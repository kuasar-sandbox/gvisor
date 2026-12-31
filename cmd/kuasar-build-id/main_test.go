// Copyright 2027 The Kuasar Sandbox Authors.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"strings"
	"testing"
)

func TestIdentity(t *testing.T) {
	const root = `{"Module":{"Path":"github.com/kuasar-sandbox/gvisor","Version":"v0.1.0","Sum":"h1:abc"}}`
	const dep = `{"Module":{"Path":"example.org/foo","Version":"v1.0.0","Sum":"h1:def"}}`
	id, err := identity([]byte(root+dep), "go1")
	if err != nil || len(id) != len("kuasar-v1-")+64 {
		t.Fatal(id, err)
	}
	if got, err := identity([]byte(dep+root+dep), "go1"); err != nil || got != id {
		t.Fatal(got, err)
	}
	for _, g := range []string{dep, root + strings.Replace(dep, "h1:def", "", 1), root + strings.Replace(dep, `"Sum"`, `"Replace":{},"Sum"`, 1), root + dep + strings.Replace(dep, "def", "def2", 1)} {
		if _, err := identity([]byte(g), "go1"); err == nil {
			t.Fatalf("accepted %s", g)
		}
	}
	for _, g := range []string{root, root + strings.Replace(dep, "def", "xxx", 1), strings.Replace(root, "v0.1.0", "v0.1.1", 1) + dep} {
		if got, err := identity([]byte(g), "go1"); err != nil || got == id {
			t.Fatal(got, err)
		}
	}
	if got, _ := identity([]byte(root+dep), "go2"); got == id {
		t.Fatal("toolchain ignored")
	}
}
