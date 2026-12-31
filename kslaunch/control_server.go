// Copyright 2026 The Kuasar Sandbox Authors.
// SPDX-License-Identifier: Apache-2.0

package kslaunch

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/kuasar-sandbox/gvisor/pkg/sentry/control/controlapi"
	"github.com/kuasar-sandbox/gvisor/runsc/boot/sentryapi"
	"github.com/kuasar-sandbox/gvisor/runsc/config"
	"github.com/kuasar-sandbox/gvisor/runsc/sandbox"
	"github.com/kuasar-sandbox/gvisor/runsc/specutils"
)

// serveOne uses only the sandbox held by this launcher. The listener owns the
// received descriptors, except that relay pipes are released before WaitPID.
func serveOne(c *config.Config, s *sandbox.Sandbox, action string, args []string, files []*os.File) error {
	if c == nil || s == nil || s.ID == "" || s.NoRootContainer {
		return fmt.Errorf("missing Kuasar root")
	}
	for _, file := range files {
		if file == nil {
			return fmt.Errorf("missing descriptor")
		}
	}
	switch action {
	case "exec":
		return serveRelay(c, s, args, files)
	case "kuasar-mount":
		return serveMount(s, args, files)
	case "kuasar-network":
		f := flag.NewFlagSet(action, flag.ContinueOnError)
		f.SetOutput(io.Discard)
		setting := f.String("kuasar-net", "", "Kuasar IPv4 configuration")
		if err := f.Parse(args); err != nil {
			return err
		}
		if f.NArg() != 0 || *setting == "" || len(files) != 0 {
			return fmt.Errorf("expected network identity only")
		}
		return s.ConfigureKuasarNetwork(s.ID, *setting)
	default:
		return fmt.Errorf("unsupported Kuasar control action %q", action)
	}
}

func serveRelay(c *config.Config, s *sandbox.Sandbox, args []string, files []*os.File) error {
	if len(args) != 2 || len(files) != 2 {
		return fmt.Errorf("relay requires mode, control ID, stdin and stdout")
	}
	switch args[0] {
	case "--host", "--guest", "--forward":
	default:
		return fmt.Errorf("unsupported relay mode")
	}
	p := bootSpec.Process
	if p == nil || len(p.Args) != 3 || p.Args[0] != "/sbin/init" || p.Args[1] != "sentry" ||
		p.Args[2] == "" || p.Args[2] != args[1] || p.User.UID != 0 || p.User.GID != 0 ||
		len(p.User.AdditionalGids) != 0 || p.Terminal || p.Capabilities == nil {
		return fmt.Errorf("incompatible relay init configuration")
	}
	caps, err := specutils.Capabilities(c.EnableRaw, p.Capabilities)
	if err != nil {
		return err
	}
	null, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	req := &controlapi.ExecArgs{
		ContainerID:      s.ID,
		Argv:             []string{"/opt/sandbox-runtime/bin/sandbox-init", "sentry-relay", args[0], args[1]},
		Envv:             p.Env,
		WorkingDirectory: p.Cwd,
		Capabilities:     caps,
		NoNewPrivileges:  p.NoNewPrivileges,
		SupportTTYs:      true,
		FilePayload:      controlapi.NewFilePayload(map[int]*os.File{0: files[0], 1: files[1], 2: null}, nil),
	}
	pid, err := s.Execute(c, req)
	// Sentry now has its own copies. A surviving launcher copy would prevent
	// EOF detection in the host or guest and could hang checkpoint draining.
	_ = files[0].Close()
	_ = files[1].Close()
	_ = null.Close()
	if err != nil {
		return err
	}
	if args[0] == "--forward" {
		fmt.Fprintln(os.Stderr, "kuasar-launch: forward relay started")
	}
	ws, err := s.WaitPID(s.ID, pid)
	if err != nil {
		return err
	}
	if !ws.Exited() || ws.ExitStatus() != 0 {
		return fmt.Errorf("relay status %#x", uint32(ws))
	}
	return nil
}

// Disk numbers are positions in the SCM_RIGHTS array, starting at 3. They
// never name descriptors in the launcher's own descriptor table.
func serveMount(s *sandbox.Sandbox, args []string, files []*os.File) error {
	f := flag.NewFlagSet("kuasar-mount", flag.ContinueOnError)
	f.SetOutput(io.Discard)
	lo := f.Int("lower-fd", -1, "EROFS root")
	up := f.Int("upper-fd", -1, "ext4 root")
	single := f.Bool("kuasar-root-ext4", false, "ext4 root without lower")
	disks := f.String("kuasar-disks", "", "data descriptors")
	fresh := f.Uint("kuasar-fresh", 0, "fresh overlays")
	slot := f.String("kuasar-slot", "", "late binding")
	if err := f.Parse(args); err != nil {
		return err
	}
	if f.NArg() != 0 {
		return fmt.Errorf("unexpected mount arguments")
	}
	if *slot != "" {
		b, n, err := sentryapi.ParseKuasarBinding(*slot)
		if err != nil {
			return err
		}
		if f.NFlag() != 1 || n != 3 || len(files) != 1 {
			return fmt.Errorf("slot requires exactly one image")
		}
		return s.BindKuasarSlot(s.ID, files[0], b)
	}
	ds, data, err := sentryapi.ParseKuasarDisks(*disks)
	if err != nil {
		return err
	}
	ds.RootExt4 = *single
	numbers := []int{*lo, *up}
	if ds.RootExt4 {
		if *lo != -1 {
			return fmt.Errorf("ext4 root must omit the lower FD")
		}
		numbers = numbers[1:]
	}
	numbers = append(numbers, data...)
	if len(numbers) != len(files) {
		return fmt.Errorf("mount descriptor count mismatch")
	}
	if err := ds.Validate(len(files), *fresh); err != nil {
		return err
	}
	ordered := make([]*os.File, len(files))
	seen := make([]bool, len(files))
	for i, n := range numbers {
		if n < 3 || n-3 >= len(files) || seen[n-3] {
			return fmt.Errorf("invalid or duplicate disk index %d", n)
		}
		seen[n-3] = true
		ordered[i] = files[n-3]
	}
	return s.MountKuasarRoot(s.ID, ordered, ds, *fresh)
}
