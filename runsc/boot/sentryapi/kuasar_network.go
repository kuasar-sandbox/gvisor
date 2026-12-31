// Copyright 2026 The Kuasar Sandbox Authors.
// SPDX-License-Identifier: Apache-2.0

package sentryapi

import (
	"fmt"
	"net"
	"net/netip"
	"strconv"
	"strings"
)

// ContMgrKuasarNetwork finishes a cold start on the already attached TAP.
const ContMgrKuasarNetwork = "containerManager.KuasarNetwork"

// KuasarNetworkOpts contains only guest-visible information.
type KuasarNetworkOpts struct {
	CID     string
	Setting string
}

func usableIPv4(ip netip.Addr) bool {
	return ip.Is4() && !ip.IsUnspecified() && !ip.IsLoopback() && !ip.IsMulticast() && ip.As4()[0] != 0 && ip.As4()[0] < 240
}

// ParseKuasarNetwork constructs the exact same routes for a cold launch
// and a restore. Only the cold runtime may initially supply just the MAC.
// In that case eth0 is disabled, with no assigned IP or default route.
func ParseKuasarNetwork(setting string, allowPending bool) (*CreateLinksAndRoutesArgs, error) {
	fields := strings.Split(setting, ",")
	pending := len(fields) == 1 && allowPending
	if pending {
		fields = []string{"", setting, "", ""}
	}
	if len(fields) != 4 {
		return nil, fmt.Errorf("expected IPv4 CIDR,MAC,gateway,MTU")
	}
	mac, err := net.ParseMAC(fields[1])
	if err != nil || len(mac) != 6 || mac[0]&1 != 0 || mac.String() == "00:00:00:00:00:00" {
		return nil, fmt.Errorf("invalid Ethernet MAC")
	}
	args := &CreateLinksAndRoutesArgs{
		LoopbackLinks:           []LoopbackLink{DefaultLoopbackLink},
		FDBasedLinks:            []FDBasedLink{{Name: "eth0", InterfaceIndex: 2, LinkAddress: mac, NumChannels: 1, ProcessorsPerChannel: 1, MTU: 1500}},
		PauseExternalNetworking: pending,
	}
	if pending {
		args.KuasarNetwork = mac.String()
		return args, nil
	}
	ip, err := netip.ParsePrefix(fields[0])
	if err != nil || !usableIPv4(ip.Addr()) {
		return nil, fmt.Errorf("invalid IPv4 prefix")
	}
	gw, err := netip.ParseAddr(fields[2])
	if err != nil || !usableIPv4(gw) || gw == ip.Addr() {
		return nil, fmt.Errorf("invalid IPv4 gateway")
	}
	mtu, err := strconv.Atoi(fields[3])
	if err != nil || mtu < 576 || mtu > 9000 {
		return nil, fmt.Errorf("invalid MTU")
	}
	link := &args.FDBasedLinks[0]
	link.MTU = mtu
	link.Addresses = []netip.Prefix{ip}
	link.Routes = []Route{{Destination: ip.Masked()}}
	if !ip.Contains(gw) {
		link.Routes = append(link.Routes, Route{Destination: netip.PrefixFrom(gw, 32)})
	}
	args.Defaultv4Gateway = DefaultRoute{Name: link.Name, Route: Route{Destination: netip.PrefixFrom(netip.IPv4Unspecified(), 0), Gateway: gw}}
	args.KuasarNetwork = fmt.Sprintf("%s,%v,%s,%v,%d", link.Name, ip, mac, gw, mtu)
	return args, nil
}

// KuasarNetworkChange validates both canonical identities. Only the IPv4
// settings can change; return true if sockets need a pre-restore binding check.
func KuasarNetworkChange(saved, target string, allow bool) (bool, error) {
	if saved == target {
		return false, nil
	}
	mismatch := fmt.Errorf("Kuasar network identity mismatch")
	if !allow {
		return false, mismatch
	}
	parse := func(key string) (FDBasedLink, bool) {
		_, rest, _ := strings.Cut(key, ",")
		args, err := ParseKuasarNetwork(rest, false)
		if err != nil || args.KuasarNetwork != key {
			return FDBasedLink{}, false
		}
		return args.FDBasedLinks[0], true
	}
	oldLink, ok := parse(saved)
	if !ok {
		return false, mismatch
	}
	newLink, ok := parse(target)
	if !ok || oldLink.LinkAddress.String() != newLink.LinkAddress.String() {
		return false, mismatch
	}
	return oldLink.Addresses[0].Addr() != newLink.Addresses[0].Addr(), nil
}
