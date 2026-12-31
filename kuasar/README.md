# Kuasar Sentry executor

This is the Linux amd64 Sentry component of [sandboxer#608](https://github.com/kuasar-sandbox/sandboxer/issues/608).
Use the project branch `experiment/kuasar-block`. The project maintains this fork
independently of upstream. The original lab remains available separately.
The executor only implements the Sentry half of the protocol. A matching
Sandboxer and Runtime Bundle are required.

## Go module and Sentry delivery

Use the [module release procedure](module/README.md) for the integrated
executor. Sandboxer links the private launcher and guest-runtime packages
the host Sentry files. Both use the same version of the generated Go module.
The commands below describe the standalone lab and its disk protocol.

## Standalone lab build

Run `bash experimental/kuasar/build.sh executor` from the repository root.
The build uses Go 1.27.4, GCC, Git, curl, Python 3, GNU coreutils, GNU tar and
zstd. For offline builds provide `GO_TREE` as the absolute path to the unpacked
b1507870 source archive and prepopulate the Go module cache. The script checks
the generated source tree before applying the project overlays and tests the
result. Preserve the version printed by `runsc --version` with each checkpoint.
Its suffix identifies the patched source tree.

Extract the generated `bin.tar.zst` into a trusted executable directory. Verify
`sha256sum -c sums` there. Keep `runsc` next to `gvisor-bin/`, with executable
helpers and traversable parent directories even after privilege drop. Keep
runsc state and its control socket in a private per-instance directory.

## Binding and recovery

Use systrap, network none, DirectFS disabled, no root overlay, a trusted
read-only EROFS Runtime Bundle and the OCI annotation
`dev.kuasar.sandbox.root=v1`. The outer init and trusted relay run in the initial
PID namespace. Always enter a child PID namespace before executing workloads.
The Sentry reserves abstract Unix addresses starting with `@kuasar-` for
the initial PID namespace, including lookup by sendto. Use a fresh random
identifier per session and reconnect the original session on restore.

After runtime readiness and ping, call
`runsc [global flags] kuasar-mount --lower-fd=3 --upper-fd=4 ID`.
Pass a read-only EROFS lower and a distinct read-write ext4 upper as
inherited descriptors. The trusted launcher must authorize the backing
generation and exact ranges, enforce single-writer ownership and keep the
byte service available. Sentry verifies the modes, lengths, and distinct
device/inode pairs, then interprets the filesystems and constructs the
overlay at `/sysroot`. No host mount of workload content is needed.

For a pre-populated writable ext4 root, use
`kuasar-mount --kuasar-root-ext4 --upper-fd=3 ID` and
`restore --kuasar-root-ext4 --kuasar-upper-fd=3 --image-path=/proc/self/fd/4`
with the usual restore options. Omit the lower descriptor. Use a private
writable instance of a supported clean, non-journaled filesystem with
the necessary userspace. A blank ext4 image cannot boot a workload.
The fresh bit for the root is invalid in this mode. The checkpoint stores
the ext4 role and byte length separately from the overlay layout.

The optional `--kuasar-disks` list describes up to eight static data disks,
in boot order. Each entry is a lowercase hex-encoded disk name followed by
either a writable ext4 FD or a read-only EROFS FD and a writable ext4 FD.
Use distinct handles, including for the checkpoint directory and TAP.
The trusted bundle must provide the corresponding directories under
`/sysdisks`. Only the runtime chooses where to expose each disk to a workload.

For example, attach a single ext4 disk named `a` and an overlay named `b`.
The root and disk `b` both have newly formatted ext4 uppers.

```sh
runsc "$@" kuasar-mount --lower-fd=3 --upper-fd=4 \
  --kuasar-disks=61:5,62:6:7 --kuasar-fresh=5 ID
```

This mounts the two data filesystems at `/sysdisks/disk-0` and
`/sysdisks/disk-1`. The cold-only decimal mask selects freshly formatted
overlay uppers. Bit 0 selects the root and bit N+1 selects data disk N.
Set a bit only for a new, private image formatted by the launcher for this
attempt. Sentry creates `upperdir` and `workdir` there and fails on existing
entries. Leave the bit clear for a supplied image with an existing
`upperdir`. A single ext4 data disk exposes its own filesystem root and
cannot take an initialization bit. On failure discard fresh images from this
attempt. The mount operation detaches any filesystems already connected.

Drain operations and stop the relay before using the
[retained-memory transaction](../experimental/kuasar/README.md#retained-memory-transaction).
The supervisor keeps the MemoryFile alive, reconstructs the pages stream
from the retained map and special page, and provides the three checkpoint files.
The standard standalone runsc checkpoint format is insufficient.

Restore with `runsc [global flags] restore --detach --direct-io=off --background=true
--image-path=/proc/self/fd/5 --kuasar-lower-fd=3 --kuasar-upper-fd=4 ID`.
The private directory descriptor names the checkpoint byte service. Keep the
same trusted Bundle and compatible OCI spec. Only single-container local restore
is supported. The disk handles travel in a dedicated SCM_RIGHTS payload.
Neither application pass-fd slots nor saved host paths are used for binding.
For the two-disk example, pass `--kuasar-disks=61:6,62:7:8` on restore
with the checkpoint directory at FD 5. Omit `--kuasar-fresh`. Disk names,
order, filesystem types and image lengths must match the checkpoint.
The supervisor must also match the build and authorize each backing image.
Lengths alone cannot distinguish two different generations of equal size.

## Late-bound data disks

[Sandboxer #625](https://github.com/kuasar-sandbox/sandboxer/issues/625)
uses the same ordered data disk list. An empty slot is
`<hex-name>:s:<capacity>` (zero permits a variable size). It consumes a
logical ordinal and no descriptor. For a bound slot append
`:<hex-binding-id>:<size>:<fd>`. All sizes are bytes. Hex fields encode
the original bytes in lowercase. Slots accept one writable ext4 image.

The trusted outer init registers each projection with a private
`kuasar-slot` mount and seals registration before starting the workload.
The supervisor can then run
`kuasar-mount --kuasar-slot=<ordinal>:<hex-name>:<hex-binding-id>:<size>:<fd> ID`.
The zero-based ordinal counts data disks, including empty slots and overlays.
Retry the same binding with its original backing on an uncertain reply.
Delivery leaves ext4 unopened until first use. The Sentry mounts the image
once under its private disk parent and projects each target on demand.

On local restore supply the exact slot layout and all bound descriptors.
The saved VFS retains projections and ext4 consumes the descriptors for
already mounted disks. The loader retains the remaining bound descriptors
until first use. Keep runsc, its helpers, the Runtime Bundle and Sandboxer
together. Regenerate memory snapshots after changing the executor build.

## One TAP per sandbox

The executor implements the Sentry side of
[sandboxer#612](https://github.com/kuasar-sandbox/sandboxer/issues/612).
Omit both network flags to keep the loopback-only behavior. For external
connectivity the supervisor must authorize a single raw TAP queue, configure
the host network and enforce its policy. Leave the queue attached to the
intended namespace. Use `IFF_TAP | IFF_NO_PI` without virtio headers or
multi-queue. Keep both TCP migration switches off.

Use the existing global flags including `--network=none`,
`--allow-connected-on-save=false` and `--allow-live-tcp-migration=false`.
The runtime can start with just the MAC. In this phase eth0 has no IPv4
address, no external routes and no carrier. Configure it once over the private
control socket before launching the workload. This example uses an inherited
TAP FD on the first invocation only.

```sh
runsc "$@" run --detach --kuasar-tap-fd=3 --kuasar-net=02:00:00:00:00:16 ID
net=192.0.2.2/24,02:00:00:00:00:16,192.0.2.1,1400
runsc "$@" kuasar-network --kuasar-net="$net" ID
```

If all four fields are available at runtime creation, pass the full value to
`run` and skip `kuasar-network`. Supply a unicast Ethernet MAC, a guest IPv4
prefix, a distinct IPv4 gateway and an MTU from 576 through 9000. An off-link
gateway gets a host route. The launcher must tear down the runtime on an
ambiguous launch. Pending configuration cannot be checkpointed.

Checkpoint metadata binds the interface name, address and prefix, MAC,
gateway and MTU. At restore authorize and attach a fresh queue with the same
guest identity. The following example assumes inherited disk FDs 3 and 4,
checkpoint directory FD 5 and TAP FD 6, without data disks. If data disks
are present, allocate a separate TAP FD after their handles.

```sh
runsc "$@" restore --detach --direct-io=off --background=true \
  --image-path=/proc/self/fd/5 --kuasar-lower-fd=3 --kuasar-upper-fd=4 \
  --kuasar-tap-fd=6 --kuasar-net="$net" NEW_ID
```

Release the supervisor's per-attempt queue FD after handoff and discard any
failed target. Keep the source queue through prepare and abort. Retirement
releases it. On restore, listeners and loopback connections survive, while
applications need to reconnect external TCP streams. The checkpoint cannot
authorize host resources.

For a single restore with a new IPv4 address, prefix, gateway or MTU,
pass `--kuasar-reconfigure-network` with the destination `--kuasar-net`
and queue. Keep the MAC and device topology unchanged. Omission retains
strict matching. A change of address also checks deserialized bindings
before installing NICs and restoring sockets. Wildcard TCP and UDP and
loopback bindings can survive. Concrete non-loopback local bindings
and unrecognized endpoint types fail closed. Retry from the original
checkpoint with a clean target. The next checkpoint records the new
identity. This flag grants no access to the host port and changes no
resolver files. See [the scope and tests](https://github.com/kuasar-sandbox/sandboxer/issues/620).

## Integration test

Use an isolated disposable Linux amd64 host with user namespaces and
`mkfs.ext4`. Copy `kuasar/test` into a fresh private directory and run
`bash fixture.sh` there as the build user. The test generates synthetic,
trusted images exclusively from its own probe. Inspect the generated files,
then run `sudo python3 -B integration.py /absolute/path/to/runsc` in that
directory. The test covers late binding, rejection cases, control isolation,
capture, new-container restore, PID 1 state and a persisted write. It copies
pages for this test only. Production serves them on demand.

For the TAP test ensure that the host also supports /dev/net/tun, iproute2,
systrap, userfaultfd and passwordless sudo for the isolated test. From the
repository root run
`bash kuasar/test/network/repeat.sh /absolute/path/to/runsc 2`.
Each round runs in fresh network and mount namespaces. Odd rounds use
two-phase launch and even rounds supply the full network at cold start.
Each checks two aborts, two rejected restores, two successful restores,
listener and stream behavior and removal of all temporary interfaces.
