#!/bin/sh
# Copies Earshot's browser modules into web/earshot at one commit, and records
# the commit and what the files must be. Nothing is taken from working files.
#
#   scripts/update-earshot.sh <Earshot checkout> [commit]
#
# The commit must be on Earshot's origin/main, so that anyone can find it.
# TestEarshotIsUnedited in web/ checks the copy.
set -eu
[ $# -ge 1 ] || { sed -n '2,/^set/s/^# \{0,1\}//p' "$0"; exit 2; }
from=$1
commit=$(git -C "$from" rev-parse --verify "${2:-origin/main}^{commit}")
git -C "$from" merge-base --is-ancestor "$commit" origin/main || {
  echo "$commit is not on Earshot's origin/main" >&2
  exit 1
}
cd "$(dirname "$0")/.."
new=$(mktemp -d)
trap 'rm -rf "$new"' EXIT
for file in segmenter.mjs queue.mjs controller.mjs capture.mjs capture-worklet.js wav.mjs; do
  git -C "$from" show "$commit:internal/earshot/ui/$file" >"$new/$file"
done
git -C "$from" show "$commit:LICENSE" >"$new/LICENSE"
(cd "$new" && shasum -a 256 -- * >SHA256SUMS)
cat >"$new/README.md" <<END
These files come from [Earshot](https://github.com/brennanMKE/Earshot), commit
\`$commit\`, under its [MIT license](LICENSE).
Don't change them here: change them there, and run \`scripts/update-earshot.sh\`.
Their own tests are in Earshot too.
END
rm -rf web/earshot
mkdir web/earshot
cp "$new"/* web/earshot/
