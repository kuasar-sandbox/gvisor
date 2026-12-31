// Copyright 2026 The Kuasar Sandbox Authors.
// SPDX-License-Identifier: Apache-2.0

package vfs

import (
	"encoding/hex"
	"path"
	"strings"

	"github.com/kuasar-sandbox/gvisor/pkg/abi/linux"
	"github.com/kuasar-sandbox/gvisor/pkg/context"
	"github.com/kuasar-sandbox/gvisor/pkg/errors/linuxerr"
	"github.com/kuasar-sandbox/gvisor/pkg/fspath"
	"github.com/kuasar-sandbox/gvisor/pkg/sentry/kernel/auth"
)

// Each trigger has its own tmpfs. Namespace clones share the filesystem
// (hence this descriptor) but have distinct Mounts. target pins the original
// mount, where projections must be installed to reach all followers.
//
// +stateify savable
type kuasarSlot struct {
	target  VirtualDentry
	disk    int
	subpath string
}

// KuasarSlotLock serializes binding, assembly and projection for one data
// disk. The returned function releases the lock. Acquire before mountMu and
// filesystem locks. Never hold this across a kernel pause.
func (vf *VirtualFilesystem) KuasarSlotLock(disk int) func() {
	mu := &vf.kuasarSlotMu[disk]
	mu.Lock()
	return mu.Unlock
}

func (vf *VirtualFilesystem) releaseKuasarSlots(ctx context.Context) {
	for _, s := range vf.kuasarSlots {
		s.target.DecRef(ctx)
	}
	for _, vd := range vf.KuasarSlotDisks {
		if vd.Ok() {
			vd.DecRef(ctx)
		}
	}
	if vf.KuasarSlotParent.Ok() {
		vf.KuasarSlotParent.DecRef(ctx)
	}
}

func parseKuasarSlot(data string) (int, string, error) {
	// One decimal digit, a colon, and the canonical hex encoding of a
	// relative path. An empty path selects the disk root.
	if len(data) < 2 || data[0] < '0' || data[0] > '7' || data[1] != ':' {
		return 0, "", linuxerr.EINVAL
	}
	b, err := hex.DecodeString(data[2:])
	sub := string(b)
	if err != nil || hex.EncodeToString(b) != data[2:] || strings.ContainsRune(sub, 0) ||
		(sub != "" && (sub == "." || sub == ".." || strings.HasPrefix(sub, "../") || path.IsAbs(sub) || path.Clean(sub) != sub)) {
		return 0, "", linuxerr.EINVAL
	}
	return int(data[0] - '0'), sub, nil
}

// MountKuasarSlot installs a read-only placeholder or ends registration.
// Only the trusted initial thread group may call this, before launching any
// workload. The runtime has already selected which ordinals are slots.
func (vf *VirtualFilesystem) MountKuasarSlot(ctx context.Context, creds *auth.Credentials, target *PathOperation, data string) error {
	vf.kuasarRegisterMu.Lock()
	defer vf.kuasarRegisterMu.Unlock()
	if vf.KuasarSlotMask == 0 || !vf.KuasarSlotParent.Ok() || vf.KuasarSlotOpen == nil || vf.kuasarSlotsSealed.Load() {
		return linuxerr.EPERM
	}
	if data == "seal" {
		vf.kuasarSlotsSealed.Store(true)
		return nil
	}
	disk, sub, err := parseKuasarSlot(data)
	if err != nil {
		return err
	}
	if vf.KuasarSlotMask&(1<<disk) == 0 {
		return linuxerr.EPERM
	}
	op := *target
	op.ResolveFlags |= linux.RESOLVE_NO_SYMLINKS
	point, err := vf.GetDentryAt(ctx, creds, &op, &GetDentryOptions{CheckSearchable: true})
	if err != nil {
		return err
	}
	defer point.DecRef(ctx)
	mnt, err := vf.MountDisconnected(ctx, creds, "sandbox-disk", "tmpfs", &MountOptions{
		Flags:    MountFlags{NoDev: true, NoSUID: true},
		ReadOnly: true, Locked: true, lockReadOnly: true,
		GetFilesystemOptions: GetFilesystemOptions{InternalMount: true, Data: "mode=0555"},
	})
	if err != nil {
		return err
	}
	defer mnt.DecRef(ctx)
	slot := &kuasarSlot{target: MakeVirtualDentry(mnt, mnt.root), disk: disk, subpath: sub}
	mnt.fs.kuasarSlot = slot
	if err := vf.attachKuasarMount(ctx, mnt, point); err != nil {
		return err
	}
	slot.target.IncRef()
	vf.kuasarSlots = append(vf.kuasarSlots, slot)
	return nil
}

// attachKuasarMount is like ConnectMountAt for a pinned mount point. Never
// follow a new mount stacked on the selected directory. Propagation uses
// the normal peer and follower machinery.
func (vf *VirtualFilesystem) attachKuasarMount(ctx context.Context, mnt *Mount, target VirtualDentry) error {
	vf.lockMounts()
	defer vf.unlockMounts(ctx)
	target.IncRef()
	mp, err := vf.lockMountpoint(target)
	if err != nil {
		return err
	}
	if mp != target || mp.mount.neverConnected() || mp.mount.ns != vf.KuasarSlotParent.mount.ns || mp.dentry == mnt.root {
		mp.dentry.mu.Unlock()
		vf.delayDecRef(mp)
		return linuxerr.EBUSY
	}
	return vf.attachTreeLocked(ctx, mnt, mp, false)
}

// kuasarDirectory walks one component at a time. Even a prepopulated disk
// must not redirect a projection through a symlink or another mount. Each
// mkdir is relative to the last pinned directory and runs as the outer owner.
func (vf *VirtualFilesystem) kuasarDirectory(ctx context.Context, creds *auth.Credentials, root VirtualDentry, subpath string) (VirtualDentry, error) {
	cur := root
	cur.IncRef()
	for it := fspath.Parse(subpath).Begin; it.Ok(); it = it.Next() {
		op := &PathOperation{
			Root: root, Start: cur, Path: fspath.Parse(it.String()),
			ResolveFlags: linux.RESOLVE_NO_SYMLINKS | linux.RESOLVE_NO_XDEV,
		}
		opts := &GetDentryOptions{CheckSearchable: true}
		next, err := vf.GetDentryAt(ctx, creds, op, opts)
		if err == linuxerr.ENOENT {
			if err = vf.MkdirAt(ctx, creds, op, &MkdirOptions{Mode: 0755}); err == nil || err == linuxerr.EEXIST {
				next, err = vf.GetDentryAt(ctx, creds, op, opts)
			}
		}
		cur.DecRef(ctx)
		if err != nil {
			return VirtualDentry{}, err
		}
		cur = next
	}
	return cur, nil
}

func (vf *VirtualFilesystem) projectKuasarSlot(ctx context.Context, s *kuasarSlot) error {
	// A caller in a detached/private clone may be missing an existing
	// projection. Never stack a second one in the original namespace.
	if old := vf.getMountAt(ctx, s.target.mount, s.target.dentry); old != nil {
		old.DecRef(ctx)
		return linuxerr.EIO
	}
	vf.lockMounts()
	ns := s.target.mount.ns
	ok := ns != nil && !s.target.mount.umounted && ns.TryIncRef()
	vf.unlockMounts(ctx)
	if !ok {
		return linuxerr.EIO
	}
	defer ns.DecRef(ctx)
	creds := auth.NewRootCredentials(ns.Owner)
	ctx = auth.ContextWithCredentials(WithMountNamespace(ctx, ns), creds)
	if !vf.KuasarSlotDisks[s.disk].Ok() {
		if vf.KuasarSlotOpen == nil {
			return linuxerr.EIO
		}
		if err := vf.KuasarSlotOpen(ctx, vf, s.disk); err != nil {
			return err
		}
	}
	disk := vf.KuasarSlotDisks[s.disk]
	if !disk.Ok() {
		return linuxerr.EIO
	}
	source, err := vf.kuasarDirectory(ctx, creds, disk, s.subpath)
	if err != nil {
		return err
	}
	defer source.DecRef(ctx)
	opts := source.mount.Options()
	opts.Flags.NoDev = true
	opts.Flags.NoSUID = true
	opts.Locked = true
	mnt := vf.NewDisconnectedMount(source.mount.fs, source.dentry, &opts)
	defer mnt.DecRef(ctx)
	return vf.attachKuasarMount(ctx, mnt, s.target)
}

func (vf *VirtualFilesystem) followKuasarSlot(ctx context.Context, rp *ResolvingPath, s *kuasarSlot, noAuto bool) error {
	// A terminal AT_NO_AUTOMOUNT joins an in-flight lookup. Only an idle
	// trigger may be reported without assembling or projecting a disk.
	defer vf.KuasarSlotLock(s.disk)()
	m := vf.getMountAt(ctx, rp.mount, rp.start)
	if m == nil {
		if noAuto && rp.Done() {
			return nil
		}
		if !vf.kuasarSlotsSealed.Load() {
			return linuxerr.EIO
		}
		if err := vf.projectKuasarSlot(ctx, s); err != nil {
			return err
		}
		m = vf.getMountAt(ctx, rp.mount, rp.start)
		if m == nil {
			// The selected namespace didn't receive propagation.
			return linuxerr.EIO
		}
	}
	// The triggering component was consumed by ResolvingPath.handleError.
	// Borrow m.root from m without consuming another path component.
	rp.decRefStartAndMount(ctx)
	rp.mount = m
	rp.start = m.root
	rp.flags = rp.flags&^rpflagsHaveStartRef | rpflagsHaveMountRef
	return nil
}
