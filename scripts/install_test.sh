#!/bin/sh
# Tests install.sh against a fake release in a temporary directory, served
# through file:// URLs, so nothing touches the network.
set -eu

installer="$(cd "$(dirname "$0")/.." && pwd)/install.sh"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0

fail() {
  echo "FAIL: $1" >&2
  failures=$((failures + 1))
}

detect() {
  case $(uname -s) in Darwin) os=darwin ;; *) os=linux ;; esac
  case $(uname -m) in x86_64 | amd64) arch=amd64 ;; *) arch=arm64 ;; esac
}

sha256_of() {
  if command -v sha256sum >/dev/null; then sha256sum "$1" | cut -d ' ' -f 1; else shasum -a 256 "$1" | cut -d ' ' -f 1; fi
}

# make_release writes a fake release 1.2.3 for this platform into $1.
make_release() {
  mkdir -p "$1/stage"
  printf '#!/bin/sh\necho "cdd v1.2.3 (fake)"\n' >"$1/stage/cdd"
  chmod 755 "$1/stage/cdd"
  archive="cdd_1.2.3_${os}_${arch}.tar.gz"
  tar -czf "$1/$archive" -C "$1/stage" ./cdd
  echo "$(sha256_of "$1/$archive")  $archive" >"$1/cdd_1.2.3_checksums.txt"
}

# run_installer installs from release dir $1 into dir $2.
run_installer() {
  CDD_VERSION=1.2.3 CDD_DOWNLOAD_URL="file://$1" CDD_INSTALL_DIR="$2" sh "$installer" >"$work/out" 2>&1
}

detect
make_release "$work/good"
run_installer "$work/good" "$work/bin" || fail "a valid release did not install: $(cat "$work/out")"
[ -x "$work/bin/cdd" ] || fail "cdd is not executable in the install dir"
grep -q "cdd v1.2.3 (fake)" "$work/out" || fail "the installer did not run cdd version"
grep -q "Add $work/bin to your PATH" "$work/out" || fail "no PATH hint for a dir outside PATH"

make_release "$work/bad"
echo "0000000000000000000000000000000000000000000000000000000000000000  cdd_1.2.3_${os}_${arch}.tar.gz" >"$work/bad/cdd_1.2.3_checksums.txt"
run_installer "$work/bad" "$work/bad-bin" && fail "a wrong checksum was accepted"
grep -q "does not match" "$work/out" || fail "no checksum message: $(cat "$work/out")"
[ -e "$work/bad-bin/cdd" ] && fail "cdd was installed after a wrong checksum"

mkdir -p "$work/empty"
run_installer "$work/empty" "$work/empty-bin" && fail "a missing archive was accepted"
grep -q "cannot download" "$work/out" || fail "no download message: $(cat "$work/out")"

if [ "$failures" -ne 0 ]; then
  exit 1
fi
echo "ok scripts/install_test.sh"
