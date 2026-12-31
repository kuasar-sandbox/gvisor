// Copyright 2026 The Kuasar Sandbox Authors.
// SPDX-License-Identifier: Apache-2.0

package sentryapi

import (
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

// KuasarDisk names a data disk by its canonical hex-encoded Sandboxer
// identity. It cannot specify a path in either the host or the Sentry.
// An overlay contributes a read-only EROFS FD before its writable ext4 FD.
type KuasarDisk struct {
	Name     string
	Overlay  bool
	Slot     bool
	Capacity int64
	Binding  string
	Size     int64
}

// KuasarDisks starts with an explicit root role. The default retains the
// two-FD overlay. Data disks follow in boot.disks order.
type KuasarDisks struct {
	RootExt4 bool
	Data     []KuasarDisk
}

func (ds KuasarDisks) Empty() bool { return !ds.RootExt4 && len(ds.Data) == 0 }

const maxKuasarDisks = 8

// Validate is called on both sides of the RPC. Fresh is an initialization
// hint, never part of a checkpoint. Bit zero denotes the root.
func (ds KuasarDisks) Validate(n int, fresh uint) error {
	if len(ds.Data) > maxKuasarDisks || fresh>>(len(ds.Data)+1) != 0 {
		return fmt.Errorf("invalid Kuasar disk count or initialization mask")
	}
	seen := make(map[string]bool)
	want := 2
	if ds.RootExt4 {
		if fresh&1 != 0 {
			return fmt.Errorf("cannot initialize overlay directories on ext4 root")
		}
		want = 1
	}
	for i, d := range ds.Data {
		b, err := hex.DecodeString(d.Name)
		if err != nil || len(b) == 0 || hex.EncodeToString(b) != d.Name || seen[d.Name] {
			return fmt.Errorf("invalid or duplicate Kuasar disk identity at %d", i)
		}
		seen[d.Name] = true
		if d.Slot {
			if d.Overlay || d.Capacity < 0 || d.Capacity > 1<<40 || d.Capacity%4096 != 0 || fresh&(2<<i) != 0 {
				return fmt.Errorf("invalid Kuasar slot %d", i)
			}
			if d.Binding == "" && d.Size == 0 {
				continue
			}
			if err := (KuasarBinding{i, d.Name, d.Binding, d.Size}).Validate(); err != nil {
				return err
			}
			if d.Capacity != 0 && d.Size != d.Capacity {
				return fmt.Errorf("slot capacity mismatch at %d", i)
			}
		} else if d.Capacity != 0 || d.Binding != "" || d.Size != 0 {
			return fmt.Errorf("unexpected slot metadata at %d", i)
		}
		want++
		if d.Overlay {
			want++
		} else if fresh&(2<<i) != 0 {
			return fmt.Errorf("cannot initialize overlay directories on single data disk %d", i)
		}
	}
	if n != want {
		return fmt.Errorf("Kuasar disk layout requires %d FDs, got %d", want, n)
	}
	return nil
}

// ParseKuasarDisks decodes <hex-name>:[<lower-fd>:]<writable-fd> entries.
// Slots use <hex-name>:s:<capacity>[:<hex-binding>:<size>:<fd>].
func ParseKuasarDisks(arg string) (KuasarDisks, []int, error) {
	if arg == "" {
		return KuasarDisks{}, nil, nil
	}
	entries := strings.SplitN(arg, ",", maxKuasarDisks+1)
	if len(entries) > maxKuasarDisks {
		return KuasarDisks{}, nil, fmt.Errorf("too many Kuasar disks")
	}
	var ds KuasarDisks
	var fds []int
	for i, v := range entries {
		p := strings.SplitN(v, ":", 7)
		d := KuasarDisk{Name: p[0]}
		var descriptors []string
		switch {
		case len(p) >= 2 && p[1] == "s":
			if len(p) != 3 && len(p) != 6 {
				return KuasarDisks{}, nil, fmt.Errorf("invalid Kuasar slot %d", i)
			}
			d.Slot = true
			d.Capacity = slotNumber(p[2])
			if len(p) == 6 {
				d.Binding, d.Size = p[3], slotNumber(p[4])
				descriptors = p[5:]
			}
		case len(p) == 2 || len(p) == 3:
			d.Overlay = len(p) == 3
			descriptors = p[1:]
		default:
			return KuasarDisks{}, nil, fmt.Errorf("invalid Kuasar disk %d", i)
		}
		ds.Data = append(ds.Data, d)
		for _, s := range descriptors {
			n, err := strconv.Atoi(s)
			if err != nil || n < 3 || strconv.Itoa(n) != s {
				return KuasarDisks{}, nil, fmt.Errorf("invalid Kuasar disk %d descriptor", i)
			}
			fds = append(fds, n)
		}
	}
	if err := ds.Validate(2+len(fds), 0); err != nil {
		return KuasarDisks{}, nil, err
	}
	return ds, fds, nil
}

// KuasarBinding describes a single, write-once transition. The descriptor
// itself travels in the private SCM_RIGHTS payload.
type KuasarBinding struct {
	Index   int
	Name    string
	Binding string
	Size    int64
}

func (b KuasarBinding) Validate() error {
	if b.Index < 0 || b.Index >= maxKuasarDisks || b.Size <= 0 || b.Size > 1<<40 || b.Size%4096 != 0 || len(b.Binding) > 256 {
		return fmt.Errorf("invalid slot index, size or binding length")
	}
	for _, s := range []string{b.Name, b.Binding} {
		if v, err := hex.DecodeString(s); err != nil || s == "" || hex.EncodeToString(v) != s {
			return fmt.Errorf("invalid slot or binding identity")
		}
	}
	return nil
}

func slotNumber(s string) int64 {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n < 0 || strconv.FormatInt(n, 10) != s {
		return -1
	}
	return n
}

// ParseKuasarBinding decodes index:hex-name:hex-binding:size:fd.
func ParseKuasarBinding(arg string) (KuasarBinding, int, error) {
	p := strings.SplitN(arg, ":", 6)
	if len(p) != 5 {
		return KuasarBinding{}, -1, fmt.Errorf("invalid slot binding")
	}
	b := KuasarBinding{int(slotNumber(p[0])), p[1], p[2], slotNumber(p[3])}
	fd := slotNumber(p[4])
	if fd < 3 || fd > 1<<31-1 {
		return KuasarBinding{}, -1, fmt.Errorf("invalid slot descriptor")
	}
	return b, int(fd), b.Validate()
}
