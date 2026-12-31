// Copyright 2026 The Kuasar Sandbox Authors.
// SPDX-License-Identifier: Apache-2.0

package vfs_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/kuasar-sandbox/gvisor/pkg/abi/linux"
	"github.com/kuasar-sandbox/gvisor/pkg/context"
	"github.com/kuasar-sandbox/gvisor/pkg/errors/linuxerr"
	"github.com/kuasar-sandbox/gvisor/pkg/fspath"
	"github.com/kuasar-sandbox/gvisor/pkg/sentry/fsimpl/tmpfs"
	"github.com/kuasar-sandbox/gvisor/pkg/sentry/kernel/auth"
	"github.com/kuasar-sandbox/gvisor/pkg/sentry/ktime"
	"github.com/kuasar-sandbox/gvisor/pkg/sentry/pgalloc"
	"github.com/kuasar-sandbox/gvisor/pkg/sentry/vfs"
)

func TestKuasarSlotTrigger(t *testing.T) {
	var vf vfs.VirtualFilesystem
	creds := auth.NewRootCredentials(auth.NewRootUserNamespace())
	ctx := auth.ContextWithCredentials(context.Background(), creds)
	ctx = context.WithValue(ctx, ktime.CtxRealtimeClock, &ktime.SyntheticClock{})
	ctx = context.WithValue(ctx, pgalloc.CtxMemoryFile, &pgalloc.MemoryFile{})
	if err := vf.Init(ctx); err != nil {
		t.Fatal(err)
	}
	defer vf.Release(ctx)
	vf.MustRegisterFilesystemType(tmpfs.Name, &tmpfs.FilesystemType{}, &vfs.RegisterFilesystemTypeOptions{AllowUserMount: true})
	ns, err := vf.NewMountNamespace(ctx, creds, "", tmpfs.Name, &vfs.MountOptions{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ns.DecRef(ctx)
	root := ns.Root(ctx)
	defer root.DecRef(ctx)
	ctx = vfs.WithRoot(vfs.WithMountNamespace(ctx, ns), root)
	path := func(where vfs.VirtualDentry, name string) *vfs.PathOperation {
		return &vfs.PathOperation{Root: where, Start: where, Path: fspath.Parse(name)}
	}
	mkdir := func(c context.Context, where vfs.VirtualDentry, name string) error {
		return vf.MkdirAt(c, creds, path(where, name), &vfs.MkdirOptions{Mode: 0755})
	}
	lookup := func(c context.Context, where vfs.VirtualDentry, name string) error {
		vd, err := vf.GetDentryAt(c, creds, path(where, name), &vfs.GetDentryOptions{})
		if err == nil {
			vd.DecRef(c)
		}
		return err
	}
	for _, name := range []string{"sysdisks", "sysdisks/disk-1", "sysdisks/disk-7", "incoming", "results", "other", "unsafe", "late"} {
		if err := mkdir(ctx, root, name); err != nil {
			t.Fatal(name, err)
		}
	}
	mount := func(name, data string) error { return vf.MountKuasarSlot(ctx, creds, path(root, name), data) }
	if err := mount("late", "1:"); err != linuxerr.EPERM {
		t.Fatal("undeclared VFS", err)
	}
	vf.KuasarSlotMask = (1 << 1) | (1 << 7)
	vf.KuasarSlotParent, err = vf.GetDentryAt(ctx, creds, path(root, "sysdisks"), &vfs.GetDentryOptions{CheckSearchable: true})
	if err != nil {
		t.Fatal(err)
	}
	bound := false
	var opened [8]int
	ready, proceed := make(chan struct{}), make(chan struct{})
	vf.KuasarSlotOpen = func(c context.Context, v *vfs.VirtualFilesystem, i int) error {
		if !bound {
			return linuxerr.EIO
		}
		opened[i]++
		if i == 1 && opened[i] == 1 {
			close(ready)
			<-proceed
		}
		m, err := v.MountAt(c, creds, "", path(v.KuasarSlotParent, fmt.Sprintf("disk-%d", i)), tmpfs.Name, &vfs.MountOptions{})
		if err != nil {
			return err
		}
		vd := vfs.MakeVirtualDentry(m, m.Root())
		vd.IncRef()
		v.KuasarSlotDisks[i] = vd
		if i == 1 {
			return v.SymlinkAt(c, creds, path(vd, "redirect"), "a/b")
		}
		return nil
	}
	if err := mount("late", "0:"); err != linuxerr.EPERM {
		t.Fatal("undeclared ordinal", err)
	}
	for name, data := range map[string]string{"incoming": "1:612f62", "results": "1:6f7574", "other": "7:", "unsafe": "1:72656469726563742f78"} {
		if err := mount(name, data); err != nil {
			t.Fatal(name, err)
		}
	}
	if err := lookup(ctx, root, "incoming"); err != linuxerr.EIO {
		t.Fatal("before seal", err)
	}
	if err := mount("", "seal"); err != nil {
		t.Fatal(err)
	}
	if err := mount("late", "1:"); err != linuxerr.EPERM {
		t.Fatal("late registration", err)
	}

	clone := func() (context.Context, vfs.VirtualDentry, func()) {
		from, cwd := ns.Root(ctx), ns.Root(ctx)
		child, e := vf.CloneMountNamespace(ctx, creds.UserNamespace, ns, &from, &cwd, vfs.KuasarTestNSRefs{})
		if e != nil {
			t.Fatal(e)
		}
		return vfs.WithRoot(vfs.WithMountNamespace(ctx, child), from), from, func() {
			from.DecRef(ctx)
			cwd.DecRef(ctx)
			child.DecRef(ctx)
		}
	}
	detached, detachedRoot, cleanupDetached := clone()
	defer cleanupDetached()
	if err := vf.SetMountPropagation(root.Mount(), linux.MS_SHARED, true); err != nil {
		t.Fatal(err)
	}
	cc, from, cleanup := clone()
	defer cleanup()
	for _, flag := range []uint32{linux.MS_SLAVE, linux.MS_SHARED} {
		if err := vf.SetMountPropagation(from.Mount(), flag, true); err != nil {
			t.Fatal(err)
		}
	}
	probe := func(name string) (linux.Statx, error) {
		return vf.StatAt(cc, creds, path(from, name), &vfs.StatOptions{Mask: linux.STATX_MNT_ID | linux.STATX_MODE, NoAutomount: true})
	}
	mountinfo := func() string {
		var b bytes.Buffer
		if err := vf.GenerateProcMountInfo(cc, from, &b); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	trigger, err := probe("incoming")
	if err != nil || trigger.Attributes&linux.STATX_ATTR_AUTOMOUNT == 0 {
		t.Fatal("idle stat", err, trigger)
	}
	if _, err := probe("incoming/sub"); err != linuxerr.EIO {
		t.Fatal("nonterminal stat", err)
	}
	if err := lookup(ctx, root, "results"); err != linuxerr.EIO {
		t.Fatal("empty", err)
	}
	if err := mkdir(cc, from, "incoming/forbidden"); err != linuxerr.EIO {
		t.Fatal("empty write", err)
	}
	bound = true
	before := mountinfo()
	if !strings.Contains(before, " /incoming ro,") || opened != [8]int{} {
		t.Fatal("mountinfo must not trigger", before, opened)
	}
	if _, err := probe("results"); err != nil || opened != [8]int{} {
		t.Fatal("idle mount triggered", err, opened)
	}
	op := path(from, "incoming")
	op.ResolveFlags = linux.RESOLVE_NO_XDEV
	if _, err := vf.GetDentryAt(cc, creds, op, &vfs.GetDentryOptions{}); err != linuxerr.EXDEV || opened != [8]int{} {
		t.Fatal("no-xdev", err, opened)
	}

	errs := make(chan error, 32)
	go func() { errs <- mkdir(cc, from, "incoming/sub") }()
	select {
	case <-ready:
	case err := <-errs:
		t.Fatal("did not reach assembly", err)
	case <-time.After(3 * time.Second):
		t.Fatal("assembly timeout")
	}
	joined := make(chan error, 1)
	go func() {
		st, e := probe("incoming")
		if e == nil && (st.MntID == trigger.MntID || st.Attributes&linux.STATX_ATTR_AUTOMOUNT != 0) {
			e = fmt.Errorf("reported stale trigger, mnt %d", st.MntID)
		}
		joined <- e
	}()
	// A separate ordinal must make progress while the first is pending.
	go func() { errs <- mkdir(cc, from, "other/marker") }()
	select {
	case err := <-errs:
		if err != nil {
			t.Fatal("other disk", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("blocked independent disk")
	}
	select {
	case err := <-joined:
		t.Fatal("stat did not join pending projection", err)
	case <-time.After(10 * time.Millisecond):
	}
	close(proceed)
	if err := <-errs; err != nil {
		t.Fatal(err)
	}
	if err := <-joined; err != nil {
		t.Fatal(err)
	}
	if err := lookup(ctx, root, "sysdisks/disk-1/a/b/sub"); err != nil {
		t.Fatal("deep path", err)
	}
	if err := lookup(ctx, root, "sysdisks/disk-7/marker"); err != nil {
		t.Fatal("whole disk", err)
	}
	if err := lookup(cc, from, "incoming/forbidden"); err != linuxerr.ENOENT {
		t.Fatal("empty write persisted", err)
	}
	if err := lookup(detached, detachedRoot, "incoming"); err != linuxerr.EIO {
		t.Fatal("missing propagation", err)
	}
	if err := lookup(cc, from, "unsafe"); err != linuxerr.ENOTDIR && err != linuxerr.ELOOP {
		t.Fatal("symlink projection", err)
	}
	if err := lookup(cc, from, "incoming/x"); err != linuxerr.ENOENT {
		t.Fatal("redirect followed", err)
	}
	if err := lookup(cc, from, "incoming/../other/marker"); err != nil {
		t.Fatal("mount parent", err)
	}
	if st, err := probe("results"); err != nil || st.Attributes&linux.STATX_ATTR_AUTOMOUNT == 0 {
		t.Fatal("projected idle sibling", err)
	}
	for i := 0; i < 32; i++ {
		go func() { errs <- lookup(cc, from, "results") }()
	}
	for i := 0; i < 32; i++ {
		if err := <-errs; err != nil {
			t.Fatal("racing projection", err)
		}
	}
	if opened != [8]int{1: 1, 7: 1} {
		t.Fatal("duplicate assembly", opened)
	}
	if err := lookup(ctx, root, "sysdisks/disk-1/out"); err != nil {
		t.Fatal("missing sibling", err)
	}
	if err := lookup(cc, from, "results/sub"); err != linuxerr.ENOENT {
		t.Fatal("leaked sibling", err)
	}
	after := mountinfo()
	if strings.Count(after, " /incoming ") != 2 || strings.Count(after, " /results ") != 2 || strings.Count(after, " /unsafe ") != 1 {
		t.Fatal(after)
	}
	for _, line := range strings.Split(before, "\n") {
		if strings.Contains(line, " /incoming ") && !strings.Contains(after, line+"\n") {
			t.Fatal("trigger mountinfo changed", line, after)
		}
	}
}
