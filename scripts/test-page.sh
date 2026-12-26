#!/bin/sh
# Tests the page in headless browsers, served by Hearsay itself, with stand-in
# speech and translation servers on 127.0.0.1. No sound, no real microphone and
# no permission prompt. It uses a Playwright that is already on this computer
# and installs nothing.
#
#   scripts/test-page.sh                 all cases
#   scripts/test-page.sh -only clear     cases with "clear" in the name
#   scripts/test-page.sh -shots <folder> also keep screenshots there
#
# To add a case, see scripts/page/cases/.
set -eu
only=. shots=
while [ $# -gt 0 ]; do
  case $1 in
    -only) only=${2:?} ;;
    -shots) mkdir -p "${2:?}"; shots=$(cd "$2" && pwd) ;;
    *) sed -n '2,/^set/s/^# \{0,1\}//p' "$0"; exit 2 ;;
  esac
  shift 2
done
cd "$(dirname "$0")/.."
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
trap 'exit 130' INT TERM
export GOWORK=off
go build -o "$dir/hearsay" ./cmd/hearsay
PAGE_DIR=$dir PAGE_SHOTS=$shots node --test-reporter=spec --test-name-pattern="$only" scripts/page/run.mjs
