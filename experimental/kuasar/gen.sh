#!/usr/bin/env bash
# Generate ext4 Go packages from gvisor/gvisor at 827f9570af33fb3ee7ee11d74fa37a0a7219133c
# into a Go branch checkout at b1507870c4d3eca7be780f3af1917efe730502f5.
# Usage: ./gen.sh <draft-tree> <go-branch-tree>
set -euo pipefail
src=$(cd "$1" && pwd)
dst=$(cd "$2" && pwd)
export GOWORK=off
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
cd "$work"
cp "$dst"/go.{mod,sum} .
for p in tools/go_generics tools/go_generics/globals tools/constraintutil tools/go_stateify tools/go_marshal tools/go_marshal/gomarshal pkg/abi/ext4 pkg/ext4 pkg/sentry/fsimpl/ext4; do
    mkdir -p "$p"
    find "$src/$p" -maxdepth 1 -name '*.go' ! -name '*_test.go' -exec cp '{}' "$p" \;
done
d=pkg/sentry/fsimpl/ext4
abi=pkg/abi/ext4
go build -buildvcs=false -mod=readonly -o gen ./tools/go_generics
./gen -p=ext4 -prefix=generic -t=Dentry=dentry -t=Filesystem=filesystem -i="$src/pkg/sentry/vfs/genericfstree/genericfstree.go" -o="$d/fstree.go"
./gen -p=ext4 -prefix=dentry '-t=Element=*dentry' '-t=Linker=*dentry' -i="$src/pkg/ilist/list.go" -o="$d/dentry_list.go"
./gen -p=ext4 -prefix=inode -t=T=inode -i="$src/pkg/refs/refs_template.go" -o="$d/inode_refs.go"
go run -mod=readonly ./tools/go_marshal -pkg ext4 -output "$abi/ext4_abi_autogen.go" -output_test marshal_test.go -output_test_unconditional marshal_unconditional_test.go "$abi"/{ext4,htree,jbd2,xattr}.go
go run -mod=readonly ./tools/go_stateify -output="$d/ext4_state_autogen.go" -fullpkg=pkg/sentry/fsimpl/ext4 -statepkg=gvisor.dev/gvisor/pkg/state -- "$d"/*.go
"$(go env GOROOT)/bin/gofmt" -w "$abi/ext4_abi_autogen.go" "$d"/{fstree,dentry_list,inode_refs,ext4_state_autogen}.go
for p in pkg/abi/ext4 pkg/ext4 pkg/sentry/fsimpl/ext4; do
    mkdir -p "$dst/$p"
    cp "$p"/*.go "$dst/$p/"
done
cd "$dst"
CGO_ENABLED=0 go build -buildvcs=false -mod=readonly -trimpath ./pkg/sentry/fsimpl/ext4

