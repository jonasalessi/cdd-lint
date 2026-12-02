#!/bin/sh
# Tests check-semver.sh and version.sh against throwaway git repositories.
# Prints one line per failure and exits 1 when any case fails.
set -eu

scripts=$(cd "$(dirname "$0")" && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0

export GIT_AUTHOR_NAME=test GIT_AUTHOR_EMAIL=test@example.com
export GIT_COMMITTER_NAME=test GIT_COMMITTER_EMAIL=test@example.com
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1

fail() {
  echo "FAIL: $1" >&2
  failures=$((failures + 1))
}

expect_valid_tag() {
  "$scripts/check-semver.sh" "$1" 2>/dev/null || fail "check-semver.sh rejected $1"
}

expect_invalid_tag() {
  ! "$scripts/check-semver.sh" "$1" 2>/dev/null || fail "check-semver.sh accepted $1"
}

# new_repo creates an empty repository in a fresh directory and enters it.
new_repo() {
  dir="$work/$1"
  mkdir "$dir"
  cd "$dir"
  git init -q
}

commit() {
  git commit -q --allow-empty -m "$1"
}

expect_version() {
  actual=$("$scripts/version.sh")
  [ "$actual" = "$2" ] || fail "$1: want $2, got $actual"
}

short_head() {
  git rev-parse --short=7 HEAD
}

for tag in v0.1.0 v1.2.3 v10.20.30 v1.0.0-rc.1 v1.0.0-alpha.beta-1 v1.0.0+build.5 v1.0.0-0.3.7+exp.sha.5114f85; do
  expect_valid_tag "$tag"
done
for tag in 1.2.3 v1.2 v1.2.3.4 v01.2.3 v1.02.3 v1.2.3-01 v1.2.3- v1.2.3+ v1.2.3-rc..1 vX.Y.Z ""; do
  expect_invalid_tag "$tag"
done
expect_invalid_tag "$(printf 'garbage\nv1.2.3')"
expect_invalid_tag "$(printf 'v1.2.3\ngarbage')"

new_repo no-tag
commit one
commit two
expect_version "no release tag" "v0.0.0-dev.2+g$(short_head)"

new_repo on-tag
commit one
git tag v0.2.0
expect_version "clean tag" "v0.2.0"
echo change >file
expect_version "dirty tag" "v0.2.1-dev.0+g$(short_head).dirty"
rm file
commit two
commit three
expect_version "after a tag" "v0.2.1-dev.2+g$(short_head)"

new_repo pre-release
commit one
git tag -a v0.3.0-rc.1 -m rc
expect_version "annotated pre-release tag" "v0.3.0-rc.1"
commit two
expect_version "after a pre-release" "v0.3.0-rc.1.dev.1+g$(short_head)"

new_repo bad-tag
commit one
git tag v1.2
! "$scripts/version.sh" 2>/dev/null || fail "version.sh accepted the tag v1.2"

cd "$work"
expect_version "outside a repository" "v0.0.0-dev"

if [ "$failures" -ne 0 ]; then
  exit 1
fi
echo "ok scripts/version_test.sh"
