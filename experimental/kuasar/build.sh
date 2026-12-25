#!/usr/bin/env bash
# Build the isolated experiment with a clean Go-branch source tree.
set -euo pipefail
umask 077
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
CGO_ENABLED=0 go test -buildvcs=false -mod=readonly -trimpath -count=100 runsc/boot/kuasar_gate{,_test}.go
CGO_ENABLED=0 go test -buildvcs=false -mod=readonly -trimpath -count=10 ./pkg/ext4
cd ..
out=$PWD/out
mkdir -p "$out/gvisor-bin"
cd experiment
export CGO_ENABLED=0 GOWORK=off
go build -buildvcs=false -mod=readonly -trimpath -o "$out/runsc-lab" ./runsc
go build -buildvcs=false -mod=readonly -trimpath -o "$out/gvisor-bin/gvisor_sentry" ./runsc/cmd/sentry
for p in procumounter prewarmer fdparking; do
 case "$p" in
 procumounter) dst=gvisor-proc-umounter;;
 prewarmer) dst=gvisor-sentry-prewarmer;;
 fdparking) dst=runsc-fd-parking;;
 esac
 gcc -O2 -ffreestanding -fno-stack-protector -nostdlib -static -no-pie -o "$out/gvisor-bin/$dst" "runsc/$p/$p.c"
done
"$out/runsc-lab" --version
cd "$out"
sha256sum runsc-lab gvisor-bin/* > sums
tar -cf - runsc-lab gvisor-bin sums | zstd -q -3 -f -o ../bin.tar.zst
echo OK
