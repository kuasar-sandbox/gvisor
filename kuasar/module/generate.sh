#!/usr/bin/env bash
# Generate the complete Go module into a new directory. The review branch
# retains upstream import paths until all patches and generation have finished.
set -euo pipefail
export LC_ALL=C GOFLAGS='' GOEXPERIMENT='' GOTOOLCHAIN=local GOWORK=off GOAMD64=v1 CGO_ENABLED=0
[[ $# == 1 ]] || { echo 'usage: generate.sh NEW_DIRECTORY' >&2; exit 2; }
test "$(go env GOVERSION)" = go1.27.5
module=$(cd "$(dirname "$0")" && pwd)
fork=$(cd "$module/../.." && pwd)
here=$fork/experimental/kuasar
dst=$(realpath -m "$1")
[[ ! -e "$dst" && ! -L "$dst" ]]
root=$(mktemp -d)
trap 'rm -rf -- "$root"' EXIT
cd "$root"
target=executor
source "$here/prepare.sh"
cp -r "$module/kslaunch" .
mkdir -p cmd
cp -r "$module/cmd/kuasar-build-id" cmd/
cp go.mod ../original.mod
go mod edit -module github.com/kuasar-sandbox/gvisor
go run "$module/rewrite.go" .
go mod tidy
go mod tidy -diff
go mod verify
python3 - <<'PY'
from pathlib import Path
import json
import subprocess

def versions(path):
    mod = json.loads(subprocess.check_output(['go', 'mod', 'edit', '-json', path]))
    if mod.get('Replace') or mod.get('Exclude'):
        raise SystemExit('unexpected module override')
    return {r['Path']: r['Version'] for r in mod['Require']}

original = versions('../original.mod')
for name, version in versions('go.mod').items():
    if original.get(name) != version:
        raise SystemExit('review dependency drift: ' + name)
for f in Path('.').rglob('*'):
    if f.is_symlink() or (f.name == 'go.mod' and f.parent != Path('.')):
        raise SystemExit('invalid module entry: ' + str(f))
    if f.is_file() and b'gvisor.dev/gvisor' in f.read_bytes():
        raise SystemExit('unclassified old path: ' + str(f))
PY
echo "Module SHA-256 inventory $(tree_hash)"
cd "$root"
mv -T experiment "$dst"
