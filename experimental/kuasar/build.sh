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
mkdir experiment
if [[ -n "${GO_TREE:-}" ]]; then
    cp -r "$GO_TREE"/. experiment/
else
    curl -fsSL --retry 3 https://codeload.github.com/gvisor/gvisor/tar.gz/b1507870c4d3eca7be780f3af1917efe730502f5 | tar -xz --strip-components=1 -C experiment/
fi
cd experiment
tree_hash() {
    find . -type f -print0 | LC_ALL=C sort -z | xargs -0 sha256sum | sha256sum | cut -d' ' -f1
}
if [[ $target == executor ]]; then
    [[ $(uname -sm) == "Linux x86_64" && $(go env GOOS GOARCH | paste -sd /) == linux/amd64 ]]
    export GOAMD64=v1 GOFLAGS='' GOEXPERIMENT=''
    test -z "$(find . -type l -print -quit)"
    if [[ $(tree_hash) != 87d49128658836f27034ead1f044d0b75457326857ceedeedda85ffdb7f190dd ]]; then
        echo "Unexpected generated Go tree (use a pristine b1507870 archive)" >&2
        exit 1
    fi
fi
sha256sum -c "$here/inputs.sha256"
git apply --no-index "$here/retained-memfd.patch"
cd ..
bash "$here/gen.sh" "$fork" "$root/experiment"
cp "$fork/pkg/ext4/close_after_save_test.go" experiment/pkg/ext4/
cd experiment
for f in runsc/config/{config,flags}.go; do
    mkdir -p "../source/$(dirname "$f")"
    cp "$f" "../source/$f"
done
for f in runsc/{boot/vfs.go,boot/sentryapi/mount_hints.go,config/config.go,config/flags.go,container/container.go,specutils/gofer_conf.go}; do
    cp "$fork/$f" "$f"
done
python3 "$here/compat.py"
sha256sum -c "$here/transaction.sha256"
git apply --no-index "$here/transaction.patch"
ldflags=()
if [[ $target == executor ]]; then
    git apply --no-index "$fork/kuasar/executor.patch"
    git apply --no-index "$fork/kuasar/network.patch"
    git apply --no-index "$fork/kuasar/multidisk.patch"
    git apply --no-index "$fork/kuasar/reconfigure.patch"
    git apply --no-index "$fork/kuasar/root.patch"
    git apply --no-index "$fork/kuasar/slots.patch"
    cp "$fork/pkg/sentry/fsimpl/ext4/owner_test.go" pkg/sentry/fsimpl/ext4/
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
