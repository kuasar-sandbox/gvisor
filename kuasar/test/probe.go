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
		l, err := net.Listen("unix", "@test-app")
		must(err)
		l.Close()
	default:
		panic("bad argument")
	}
}
