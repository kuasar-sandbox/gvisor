// Copyright 2026 The Kuasar Sandbox Authors.
// SPDX-License-Identifier: Apache-2.0

package boot

import (
	"errors"
	"sync"
	"testing"
)

func TestKuasarAbort(t *testing.T) {
	var g kuasarGate
	if !g.enter() || g.begin(1) == nil {
		t.Fatal("overlapped ordinary operation")
	}
	g.leave()
	if g.begin(0) == nil || g.begin(1) != nil || g.begin(2) == nil || g.enter() {
		t.Fatal("invalid admission")
	}
	if _, err := g.decide(1, "abort"); err == nil {
		t.Fatal("aborted before prepared")
	}
	g.finish(errors.New("failed save"))
	if g.begin(1) == nil || g.begin(2) != nil {
		t.Fatal("stale epoch accepted")
	}
	ready := make(chan error, 1)
	done := make(chan struct{})
	go func() { g.hold(ready); g.finish(nil); close(done) }()
	<-ready
	if _, e := g.decide(1, "abort"); e == nil {
		t.Fatal("stale decision accepted")
	}
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, e := g.decide(2, "abort"); e != nil {
				t.Error(e)
			}
		}()
	}
	wg.Wait()
	<-done
	if s, e := g.decide(2, "query"); e != nil || s != "aborted" {
		t.Fatalf("status %q %v", s, e)
	}
	if _, e := g.decide(2, "retire"); e == nil {
		t.Fatal("conflicting decision accepted")
	}
	if g.begin(3) != nil {
		t.Fatal("failed to retry")
	}
}

func TestKuasarRetire(t *testing.T) {
	var g kuasarGate
	if g.begin(1) != nil {
		t.Fatal("begin")
	}
	ready := make(chan error, 1)
	done := make(chan struct{})
	go func() { g.hold(ready); close(done) }()
	<-ready
	for _, a := range []string{"retire", "query", "retire"} {
		if s, e := g.decide(1, a); e != nil || s != "retiring" {
			t.Fatalf("%q %v", s, e)
		}
	}
	if _, e := g.decide(1, "abort"); e == nil || g.enter() || g.begin(2) == nil {
		t.Fatal("terminal fence lost")
	}
	select {
	case <-g.wake:
		t.Fatal("retire released the save")
	default:
	}
	close(g.wake) // Test teardown stands in for process death.
	<-done
}

func TestKuasarAbortFailure(t *testing.T) {
	var g kuasarGate
	if g.begin(1) != nil {
		t.Fatal("begin")
	}
	ready := make(chan error, 1)
	done := make(chan struct{})
	go func() { g.hold(ready); g.finish(errors.New("resume failed")); close(done) }()
	<-ready
	if _, err := g.decide(1, "abort"); err != nil {
		t.Fatal(err)
	}
	<-done
	if s, _ := g.decide(1, "query"); s != "broken" || g.enter() || g.begin(2) == nil {
		t.Fatal("admitted broken execution")
	}
}
