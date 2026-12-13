#!/usr/bin/env bash
# Tag a release: ./release.sh v0.2.0
#
# Go modules take their version from the git tag, so there is no version
# file to bump. This refuses a dirty tree, checks both trees, regenerates
# CHANGELOG.md with git-cliff, commits it, and writes an annotated tag whose
# message is that version's changelog. It does not push.
set -euo pipefail

version="${1:-}"
if [[ ! "$version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
	echo "usage: ./release.sh vMAJOR.MINOR.PATCH" >&2
	exit 2
fi
if [[ -n "$(git status --porcelain)" ]]; then
	echo "release: working tree is dirty" >&2
	exit 1
fi
if git rev-parse -q --verify "refs/tags/$version" >/dev/null; then
	echo "release: tag $version already exists" >&2
	exit 1
fi

go run ./cmd/golings verify solutions
go run ./cmd/golings verify shipped

git cliff --tag "$version" --output CHANGELOG.md
git add CHANGELOG.md
git commit -m "chore(release): prepare for $version"
git tag -a "$version" -m "$(git cliff --tag "$version" --unreleased --strip all)"

echo "Tagged $version. Push with: git push --follow-tags"
