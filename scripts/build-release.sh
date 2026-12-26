#!/bin/sh
# Builds the server for a Linux computer with an arm64 processor, with its
# SHA-256: scripts/build-release.sh [folder]. The page is inside the program.
# It builds only what is committed, so that a release can be built again.
set -eu
cd "$(dirname "$0")/.."
if [ -n "$(git status --porcelain)" ]; then
  echo "commit or remove these changes first:" >&2
  git status --short >&2
  exit 1
fi
version=$(git describe --tags --always)
out=${1:-build/release}
mkdir -p "$out"
export GOWORK=off CGO_ENABLED=0
GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w -X main.version=$version" -o "$out/hearsay-linux-arm64" ./cmd/hearsay
cd "$out"
shasum -a 256 hearsay-linux-arm64 | tee hearsay-linux-arm64.sha256
echo "version $version"
