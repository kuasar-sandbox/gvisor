// Copyright 2026 The Kuasar Sandbox Authors.
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/google/subcommands"
	specs "github.com/opencontainers/runtime-spec/specs-go"
	"golang.org/x/sys/unix"
	"github.com/kuasar-sandbox/gvisor/runsc/boot/sentryapi"
	"github.com/kuasar-sandbox/gvisor/runsc/cmd/util"
	"github.com/kuasar-sandbox/gvisor/runsc/config"
	"github.com/kuasar-sandbox/gvisor/runsc/container"
	"github.com/kuasar-sandbox/gvisor/runsc/flag"
)

// KuasarMount passes private byte sources to a running Runtime Bundle.
type KuasarMount struct {
	lower, upper int
	rootExt4     bool
	disks        string
	slot         string
	fresh        uint
}

func (*KuasarMount) Name() string     { return "kuasar-mount" }
func (*KuasarMount) Synopsis() string { return "attach a Kuasar root inside the Sentry" }
func (*KuasarMount) Usage() string {
	return "kuasar-mount (--lower-fd=N | --kuasar-root-ext4) --upper-fd=M [--kuasar-disks=LIST] [--kuasar-fresh=MASK] <container id>\nkuasar-mount --kuasar-slot=BINDING <container id>\n"
}
func (m *KuasarMount) SetFlags(f *flag.FlagSet) {
	f.BoolVar(&m.rootExt4, "kuasar-root-ext4", false, "use only a writable ext4 FD for the root")
	f.StringVar(&m.disks, "kuasar-disks", "", "ordered Kuasar data disk descriptors")
	f.StringVar(&m.slot, "kuasar-slot", "", "bind a declared Kuasar data slot")
	f.UintVar(&m.fresh, "kuasar-fresh", 0, "fresh overlay initialization mask")
	f.IntVar(&m.lower, "lower-fd", -1, "authorized read-only EROFS image FD")
	f.IntVar(&m.upper, "upper-fd", -1, "authorized writable ext4 image FD")
}
func kuasarContainer(conf *config.Config, f *flag.FlagSet) (*container.Container, error) {
	if f.NArg() != 1 {
		return nil, fmt.Errorf("one Kuasar container id is required")
	}
	id := f.Arg(0)
	return container.Load(conf.RootDir, container.FullID{SandboxID: id, ContainerID: id}, container.LoadOpts{Exact: true, ReadOnly: true})
}
func (*KuasarMount) FetchSpec(conf *config.Config, f *flag.FlagSet) (string, *specs.Spec, error) {
	c, err := kuasarContainer(conf, f)
	if err != nil {
		return "", nil, err
	}
	return c.ID, c.Spec, nil
}
func kuasarFiles(lower, upper, tap int, disks string, fresh uint, rootExt4 bool) ([]*os.File, sentryapi.KuasarDisks, error) {
	ds, data, err := sentryapi.ParseKuasarDisks(disks)
	if err != nil {
		return nil, sentryapi.KuasarDisks{}, err
	}
	ds.RootExt4 = rootExt4
	root := []int{lower, upper}
	if rootExt4 {
		if lower != -1 {
			return nil, sentryapi.KuasarDisks{}, fmt.Errorf("ext4 root must omit the lower FD")
		}
		root = root[1:]
	}
	fds := append(root, data...)
	if err := ds.Validate(len(fds), fresh); err != nil {
		return nil, sentryapi.KuasarDisks{}, err
	}
	seen := map[int]bool{tap: true}
	for _, n := range fds {
		if n < 3 || seen[n] {
			return nil, sentryapi.KuasarDisks{}, fmt.Errorf("Kuasar requires distinct non-stdio image descriptors")
		}
		seen[n] = true
		if _, err := unix.FcntlInt(uintptr(n), unix.F_GETFD, 0); err != nil {
			return nil, sentryapi.KuasarDisks{}, fmt.Errorf("invalid Kuasar image descriptor %d: %w", n, err)
		}
		unix.CloseOnExec(n)
	}
	files := make([]*os.File, 0, len(fds))
	for _, n := range fds {
		files = append(files, os.NewFile(uintptr(n), "kuasar-image"))
	}
	return files, ds, nil
}

func (m *KuasarMount) Execute(_ context.Context, f *flag.FlagSet, args ...any) subcommands.ExitStatus {
	if m.slot != "" {
		if m.lower != -1 || m.upper != -1 || m.rootExt4 || m.disks != "" || m.fresh != 0 {
			return util.Errorf("slot bind cannot include boot media")
		}
		b, n, err := sentryapi.ParseKuasarBinding(m.slot)
		if err != nil {
			return util.Errorf("Kuasar slot: %v", err)
		}
		if _, err := unix.FcntlInt(uintptr(n), unix.F_GETFD, 0); err != nil {
			return util.Errorf("slot descriptor: %v", err)
		}
		unix.CloseOnExec(n)
		image := os.NewFile(uintptr(n), "kuasar-slot")
		defer image.Close()
		c, err := kuasarContainer(args[0].(*config.Config), f)
		if err != nil {
			return util.Errorf("loading Kuasar container: %v", err)
		}
		if err := c.Sandbox.BindKuasarSlot(c.ID, image, b); err != nil {
			return util.Errorf("binding Kuasar slot: %v", err)
		}
		return subcommands.ExitSuccess
	}
	files, disks, err := kuasarFiles(m.lower, m.upper, -1, m.disks, m.fresh, m.rootExt4)
	if err != nil {
		return util.Errorf("Kuasar mount: %v", err)
	}
	for _, image := range files {
		defer image.Close()
	}
	c, err := kuasarContainer(args[0].(*config.Config), f)
	if err != nil {
		return util.Errorf("loading Kuasar container: %v", err)
	}
	if err := c.Sandbox.MountKuasarRoot(c.ID, files, disks, m.fresh); err != nil {
		return util.Errorf("mounting Kuasar root: %v", err)
	}
	return subcommands.ExitSuccess
}
