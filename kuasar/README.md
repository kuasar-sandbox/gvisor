# Kuasar Sentry executor

This is the Linux amd64 Sentry component of [sandboxer#608](https://github.com/kuasar-sandbox/sandboxer/issues/608).
Use the project branch `experiment/kuasar-block`. The project maintains this fork
independently of upstream. The original lab remains available separately.
The executor only implements the Sentry half of the protocol. A matching
Sandboxer and Runtime Bundle are required.

## Build and install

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
Pass only a read-only EROFS lower and a distinct read-write ext4 upper as
inherited descriptors. The trusted launcher must authorize the backing
generation and exact ranges, enforce single-writer ownership and keep the
byte service available. Sentry verifies the modes, lengths, and distinct
device/inode pairs, then interprets the filesystems and constructs the
overlay at `/sysroot`. No host mount of workload content is needed.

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
A missing pair, changed disk length or mismatched build fails recovery.

## Integration test

Use an isolated disposable Linux amd64 host with user namespaces and
`mkfs.ext4`. Copy `kuasar/test` into a fresh private directory and run
`bash fixture.sh` there as the build user. The test generates synthetic,
trusted images exclusively from its own probe. Inspect the generated files,
then run `sudo python3 -B integration.py /absolute/path/to/runsc` in that
directory. The test covers late binding, rejection cases, control isolation,
capture, new-container restore, PID 1 state and a persisted write. It copies
pages for this test only. Production serves them on demand.
