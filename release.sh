#!/usr/bin/env bash
# Tag a release: ./release.sh v0.2.0. It does not push. Go modules take their
# version from the git tag, so no file has to change.
set -euo pipefail

version="${1:-}"
if [[ ! "$version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
	echo "usage: ./release.sh vMAJOR.MINOR.PATCH" >&2
	exit 2
fi
branch="$(git branch --show-current)"
if [[ "$branch" != master ]]; then
	echo "release: on ${branch:-no branch}, and a release is made on master" >&2
	exit 1
fi
if [[ -n "$(git status --porcelain)" ]]; then
	echo "release: working tree is dirty" >&2
	exit 1
fi
if git rev-parse -q --verify "refs/tags/$version" >/dev/null; then
	echo "release: tag $version already exists" >&2
	exit 1
fi

go test ./cmd/... ./internal/...
go run ./cmd/golings verify solutions
go run ./cmd/golings verify shipped

git cliff --tag "$version" --output CHANGELOG.md
git add CHANGELOG.md
git commit -m "chore(release): prepare for $version"
git tag -a "$version" -m "$(git cliff --tag "$version" --unreleased --strip all)"

echo "Tagged $version. Push with: git push --follow-tags"
