#!/bin/sh
# Tests homebrew-formula.sh with a checksums file in a temporary directory.
set -eu

script="$(cd "$(dirname "$0")" && pwd)/homebrew-formula.sh"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0

fail() {
  echo "FAIL: $1" >&2
  failures=$((failures + 1))
}

expect_line() {
  grep -qF -- "$1" "$work/cdd.rb" || fail "formula has no line: $1"
}

cat >"$work/sums" <<'EOF'
1111111111111111111111111111111111111111111111111111111111111111  cdd_1.2.3_darwin_amd64.tar.gz
2222222222222222222222222222222222222222222222222222222222222222  cdd_1.2.3_darwin_arm64.tar.gz
3333333333333333333333333333333333333333333333333333333333333333  cdd_1.2.3_linux_amd64.tar.gz
4444444444444444444444444444444444444444444444444444444444444444  cdd_1.2.3_linux_arm64.tar.gz
5555555555555555555555555555555555555555555555555555555555555555  cdd_1.2.3_windows_amd64.zip
EOF

sh "$script" 1.2.3 "$work/sums" >"$work/cdd.rb" || fail "a full checksums file was refused"
grep -q '^ *version ' "$work/cdd.rb" && fail "the formula repeats the version that brew reads from the url"
expect_line 'url "https://github.com/jonasalessi/cdd-lint/releases/download/v1.2.3/cdd_1.2.3_darwin_arm64.tar.gz"'
expect_line 'sha256 "2222222222222222222222222222222222222222222222222222222222222222"'
expect_line 'sha256 "3333333333333333333333333333333333333333333333333333333333333333"'
grep -A2 'darwin_amd64' "$work/cdd.rb" | grep -qF '1111' || fail "darwin_amd64 has the wrong sha256"
grep -A2 'linux_arm64' "$work/cdd.rb" | grep -qF '4444' || fail "linux_arm64 has the wrong sha256"
grep -q windows "$work/cdd.rb" && fail "the formula names the Windows archive"
if command -v ruby >/dev/null; then
  ruby -c "$work/cdd.rb" >/dev/null || fail "the formula is not valid Ruby"
fi

grep -v linux_arm64 "$work/sums" >"$work/short"
sh "$script" 1.2.3 "$work/short" >/dev/null 2>&1 && fail "a missing archive was accepted"
sh "$script" 1.2.3 >/dev/null 2>&1 && fail "a missing argument was accepted"

if [ "$failures" -ne 0 ]; then
  exit 1
fi
echo "ok scripts/homebrew-formula_test.sh"
