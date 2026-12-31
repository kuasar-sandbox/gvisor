// Copyright 2026 The Kuasar Sandbox Authors.
// SPDX-License-Identifier: Apache-2.0
package kslaunch

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	specs "github.com/opencontainers/runtime-spec/specs-go"
	"github.com/kuasar-sandbox/gvisor/runsc/config"
	"github.com/kuasar-sandbox/gvisor/runsc/specutils"
	"github.com/kuasar-sandbox/gvisor/runsc/version"
)

var bootSpec *specs.Spec

func fixedSpec(dir string, conf *config.Config) (*specs.Spec, error) {
	var b struct {
		Bundle, Control, Build string
		Capacity               uint64
	}
	var buf [8192]byte
	n, err := peer.Read(buf[:])
	if err != nil {
		return nil, err
	}
	if n == len(buf) || json.Unmarshal(buf[:n], &b) != nil || version.Version() != "kuasar-v1-"+b.Build || !filepath.IsAbs(b.Bundle) || !regexp.MustCompile("^[0-9a-f]{32}$").MatchString(b.Control) || b.Capacity == 0 || b.Capacity > 1<<62 {
		return nil, fmt.Errorf("invalid boot identity")
	}
	bundle, empty := b.Bundle, filepath.Join(dir, "empty")
	caps := strings.Fields("CAP_SYS_ADMIN CAP_SYS_CHROOT CAP_SETUID CAP_SETGID CAP_DAC_OVERRIDE CAP_KILL CAP_CHOWN CAP_FOWNER CAP_SETPCAP CAP_NET_ADMIN CAP_NET_RAW CAP_MKNOD CAP_SYS_PTRACE CAP_DAC_READ_SEARCH CAP_FSETID CAP_SYS_RESOURCE")
	type object = map[string]any
	var ns []object
	for _, kind := range []string{"mount", "pid", "uts", "ipc", "network"} {
		ns = append(ns, object{"type": kind})
	}
	oci := object{
		"ociVersion":  "1.0.2",
		"root":        object{"path": empty, "readonly": true},
		"annotations": object{"dev.kuasar.sandbox.root": "v1", "dev.gvisor.spec.rootfs.type": "erofs", "dev.gvisor.spec.rootfs.source": bundle},
		"process":     object{"args": []string{"/sbin/init", "sentry", b.Control}, "cwd": "/", "user": object{"uid": 0, "gid": 0}, "env": []string{"PATH=/bin:/sbin:/opt/sandbox-runtime/bin:/usr/bin"}, "capabilities": object{"bounding": caps, "effective": caps, "permitted": caps}},
		"mounts":      []object{{"type": "proc", "source": "proc", "destination": "/proc"}, {"type": "sysfs", "source": "sysfs", "destination": "/sys"}, {"type": "tmpfs", "source": "tmpfs", "destination": "/dev"}},
		"linux":       object{"namespaces": ns, "resources": object{"memory": object{"limit": b.Capacity}}},
	}
	data, err := json.Marshal(oci)
	if err != nil {
		return nil, err
	}

	var spec specs.Spec
	if err := json.Unmarshal(data, &spec); err != nil {
		return nil, err
	}
	sf, err := specutils.CopySpec(&spec)
	if err != nil {
		return nil, err
	}
	defer sf.Close()
	bootSpec, err = specutils.ReadSpecFromFile(dir, sf, specutils.SpecOpts{Conf: conf})
	return bootSpec, err
}
