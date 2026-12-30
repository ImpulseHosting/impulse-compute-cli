#!/bin/sh
# Installs the impulse-compute CLI from GitHub Releases into ~/.local/bin (or $INSTALL_DIR),
# verifying the archive's SHA-256 against SHA256SUMS before installing.
#
# Usage:
#   curl -fsSL https://impulsecompute.io/install.sh | sh
#   IMPULSE_COMPUTE_VERSION=0.3.0 INSTALL_DIR=/usr/local/bin sh install.sh
set -eu

REPO="ImpulseHosting/impulse-compute-cli"
INSTALL_DIR="${INSTALL_DIR:-$HOME/.local/bin}"

os="$(uname -s | tr '[:upper:]' '[:lower:]')"
case "$os" in
  linux|darwin) ;;
  *) echo "impulse-compute: unsupported OS: $os" >&2; exit 1 ;;
esac

arch="$(uname -m)"
case "$arch" in
  x86_64|amd64) arch="amd64" ;;
  aarch64|arm64) arch="arm64" ;;
  *) echo "impulse-compute: unsupported architecture: $arch" >&2; exit 1 ;;
esac

if [ -n "${IMPULSE_COMPUTE_VERSION:-}" ]; then
  ver="${IMPULSE_COMPUTE_VERSION#v}"
else
  tag="$(curl -fsSL "https://api.github.com/repos/$REPO/releases/latest" | sed -n 's/.*"tag_name":[[:space:]]*"\([^"]*\)".*/\1/p' | head -n 1)"
  if [ -z "$tag" ]; then
    echo "impulse-compute: could not determine latest release version" >&2
    exit 1
  fi
  ver="${tag#v}"
fi

archive="impulse-compute_${ver}_${os}_${arch}.tar.gz"
base_url="https://github.com/$REPO/releases/download/v${ver}"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT INT TERM

echo "Downloading ${archive}..."
curl -fsSL "$base_url/$archive" -o "$tmp/$archive"
curl -fsSL "$base_url/SHA256SUMS" -o "$tmp/SHA256SUMS"

expected="$(awk -v f="$archive" '$2 == f || $2 == "*"f { print $1; exit }' "$tmp/SHA256SUMS")"
if [ -z "$expected" ]; then
  echo "impulse-compute: $archive not found in SHA256SUMS" >&2
  exit 1
fi

if command -v sha256sum >/dev/null 2>&1; then
  actual="$(sha256sum "$tmp/$archive" | awk '{print $1}')"
elif command -v shasum >/dev/null 2>&1; then
  actual="$(shasum -a 256 "$tmp/$archive" | awk '{print $1}')"
else
  echo "impulse-compute: neither sha256sum nor shasum found to verify archive" >&2
  exit 1
fi

if [ "$actual" != "$expected" ]; then
  echo "impulse-compute: SHA-256 mismatch for $archive (expected $expected, got $actual)" >&2
  exit 1
fi

tar -xzf "$tmp/$archive" -C "$tmp"
mkdir -p "$INSTALL_DIR"
install -m 0755 "$tmp/impulse-compute" "$INSTALL_DIR/impulse-compute"
ln -sf "$INSTALL_DIR/impulse-compute" "$INSTALL_DIR/impulse"

echo "Installed impulse-compute $ver ($os/$arch) to $INSTALL_DIR/impulse-compute (alias: $INSTALL_DIR/impulse)"
case ":${PATH:-}:" in
  *":$INSTALL_DIR:"*) ;;
  *) echo "Note: add $INSTALL_DIR to your PATH to run impulse or impulse-compute directly." ;;
esac
