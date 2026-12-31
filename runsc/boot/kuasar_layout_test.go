// Copyright 2026 The Kuasar Sandbox Authors.
// SPDX-License-Identifier: Apache-2.0

package boot

import (
	"os"
	"testing"

	"github.com/kuasar-sandbox/gvisor/pkg/fd"
	"github.com/kuasar-sandbox/gvisor/runsc/boot/sentryapi"
)

func TestKuasarLayout(t *testing.T) {
	dir := t.TempDir()
	makeFile := func(name string, size int64) *os.File {
		f, err := os.Create(dir + "/" + name)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { f.Close() })
		if err := f.Truncate(size); err != nil {
			t.Fatal(err)
		}
		return f
	}
	alias := makeFile("lower", 4096)
	lo, err := os.Open(alias.Name())
	if err != nil {
		t.Fatal(err)
	}
	defer lo.Close()
	up := makeFile("upper", 8192)
	empty := makeFile("empty", 0)
	appendOnly, err := os.OpenFile(up.Name(), os.O_RDWR|os.O_APPEND, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer appendOnly.Close()
	layout := func(ds sentryapi.KuasarDisks, fresh uint, files ...*os.File) (string, error) {
		images, err := fd.NewFromFiles(files)
		if err != nil {
			t.Fatal(err)
		}
		for _, image := range images {
			defer image.Close()
		}
		return kuasarDiskLayout(images, ds, fresh)
	}
	if got, err := layout(sentryapi.KuasarDisks{}, 0, lo, up); got != "erofs:4096,ext4:8192" || err != nil {
		t.Fatal(got, err)
	}
	for _, p := range [][2]*os.File{{up, lo}, {lo, alias}, {lo, empty}, {lo, appendOnly}, {lo, lo}} {
		if _, err := layout(sentryapi.KuasarDisks{}, 0, p[0], p[1]); err == nil {
			t.Fatalf("accepted invalid %v, %v", p[0], p[1])
		}
	}
	single := sentryapi.KuasarDisks{RootExt4: true}
	if got, err := layout(single, 0, up); err != nil || got != "ext4:8192" {
		t.Fatal(got, err)
	}
	for _, files := range [][]*os.File{nil, {lo}, {empty}, {appendOnly}, {lo, up}} {
		if _, err := layout(single, 0, files...); err == nil {
			t.Fatalf("invalid ext4 root accepted: %v", files)
		}
	}
	if _, err := layout(single, 1, up); err == nil {
		t.Fatal("fresh bit accepted for single root")
	}
	if _, err := layout(sentryapi.KuasarDisks{}, 0, up); err == nil {
		t.Fatal("missing lower silently accepted")
	}
	data := makeFile("data", 12288)
	// Logical ordinals stay fixed around empty slots even though the
	// SCM_RIGHTS payload is dense. A bound slot retains its identity.
	mixed, ordered, err := sentryapi.ParseKuasarDisks("61:s:0,62:5,63:s:12288:6162:12288:6,64:s:4096")
	if err != nil || len(ordered) != 2 || ordered[0] != 5 || ordered[1] != 6 {
		t.Fatal(mixed, ordered, err)
	}
	mixed.RootExt4 = true
	other := makeFile("other", 4096)
	got, err := layout(mixed, 0, up, other, data)
	if err != nil || got != "ext4:8192;61:slot:0::;62:ext4:4096;63:slot:12288:6162:ext4:12288;64:slot:4096::" {
		t.Fatal(got, err)
	}
	if _, err := layout(mixed, 0, up, data, other); err == nil {
		t.Fatal("slot accepted wrong size")
	}
	if _, err := layout(mixed, 0, up, data, data); err == nil {
		t.Fatal("slot accepted alias")
	}
	if _, err := layout(mixed, 2, up, other, data); err == nil {
		t.Fatal("fresh slot accepted")
	}
	mixed.Data[2].Binding = "6263"
	if otherID, err := layout(mixed, 0, up, other, data); err != nil || otherID == got {
		t.Fatal(otherID, err)
	}
	dataLower, err := os.Open(makeFile("data-lower", 4096).Name())
	if err != nil {
		t.Fatal(err)
	}
	defer dataLower.Close()
	dataUpper := makeFile("data-upper", 16384)
	ds, fds, err := sentryapi.ParseKuasarDisks("61:5,62:6:7")
	if err != nil || len(fds) != 3 || fds[0] != 5 || fds[1] != 6 || fds[2] != 7 {
		t.Fatal(ds, fds, err)
	}
	const want = "erofs:4096,ext4:8192;61:ext4:12288;62:erofs:4096,ext4:16384"
	for _, fresh := range []uint{0, 1, 4, 5} {
		if got, err := layout(ds, fresh, lo, up, data, dataLower, dataUpper); err != nil || got != want {
			t.Fatal(got, err)
		}
	}
	single.Data = ds.Data
	if got, err := layout(single, 4, up, data, dataLower, dataUpper); err != nil || got != "ext4:8192;61:ext4:12288;62:erofs:4096,ext4:16384" {
		t.Fatal(got, err)
	}
	ds.Data[0].Name, ds.Data[1].Name = ds.Data[1].Name, ds.Data[0].Name
	if got, err := layout(ds, 0, lo, up, data, dataLower, dataUpper); err != nil || got == want {
		t.Fatal(got, err)
	}
	for _, files := range [][]*os.File{
		{lo, up, data, dataLower}, {lo, up, data, dataLower, dataUpper, data},
		{lo, up, data, dataLower, up}, {lo, up, alias, dataLower, dataUpper},
		{lo, up, data, dataUpper, dataLower}, {lo, up, lo, dataLower, dataUpper},
	} {
		if _, err := layout(ds, 0, files...); err == nil {
			t.Fatalf("accepted invalid layout %v", files)
		}
	}
	mounts := kuasarMounts(ds)
	if len(mounts) != 3 || mounts[0].destination != "/sysroot" || mounts[1].destination != "/sysdisks/disk-0" ||
		mounts[2].destination != "/sysdisks/disk-1" || mounts[2].first != 3 || !mounts[2].overlay {
		t.Fatal(mounts)
	}
}

func TestKuasarDiskFlags(t *testing.T) {
	for _, entry := range []string{":5", "ab:2", "AB:4", "a:3", "61:4,61:5", "61:4:5:6", "61:04", "61:-3", "61:4,", "61:4,62:5,63:6,64:7,65:8,66:9,67:10,68:11,69:12"} {
		if _, _, err := sentryapi.ParseKuasarDisks(entry); err == nil {
			t.Fatalf("accepted %q", entry)
		}
	}
	ds, _, err := sentryapi.ParseKuasarDisks("61:4,62:5,63:6,64:7,65:8,66:9,67:10,68:11:12")
	if err != nil || ds.Validate(11, 257) != nil || ds.Validate(11, 512) == nil || ds.Validate(11, 2) == nil {
		t.Fatal(ds, err)
	}
}

func TestKuasarSlotFlags(t *testing.T) {
	for _, arg := range []string{"61:s", "61:s:00", "61:s:1", "61:s:0:6162:4096", "61:s:0::4096:4", "61:s:0:61:0:3", "61:s:4096:61:8192:3", "61:s:0:61:4096:2", "61:s:0,61:3", "61:s:1099511631872"} {
		if _, _, err := sentryapi.ParseKuasarDisks(arg); err == nil {
			t.Errorf("accepted %s", arg)
		}
	}
	b, n, err := sentryapi.ParseKuasarBinding("7:61:6162:4096:3")
	if err != nil || b.Index != 7 || b.Name != "61" || b.Binding != "6162" || b.Size != 4096 || n != 3 {
		t.Fatal(b, n, err)
	}
	for _, arg := range []string{"8:61:6162:4096:3", "-1:61:61:4096:3", "01:61:61:4096:3", "0:61::4096:3", "0:61:FA:4096:3", "0:61:61:-1:3", "0:61:61:1:3", "0:61:61:4096:2", "0:61:61:4096:3:4"} {
		if _, _, err := sentryapi.ParseKuasarBinding(arg); err == nil {
			t.Errorf("accepted %s", arg)
		}
	}
}
