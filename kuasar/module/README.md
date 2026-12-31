# Kuasar Go module

Maintain the patch series and generator on `experiment/kuasar-block`.
The reference branches `master` and `go` track upstream. Only the generated
module belongs on `kuasar/go`. Its public path is
`github.com/kuasar-sandbox/gvisor`. Fix defects on the maintenance branch
and regenerate. Never edit the distribution branch or move a published tag.

## Inputs and update policy

The Go tree is b1507870c4d3eca7be780f3af1917efe730502f5
(upstream source 88a10c9fe5aaa8bb9540d28576fdeaa4ff5e7e06).
The ext4 source descends from 827f9570af33fb3ee7ee11d74fa37a0a7219133c
in gvisor/gvisor#18216. Review one baseline per change. Compare all affected
files and re-evaluate each overlay. Retire a workaround when upstream
preserves the same behavior and its tests pass without it.

| Ordered input | Contract | Checks |
| --- | --- | --- |
| inputs.sha256 and retained-memfd | Preserve checkpoint backing | Memory restore |
| gen.sh, runsc copies and compat.py | Regenerate ext4, adapt config and debug logging | Tree hash, ext4 and config |
| transaction.sha256 and transaction | Serialize capture with mutation | Repeated gate tests |
| executor, network and multidisk | Attached root, TAP and static disks | Layout, network, integration |
| reconfigure, root and slots | Replace addresses, single ext4 and late bindings | Restore, VFS and activation |
| kslaunch and kuasar-build-id | One private session and matching Sentry | Packet, identity and consumer tests |

Use Linux/amd64 with Go 1.27.5 on PATH, Git, Python 3, Bash, curl and GNU
coreutils. An absolute GO_TREE may point at the unpacked pristine upstream
Go archive. The shared experimental/kuasar/prepare.sh checks its inventory.
The generator applies all overlays before rewriting imports. It checks the
special package strings and rejects unclassified paths and version drift.

```sh
out=$(mktemp -d)
bash kuasar/module/generate.sh "$out/module"
bash kuasar/module/verify.sh "$out/module"
git -C "$out/module" init -q
git -C "$out/module" add -f .
git -C "$out/module" write-tree
```

Review the tree diff against the previous distribution before updating
`kuasar/module/tree.lock` with the printed Git tree ID. Review changes to
the input checksums and output lock in the same PR. Run the original
standalone build separately when changing shared preparation logic.

## Distribution

Check out the exact merged maintenance commit. Use a clean directory
outside that checkout for TMPDIR. Publishing generates twice, compares
both trees, verifies the suite and the reviewed tree ID, and checks the
remote maintenance tip. The first distribution commit is independent of
upstream history. Subsequent commits advance by fast-forward. Unchanged
trees reuse the existing commit. The branch and lightweight tag update
atomically. A conflicting tag fails without advancing the branch.
Only the last invocation below writes remote refs.

```sh
remote=https://github.com/kuasar-sandbox/gvisor.git
bash kuasar/module/publish.sh "$remote" v0.1.0-rc.1
bash kuasar/module/publish.sh "$remote" v0.1.0-rc.1 --push
```

Use `branch` in place of a version for an untagged integration commit.
Record source and generated commits, tree, Go version, test results, module
sum and go.mod sum. Verify with fresh caches through a public Go proxy
and the public checksum database. Compare the downloaded file set and
bytes with the generated tree. Build both consumers against the exact
verified version without replacing this module. Promote the same tree
after paired Runtime, snapshot, rollback and KVM checks. Repeat the
consumer checks for the stable version.

## Consumers

Both build modules declare `tool github.com/kuasar-sandbox/gvisor/runsc/cmd/sentry`
so that Go retains the Sentry dependency graph. Calculate the shared identity
from the selected modules, toolchain, platform and protocol before linking.
Sentry uses the following settings.

```sh
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOFLAGS='' GOEXPERIMENT=''
m=github.com/kuasar-sandbox/gvisor
id=$(go run -mod=readonly "$m/cmd/kuasar-build-id")
go build -mod=readonly -trimpath -buildvcs=false -ldflags "-s -w -X $m/runsc/version.version=$id" -o gvisor_sentry "$m/runsc/cmd/sentry"
```

The CLI embeds the same version and calls kslaunch in a dedicated child.
Keep Sentry, the proc umounter and the prewarmer together in gvisor-bin.
Check independent artifact digests before running `sandbox-ctl gvisor --check`.
Keep the original matched set for memory snapshots. Do not assume snapshot
compatibility after a module, dependency or toolchain change.
