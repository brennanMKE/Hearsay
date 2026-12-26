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
running=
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
trap 'kill $running 2>/dev/null; exit 130' INT TERM
export GOWORK=off
go build -o "$dir/hearsay" ./cmd/hearsay
# In parts at the same time, each with its own servers and browsers.
parts=4 failed=0 running=
for part in $(seq $parts); do
  mkdir "$dir/$part"
  cp "$dir/hearsay" "$dir/$part/hearsay"
  PAGE_DIR=$dir/$part PAGE_SHOTS=$shots PAGE_PART=$part/$parts \
    node --test-force-exit --test-reporter=spec --test-name-pattern="$only" scripts/page/run.mjs >"$dir/$part.txt" 2>&1 &
  running="$running $!"
done
for process in $running; do wait "$process" || failed=1; done
cat "$dir"/?.txt | grep -v '^ℹ'
echo
cat "$dir"/?.txt | awk '$1 == "ℹ" && $2 ~ /^(tests|pass|fail|cancelled|skipped)$/ {n[$2] += $3} END {
  printf "all parts: %d tests, %d passed, %d failed, %d cancelled, %d skipped\n", n["tests"], n["pass"], n["fail"], n["cancelled"], n["skipped"]
  exit n["pass"] == 0 }' || failed=1
exit $failed
