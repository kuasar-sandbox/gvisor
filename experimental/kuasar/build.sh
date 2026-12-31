#!/usr/bin/env bash
# Build either the original isolated lab or the Kuasar executor.
set -euo pipefail
umask 077
target=${1:-lab}
case $target in
    lab) binary=runsc-lab;;
    executor) binary=runsc;;
    *) echo 'usage: build.sh [lab|executor]' >&2; exit 2;;
esac
here=$(cd "$(dirname "$0")" && pwd)
fork=$(cd "$here/../.." && pwd)
export GOWORK=off GOTELEMETRY=off GOTOOLCHAIN=go1.27.4
root=$(mktemp -d "${TMPDIR:-/tmp}/kuasar-gvisor.XXXXXXXX")
echo "Build directory $root"
cd "$root"
source "$here/prepare.sh"
ldflags=()
if [[ $target == executor ]]; then
    CGO_ENABLED=0 go test -buildvcs=false -mod=readonly -trimpath ./pkg/sentry/fsimpl/ext4
    CGO_ENABLED=0 go test -buildvcs=false -mod=readonly -trimpath "$fork/kuasar/test/network/config_test.go"
    CGO_ENABLED=0 go test -buildvcs=false -mod=readonly -trimpath runsc/boot/kuasar_layout{,_test}.go
    CGO_ENABLED=0 go test -buildvcs=false -mod=readonly -trimpath -run '^TestKuasarSlot' ./pkg/sentry/vfs
    version="kuasar-v1-$(tree_hash)"
    ldflags=(-ldflags "-X gvisor.dev/gvisor/runsc/version.version=$version")
fi
CGO_ENABLED=0 go test -buildvcs=false -mod=readonly -trimpath -count=100 runsc/boot/kuasar_gate{,_test}.go
CGO_ENABLED=0 go test -buildvcs=false -mod=readonly -trimpath -count=10 ./pkg/ext4
cd ..
out=$PWD/out
mkdir -p "$out/gvisor-bin"
cd experiment
export CGO_ENABLED=0 GOWORK=off
go build "${ldflags[@]}" -buildvcs=false -mod=readonly -trimpath -o "$out/$binary" ./runsc
go build "${ldflags[@]}" -buildvcs=false -mod=readonly -trimpath -o "$out/gvisor-bin/gvisor_sentry" ./runsc/cmd/sentry
for p in procumounter prewarmer fdparking; do
 case "$p" in
 procumounter) dst=gvisor-proc-umounter;;
 prewarmer) dst=gvisor-sentry-prewarmer;;
 fdparking) dst=runsc-fd-parking;;
 esac
 gcc -O2 -ffreestanding -fno-stack-protector -nostdlib -static -no-pie -o "$out/gvisor-bin/$dst" "runsc/$p/$p.c"
done
"$out/$binary" --version
cd "$out"
if [[ $target == executor ]]; then
    chmod 0755 . gvisor-bin "$binary" gvisor-bin/*
fi
sha256sum "$binary" gvisor-bin/* > sums
tar --sort=name --mtime=@0 --owner=0 --group=0 --numeric-owner -cf - "$binary" gvisor-bin sums | zstd -q -3 -f -o ../bin.tar.zst
echo OK
