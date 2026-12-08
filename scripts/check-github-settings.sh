#!/bin/sh
# Says which of the repository settings of Stellatinus/Regulus-Automations#1 are
# in place, WITHOUT changing anything. Run it from the root of the repository
# with `gh` signed in. Exit status 0 only when everything it can read is set.
#
# Some settings cannot be read with every token (environments, Pages need
# admin rights): those are reported as "cannot read", never as set.
#
# Usage: scripts/check-github-settings.sh [OWNER/NAME]
set -eu

# `gh repo view` needs GraphQL, which some tokens and proxies refuse: fall back
# to the address of the origin remote.
repo=${1:-$(gh repo view --json nameWithOwner --jq .nameWithOwner 2>/dev/null || git remote get-url origin | sed -e 's#^.*github.com[:/]##' -e 's#\.git$##' -e 's#^.*/git/##')}
status=0

ok() { echo "ok          $1"; }
missing() { echo "NOT SET     $1"; status=1; }
unknown() { echo "cannot read $1"; status=1; }

# Branch protection of main, with "All checks" required.
if out=$(gh api "repos/$repo/branches/main/protection" 2>&1); then
	if printf '%s' "$out" | grep -q '"All checks"'; then
		ok "main is protected and requires All checks"
	else
		missing "main is protected but All checks is not a required check"
	fi
else
	case $out in
	*"Branch not protected"*) missing "main is not protected" ;;
	*) unknown "branch protection of main" ;;
	esac
fi

# A tag ruleset for automation/*.
if out=$(gh api "repos/$repo/rulesets" 2>&1); then
	if printf '%s' "$out" | grep -q 'automation/'; then
		ok "a ruleset names automation/* tags"
	else
		missing "no ruleset restricts who creates automation/* tags"
	fi
else
	unknown "rulesets"
fi

# The release environment.
if out=$(gh api "repos/$repo/environments" 2>&1); then
	printf '%s' "$out" | grep -q '"automation-release"' && ok "environment automation-release exists" || missing "environment automation-release"
else
	unknown "environments (automation-release, github-pages)"
fi

# Pages from GitHub Actions.
if out=$(gh api "repos/$repo/pages" 2>&1); then
	printf '%s' "$out" | grep -q '"build_type":"workflow"' && ok "Pages builds from GitHub Actions" || missing "Pages does not build from GitHub Actions"
else
	case $out in
	*"Not Found"*) missing "Pages is not enabled" ;;
	*) unknown "Pages" ;;
	esac
fi

# A label and a milestone for every automation, a milestone for every open issue.
labels=$(gh api "repos/$repo/labels?per_page=100" --jq '.[].name' 2>/dev/null || true)
miles=$(gh api "repos/$repo/milestones?state=all&per_page=100" --jq '.[].title' 2>/dev/null || true)
for d in automations/*/; do
	[ -d "$d" ] || continue
	id=$(basename "$d")
	printf '%s\n' "$labels" | grep -Fxq -- "$id" && ok "label $id" || missing "label $id"
	printf '%s\n' "$miles" | grep -Fxq -- "$id" && ok "milestone $id" || missing "milestone $id"
done
for n in $(gh api "repos/$repo/issues?state=open&per_page=100" --jq '.[] | select(.pull_request|not) | select(.milestone==null) | .number' 2>/dev/null || true); do
	missing "open issue #$n has no milestone"
done

exit $status
