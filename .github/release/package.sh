#!/bin/sh
# Build rmd's release archives and checksums.txt into DIR:
#   .github/release/package.sh vX.Y.Z DIR
# Each archive holds the static binary, named rmd, and LICENSE, as install.sh
# and update expect.
set -eu
tag=$1
out=$2
case $tag in v[0-9]*.[0-9]*.[0-9]*) ;; *) echo "package: $tag isn't vX.Y.Z" >&2; exit 1 ;; esac
mkdir -p "$out"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
for target in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64; do
    os=${target%/*}
    arch=${target#*/}
    CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -ldflags "-s -w -X main.version=$tag" -o "$work/rmd" .
    if [ "$os/$arch" = "$(go env GOHOSTOS)/$(go env GOHOSTARCH)" ]; then
        got=$("$work/rmd" --version)
        [ "$got" = "rmd $tag" ] || { echo "package: the binary says \"$got\", not rmd $tag" >&2; exit 1; }
    fi
    cp LICENSE "$work/LICENSE"
    tar -czf "$out/rmd_${tag}_${os}_${arch}.tar.gz" -C "$work" rmd LICENSE
done
cd "$out"
if command -v sha256sum >/dev/null 2>&1; then sha256sum rmd_"$tag"_*.tar.gz; else shasum -a 256 rmd_"$tag"_*.tar.gz; fi > checksums.txt
cat checksums.txt
