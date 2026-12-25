# Kuasar block storage experiment

This branch is a Linux amd64 research build for ordinary VMs without nested virtualization. It pins the proposed ext4 stack at [gVisor PR 18216](https://github.com/gvisor/gvisor/pull/18216) (827f9570) and uses the generated Go tree at b1507870. The ext4 stack is under upstream review. This branch is unsuitable for production or untrusted public workloads.

## Build

Run `bash experimental/kuasar/build.sh` in a clean checkout with Go toolchain selection, GCC, Git, curl, Python 3, tar and zstd available. An optional absolute `GO_TREE` points to an unpacked copy of the exact generated Go tree. The script verifies the memory patch inputs, regenerates ext4 bindings, adapts two unrelated Go-tree API differences, verifies the transaction patch inputs, runs the gate tests 100 times and the close-after-save test ten times and writes a temporary directory containing `out/runsc-lab` and `out/gvisor-bin`. The tested toolchain is Go 1.27.4. Preserve both executables and all helpers together.

**Do not use this experiment to create standalone runsc checkpoints.** The build script applies a test-only memory patch. It requires a paused workload, an external owner of the application MemoryFile, a versioned parent map, a retained VVAR page and a demand page reader. The ordinary pages stream alone cannot restore memory. Keep this build isolated from stock runsc installations and discard all test data after use.

## Disk ownership

The trusted launcher provides the EROFS lower as a read-only, mmap-capable regular byte stream through the standard rootfs hint. It selects an existing, private, fixed-length writable byte stream with `--overlay2=root:ext4=/absolute/path`. The host must never mount or traverse either guest filesystem. The experiment uses a private byte bridge with exactly two regular-file inodes. The bridge maps offsets to the underlying lower and DiffStore. It accepts no guest paths. The supervisor, bridge and selected byte streams are trusted control-plane inputs.

Sentry resolves the on-disk upperdir directory and creates the overlay. The existing workdir remains hidden. Mount and restore consume the image FDs. The ext4 file cache uses a soft budget of 2,048 pages. The test service treats device sync as a writeback barrier. It does not provide power-loss durability. The lifecycle controller must fence late writes before releasing a generation. The branch handles invalidation of shared writable translations before checkpoint and avoids a clean-unmount superblock update when retiring a saved filesystem.

## Retained-memory transaction

The build applies `transaction.patch` to the generated Go tree after the compatibility pass. Use the resulting Sentry and helpers together. These experimental RPCs require one trusted lifecycle owner with exclusive access to the control socket. Use a fresh run identity per Sentry and a positive, strictly increasing Epoch per capture. The epoch is local to that Sentry.

1. Drain exec and workload operations. Take an outer pause and retain the application MemoryFile FD and three output FDs. Call `containerManager.KuasarPrepare` with the local three-file save options, `have_pages_file=true`, `Resume=true`, `app_mf_exclude_committed_zero_pages=false` and `Epoch`. Retain the output FDs through reconciliation. Use dedicated local outputs for each attempt.
2. On `prepared`, state and memory writers have closed inside the save callback. Task execution, kernel timers and fd notifications remain paused. Freeze the disk after this point. Keep the memory view immutable. Separate the saved VVAR bytes from the active MemoryFile. A read-only descriptor alone does not make a snapshot. The test controller uses fixed file geometry and applies the final write seal after retirement.
3. Call `containerManager.KuasarDecide` with `Epoch` and `Action` set to `query`, `abort` or `retire`. A dropped connection never resumes the source. When the prepare reply is lost, query the same running instance. While preparing, wait for a terminal preparation result. A failed prepare does not publish an image. An unknown decision requires reconciliation by the owner.
4. Only after confirmed non-commit, undo all disk fences and restore the active writer before sending `abort`. Wait for `aborted` before resuming the outer pause. A `broken` result requires recovery. An unconfirmed group commit must never trigger this branch.
5. On confirmed commit and readable handoff, send `retire`. The `retiring` latch is terminal. Terminate and reap the original Sentry via a trusted pidfd before regular teardown. Do not call into a path requiring kernel locks to terminate a held Sentry. A native checkpoint notification only reports the internal save operation. Sandboxer owns the commit decision.

The control gate also excludes ordinary checkpoint, pause and resume calls during a pending transaction. It does not police all management RPCs or prevent an independent privileged writer. This is a cooperative protocol. It has no timeout-based rollback or built-in controller recovery.

During lazy memory restoration, the first mapping remains small. An adjacent fault can extend a mapping forward to a 256 KiB boundary. Existing PMA and permission checks still apply. The hint is per memory manager, is never serialized and is only a heuristic for interleaved faults.

For a race-enabled check, run the following in the generated experiment directory with a working C toolchain.

```bash
GOTOOLCHAIN=go1.27.4 CGO_ENABLED=1 go test -race -count=100 runsc/boot/kuasar_gate{,_test}.go
```

## Scope

The exercised path used systrap with seccomp, a Kuasar-generated uncompressed EROFS image and a 64 MiB journal-free empty-ext4/v1 upper. Linux guest and Sentry consumed each other's disk changes. Memory checkpoints require the matching Sentry build. An external controller must store Sentry state, mapping metadata, the disk reference and the memory descriptor in one recoverable generation. This fork alone does not provide the Sandboxer adapter. A complete sandbox-ctl backend, multi-disk recovery, fault-tolerant publication, compatibility with arbitrary ext4 profiles and a production resource policy remain separate work.
