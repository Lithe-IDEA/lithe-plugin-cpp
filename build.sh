#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
core=${LITHE_CORE:-../Lithe-core-rust}
pin=7b9c5fdd20532ef0d4f6398679537efc89e58058
[[ $(git -C "$core" rev-parse HEAD) == "$pin" ]] || { echo "Expected Core $pin" >&2; exit 1; }
[[ -z $(git -C "$core" status --porcelain -- shared/plugins/sdk/go) ]] || exit 1
mkdir -p dist
scratch=$(mktemp -d "$PWD/dist/build.XXXXXXXX")
trap 'rm -rf "$scratch"' EXIT
export GOWORK="$scratch/go.work"
go work init . "$core/shared/plugins/sdk/go"
go test -timeout 30s ./...
go vet ./...
id=io.github.lithe-idea.cpp-support
for os in darwin linux windows; do
 for cpu in arm64 x64; do
  tag="$os-$cpu"; suffix=''; arch=$cpu
  if [[ $cpu == x64 ]]; then arch=amd64; fi
  if [[ $os == windows ]]; then suffix=.exe; fi
  stage="$scratch/$tag"; root="$stage/$id"
  mkdir -p "$root/bin"
  cp -R grammars templates l10n "$root/"
  sed "s|"bin/backend"|"bin/backend$suffix"|" plugin.json > "$root/plugin.json"
  CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -buildvcs=false -trimpath -o "$root/bin/backend$suffix" .
  out="cpp-support-0.1.0-$tag.zip"
  (cd "$stage" && COPYFILE_DISABLE=1 zip -q -X -r "$out" "$id" && unzip -tq "$out")
  mv "$stage/$out" dist/
 done
done
