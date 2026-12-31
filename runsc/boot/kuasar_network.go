// Copyright 2026 The Kuasar Sandbox Authors.
// SPDX-License-Identifier: Apache-2.0

package boot

import (
	"fmt"

	"github.com/kuasar-sandbox/gvisor/pkg/sentry/socket/netstack"
	"github.com/kuasar-sandbox/gvisor/pkg/tcpip"
	"github.com/kuasar-sandbox/gvisor/pkg/tcpip/network/ipv4"
	"github.com/kuasar-sandbox/gvisor/pkg/tcpip/stack"
	"github.com/kuasar-sandbox/gvisor/runsc/boot/sentryapi"
)

// KuasarNetwork permits one address assignment on a cold L2-only runtime.
// The supervisor destroys the runtime on an ambiguous or failed launch.
func (cm *containerManager) KuasarNetwork(req *sentryapi.KuasarNetworkOpts, _ *struct{}) error {
	next, err := sentryapi.ParseKuasarNetwork(req.Setting, false)
	if err != nil {
		return err
	}
	if !cm.kuasar.enter() {
		return fmt.Errorf("Kuasar capture in progress")
	}
	defer cm.kuasar.leave()
	l := cm.l
	l.mu.Lock()
	defer l.mu.Unlock()
	old := l.networkArgs
	if l.state != started || req.CID != l.root.cid || l.root.spec.Annotations[sentryapi.KuasarRootAnnotation] != "v1" || old == nil || old.KuasarNetwork == "" || !old.PauseExternalNetworking || len(old.FDBasedLinks) != 1 {
		return fmt.Errorf("Kuasar requires a pending cold network")
	}
	link := next.FDBasedLinks[0]
	if old.KuasarNetwork != link.LinkAddress.String() {
		return fmt.Errorf("Kuasar MAC mismatch")
	}
	eps, ok := l.k.RootNetworkNamespace().Stack().(*netstack.Stack)
	if !ok {
		return fmt.Errorf("Kuasar requires netstack")
	}
	s := eps.Stack
	id := tcpip.NICID(link.InterfaceIndex)
	info, ok := s.SingleNICInfo(id)
	if !ok || info.Name != link.Name || info.LinkAddress != tcpip.LinkAddress(link.LinkAddress) {
		return fmt.Errorf("Kuasar TAP identity mismatch")
	}
	routes := s.GetRouteTable()
	for _, r := range append(link.Routes, next.Defaultv4Gateway.Route) {
		rt, err := toTcpipRoute(&r, id)
		if err != nil {
			return err
		}
		routes = append(routes, rt)
	}
	if err := s.SetNICMTU(id, uint32(link.MTU)); err != nil {
		return fmt.Errorf("Kuasar MTU: %s", err)
	}
	addr := tcpip.ProtocolAddress{Protocol: ipv4.ProtocolNumber, AddressWithPrefix: link.Addresses[0]}
	if err := s.AddProtocolAddress(id, addr, stack.AddressProperties{}); err != nil {
		return fmt.Errorf("Kuasar address: %s", err)
	}
	s.SetRouteTable(routes)
	s.EnableAllNonLoopbackNICs()
	l.networkArgs = next
	return nil
}
