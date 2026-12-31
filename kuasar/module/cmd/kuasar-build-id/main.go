// Copyright 2027 The Kuasar Sandbox Authors.
// SPDX-License-Identifier: Apache-2.0

// Command kuasar-build-id computes the same Sentry identity in both consumers.
// Run inside the consumer module, before linking either executable.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strings"
)

const fork = "github.com/kuasar-sandbox/gvisor"

type module struct {
	Path, Version, Sum string
	Replace            *module
}

func identity(graph []byte, version string) (string, error) {
	mods := make(map[string]string)
	dec := json.NewDecoder(bytes.NewReader(graph))
	for dec.More() {
		var pkg struct{ Module *module }
		if err := dec.Decode(&pkg); err != nil {
			return "", err
		}
		m := pkg.Module
		if m == nil {
			continue
		}
		if m.Replace != nil || m.Version == "" || !strings.HasPrefix(m.Sum, "h1:") {
			return "", fmt.Errorf("unverified Sentry dependency %s (need an immutable version without replace)", m.Path)
		}
		line := m.Path + " " + m.Version + " " + m.Sum
		if old, ok := mods[m.Path]; ok && old != line {
			return "", fmt.Errorf("inconsistent Sentry dependency %s", m.Path)
		}
		mods[m.Path] = line
	}
	if _, ok := mods[fork]; !ok {
		return "", fmt.Errorf("missing %s", fork)
	}
	lines := make([]string, 0, len(mods))
	for _, line := range mods {
		lines = append(lines, line)
	}
	sort.Strings(lines)
	manifest := "kuasar-launch/1 linux/amd64 GOAMD64=v1 CGO_ENABLED=0 -trimpath -s -w\n" + version + "\n" + strings.Join(lines, "\n") + "\n"
	return fmt.Sprintf("kuasar-v1-%x", sha256.Sum256([]byte(manifest))), nil
}

func main() {
	log.SetFlags(0)
	env := exec.Command("go", "env", "GOVERSION", "GOOS", "GOARCH", "GOAMD64", "CGO_ENABLED", "GOEXPERIMENT")
	env.Stderr = os.Stderr
	out, err := env.Output()
	if err != nil {
		log.Fatal(err)
	}
	if string(out) != runtime.Version()+"\nlinux\namd64\nv1\n0\n\n" {
		log.Fatalf("unexpected Sentry build environment %q", out)
	}
	cmd := exec.Command("go", "list", "-mod=readonly", "-deps", "-json=Module", fork+"/runsc/cmd/sentry")
	cmd.Stderr = os.Stderr
	graph, err := cmd.Output()
	if err != nil {
		log.Fatal(err)
	}
	id, err := identity(graph, runtime.Version())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(id)
}
