// Copyright 2026 The Kuasar Sandbox Authors.
// SPDX-License-Identifier: Apache-2.0

package boot

import (
	"errors"

	"github.com/kuasar-sandbox/gvisor/pkg/sentry/control"
	"github.com/kuasar-sandbox/gvisor/pkg/sentry/control/controlapi"
	"github.com/kuasar-sandbox/gvisor/runsc/boot/sentryapi"
)

// KuasarPrepareOpts is limited to the local, three-file retained-MF protocol.
type KuasarPrepareOpts struct {
	controlapi.SaveOpts
	Epoch uint64
}

// KuasarDecision is sent by the exclusive owner of a running Sentry.
type KuasarDecision struct {
	Epoch  uint64
	Action string
}

// KuasarPrepare acknowledges capture only after state and page writers
// are closed. The outer pause must outlive this transaction. A lost reply
// does not abort capture. Query this same Sentry and epoch to reconcile.
func (cm *containerManager) KuasarPrepare(o *KuasarPrepareOpts, phase *string) error {
	if !o.HavePagesFile || !o.Resume || o.UseCheckpointGofer || len(o.SplitFSCheckpointPaths) != 0 || o.ExecOpts.Argv != "" || o.CudaCheckpointPath != "" || o.AppMFExcludeCommittedZeroPages {
		return errors.New("unsupported Kuasar save options")
	}
	if cm.l.root.spec.Annotations[sentryapi.KuasarRootAnnotation] == "v1" && cm.l.kuasarRoot.Load() == nil {
		return errors.New("attach the Kuasar root before capture")
	}
	if err := cm.kuasar.begin(o.Epoch); err != nil {
		return err
	}
	if !cm.l.k.IsPaused() {
		err := errors.New("Kuasar capture requires outer pause")
		cm.kuasar.finish(err)
		return err
	}
	opts, err := control.ConvertToStateSaveOpts(&o.SaveOpts)
	if err != nil {
		cm.kuasar.finish(err)
		return err
	}
	// ConvertToStateSaveOpts transfers or duplicates all three descriptors.
	// The save goroutine owns them independently of the requesting connection.
	ready := make(chan error, 1)
	held := false
	opts.KuasarPrepared = func() { held = true; cm.kuasar.hold(ready) }
	exec := o.ExecOpts
	go func() {
		cm.l.lifecycleCPUs.hold()
		err := cm.l.saveWithOpts(opts, &exec)
		if err == nil {
			err = cm.l.waitResume()
		}
		cm.l.lifecycleCPUs.release()
		err = errors.Join(err, opts.Close())
		if !held && err == nil {
			err = errors.New("Kuasar save skipped the capture barrier")
		}
		cm.kuasar.finish(err)
		if !held {
			ready <- err
		}
	}()
	if err := <-ready; err != nil {
		return err
	}
	*phase = "prepared"
	return nil
}

// KuasarDecide accepts query, abort, and retire. Wait for aborted before
// resuming the outer pause. Retiring is terminal until the owner reaps us.
func (cm *containerManager) KuasarDecide(o *KuasarDecision, phase *string) error {
	s, err := cm.kuasar.decide(o.Epoch, o.Action)
	*phase = s
	return err
}
