#!/bin/sh
# Fails unless the argument is a release tag in strict Semantic Versioning
# 2.0 with a leading v: vMAJOR.MINOR.PATCH, an optional -pre-release and an
# optional +build part. Numeric identifiers carry no leading zero.
#
#   check-semver.sh v1.2.3          passes
#   check-semver.sh v1.2.3-rc.1     passes
#   check-semver.sh v1.2            fails
set -eu

number='(0|[1-9][0-9]*)'
identifier='(0|[1-9][0-9]*|[0-9]*[a-zA-Z-][0-9a-zA-Z-]*)'
pre_release="(-$identifier(\.$identifier)*)?"
build_metadata='(\+[0-9a-zA-Z-]+(\.[0-9a-zA-Z-]+)*)?'
pattern="^v$number\.$number\.$number$pre_release$build_metadata\$"

if [ $# -ne 1 ]; then
  echo "usage: check-semver.sh <tag>" >&2
  exit 2
fi
reject() {
  echo "$1 is not a SemVer 2.0 release tag such as v1.2.3 or v1.2.3-rc.1" >&2
  exit 1
}

# grep matches line by line, so a value with a second line is rejected first.
case $1 in
  *"
"*) reject "$1" ;;
esac
printf '%s\n' "$1" | grep -Eq "$pattern" || reject "$1"
