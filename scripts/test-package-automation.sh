#!/bin/sh
# Tests scripts/package-automation.sh with automations made on the fly.
#
# Usage: scripts/test-package-automation.sh
# shellcheck disable=SC2015 # ok always succeeds, so `A && ok || bad` is an if-else here
set -eu

here=$(cd "$(dirname "$0")" && pwd)
failures=0
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cd "$work"

ok() { printf 'ok   %s\n' "$1"; }
bad() {
	printf 'FAIL %s\n' "$1"
	failures=$((failures + 1))
}

mkdir -p automations/mini automations/wrongdir automations/noid
printf 'id: mini\nversion: 1.0.0\n' >automations/mini/automation.yaml
echo "docs are not packed" >automations/mini/README.md
printf 'id: other\nversion: 1.0.0\n' >automations/wrongdir/automation.yaml
printf 'version: 1.0.0\n' >automations/noid/automation.yaml
mkdir -p automations/nomanifest

"$here/package-automation.sh" automations/mini dist >/dev/null 2>&1 && ok "an automation is packed" || bad "an automation is packed"
a=dist/mini_1.0.0.tar.gz
[ -f "$a" ] && [ -f "$a.sha256" ] && [ -f dist/mini_1.0.0_automation.yaml ] && ok "archive, checksum and manifest copy are written" || bad "archive, checksum and manifest copy are written"
(cd dist && sha256sum -c mini_1.0.0.tar.gz.sha256 >/dev/null) && ok "the checksum file is in the form sha256sum -c reads" || bad "the checksum file is valid"
tar -tzf "$a" | sort | tr '\n' ' ' | grep -q '^mini/ mini/automation.yaml $' && ok "the archive holds the manifest and nothing else" || bad "the archive layout ($(tar -tzf "$a" | tr '\n' ' '))"

cp "$a" first.tar.gz
"$here/package-automation.sh" automations/mini dist2 >/dev/null 2>&1
[ "$(sha256sum <first.tar.gz)" = "$(sha256sum <dist2/mini_1.0.0.tar.gz)" ] && ok "the archive is reproducible" || bad "the archive is reproducible"

for p in wrongdir noid nomanifest; do
	if "$here/package-automation.sh" "automations/$p" refused >/dev/null 2>err.txt; then
		bad "$p is refused"
	else
		ok "$p is refused: $(head -n 1 err.txt)"
	fi
	[ -z "$(ls refused 2>/dev/null)" ] || bad "$p left files behind"
done
rm -rf refused

if [ "$failures" -gt 0 ]; then
	echo "$failures failed" >&2
	exit 1
fi
echo "all passed"
