// Copyright 2026 The Kuasar Sandbox Authors.
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/google/subcommands"
	specs "github.com/opencontainers/runtime-spec/specs-go"
	"golang.org/x/sys/unix"
	"github.com/kuasar-sandbox/gvisor/runsc/boot/sentryapi"
	"github.com/kuasar-sandbox/gvisor/runsc/cmd/util"
	"github.com/kuasar-sandbox/gvisor/runsc/config"
	"github.com/kuasar-sandbox/gvisor/runsc/flag"
)

type kuasarNet struct {
	fd      int
	setting string
}

func (n *kuasarNet) flags(f *flag.FlagSet) {
	f.IntVar(&n.fd, "kuasar-tap-fd", -1, "single raw Ethernet TAP queue")
	f.StringVar(&n.setting, "kuasar-net", "", "IPv4 CIDR,MAC,gateway,MTU or MAC for two-phase launch")
}

func (n *kuasarNet) args(c *config.Config, restore, conflicting bool) (*sentryapi.CreateLinksAndRoutesArgs, error) {
	if n.fd == -1 && n.setting == "" {
		return nil, nil
	}
	if n.fd < 3 || conflicting || c.Network != config.NetworkNone || c.AllowLiveTCPMigration || c.AllowConnectedOnSave || c.Rootless {
		return nil, fmt.Errorf("require a private Kuasar root, isolated netstack and raw TAP without TCP migration")
	}
	args, err := sentryapi.ParseKuasarNetwork(n.setting, !restore)
	if err != nil {
		return nil, err
	}
	ifr, err := unix.NewIfreq("")
	if err != nil {
		return nil, err
	}
	if err := unix.IoctlIfreq(n.fd, unix.TUNGETIFF, ifr); err != nil {
		return nil, fmt.Errorf("TUNGETIFF: %w", err)
	}
	if flags := ifr.Uint16(); flags&(unix.IFF_TAP|unix.IFF_TUN|unix.IFF_NO_PI|unix.IFF_VNET_HDR|unix.IFF_MULTI_QUEUE) != unix.IFF_TAP|unix.IFF_NO_PI {
		return nil, fmt.Errorf("expected raw single-queue TAP (flags=%#x)", flags)
	}
	unix.CloseOnExec(n.fd)
	if err := unix.SetNonblock(n.fd, true); err != nil {
		return nil, err
	}
	args.IsRestore = restore
	args.Files = []*os.File{os.NewFile(uintptr(n.fd), "kuasar-net")}
	return args, nil
}

// KuasarNetwork configures the attached device just before workload launch.
type KuasarNetwork struct{ setting string }

func (*KuasarNetwork) Name() string     { return "kuasar-network" }
func (*KuasarNetwork) Synopsis() string { return "configure the authorized Kuasar TAP" }
func (*KuasarNetwork) Usage() string {
	return "kuasar-network --kuasar-net=IPCIDR,MAC,GATEWAY,MTU <container id>\n"
}
func (n *KuasarNetwork) SetFlags(f *flag.FlagSet) {
	f.StringVar(&n.setting, "kuasar-net", "", "IPv4 CIDR,MAC,gateway,MTU")
}
func (*KuasarNetwork) FetchSpec(conf *config.Config, f *flag.FlagSet) (string, *specs.Spec, error) {
	return (&KuasarMount{}).FetchSpec(conf, f)
}
func (n *KuasarNetwork) Execute(_ context.Context, f *flag.FlagSet, args ...any) subcommands.ExitStatus {
	c, err := kuasarContainer(args[0].(*config.Config), f)
	if err != nil {
		return util.Errorf("loading Kuasar container: %v", err)
	}
	if err := c.Sandbox.ConfigureKuasarNetwork(c.ID, n.setting); err != nil {
		return util.Errorf("configuring Kuasar network: %v", err)
	}
	return subcommands.ExitSuccess
}
