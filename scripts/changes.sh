#!/bin/sh
# Decides what CI has to do for a change, in seconds, from the list of files
# that changed. It writes key=value lines (to $GITHUB_OUTPUT in a workflow, to
# standard output otherwise):
#
#   docs_only   true when every changed file is a document: nothing heavy runs
#   tooling     true when scripts, tools, workflows or anything that is not an
#               automation or a document changed (or when this is not a pull request):
#               the tooling is tested and every automation is checked
#   automations        JSON array of the ids of the automations to check: those that changed,
#               or all of them when tooling is true
#   has_automations    "true" when the array is not empty, for `if:`
#
# An automation has no code to build (it is a manifest, and the program is the
# container image), so unlike regulus-plugins there is no list of automations with code.
#
# Usage: scripts/changes.sh EVENT BASE HEAD
#   EVENT  the GitHub event name; anything but pull_request means "everything"
#   BASE   the commit the change starts from (the pull request's base)
#   HEAD   the commit where it ends (default: HEAD)
#
# A document is any *.md, LICENSE*, .gitignore, the issue templates and the pull
# request template. A *.md inside an automation still makes that automation be checked,
# because its README.md, CHANGELOG.md and decisions.md are part of the check.
# Anything unknown counts as tooling, so a new kind of file is never skipped by
# mistake. Run it from the root of the repository.
set -eu

event=${1:?usage: scripts/changes.sh EVENT BASE HEAD}
base=${2:-}
head=${3:-HEAD}
nl='
'

automation_ids() {
	for d in automations/*/; do
		[ -f "${d}automation.yaml" ] && basename "$d"
	done
	return 0
}

keep_existing() { # ids on stdin: those that still have an automation.yaml
	while IFS= read -r id; do
		[ -n "$id" ] && [ -f "automations/$id/automation.yaml" ] && echo "$id"
	done
	return 0
}

json_array() { # ids on stdin, one per line
	printf '['
	first=1
	while IFS= read -r id; do
		[ -n "$id" ] || continue
		[ "$first" = 1 ] || printf ','
		printf '"%s"' "$id"
		first=0
	done
	printf ']'
}

docs_only=false
tooling=false
changed=

if [ "$event" != pull_request ] || [ -z "$base" ] || [ "$base" = 0000000000000000000000000000000000000000 ]; then
	tooling=true # a push to main, a manual run: check everything
else
	files=$(git diff --name-only "$base...$head")
	docs_only=true
	while IFS= read -r f; do
		[ -n "$f" ] || continue
		case "$f" in
			automations/*/*.md) # (a * in a case pattern also matches a /, so this includes deeper files)
				id=${f#automations/}
				changed="$changed${id%%/*}$nl"
				;;
			automations/*/*)
				id=${f#automations/}
				changed="$changed${id%%/*}$nl"
				docs_only=false
				;;
			*.md | LICENSE | LICENSE.* | .gitignore | .github/ISSUE_TEMPLATE/*) ;; # (*.md includes the pull request template)
			*)
				tooling=true
				docs_only=false
				;;
		esac
	done <<EOF2
$files
EOF2
fi

if [ "$tooling" = true ]; then
	automations=$(automation_ids)
else
	automations=$(printf '%s' "$changed" | sort -u | keep_existing)
fi

automations_json=$(printf '%s\n' "$automations" | json_array)
has_automations=true
[ "$automations_json" = '[]' ] && has_automations=false

{
	echo "docs_only=$docs_only"
	echo "tooling=$tooling"
	echo "automations=$automations_json"
	echo "has_automations=$has_automations"
} >>"${GITHUB_OUTPUT:-/dev/stdout}"
