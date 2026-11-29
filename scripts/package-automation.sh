#!/bin/sh
# Packs one automation into the archive the store downloads: its manifest, and
# nothing else. An automation is data, not code: Regulus runs it (it is a trigger,
# a condition and actions the hub knows), so there is nothing to build and the
# package is the same for every architecture.
#
# Usage: scripts/package-automation.sh automations/<id> [output-directory]
#
# It writes, in the output directory (default: dist):
#   <id>_<version>.tar.gz              the package
#   <id>_<version>.tar.gz.sha256       "<sha256>  <file name>"
#   <id>_<version>_automation.yaml     a copy of the manifest, which the
#                                      automation index is built from
# The archive holds one directory named after the automation id with
# automation.yaml. README.md, CHANGELOG.md and decisions.md are not packed.
#
# Nothing is signed here: the index is signed (publish-index.yml). The manifest
# was already validated by `autoctl check`; this script only reads two lines of it.
set -eu

src=${1:?usage: scripts/package-automation.sh automations/<id> [output-directory]}
out=${2:-dist}
src=${src%/}
[ -f "$src/automation.yaml" ] || { echo "no $src/automation.yaml" >&2; exit 1; }

# Top-level, unindented id: and version: lines.
id=$(sed -n 's/^id:[[:space:]]*//p' "$src/automation.yaml" | head -n 1)
version=$(sed -n 's/^version:[[:space:]]*//p' "$src/automation.yaml" | head -n 1)
[ -n "$id" ] && [ -n "$version" ] || { echo "$src/automation.yaml has no id or version" >&2; exit 1; }
[ "$(basename "$src")" = "$id" ] || { echo "the directory $src is not named after the id $id" >&2; exit 1; }

here=$(pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
stage="$work/$id"
mkdir -p "$stage"
cp "$src/automation.yaml" "$stage/"

mkdir -p "$out"
out=$(cd "$out" && pwd)
archive="$out/${id}_${version}.tar.gz"
# A fixed order and time make the same source give the same archive. It is
# written aside and renamed, so a failed tar leaves no truncated archive.
if ! (cd "$work" && find "$id" | LC_ALL=C sort | tar --no-recursion --mtime='UTC 1970-01-01' --owner=0 --group=0 --numeric-owner -czf - -T -) >"$archive.tmp"; then
	rm -f "$archive.tmp"
	echo "tar failed (this script needs GNU tar)" >&2
	exit 1
fi
mv "$archive.tmp" "$archive"
(cd "$out" && sha256sum "$(basename "$archive")" >"$(basename "$archive").sha256")
cp "$here/$src/automation.yaml" "$out/${id}_${version}_automation.yaml"
echo "$archive"
