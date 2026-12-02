#!/bin/sh
# Builds the release binary for the host platform into stage/, then checks
# that it reports the version it was given. VERSION, COMMIT and DATE name the
# build. LINK=static links the binary fully, so one Linux binary runs on every
# distribution, glibc or musl.
set -eu

: "${VERSION:?VERSION is required}" "${COMMIT:?COMMIT is required}" "${DATE:?DATE is required}"

module=github.com/jonasalessi/cdd-lint
ldflags="-s -w -X $module/cmd.version=$VERSION -X $module/cmd.commit=$COMMIT -X $module/cmd.date=$DATE"
tags=""
if [ "${LINK:-}" = static ]; then
  ldflags="$ldflags -linkmode=external -extldflags=-static"
  tags="netgo,osusergo"
fi

exe=cdd
[ "$(go env GOOS)" = windows ] && exe=cdd.exe

go build -trimpath -tags "$tags" -ldflags "$ldflags" -o "stage/$exe" ./cmd/cdd
"stage/$exe" version | grep -F "cdd $VERSION " || {
  echo "stage/$exe does not report version $VERSION" >&2
  exit 1
}
