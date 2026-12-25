# Kuasar block storage experiment

This branch is a Linux amd64 research build for ordinary VMs without nested virtualization. It pins the proposed ext4 stack at [gVisor PR 18216](https://github.com/gvisor/gvisor/pull/18216) (827f9570) and uses the generated Go tree at b1507870. The ext4 stack is under upstream review. This branch is unsuitable for production or untrusted public workloads.

## Build

Run `bash experimental/kuasar/build.sh` in a clean checkout with Go toolchain selection, GCC, Git, curl, Python 3, tar and zstd available. An optional absolute `GO_TREE` points to an unpacked copy of the exact generated Go tree. The script checks the six memory patch inputs, regenerates ext4 bindings, adapts two unrelated Go-tree API differences, runs the close-after-save test ten times and writes a temporary directory containing `out/runsc-lab` and `out/gvisor-bin`. The tested toolchain is Go 1.27.4. Preserve both executables and all helpers together.

**Do not use this experiment to create standalone runsc checkpoints.** The build script applies a test-only memory patch. It requires a paused workload, an external owner of the application MemoryFile, a versioned parent map, a retained VVAR page and a demand page reader. The ordinary pages stream alone cannot restore memory. Keep this build isolated from stock runsc installations and discard all test data after use.

## Disk ownership

The trusted launcher provides the EROFS lower as a read-only, mmap-capable regular byte stream through the standard rootfs hint. It selects an existing, private, fixed-length writable byte stream with `--overlay2=root:ext4=/absolute/path`. The host must never mount or traverse either guest filesystem. The experiment uses a private byte bridge with exactly two regular-file inodes. The bridge maps offsets to the underlying lower and DiffStore. It accepts no guest paths. The supervisor, bridge and selected byte streams are trusted control-plane inputs.

Sentry resolves the on-disk upperdir directory and creates the overlay. The existing workdir remains hidden. Mount and restore consume the image FDs. The ext4 file cache uses a soft budget of 2,048 pages. The test service treats device sync as a writeback barrier. It does not provide power-loss durability. The lifecycle controller must fence late writes before releasing a generation. The branch handles invalidation of shared writable translations before checkpoint and avoids a clean-unmount superblock update when retiring a saved filesystem.

## Scope

The exercised path used systrap with seccomp, a Kuasar-generated uncompressed EROFS image and a 64 MiB journal-free empty-ext4/v1 upper. Linux guest and Sentry consumed each other's disk changes. Memory checkpoints require the matching Sentry build. The prototype keeps Sentry state and mapping metadata outside the native Holder manifest. A complete sandbox-ctl backend, multi-disk recovery, fault-tolerant publication, compatibility with arbitrary ext4 profiles and a production resource policy remain separate work.
