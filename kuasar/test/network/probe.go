// Copyright 2026 The Kuasar Sandbox Authors.
// SPDX-License-Identifier: Apache-2.0

// This program runs only inside the Sentry, first as a trusted test-init,
// then as a workload from a synthetic EROFS fixture.
package main

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"syscall"
	"time"
)

const probe = "/sysroot/bin/probe"

func must(err error) {
	if err != nil {
		panic(err)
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
	case "pending":
		checkNetwork(false)
	case "sleep":
		runNetwork()
	default:
		panic("bad argument")
	}
}

func checkNetwork(ready bool) {
	nic, err := net.InterfaceByName("eth0")
	must(err)
	if nic.HardwareAddr.String() != "02:00:00:00:00:16" || (nic.Flags&net.FlagRunning != 0) != ready || (ready && nic.MTU != 1400) {
		panic(fmt.Sprintf("unexpected eth0: %+v", nic))
	}
	addrs, err := nic.Addrs()
	must(err)
	found := false
	for _, addr := range addrs {
		ip, _, err := net.ParseCIDR(addr.String())
		must(err)
		if ip.To4() == nil {
			continue
		}
		if addr.String() != "192.0.2.2/24" {
			panic(fmt.Sprintf("unexpected IPv4 address: %v", addr))
		}
		found = true
	}
	if found != ready {
		panic(fmt.Sprintf("unexpected interface addresses: %v", addrs))
	}
}

func runNetwork() {
	loop, e := net.Listen("tcp4", "127.0.0.1:8898")
	must(e)
	loopC, e := net.DialTimeout("tcp4", "127.0.0.1:8898", 3*time.Second)
	must(e)
	loopS, e := loop.Accept()
	must(e)
	srv, e := net.Listen("tcp4", "192.0.2.2:8899")
	must(e)
	var external net.Conn
	alias := os.Getenv("KSTAG")
	counter := 0
	for {
		peer, e := srv.Accept()
		must(e)
		checkNetwork(true)
		peer.SetDeadline(time.Now().Add(4 * time.Second))
		_, e = loopC.Write([]byte("LO"))
		must(e)
		loopS.SetDeadline(time.Now().Add(3 * time.Second))
		b := make([]byte, 2)
		_, e = io.ReadFull(loopS, b)
		must(e)
		if string(b) != "LO" {
			panic("bad lo")
		}
		status := "new"
		if external != nil {
			external.SetDeadline(time.Now().Add(1800 * time.Millisecond))
			_, e = external.Write([]byte("ab"))
			if e == nil {
				_, e = io.ReadFull(external, b)
			}
			if e == nil && string(b) == "ab" {
				status = "same"
			} else {
				status = "error"
				if te, ok := e.(net.Error); ok && te.Timeout() {
					status = "timeout"
				}
				fmt.Printf("old conn: %v\n", e)
				external.Close()
				external = nil
			}
		}
		if external == nil {
			external, e = net.DialTimeout("tcp4", "192.0.2.1:8181", 3*time.Second)
			must(e)
			external.SetDeadline(time.Now().Add(3 * time.Second))
			_, e = external.Write([]byte("ab"))
			must(e)
			_, e = io.ReadFull(external, b)
			must(e)
			if string(b) != "ab" {
				panic("bad peer")
			}
		}
		fmt.Fprintf(peer, "%d %s %s\n", counter, status, alias)
		counter++
		peer.Close()
	}
}
