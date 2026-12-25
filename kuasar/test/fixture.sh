#!/bin/bash
set -euo pipefail
mkdir -p bundle/{dev,proc,sys,sysroot,tmp} lower/bin upper/{upperdir,workdir}
go build -trimpath -o bundle/test-init probe.go
cp bundle/test-init lower/bin/probe
echo 'module fixture

go 1.27

require github.com/kuasar-sandbox/go-erofs v0.0.0-20261014160540-827da6f90114' >go.mod
go run -mod=mod images.go
truncate -s 64M upper.raw
mkfs.ext4 -q -b 4096 -d upper -O ^has_journal,^metadata_csum_seed,^orphan_file upper.raw
