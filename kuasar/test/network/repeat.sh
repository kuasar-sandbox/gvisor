#!/usr/bin/env bash
# Test only on an isolated Linux development host with sudo, userfaultfd, TAP
# and systrap support. Use trusted forks and trusted test fixtures.
set -euo pipefail
umask 077
here=$(cd "$(dirname "$0")" && pwd)
fork=$(cd "$here/../../.." && pwd)
runsc=$(realpath "$1")
count=${2:-2}
[[ $count =~ ^[1-9][0-9]*$ ]]
work=$(mktemp -d /tmp/knr.XXXXXXXX)
trap 'echo "Local test logs in $work"' EXIT
cd "$work"
cp "$fork"/kuasar/test/{images.go,holdmap.py} "$here"/{probe.go,trial.py} .
mkdir -p bundle/{dev,proc,sys,sysroot,tmp} lower/bin upper/{upperdir,workdir}
export GOWORK=off GOTELEMETRY=off GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0
go build -trimpath -o bundle/test-init probe.go
cp bundle/test-init lower/bin/probe
chmod 755 bundle lower bundle/* lower/bin lower/bin/probe
printf 'module fixture\n\ngo 1.27\n\nrequire github.com/kuasar-sandbox/go-erofs v0.0.0-20261014160540-827da6f90114\n' >go.mod
cat >go.sum <<'SUM'
github.com/kuasar-sandbox/go-erofs v0.0.0-20261014160540-827da6f90114 h1:cizGvwLJ7k1feqt4ROVYwy6K+w4UTQxaXWjHjQYLp6E=
github.com/kuasar-sandbox/go-erofs v0.0.0-20261014160540-827da6f90114/go.mod h1:dSHtzRj2SkFvXd4w9CllMZRw2WtMV3lzJOHiEe0oapU=
SUM
go run -mod=readonly images.go
truncate -s 64M upper.raw
mkfs.ext4 -q -b 4096 -d upper -O ^has_journal,^metadata_csum_seed,^orphan_file upper.raw
for ((i=1;i<=count;i++)); do
    mkdir "trial$i"
    cp {bundle,lower,upper}.raw holdmap.py trial.py "trial$i/"
    (
        cd "trial$i"
        sudo -n unshare --mount --net -- python3 -Bu trial.py "$runsc" "$((i % 2))" 2>&1 | tee ../"$i".log
    )
    grep -qx PASS "$i.log"
    sudo -n rm -rf -- "$work/trial$i"
done
