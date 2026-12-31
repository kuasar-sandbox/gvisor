// Copyright 2026 The Kuasar Sandbox Authors.
// SPDX-License-Identifier: Apache-2.0

package boot

import (
	"fmt"
	"strings"

	"golang.org/x/sys/unix"
	"github.com/kuasar-sandbox/gvisor/pkg/fd"
	"github.com/kuasar-sandbox/gvisor/runsc/boot/sentryapi"
)

type kuasarMount struct {
	destination string
	first       int // First image in the private payload.
	overlay     bool
	slot        bool
}

// kuasarMounts defines a single FD order and fixed trusted destinations for
// cold attachment, checkpoint layout validation and restore resource IDs.
func kuasarMounts(disks sentryapi.KuasarDisks) []kuasarMount {
	mounts := []kuasarMount{{destination: "/sysroot", overlay: !disks.RootExt4}}
	next := 2
	if disks.RootExt4 {
		next = 1
	}
	for i, d := range disks.Data {
		mounts = append(mounts, kuasarMount{destination: fmt.Sprintf("/sysdisks/disk-%d", i), first: next, overlay: d.Overlay, slot: d.Slot})
		if d.Slot && d.Binding == "" {
			continue
		}
		next++
		if d.Overlay {
			next++
		}
	}
	return mounts
}

// kuasarDiskLayout validates all capabilities before touching any filesystem.
// Retain the root-only v1 layout. The supervisor authorizes disk generations:
// record ordered identities, roles and lengths, never host inode numbers.
func kuasarDiskLayout(images []*fd.FD, disks sentryapi.KuasarDisks, fresh uint) (string, error) {
	return checkKuasarLayout(images, disks, fresh, make(map[kuasarIdentity]int))
}
func checkKuasarLayout(images []*fd.FD, disks sentryapi.KuasarDisks, fresh uint, seen map[kuasarIdentity]int) (string, error) {
	if err := disks.Validate(len(images), fresh); err != nil {
		return "", err
	}

	var layout strings.Builder
	for i, m := range kuasarMounts(disks) {
		if i != 0 {
			fmt.Fprintf(&layout, ";%s:", disks.Data[i-1].Name)
		}
		if m.slot {
			d := disks.Data[i-1]
			fmt.Fprintf(&layout, "slot:%d:%s:", d.Capacity, d.Binding)
			if d.Binding == "" {
				continue
			}
		}
		last := m.first
		if m.overlay {
			last++
		}
		for j := m.first; j <= last; j++ {
			id, size, err := kuasarImage(images[j], j, j < last)
			if err != nil {
				return "", err
			}
			if _, dup := seen[id]; dup {
				return "", fmt.Errorf("Kuasar image %d: aliased backing file", j)
			}
			if m.slot && size != disks.Data[i-1].Size {
				return "", fmt.Errorf("slot image size mismatch at %d", i-1)
			}
			seen[id] = i
			if j < last {
				fmt.Fprintf(&layout, "erofs:%d,", size)
			} else {
				fmt.Fprintf(&layout, "ext4:%d", size)
			}
		}
	}
	return layout.String(), nil
}

type kuasarIdentity struct{ dev, ino uint64 }

func kuasarImage(image *fd.FD, j int, lower bool) (kuasarIdentity, int64, error) {
	raw := image.FD()
	flags, err := unix.FcntlInt(uintptr(raw), unix.F_GETFL, 0)
	if err != nil {
		return kuasarIdentity{}, 0, err
	}
	mode := unix.O_RDWR
	if lower {
		mode = unix.O_RDONLY
	}
	if flags&unix.O_ACCMODE != mode || flags&(unix.O_APPEND|unix.O_PATH) != 0 {
		return kuasarIdentity{}, 0, fmt.Errorf("Kuasar image %d: incompatible access", j)
	}
	var st unix.Stat_t
	if err := unix.Fstat(raw, &st); err != nil {
		return kuasarIdentity{}, 0, err
	}
	if st.Mode&unix.S_IFMT != unix.S_IFREG || st.Size <= 0 {
		return kuasarIdentity{}, 0, fmt.Errorf("Kuasar image %d: require a nonempty regular byte source", j)
	}
	return kuasarIdentity{st.Dev, st.Ino}, st.Size, nil

}
