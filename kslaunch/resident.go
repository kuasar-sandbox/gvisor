// Copyright 2026 The Kuasar Sandbox Authors.
// SPDX-License-Identifier: Apache-2.0
// One attached launcher per running sandbox. Parent-only socketpair, no
// rediscovery by sandbox ID, registry, state file, control worker or Gofer.
package kslaunch

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"sync"

	"golang.org/x/sys/unix"
	"github.com/kuasar-sandbox/gvisor/pkg/log"
	"github.com/kuasar-sandbox/gvisor/runsc/config"
	_ "github.com/kuasar-sandbox/gvisor/runsc/coretagprime"
	"github.com/kuasar-sandbox/gvisor/runsc/flag"
	"github.com/kuasar-sandbox/gvisor/runsc/gvisorbinaries"
	"github.com/kuasar-sandbox/gvisor/runsc/sandbox"
	"github.com/kuasar-sandbox/gvisor/runsc/version"
)

var peer *net.UnixConn

// Main serves a single attached sandbox in a dedicated child process.
func Main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "kuasar-launch:", err)
		os.Exit(1)
	}
}

func run() (retErr error) {
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		fmt.Println("kuasar-launch/1 " + version.Version())
		return nil
	}
	log.SetLevel(log.Warning)
	if len(os.Args) < 4 {
		return fmt.Errorf("expected control FD, operation and instance")
	}
	fd, err := strconv.Atoi(os.Args[1])
	if err != nil || fd < 3 {
		return fmt.Errorf("invalid control FD")
	}
	unix.CloseOnExec(fd)
	f := os.NewFile(uintptr(fd), "session")
	c, err := net.FileConn(f)
	f.Close()
	if err != nil {
		return err
	}
	defer c.Close()
	var ok bool
	peer, ok = c.(*net.UnixConn)
	if !ok || c.LocalAddr().Network() != "unixpacket" {
		return fmt.Errorf("expected private Unix packet session")
	}
	defer func() {
		// A parent is allowed to cancel the child as soon as the handshake
		// ends. Deliver rejection before closing the session.
		if retErr != nil {
			a := "error/1 " + retErr.Error()
			if len(a) > 4095 {
				a = a[:4095]
			}
			_, _ = c.Write([]byte(a))
		}
	}()
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	for _, name := range []string{"GVISOR_SIDECAR_BINARIES_DIR", "GVISOR_ENFORCE_RELEASE"} {
		os.Unsetenv(name)
	}
	fs := flag.NewFlagSet("kuasar", flag.ContinueOnError)
	config.RegisterFlags(fs)
	if err := fs.Parse([]string{"--root=" + filepath.Join(cwd, "s"), "--platform=systrap", "--network=none", "--allow-live-tcp-migration=false", "--allow-connected-on-save=false", "--ignore-cgroups", "--in-sandbox-cgroup=v2", "--overlay2=none", "--directfs=false", "--sidecar-release-enforcement-policy=ALWAYS"}); err != nil {
		return err
	}
	conf, err := config.NewFromFlags(fs)
	if err != nil {
		return err
	}
	gvisorbinaries.ReleaseEnforcementPolicy = config.SidecarReleaseAlways
	gvisorbinaries.VerifyMatchingRelease(nil)
	id := os.Args[len(os.Args)-1]
	if !regexp.MustCompile("^ks[0-9a-f]{12}$").MatchString(id) {
		return fmt.Errorf("bad instance")
	}
	mode := os.Args[2]
	if mode != "cold" && mode != "restore" {
		return fmt.Errorf("bad launch mode")
	}
	return launch(conf, id, os.Args[3:len(os.Args)-1], mode == "restore")
}

func receive(conn *net.UnixConn) ([]string, []*os.File, error) {
	b := make([]byte, 16384)
	o := make([]byte, unix.CmsgSpace(4*19))
	n, m, flags, _, err := conn.ReadMsgUnix(b, o)
	if err != nil {
		return nil, nil, err
	}
	cms, err := unix.ParseSocketControlMessage(o[:m])
	if err != nil {
		return nil, nil, err
	}
	var files []*os.File
	for i := range cms {
		ns, e := unix.ParseUnixRights(&cms[i])
		if e != nil {
			return nil, files, e
		}
		for _, v := range ns {
			unix.CloseOnExec(v)
			files = append(files, os.NewFile(uintptr(v), "received"))
		}
	}
	if flags&(unix.MSG_CTRUNC|unix.MSG_TRUNC) != 0 || len(files) < 1 || len(files) > 19 {
		return nil, files, fmt.Errorf("bad frame")
	}
	var args []string
	if err := json.Unmarshal(b[:n], &args); err != nil || len(args) < 1 {
		return nil, files, fmt.Errorf("bad request")
	}
	return args, files, nil
}

func handle(c *config.Config, s *sandbox.Sandbox, args []string, f []*os.File) {
	defer closeGroup(f)
	err := serveOne(c, s, args[0], args[1:], f[1:])
	reply := "ok"
	if err != nil {
		reply = "error " + err.Error()
		if len(reply) > 4095 {
			reply = reply[:4095]
		}
	}
	f[0].Write([]byte(reply))
}

func closeGroup(f []*os.File) {
	for _, x := range f {
		x.Close()
	}
}

func session(c *config.Config, s *sandbox.Sandbox) error {
	if s.ControlSocketPath != filepath.Join(c.RootDir, "runsc-"+s.ID+".sock") {
		return errors.Join(fmt.Errorf("unexpected Sentry control socket"), s.DestroyContainer(s.ID))
	}
	if _, err := peer.Write([]byte("ready/1")); err != nil {
		return errors.Join(err, s.DestroyContainer(s.ID))
	}
	done := make(chan struct{})
	var destroyErr error
	destroy := func() error {
		destroyErr = s.DestroyContainer(s.ID)
		return destroyErr
	}
	go func() {
		defer close(done)
		var group sync.WaitGroup
		defer group.Wait()
		for {
			a, files, e := receive(peer)
			if e != nil {
				closeGroup(files)
				destroy()
				return
			}
			if a[0] == "delete" {
				if len(files) == 1 && len(a) == 2 && a[1] == "--force" {
					e = destroy()
					if e != nil {
						files[0].Write([]byte("error " + e.Error()))
					} else {
						files[0].Write([]byte("ok"))
					}
					closeGroup(files)
					return
				}
				closeGroup(files)
				continue
			}
			group.Add(1)
			go func() { defer group.Done(); handle(c, s, a, files) }()
		}
	}()
	ws, err := s.Wait(s.ID)
	peer.Close()
	<-done
	if destroyErr != nil {
		return destroyErr
	}
	if err != nil {
		return err
	}
	if ws.Signaled() || ws.ExitStatus() != 0 {
		return fmt.Errorf("Sentry exited with status %v", ws)
	}
	return nil
}
