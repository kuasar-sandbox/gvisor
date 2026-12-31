#!/usr/bin/env bash
# Run from a clean maintenance checkout. Only --push can update a remote.
set -euo pipefail
export LC_ALL=C GOWORK=off GOTOOLCHAIN=local
umask 022
die() { echo "$*" >&2; exit 1; }
[[ $# == 2 || ( $# == 3 && $3 == --push ) ]] || die 'usage: publish.sh REMOTE_URL VERSION|branch [--push]'
remote=$1
version=$2
[[ $remote != -* && -n $remote ]] || die 'expected an explicit remote URL or absolute path'
number='(0|[1-9][0-9]*)'
[[ $version == branch || $version =~ ^v0\.${number}\.${number}(-rc\.[1-9][0-9]*)?$ ]] || die 'expected a v0.x.y version, optional -rc.N, or branch'
here=$(cd "$(dirname "$0")" && pwd)
cd "$here/../.."
src=$(git rev-parse HEAD)
[[ -z $(git status --porcelain --untracked-files=normal) ]] || die 'commit the maintenance inputs first'
base=refs/heads/experiment/kuasar-block
branch=refs/heads/kuasar/go
tag=refs/tags/$version
refs=$(git ls-remote --refs "$remote" "$base" "$branch" "$tag")
lookup() { awk -v name="$1" '$2 == name {print $1}' <<<"$refs"; }
[[ $(lookup "$base") == "$src" ]] || die 'maintenance checkout differs from the remote'
previous=$(lookup "$branch")
existing=$(lookup "$tag")
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
mkdir "$work/src"
git archive "$src" | tar -xf - -C "$work/src"
scripts=$work/src/kuasar/module
for dir in first second; do
    bash "$scripts/generate.sh" "$work/$dir"
done
diff -qr "$work/first" "$work/second"
bash "$scripts/verify.sh" "$work/first"
cd "$work/first"
git init -q -b kuasar/go
git add -f .
tree=$(git write-tree)
[[ $tree == "$(cat "$scripts/tree.lock")" ]] || die "review the generated tree $tree before publishing"
parents=()
if [[ -n $previous ]]; then
    git fetch -q --no-tags "$remote" "$branch"
    [[ $(git rev-parse FETCH_HEAD) == "$previous" ]] || die 'concurrent publication'
    parents=(-p "$previous")
fi
if [[ -n $previous && $(git rev-parse "$previous^{tree}") == "$tree" ]]; then
    head=$previous
else
    head=$(git commit-tree "$tree" "${parents[@]}" -m "Generate Kuasar Go module from $src")
fi
targets=("$head:$branch")
if [[ $version != branch ]]; then
    [[ -z $existing || $existing == "$head" ]] || die "refusing to move $tag"
    targets+=("$head:$tag")
fi
printf 'source %s\ntree %s\ncommit %s\nversion %s\n' "$src" "$tree" "$head" "$version"
flags=(--atomic)
if [[ ${3:-} != --push ]]; then flags+=(--dry-run); fi
git push "${flags[@]}" "$remote" "${targets[@]}"
