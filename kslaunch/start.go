// Copyright 2026 The Kuasar Sandbox Authors.
// SPDX-License-Identifier: Apache-2.0

package kslaunch

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
	"github.com/kuasar-sandbox/gvisor/runsc/boot/sentryapi"
	"github.com/kuasar-sandbox/gvisor/runsc/config"
	"github.com/kuasar-sandbox/gvisor/runsc/sandbox"
	"github.com/kuasar-sandbox/gvisor/runsc/specutils"
)

// getLaunchImages keeps root and data descriptors in the wire order required
// by the Sentry. Empty slots contribute metadata, never a placeholder FD.
func getLaunchImages(lower, upper, tap, checkpoint int, disks string, fresh uint, rootExt4 bool) ([]*os.File, sentryapi.KuasarDisks, error) {
	ds, data, err := sentryapi.ParseKuasarDisks(disks)
	if err != nil {
		return nil, ds, err
	}
	ds.RootExt4 = rootExt4
	fds := []int{lower, upper}
	if rootExt4 {
		if lower != -1 {
			return nil, ds, errors.New("ext4 root must omit the lower FD")
		}
		fds = fds[1:]
	}
	fds = append(fds, data...)
	if err := ds.Validate(len(fds), fresh); err != nil {
		return nil, ds, err
	}
	seen := map[int]bool{tap: true, checkpoint: true}
	for _, fd := range fds {
		if fd < 3 || seen[fd] {
			return nil, ds, fmt.Errorf("invalid or duplicate disk FD %d", fd)
		}
		if _, err := unix.FcntlInt(uintptr(fd), unix.F_GETFD, 0); err != nil {
			return nil, ds, fmt.Errorf("disk FD %d: %w", fd, err)
		}
		seen[fd] = true
		unix.CloseOnExec(fd)
	}
	files := make([]*os.File, len(fds))
	for i, fd := range fds {
		files[i] = os.NewFile(uintptr(fd), "kuasar-image")
	}
	return files, ds, nil
}

func launchNetwork(tap int, setting string, restore, change bool) (*sentryapi.CreateLinksAndRoutesArgs, error) {
	if tap == -1 && setting == "" && !change {
		return nil, nil
	}
	if tap < 3 || setting == "" || change && !restore {
		return nil, errors.New("invalid TAP or network configuration")
	}
	net, err := sentryapi.ParseKuasarNetwork(setting, !restore)
	if err != nil {
		return nil, err
	}
	ifr, err := unix.NewIfreq("")
	if err != nil {
		return nil, err
	}
	if err := unix.IoctlIfreq(tap, unix.TUNGETIFF, ifr); err != nil {
		return nil, fmt.Errorf("TUNGETIFF: %w", err)
	}
	const mask = unix.IFF_TAP | unix.IFF_TUN | unix.IFF_NO_PI | unix.IFF_VNET_HDR | unix.IFF_MULTI_QUEUE
	if ifr.Uint16()&mask != unix.IFF_TAP|unix.IFF_NO_PI {
		return nil, errors.New("expected raw single-queue TAP")
	}
	unix.CloseOnExec(tap)
	if err := unix.SetNonblock(tap, true); err != nil {
		return nil, err
	}
	net.IsRestore = restore
	net.KuasarReconfigure = change
	net.Files = []*os.File{os.NewFile(uintptr(tap), "kuasar-tap")}
	return net, nil
}

// launch is always attached. The launcher owns the Sentry until Wait returns.
// The trusted bundle is the only boot volume. Application media are supplied
// separately, on cold mount or during restore.
func launch(conf *config.Config, id string, args []string, restore bool) (retErr error) {
	if conf.Platform != "systrap" || conf.Network != config.NetworkNone || conf.AllowLiveTCPMigration || conf.AllowConnectedOnSave || conf.Rootless || conf.DirectFS || !conf.IgnoreCgroups {
		return errors.New("unsupported Kuasar execution profile")
	}
	fs := flag.NewFlagSet("launch", flag.ContinueOnError)
	tap := fs.Int("kuasar-tap-fd", -1, "")
	setting := fs.String("kuasar-net", "", "")
	var change, rootExt4, background bool
	var lower, upper int
	var disks, imagePath, directIO string
	if restore {
		fs.BoolVar(&change, "kuasar-reconfigure-network", false, "")
		fs.BoolVar(&rootExt4, "kuasar-root-ext4", false, "")
		fs.IntVar(&lower, "kuasar-lower-fd", -1, "")
		fs.IntVar(&upper, "kuasar-upper-fd", -1, "")
		fs.StringVar(&disks, "kuasar-disks", "", "")
		fs.StringVar(&imagePath, "image-path", "", "")
		fs.BoolVar(&background, "background", false, "")
		fs.StringVar(&directIO, "direct-io", "off", "")
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 || restore && directIO != "off" {
		return errors.New("unexpected launch arguments")
	}
	net, err := launchNetwork(*tap, *setting, restore, change)
	if err != nil {
		return err
	}
	if net != nil {
		defer net.Close()
	}
	var images []*os.File
	var ds sentryapi.KuasarDisks
	var stateDir *os.File
	if restore {
		const prefix = "/proc/self/fd/"
		n, err := strconv.Atoi(strings.TrimPrefix(imagePath, prefix))
		if err != nil || n < 3 || n == *tap || imagePath != prefix+strconv.Itoa(n) {
			return errors.New("invalid checkpoint descriptor")
		}
		var st unix.Stat_t
		if err := unix.Fstat(n, &st); err != nil || st.Mode&unix.S_IFMT != unix.S_IFDIR {
			return errors.New("checkpoint descriptor must be a directory")
		}
		unix.CloseOnExec(n)
		stateDir = os.NewFile(uintptr(n), "checkpoint-dir")
		defer stateDir.Close()
		images, ds, err = getLaunchImages(lower, upper, *tap, n, disks, 0, rootExt4)
		if err != nil {
			return err
		}
		for _, file := range images {
			defer file.Close()
		}
	}
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	spec, err := fixedSpec(dir, conf)
	if err != nil {
		return err
	}
	if spec.Annotations["dev.kuasar.sandbox.root"] != "v1" || spec.Root == nil || !spec.Root.Readonly || spec.Linux == nil || spec.Process == nil || len(spec.Process.Args) != 3 || spec.Process.Args[0] != "/sbin/init" || spec.Process.Args[1] != "sentry" || spec.Process.Terminal || spec.Hooks != nil {
		return errors.New("expected a single Kuasar root and trusted init")
	}
	for _, m := range spec.Mounts {
		if specutils.HasMountConfig(m) || (m.Type != "proc" && m.Type != "sysfs" && m.Type != "tmpfs") {
			return fmt.Errorf("unexpected boot mount %q", m.Type)
		}
	}
	root, err := sentryapi.NewRootfsHint(spec)
	if err != nil {
		return err
	}
	if root == nil || root.Mount.Type != "erofs" || !filepath.IsAbs(root.Mount.Source) {
		return errors.New("expected a local EROFS runtime")
	}
	hints, err := sentryapi.NewPodMountHints(spec)
	if err != nil {
		return err
	}
	sf, err := specutils.CopySpec(spec)
	if err != nil {
		return err
	}
	defer sf.Close()
	rt, err := specutils.OpenRegularFile(root.Mount.Source)
	if err != nil {
		return err
	}
	defer rt.Close()
	s, err := sandbox.New(conf, &sandbox.Args{
		ID: id, Spec: spec, BundleDir: dir, Attached: true,
		SpecFile: sf, IOFiles: []*os.File{rt}, MountHints: hints,
		GoferMountConfs: specutils.GoferMountConfFlags{{
			Lower: specutils.Erofs, Upper: specutils.NoOverlay, SuppressDirectFS: root.SuppressDirectFS,
		}},
	})
	if err != nil {
		return fmt.Errorf("create Sentry: %w", err)
	}
	entered := false
	defer func() {
		if !entered {
			retErr = errors.Join(retErr, s.DestroyContainer(id))
		}
	}()
	_ = sf.Close()
	if restore {
		err = s.RestoreWithKuasarRoot(conf, spec, id, imagePath, sandbox.DirectIOOff, background, net, images, ds)
		_ = stateDir.Close()
		for _, file := range images {
			_ = file.Close()
		}
	} else {
		err = s.StartRootWithKuasarNetwork(conf, spec, net)
	}
	if err != nil {
		return fmt.Errorf("boot Sentry: %w", err)
	}
	entered = true
	return session(conf, s)
}
