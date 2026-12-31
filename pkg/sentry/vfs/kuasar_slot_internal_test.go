// Copyright 2026 The Kuasar Sandbox Authors.
// SPDX-License-Identifier: Apache-2.0

package vfs

import (
	"bytes"
	"testing"

	"github.com/kuasar-sandbox/gvisor/pkg/context"
	"github.com/kuasar-sandbox/gvisor/pkg/refs"
	"github.com/kuasar-sandbox/gvisor/pkg/state"
)

// KuasarTestNSRefs supplies the default namespace references for clone tests.
type KuasarTestNSRefs struct{}

func (KuasarTestNSRefs) GetNamespaceInode(ctx context.Context, ns Namespace) refs.TryRefCounter {
	r := &namespaceDefaultRefs{destroy: ns.Destroy}
	r.InitRefs()
	return r
}

func TestKuasarSlotEncoding(t *testing.T) {
	for _, data := range []string{"", "0", "1:a", "8:", "00:", "-1:", "a:", "0:GG", "0:AF", "0:00", "0:2f61", "0:2e", "0:2e2e", "0:2e2e2f61", "0:612f2e2e2f62", "0:612f2f62", "0:612f"} {
		if _, _, err := parseKuasarSlot(data); err == nil {
			t.Errorf("invalid data accepted: %q", data)
		}
	}
	if i, sub, err := parseKuasarSlot("7:612f62"); err != nil || i != 7 || sub != "a/b" {
		t.Fatalf("nested path decoded as (%d,%q,%v)", i, sub, err)
	}
	if i, sub, err := parseKuasarSlot("0:"); err != nil || i != 0 || sub != "" {
		t.Fatalf("root decoded as (%d,%q,%v)", i, sub, err)
	}
}

func TestKuasarSlotState(t *testing.T) {
	ctx := context.Background()
	var vf VirtualFilesystem
	if err := vf.Init(ctx); err != nil {
		t.Fatal(err)
	}
	defer vf.Release(ctx)
	vf.KuasarSlotMask = 1 << 7
	vf.KuasarSlotParent = vf.NewAnonVirtualDentry("parent")
	vf.KuasarSlotOpen = func(context.Context, *VirtualFilesystem, int) error { return nil }
	trigger := &kuasarSlot{target: vf.NewAnonVirtualDentry("trigger"), disk: 7, subpath: "data/input"}
	trigger.target.mount.fs.kuasarSlot = trigger
	vf.kuasarSlots = []*kuasarSlot{trigger}
	vf.kuasarSlotsSealed.Store(true)
	for _, assembled := range []bool{false, true} {
		if assembled {
			vf.KuasarSlotDisks[7] = vf.NewAnonVirtualDentry("disk")
		}
		var b bytes.Buffer
		if _, err := state.Save(ctx, &b, &vf); err != nil {
			t.Fatal(err)
		}
		var restored VirtualFilesystem
		if _, err := state.Load(ctx, &b, &restored); err != nil {
			t.Fatal(err)
		}
		if !restored.kuasarSlotsSealed.Load() || restored.KuasarSlotMask != 1<<7 || !restored.KuasarSlotParent.Ok() ||
			restored.KuasarSlotDisks[7].Ok() != assembled || restored.KuasarSlotOpen != nil || len(restored.kuasarSlots) != 1 {
			t.Fatalf("incorrect slot state, assembled=%v", assembled)
		}
		slot := restored.kuasarSlots[0]
		if slot.disk != 7 || slot.subpath != "data/input" || !slot.target.Ok() || slot.target.mount.fs.kuasarSlot != slot {
			t.Fatal("trigger identity not restored")
		}
		restored.Release(ctx)
	}
}
