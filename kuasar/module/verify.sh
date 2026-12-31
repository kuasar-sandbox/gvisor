#!/usr/bin/env bash
# Exercise the exact tree a consumer will download.
set -euo pipefail
export LC_ALL=C GOFLAGS=-buildvcs=false GOWORK=off GOTOOLCHAIN=local GOEXPERIMENT='' CGO_ENABLED=0 GOAMD64=v1
[[ $# == 1 ]] || { echo 'usage: verify.sh GENERATED_DIRECTORY' >&2; exit 2; }
test "$(go env GOVERSION)" = go1.27.5
here=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
cd "$1"
test "$(go list -m)" = github.com/kuasar-sandbox/gvisor
go mod tidy -diff
go mod verify
go test -trimpath -mod=readonly -count=1 ./...
sed 's|gvisor.dev/gvisor|github.com/kuasar-sandbox/gvisor|g' "$here/../test/network/config_test.go" >"$tmp/network_test.go"
go test -trimpath -mod=readonly -count=1 "$tmp/network_test.go"
go test -trimpath -mod=readonly -count=1 runsc/boot/kuasar_layout{,_test}.go
go test -trimpath -mod=readonly -count=100 runsc/boot/kuasar_gate{,_test}.go
go test -trimpath -mod=readonly -count=10 ./pkg/ext4
go vet -mod=readonly ./kslaunch ./cmd/kuasar-build-id
