#!/bin/sh
# Creates the labels and the milestones this repository's rules ask for, and
# puts the issues that exist in their milestone. Labels and milestones are not
# files, so a pull request cannot add them; the maintainer (or anyone with write
# access and `gh` signed in) runs this once, and again after adding an
# automation. It is idempotent: what exists is left as it is.
#
# Run it from the root of the repository (it reads automations/). To see what
# is and is not set, without changing anything: scripts/check-github-settings.sh.
#
# Usage: scripts/setup-github.sh [OWNER/NAME]      (default: this repository)
set -eu

# `gh repo view` needs GraphQL, which some tokens and proxies refuse: fall back
# to the address of the origin remote.
repo=${1:-$(gh repo view --json nameWithOwner --jq .nameWithOwner 2>/dev/null || git remote get-url origin | sed -e 's#^.*github.com[:/]##' -e 's#\.git$##' -e 's#^.*/git/##')}

label() { # name description color
	gh label create "$1" --repo "$repo" --description "$2" --color "$3" >/dev/null 2>&1 && echo "label $1" || true
}
milestone() { # title description
	if gh api "repos/$repo/milestones?state=all&per_page=100" --jq '.[].title' | grep -Fxq -- "$1"; then
		return 0
	fi
	gh api "repos/$repo/milestones" -f title="$1" -f description="$2" >/dev/null && echo "milestone $1"
}
assign() { # issue milestone-title
	gh issue edit "$1" --repo "$repo" --milestone "$2" >/dev/null && echo "#$1 -> $2"
}

label design "A design to agree before any code" fbca04
label test "A check on a real machine or on GitHub" 5319e7

# One label and one milestone per automation, from its directory: a new
# automation needs no edit here.
for d in automations/*/; do
	[ -d "$d" ] || continue
	id=$(basename "$d")
	label "$id" "The $id automation" 0e8a16
done

milestone "Core: index, build and workflows" "The tooling of this repository: autoctl, the scripts, the workflows, the index."
milestone "Security: signing and trust" "Signing, the repository settings, who may publish, what an automation may do."
milestone "Documentation" "Documents that belong to no single automation."
milestone "Testing" "Checks on real machines and in CI that belong to no single automation."
for d in automations/*/; do
	[ -d "$d" ] || continue
	id=$(basename "$d")
	milestone "$id" "Everything about the $id automation: manifest, tests, documentation."
done

# The issues that existed when this script was written, in their milestones
# (the tools that opened them could not set one). Add a line for a new issue, or
# set its milestone by hand: the first line of every issue names it.
assign 1 "Security: signing and trust"
assign 2 "app-auto-update"
assign 5 "disk-smart-tests"
assign 6 "Core: index, build and workflows"
