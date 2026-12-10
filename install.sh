#!/bin/sh
# Installs rmd from its release: the archive for this computer, checked
# against the release's checksums, into ~/.local/bin (or $RMD_INSTALL_DIR).
# update keeps it current once installed (see below); running this again also updates., or let update (rmd.update) do it.
#
#   curl -fsSL https://get.fschrhunt.com/rmd/install.sh | sh
#   curl -fsSL https://get.fschrhunt.com/rmd/install.sh | sh -s -- --version v1.0.0
#
# $RMD_RELEASES replaces https://get.fschrhunt.com/rmd, for testing.
set -eu

releases=${RMD_RELEASES:-https://get.fschrhunt.com/rmd}
dir=${RMD_INSTALL_DIR:-$HOME/.local/bin}
version=${RMD_VERSION:-}

fail() { echo "rmd install: $*" >&2; exit 1; }

while [ $# -gt 0 ]; do
  case $1 in
    --version) [ $# -ge 2 ] || fail "--version needs a version, like v1.0.0"; version=$2; shift 2 ;;
    --version=*) version=${1#--version=}; shift ;;
    --dir) [ $# -ge 2 ] || fail "--dir needs a folder"; dir=$2; shift 2 ;;
    -h|--help) sed -n '2,8p' "$0" 2>/dev/null | sed 's/^# \{0,1\}//'; exit 0 ;;
    *) fail "unknown option $1; options: --version vX.Y.Z, --dir DIR" ;;
  esac
done

case $(uname -s) in
  Darwin) os=darwin ;;
  Linux) os=linux ;;
  *) fail "rmd runs on macOS and Linux; this is $(uname -s)" ;;
esac
case $(uname -m) in
  arm64|aarch64) arch=arm64 ;;
  x86_64|amd64) arch=amd64 ;;
  *) fail "rmd is built for arm64 and x86_64; this is $(uname -m)" ;;
esac

fetch() { # fetch URL FILE
  if command -v curl >/dev/null 2>&1; then curl -fsSL "$1" -o "$2"
  elif command -v wget >/dev/null 2>&1; then wget -q "$1" -O "$2"
  else fail "needs curl or wget"; fi
}

if [ -z "$version" ]; then
  # The latest release redirects to its tag; read the tag from where it lands.
  if command -v curl >/dev/null 2>&1; then
    landing=$(curl -fsSLI -o /dev/null -w '%{url_effective}' "$releases/latest") || fail "could not reach $releases"
  else
    landing=$(wget -q --max-redirect=5 --server-response --spider "$releases/latest" 2>&1 | sed -n 's/^ *[Ll]ocation: *//p' | tail -1 | tr -d '\r')
  fi
  version=${landing##*/}
fi
case $version in
  v[0-9]*.[0-9]*.[0-9]*) ;;
  [0-9]*.[0-9]*.[0-9]*) version=v$version ;;
  *) fail "could not tell the latest version from $releases (got \"$version\")" ;;
esac

# A symlink in the install folder belongs to a package manager; do not replace it.
if [ -L "$dir/rmd" ]; then
  fail "$dir/rmd is a symlink; it likely belongs to a package manager, which should update it, or choose another folder with --dir"
fi

archive="rmd_${version}_${os}_${arch}.tar.gz"
work=$(mktemp -d "${TMPDIR:-/tmp}/rmd-install.XXXXXX")
trap 'rm -rf "$work"' EXIT INT TERM

echo "Installing rmd $version for $os/$arch"
fetch "$releases/download/$version/$archive" "$work/$archive" || fail "could not download $archive"
fetch "$releases/download/$version/checksums.txt" "$work/checksums.txt" || fail "could not download checksums.txt"

expected=$(grep " $archive\$" "$work/checksums.txt" | cut -d' ' -f1)
if command -v sha256sum >/dev/null 2>&1; then actual=$(sha256sum "$work/$archive" | cut -d' ' -f1)
else actual=$(shasum -a 256 "$work/$archive" | cut -d' ' -f1); fi
if [ -z "$expected" ] || [ "$expected" != "$actual" ]; then
  fail "checksum mismatch for $archive; refusing to install"
fi

tar -xzf "$work/$archive" -C "$work" rmd
if [ ! -f "$work/rmd" ] || [ -L "$work/rmd" ]; then
  fail "$archive has no rmd binary"
fi
got=$("$work/rmd" --version 2>/dev/null | awk '{print $NF}')
[ "$got" = "$version" ] || fail "$archive says it is \"$got\", not $version"

mkdir -p "$dir"
cp "$work/rmd" "$dir/.rmd.next"
chmod 755 "$dir/.rmd.next"
mv -f "$dir/.rmd.next" "$dir/rmd"
echo "Installed $dir/rmd"

# Hand future updates to update (github.com/arocomputer/update) when it's
# installed: this release's rmd.update goes in update's folder, pointed at this
# install. An existing file is the owner's and stays as it is.
if command -v update >/dev/null 2>&1; then
  if [ "$(id -u)" = 0 ]; then policies=/etc/update; else policies=${XDG_CONFIG_HOME:-$HOME/.config}/update; fi
  if [ ! -e "$policies/rmd.update" ] && fetch "$releases/download/$version/rmd.update" "$work/rmd.update" 2>/dev/null; then
    mkdir -p "$policies"
    { cat "$work/rmd.update"; printf 'path %s/rmd\n' "$(cd "$dir" && pwd)"; } > "$policies/rmd.update"
    chmod 644 "$policies/rmd.update"
    echo "update keeps rmd current: $policies/rmd.update"
  fi
fi

case ":$PATH:" in
  *":$dir:"*) ;;
  *) echo "Add $dir to your PATH, for example in ~/.zshrc or ~/.bashrc:"
     echo "  export PATH=\"$dir:\$PATH\"" ;;
esac
command -v exiftool >/dev/null 2>&1 || echo "rmd needs ExifTool: brew install exiftool, or apt install libimage-exiftool-perl"
echo "Next: type rmd, drag a file into the terminal, and press Enter"