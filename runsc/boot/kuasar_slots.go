// Copyright 2026 The Kuasar Sandbox Authors.
// SPDX-License-Identifier: Apache-2.0

package boot

import (
	"fmt"
	"os"
	"strings"

	"golang.org/x/sys/unix"
	"github.com/kuasar-sandbox/gvisor/pkg/context"
	"github.com/kuasar-sandbox/gvisor/pkg/errors/linuxerr"
	"github.com/kuasar-sandbox/gvisor/pkg/fd"
	"github.com/kuasar-sandbox/gvisor/pkg/fspath"
	"github.com/kuasar-sandbox/gvisor/pkg/sentry/checkpoint"
	"github.com/kuasar-sandbox/gvisor/pkg/sentry/fsimpl/ext4"
	"github.com/kuasar-sandbox/gvisor/pkg/sentry/kernel/auth"
	"github.com/kuasar-sandbox/gvisor/pkg/sentry/vfs"
	"github.com/kuasar-sandbox/gvisor/runsc/boot/sentryapi"
)

// Private byte sources live in the loader, outside the saved object graph.
// Once opened, the filesystem owns its descriptor and restores it by key.
type kuasarSlots struct {
	disks []sentryapi.KuasarDisk
	// serialized by Loader.mu on bind
	seen map[kuasarIdentity]int
	// serialized with first access by the corresponding VFS slot lock
	media [8]*fd.FD
}

func (s *kuasarSlots) close() {
	if s != nil {
		for _, f := range s.media {
			if f != nil {
				f.Close()
			}
		}
	}
}

func (l *Loader) slotResource(i int) checkpoint.ResourceID {
	return checkpoint.ResourceID{ContainerName: l.root.containerName, Path: fmt.Sprintf("/sysdisks/disk-%d", i)}
}

// At restore, ext4.CompleteRestore consumes and removes its descriptor from
// fdmap. Only bound, unopened slots should have a descriptor left over.
func (l *Loader) setupKuasarSlots(ctx context.Context, c *auth.Credentials, root vfs.VirtualDentry, ds sentryapi.KuasarDisks, seen map[kuasarIdentity]int, images []*fd.FD, fdmap map[checkpoint.ResourceID]int) error {
	vf := l.k.VFS()
	var mask uint8
	for i, d := range ds.Data {
		if d.Slot {
			mask |= 1 << i
		}
	}
	if fdmap != nil && mask != vf.KuasarSlotMask {
		return fmt.Errorf("Kuasar: inconsistent slot declaration")
	}
	if mask == 0 {
		return nil
	}
	s := &kuasarSlots{disks: ds.Data, seen: seen}
	if fdmap == nil {
		op := vfs.PathOperation{Root: root, Start: root, Path: fspath.Parse("/sysdisks")}
		parent, err := vf.GetDentryAt(ctx, c, &op, &vfs.GetDentryOptions{CheckSearchable: true})
		if err != nil {
			return fmt.Errorf("Kuasar slot directory: %w", err)
		}
		vf.KuasarSlotParent = parent
		vf.KuasarSlotMask = mask
	} else if !vf.KuasarSlotParent.Ok() {
		return fmt.Errorf("Kuasar: missing slot directory")
	}
	mounts := kuasarMounts(ds)
	for i, d := range ds.Data {
		if !d.Slot {
			continue
		}
		if fdmap == nil {
			if d.Binding != "" {
				s.media[i] = fd.New(images[mounts[i+1].first].Release())
			}
			continue
		}
		key := l.slotResource(i)
		raw, unused := fdmap[key]
		opened := vf.KuasarSlotDisks[i].Ok()
		if (d.Binding != "") != (opened || unused) || (opened && unused) {
			s.close()
			return fmt.Errorf("Kuasar: inconsistent slot state at %d", i)
		}
		if unused {
			s.media[i] = fd.New(raw)
			delete(fdmap, key)
		}
	}
	l.kuasarSlots = s
	vf.KuasarSlotOpen = l.openKuasarSlot
	return nil
}

// bindKuasarSlot runs under Loader.mu and the capture gate. Never replace an
// acknowledged descriptor, even on a duplicate delivery after a lost reply.
func (l *Loader) bindKuasarSlot(b sentryapi.KuasarBinding, file *os.File) error {
	if err := b.Validate(); err != nil {
		return err
	}
	s := l.kuasarSlots
	if b.Index >= len(s.disks) {
		return fmt.Errorf("undeclared Kuasar slot %d", b.Index)
	}
	unlock := l.k.VFS().KuasarSlotLock(b.Index)
	defer unlock()
	d := &s.disks[b.Index]
	if !d.Slot || d.Name != b.Name || (d.Capacity != 0 && d.Capacity != b.Size) {
		return fmt.Errorf("Kuasar slot declaration mismatch")
	}
	image, err := fd.NewFromFile(file)
	if err != nil {
		return err
	}
	defer image.Close()
	id, size, err := kuasarImage(image, b.Index, false)
	if err != nil {
		return err
	}
	if size != b.Size {
		return fmt.Errorf("Kuasar slot backing size mismatch")
	}
	if d.Binding != "" {
		if d.Binding == b.Binding && d.Size == size && s.seen[id] == b.Index+1 {
			return nil
		}
		return fmt.Errorf("Kuasar slot already bound")
	}
	if _, dup := s.seen[id]; dup {
		return fmt.Errorf("aliased Kuasar slot backing")
	}
	parts := strings.Split(*l.kuasarRoot.Load(), ";")
	parts[b.Index+1] = fmt.Sprintf("%s:slot:%d:%s:ext4:%d", d.Name, d.Capacity, b.Binding, size)
	layout := strings.Join(parts, ";")
	s.seen[id] = b.Index + 1
	d.Binding, d.Size = b.Binding, size
	s.media[b.Index] = fd.New(image.Release())
	l.kuasarRoot.Store(&layout)
	return nil
}

// Called under the VFS slot lock. The mount point is a pinned directory in
// the outer Runtime Bundle, never a path resolved against the caller's root.
func (l *Loader) openKuasarSlot(_ context.Context, vf *vfs.VirtualFilesystem, i int) error {
	if vf.KuasarSlotDisks[i].Ok() {
		return nil
	}
	s := l.kuasarSlots
	image := s.media[i]
	if image == nil {
		return linuxerr.EIO
	}
	raw, err := unix.Dup(image.FD())
	if err != nil {
		return linuxerr.EIO
	}
	ctx := l.k.SupervisorContext()
	c := auth.NewRootCredentials(l.k.RootUserNamespace())
	op := vfs.PathOperation{Root: vf.KuasarSlotParent, Start: vf.KuasarSlotParent, Path: fspath.Parse(fmt.Sprintf("disk-%d", i))}
	opts := vfs.MountOptions{GetFilesystemOptions: ext4MountOptions(fd.New(raw), l.slotResource(i))}
	m, err := vf.MountAt(ctx, c, "sandbox-disk", &op, ext4.Name, &opts)
	if err != nil {
		return linuxerr.EIO
	}
	vd := vfs.MakeVirtualDentry(m, m.Root())
	vd.IncRef()
	vf.KuasarSlotDisks[i] = vd
	image.Close()
	s.media[i] = nil
	return nil
}
