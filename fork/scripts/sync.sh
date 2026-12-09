#!/usr/bin/env bash
# Merge upstream develop into the fork and re-splice the fork's custom objects.
# Run by .github/workflows/fork-sync.yml; runnable by hand from a clean develop.
#
#   1. strip our spliced entries and commit, so upstream's generated files merge
#      as plain fast-forward-style changes
#   2. merge upstream/develop; on conflict abort and retry with -X theirs
#   3. splice again (drops any object upstream now ships), build, test
#   4. fold the splice into the merge commit
# Pushing is left to the caller.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

UPSTREAM_URL="${UPSTREAM_URL:-https://github.com/KQM-git/kqmsim.git}"
UPSTREAM_BRANCH="${UPSTREAM_BRANCH:-develop}"
PY="$(command -v python3 || command -v python)"

if ! git diff --quiet || ! git diff --cached --quiet; then
  echo "working tree is not clean" >&2
  exit 1
fi

git remote get-url upstream >/dev/null 2>&1 || git remote add upstream "$UPSTREAM_URL"
git fetch --no-tags upstream "$UPSTREAM_BRANCH"
ref="upstream/$UPSTREAM_BRANCH"

if git merge-base --is-ancestor "$ref" HEAD; then
  echo "already contains $ref ($(git rev-parse --short "$ref")); nothing to do"
  exit 0
fi

echo "::group::strip"
"$PY" fork/scripts/splice.py --strip --upstream-ref "$ref"
git add -A
git diff --cached --quiet || git commit -q -m "chore(fork): unsplice custom objects before upstream merge"
echo "::endgroup::"

echo "::group::merge $ref"
merge_note=""
if ! git merge --no-edit --no-ff "$ref"; then
  echo "merge conflicted; retrying with -X theirs (upstream wins every conflicting hunk)"
  git diff --name-only --diff-filter=U | sed 's/^/  conflict: /'
  conflicts="$(git diff --name-only --diff-filter=U | tr '\n' ' ')"
  git merge --abort
  git merge --no-edit --no-ff -X theirs "$ref"
  merge_note="Conflicts resolved with -X theirs: ${conflicts}"
fi
echo "::endgroup::"

echo "::group::splice"
splice_log="$("$PY" fork/scripts/splice.py --upstream-ref "$ref" 2>&1)" || { echo "$splice_log"; exit 1; }
echo "$splice_log"
echo "::endgroup::"

echo "::group::build and test"
go build ./...
# Upstream's own CI test set (.github/actions/go-setup-and-test).
go test ./internal/... ./pkg/gcs/... ./pkg/reactable/...
"$PY" fork/scripts/splice.py --check --upstream-ref "$ref"
echo "::endgroup::"

git add -A
msg="$(git log -1 --format=%B)"
[ -n "$merge_note" ] && msg="$msg

$merge_note"
dropped="$(printf '%s\n' "$splice_log" | grep -E '^(upstream now ships|drop:)' || true)"
[ -n "$dropped" ] && msg="$msg

$dropped"
git commit -q --amend -m "$msg"
git log -1 --stat --format='%H%n%B' | head -40
