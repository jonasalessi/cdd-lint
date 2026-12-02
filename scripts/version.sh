#!/bin/sh
# Prints the SemVer 2.0 version of the checked-out commit, with a leading v.
# A build that is not a release sorts after the tag it starts from and
# before the next release:
#
#   on the clean tag v0.2.0           v0.2.0
#   3 commits after v0.2.0            v0.2.1-dev.3+gabc1234
#   3 commits after v0.3.0-rc.1       v0.3.0-rc.1.dev.3+gabc1234
#   uncommitted changes               ...dev.<n>+gabc1234.dirty
#   no release tag yet                v0.0.0-dev.<n>+gabc1234
#   no git repository                 v0.0.0-dev
set -eu

script_dir=$(dirname "$0")

# next_patch turns v1.2.3 into v1.2.4.
next_patch() {
  patch=${1##*.}
  echo "${1%.*}.$((patch + 1))"
}

# dev_version names a build <count> commits after <tag>.
dev_version() {
  tag=${1%%+*}
  case $tag in
    *-*) echo "$tag.dev.$2" ;;
    *) echo "$(next_patch "$tag")-dev.$2" ;;
  esac
}

if ! git rev-parse --git-dir >/dev/null 2>&1; then
  echo v0.0.0-dev
  exit 0
fi

commit=$(git rev-parse --short=7 HEAD)
build="g$commit"
[ -z "$(git status --porcelain)" ] || build="$build.dirty"

if ! described=$(git describe --tags --long --abbrev=7 --match 'v[0-9]*' 2>/dev/null); then
  echo "v0.0.0-dev.$(git rev-list --count HEAD)+$build"
  exit 0
fi

rest=${described%-g*}
count=${rest##*-}
tag=${rest%-*}
"$script_dir/check-semver.sh" "$tag"

if [ "$count" -eq 0 ] && [ "$build" = "g$commit" ]; then
  echo "$tag"
else
  echo "$(dev_version "$tag" "$count")+$build"
fi
