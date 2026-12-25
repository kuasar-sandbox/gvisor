// Copyright 2026 The Kuasar Sandbox Authors.
// SPDX-License-Identifier: Apache-2.0

// This program runs only inside the Sentry, first as a trusted test-init,
// then as a workload from a synthetic EROFS fixture.
package main

import (
	"crypto/rand"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"syscall"
	"time"
	"unsafe"
)

const probe = "/sysroot/bin/probe"
const address = "@kuasar-0123456789abcdef0123456789abcdef-host"

func must(err error) {
	if err != nil {
		panic(err)
	}
}
func denied(err error) {
	if !errors.Is(err, syscall.EACCES) {
		panic(fmt.Sprintf("wanted EACCES, got %v", err))
	}
}
func peerPID(c *net.UnixConn, want int) {
	raw, err := c.SyscallConn()
	must(err)
	var peer *syscall.Ucred
	var sockErr error
	must(raw.Control(func(fd uintptr) {
		peer, sockErr = syscall.GetsockoptUcred(int(fd), syscall.SOL_SOCKET, syscall.SO_PEERCRED)
	}))
	must(sockErr)
	if int(peer.Pid) != want {
		panic(fmt.Sprintf("SO_PEERCRED pid=%d, want %d", peer.Pid, want))
	}
}

func checkCredentials(network string) {
	name := "@test-peer-" + network
	l, err := net.ListenUnix(network, &net.UnixAddr{Name: name, Net: network})
	must(err)
	defer l.Close()
	child := exec.Command(probe, "peer", network, name)
	child.Stderr = os.Stderr
	must(child.Start())
	c, err := l.AcceptUnix()
	must(err)
	defer c.Close()
	peerPID(c, child.Process.Pid)
	must(child.Wait())
}

func main() {
	switch os.Args[1] {
	case "wait":
		buf := make([]byte, 16)
		_, err := rand.Read(buf)
		must(err)
		for i := 0; i < 2000; i++ {
			err = syscall.Exec(probe, []string{probe, "sleep"}, []string{fmt.Sprintf("KSTAG=%x", buf)})
			if !errors.Is(err, syscall.ENOENT) {
				panic(err)
			}
			time.Sleep(10 * time.Millisecond)
		}
		panic("root did not arrive")
	case "sleep":
		time.Sleep(4 * time.Minute)
	case "check":
		b, err := os.ReadFile("/proc/1/environ")
		must(err)
		entries, err := os.ReadDir("/proc/1/fd")
		must(err)
		fmt.Printf("%s", b)
		for _, f := range entries {
			if f.Name() != "0" && f.Name() != "1" && f.Name() != "2" {
				target, err := os.Readlink("/proc/1/fd/" + f.Name())
				must(err)
				if target != "anon_inode:[eventpoll]" && target != "anon_inode:[eventfd]" {
					panic(target)
				}
				continue
			}
			fmt.Printf(" %s", f.Name())
		}
	case "time":
		var ts syscall.Timespec
		_, _, e := syscall.Syscall(syscall.SYS_CLOCK_GETTIME, 0, uintptr(unsafe.Pointer(&ts)), 0)
		if e != 0 {
			panic(e)
		}
		fmt.Printf("%d %d", ts.Nano(), time.Now().UnixNano())
	case "peer":
		c, err := net.DialUnix(os.Args[2], nil, &net.UnixAddr{Name: os.Args[3], Net: os.Args[2]})
		must(err)
		defer c.Close()
		peerPID(c, os.Getppid())
	case "write":
		must(os.WriteFile("/sysroot/tmpfile", []byte("42"), 0600))
	case "read":
		b, err := os.ReadFile("/sysroot/tmpfile")
		must(err)
		fmt.Print(string(b))
	case "isolate":
		l, err := net.Listen("unix", address)
		must(err)
		defer l.Close()
		c, err := net.Dial("unix", address)
		must(err)
		c.Close()
		child := exec.Command(probe, "inner")
		child.SysProcAttr = &syscall.SysProcAttr{Cloneflags: syscall.CLONE_NEWPID}
		child.Stderr = os.Stderr
		must(child.Run())
	case "inner":
		if os.Getpid() != 1 {
			panic("not an inner init")
		}
		_, err := net.Dial("unix", address)
		denied(err)
		_, err = net.Listen("unix", address+"-other")
		denied(err)
		checkCredentials("unixpacket")
		checkCredentials("unix")
		l, err := net.Listen("unix", "@test-app")
		must(err)
		l.Close()
	default:
		panic("bad argument")
	}
}
