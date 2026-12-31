// Copyright 2026 The Kuasar Sandbox Authors.
// SPDX-License-Identifier: Apache-2.0

package boot

import (
	"errors"
	"sync"
)

// kuasarGate belongs to one running Sentry and is never serialized.
// Its owner serializes the runsc control surface. Each new attempt must
// have a strictly greater epoch, even after a pre-capture failure.
type kuasarGate struct {
	mu      sync.Mutex
	epoch   uint64
	phase   string
	wake    chan struct{}
	regular bool
}

func (g *kuasarGate) idle() bool {
	return !g.regular && (g.phase == "" || g.phase == "aborted" || g.phase == "failed")
}

// enter serializes ordinary checkpoint/pause/resume RPCs with prepare.
// No kernel lock may be acquired with mu held.
func (g *kuasarGate) enter() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if !g.idle() {
		return false
	}
	g.regular = true
	return true
}
func (g *kuasarGate) leave() {
	g.mu.Lock()
	g.regular = false
	g.mu.Unlock()
}

func (g *kuasarGate) begin(epoch uint64) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if !g.idle() || epoch <= g.epoch {
		return errors.New("busy or stale Kuasar epoch")
	}
	g.epoch = epoch
	g.phase = "preparing"
	g.wake = make(chan struct{})
	return nil
}

// hold runs at the end of saveToLocked, before timers, fd notifications,
// networking, VFS or tasks resume. Only confirmed abort opens the gate.
// Retire keeps it shut through owner-directed process termination.
func (g *kuasarGate) hold(ready chan<- error) {
	g.mu.Lock()
	wake := g.wake
	g.phase = "prepared"
	g.mu.Unlock()
	ready <- nil
	<-wake
}

func (g *kuasarGate) finish(err error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	switch {
	case g.phase == "preparing":
		g.phase = "failed"
	case g.phase == "aborting" && err == nil:
		g.phase = "aborted"
	default:
		// Never authorize further activity after a failed resume.
		g.phase = "broken"
	}
}

func (g *kuasarGate) decide(epoch uint64, action string) (string, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if epoch == 0 || epoch != g.epoch {
		return "", errors.New("unknown Kuasar epoch")
	}
	switch action {
	case "query":
	case "abort":
		switch g.phase {
		case "aborted", "aborting":
		case "prepared":
			g.phase = "aborting"
			close(g.wake)
		default:
			return "", errors.New("cannot abort Kuasar epoch")
		}
	case "retire":
		if g.phase != "prepared" && g.phase != "retiring" {
			return "", errors.New("cannot retire Kuasar epoch")
		}
		g.phase = "retiring"
	default:
		return "", errors.New("invalid Kuasar decision")
	}
	return g.phase, nil
}
