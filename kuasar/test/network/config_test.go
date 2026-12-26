// Copyright 2026 The Kuasar Sandbox Authors.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"testing"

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
