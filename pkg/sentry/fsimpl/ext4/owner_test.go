// Copyright 2026 The Kuasar Sandbox Authors.
// SPDX-License-Identifier: Apache-2.0

package ext4

import (
	"testing"

	"github.com/kuasar-sandbox/gvisor/pkg/abi/linux"
	"github.com/kuasar-sandbox/gvisor/pkg/sentry/kernel/auth"
)

// Overlayfs changes only the filesystem IDs of the mounter's credentials
// before creating files, directories, symlinks and nodes in an upper layer.
func TestCreateOwner(t *testing.T) {
	creds := auth.NewRootCredentials(auth.NewRootUserNamespace())
	creds.FilesystemKUID = 1000
	creds.FilesystemKGID = 1001
	for _, tc := range []struct {
		name       string
		parentMode uint16
		isDir      bool
		gid        uint32
		mode       uint16
	}{
		{"file", 0755, false, 1001, 0750},
		{"dir", 0755, true, 1001, 0750},
		{"setgid-file", 02755, false, 1002, 0750},
		{"setgid-dir", 02755, true, 1002, 02750},
	} {
		parent := &inode{mode: linux.S_IFDIR | tc.parentMode, gid: 1002}
		uid, gid, mode := initOwnerAndMode(parent, creds, 0750, tc.isDir)
		if uid != 1000 || gid != tc.gid || mode != tc.mode {
			t.Errorf("%s: got (%d, %d, %#o), want (1000, %d, %#o)", tc.name, uid, gid, mode, tc.gid, tc.mode)
		}
	}
}
