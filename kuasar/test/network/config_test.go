// Copyright 2026 The Kuasar Sandbox Authors.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"net/netip"
	"testing"

	"gvisor.dev/gvisor/pkg/tcpip/stack"
	"gvisor.dev/gvisor/runsc/boot/sentryapi"
)

const mac = "02:00:00:00:00:16"

func TestPendingNetwork(t *testing.T) {
	pending, err := sentryapi.ParseKuasarNetwork(mac, true)
	if err != nil {
		t.Fatal(err)
	}
	nic := pending.FDBasedLinks[0]
	if !pending.PauseExternalNetworking || pending.KuasarNetwork != mac ||
		nic.Name != "eth0" || nic.LinkAddress.String() != mac || nic.NumChannels != 1 ||
		len(nic.Addresses) != 0 || len(nic.Routes) != 0 || pending.Defaultv4Gateway.Name != "" {
		t.Fatalf("unexpected pending network: %+v", pending)
	}
}

func TestNetworkRoutes(t *testing.T) {
	for _, tc := range []struct {
		prefix, gateway, onLink string
		routes                  int
	}{
		{"192.0.2.2/24", "192.0.2.1", "192.0.2.0/24", 1},
		{"192.0.2.2/31", "192.0.2.3", "192.0.2.2/31", 1},
		{"192.0.2.2/32", "169.254.1.1", "192.0.2.2/32", 2},
	} {
		setting := tc.prefix + "," + mac + "," + tc.gateway + ",1400"
		for _, cold := range []bool{true, false} {
			a, err := sentryapi.ParseKuasarNetwork(setting, cold)
			if err != nil {
				t.Fatal(err)
			}
			n := a.FDBasedLinks[0]
			if a.KuasarNetwork != "eth0,"+setting || a.PauseExternalNetworking ||
				n.MTU != 1400 || n.Addresses[0].String() != tc.prefix ||
				a.Defaultv4Gateway.Name != n.Name ||
				a.Defaultv4Gateway.Route.Gateway.String() != tc.gateway ||
				len(n.Routes) != tc.routes || n.Routes[0].Destination.String() != tc.onLink ||
				(tc.routes == 2 && n.Routes[1].Destination.String() != tc.gateway+"/32") {
				t.Errorf("bad routes for %s: %+v", setting, a)
			}
		}
	}
}

func TestRejectNetwork(t *testing.T) {
	for _, v := range []string{
		"", mac, "::1/128," + mac + ",192.0.2.1,1400", "192.0.2.1," + mac + ",192.0.2.1,1400",
		"127.0.0.1/8," + mac + ",192.0.2.1,1400", "0.0.0.0/32," + mac + ",192.0.2.1,1400",
		"192.0.2.1/24," + mac + ",192.0.2.1,1400", "192.0.2.2/24," + mac + ",224.0.0.1,1400",
		"192.0.2.2/24,00:00:00:00:00:00,192.0.2.1,1400",
		"192.0.2.2/24,01:00:00:00:00:16,192.0.2.1,1400",
		"192.0.2.2/24," + mac + ",192.0.2.1,575", "192.0.2.2/24," + mac + ",192.0.2.1,9001",
		"192.0.2.2/24," + mac + ",192.0.2.1,1500,tap0",
	} {
		if _, err := sentryapi.ParseKuasarNetwork(v, false); err == nil {
			t.Errorf("accepted invalid restore network %q", v)
		}
	}
}

func TestKuasarNetworkChange(t *testing.T) {
	const source = "eth0,192.0.2.2/30," + mac + ",192.0.2.1,1400"
	const moved = "eth0,198.51.100.2/32," + mac + ",198.51.100.1,1380"
	for _, tc := range []struct {
		saved, target          string
		enabled, check, accept bool
	}{
		{"", "", false, false, true},
		{source, source, false, false, true},
		{source, moved, false, false, false},
		{source, moved, true, true, true},
		{moved, moved, false, false, true},
		{moved, source, false, false, false},
		{source, "eth0,192.0.2.2/32," + mac + ",192.0.2.4,1300", true, false, true},
		{source, "eth0,198.51.100.2/32,02:00:00:00:00:17,198.51.100.1,1380", true, false, false},
		{source, "eth1,198.51.100.2/32," + mac + ",198.51.100.1,1380", true, false, false},
		{"", moved, true, false, false},
		{source, "", true, false, false},
		{mac, moved, true, false, false},
		{"eth0,192.0.2.2/30," + mac + ",192.0.2.1,01400", moved, true, false, false},
	} {
		check, err := sentryapi.KuasarNetworkChange(tc.saved, tc.target, tc.enabled)
		if (err == nil) != tc.accept || check != tc.check {
			t.Errorf("%+v: check=%t, err=%v", tc, check, err)
		}
	}
}

type unknownEndpoint struct{}

func (unknownEndpoint) Restore(*stack.Stack) { panic("endpoint resumed during preflight") }

type savedEndpoint struct {
	unknownEndpoint
	info stack.TransportEndpointInfo
}

func (e savedEndpoint) KuasarRestoreInfo() stack.TransportEndpointInfo { return e.info }

func TestKuasarSavedBindings(t *testing.T) {
	var s stack.Stack
	for _, raw := range []string{"0.0.0.0", "::", "127.0.0.1", "::1", "::ffff:127.0.0.1"} {
		addr := netip.MustParseAddr(raw)
		s.RegisterRestoredEndpoint(savedEndpoint{info: stack.TransportEndpointInfo{BindAddr: addr}})
	}
	if !s.KuasarCanReaddress() {
		t.Fatal("rejected wildcard or loopback binding")
	}
	for _, raw := range []string{"192.0.2.2", "::ffff:192.0.2.2", "2001:db8::1"} {
		addr := netip.MustParseAddr(raw)
		for _, info := range []stack.TransportEndpointInfo{
			{BindAddr: addr},
			{ID: stack.TransportEndpointID{Local: netip.AddrPortFrom(addr, 8080)}},
		} {
			var s stack.Stack
			s.RegisterRestoredEndpoint(savedEndpoint{})
			s.RegisterRestoredEndpoint(savedEndpoint{info: info})
			if s.KuasarCanReaddress() {
				t.Error("allowed incompatible binding", info)
			}
		}
	}
	s.RegisterRestoredEndpoint(unknownEndpoint{})
	if s.KuasarCanReaddress() {
		t.Fatal("allowed unknown transport")
	}
}
