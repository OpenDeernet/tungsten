#!/usr/bin/env bash
# Compares the public API of the panel and of each official plugin with its
# last release, as CI does on every push and pull request. Compatible
# changes are listed; an incompatible one fails unless the changelog's parts
# since that release name it, as the versioning promise requires.
#
#   scripts/apidiff.sh        # needs apidiff: go install golang.org/x/exp/cmd/apidiff@latest
set -euo pipefail
cd "$(dirname "$0")/.."
root="$(pwd)"
work="$(mktemp -d)"
trap 'git worktree prune; rm -rf "$work"' EXIT
summary="${GITHUB_STEP_SUMMARY:-/dev/null}"
status=0

for dir in admin plugins/*; do
	[ -f "$dir/go.mod" ] || continue
	module="$(awk '/^module /{print $2; exit}' "$dir/go.mod")"
	tag="$(git tag --list "$dir/v*" --sort=-v:refname | head -n 1)"
	if [ -z "$tag" ]; then
		echo "$module: no release yet"
		continue
	fi
	old="$work/$(echo "$dir" | tr / _)"
	git worktree add -q --detach "$old" "$tag"
	(cd "$old/$dir" && apidiff -m -w "$work/old.x" "$module" 2>/dev/null)
	git worktree remove --force "$old"
	if ! (cd "$root/$dir" && apidiff -m -w "$work/new.x" "$module" 2>"$work/err"); then
		# Most often a plugin that no longer builds against this panel.
		grep -v '^Ignoring internal package' "$work/err" || true
		echo "::error::$module does not build: see above."
		status=1
		continue
	fi
	report="$(apidiff -m "$work/old.x" "$work/new.x" 2>/dev/null || true)"
	broken="$(apidiff -m -incompatible "$work/old.x" "$work/new.x" 2>/dev/null | grep '^- ' || true)"

	echo "== $module since $tag"
	echo "${report:-No change.}"
	{ echo "### \`$module\` since \`$tag\`"; echo; echo '```'; echo "${report:-No change.}"; echo '```'; } >> "$summary"

	# Each incompatible change's name must be in the changelog's parts for
	# what came after that release: newest first, so those above its own.
	added="$(awk -v part="## $tag " 'index($0 " ", part) == 1 { found = 1; exit } { print } END { if (!found) print "::no part for this release" }' CHANGELOG.md)"
	if grep -qxF "::no part for this release" <<<"$added"; then
		echo "::error::CHANGELOG.md has no part for $tag: move what it released out of Unreleased, under \"## $tag (date)\"."
		status=1
		continue
	fi
	while IFS= read -r line; do
		[ -n "$line" ] || continue
		name="${line#- }"
		name="${name%%:*}"
		name="${name##*.}"
		name="${name#\*}"
		name="${name%)}"
		if ! grep -qF -- "$name" <<<"$added"; then
			echo "::error::$module: \"${line#- }\" breaks the API since $tag, and no changelog line added since names $name. Add it under Changed, with what to write instead."
			status=1
		fi
	done <<<"$broken"
done
exit "$status"
