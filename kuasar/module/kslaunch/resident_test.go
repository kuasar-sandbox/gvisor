// Copyright 2027 The Kuasar Sandbox Authors.
// SPDX-License-Identifier: Apache-2.0

package kslaunch

import (
	"net"
	"os"
	"testing"

	"golang.org/x/sys/unix"
)

func TestControlPacket(t *testing.T) {
	pair, err := unix.Socketpair(unix.AF_UNIX, unix.SOCK_SEQPACKET|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer unix.Close(pair[0])
	f := os.NewFile(uintptr(pair[1]), "receiver")
	conn, err := net.FileConn(f)
	f.Close()
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	for _, tt := range []struct {
		name, frame string
		count       int
		valid       bool
	}{
		{"valid", `["delete","--force"]`, 1, true},
		{"no-reply-fd", `["delete","--force"]`, 0, false},
		{"missing-command", `[]`, 1, false},
		{"malformed", `{`, 1, false},
		{"too-many-fds", `["exec"]`, 21, false},
		{"too-large", `["exec"]` + string(make([]byte, 16384)), 1, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var fds []int
			for range tt.count {
				fds = append(fds, pair[0])
			}
			if err := unix.Sendmsg(pair[0], []byte(tt.frame), unix.UnixRights(fds...), nil, 0); err != nil {
				t.Fatal(err)
			}
			args, files, err := receive(conn.(*net.UnixConn))
			defer closeGroup(files)
			if (err == nil) != tt.valid {
				t.Fatalf("args %q, files %d, err %v", args, len(files), err)
			}
			if tt.valid && (len(args) != 2 || args[0] != "delete" || len(files) != 1) {
				t.Fatalf("bad message %v", args)
			}
		})
	}
}

func TestRejectBadLaunchInputs(t *testing.T) {
	if _, err := launchNetwork(-1, "", false, true); err == nil {
		t.Fatal("accepted network change without restore")
	}
	if _, _, err := getLaunchImages(1, 1, -1, -1, "", 0, false); err == nil {
		t.Fatal("accepted invalid disk FDs")
	}
	if err := serveOne(nil, nil, "exec", nil, nil); err == nil {
		t.Fatal("accepted request without a live sandbox")
	}
}
