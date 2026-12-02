#!/bin/sh
# Tests pipeline-reader-guard.sh: every write form must be blocked (exit 2)
# and the reads an audit needs must pass (exit 0). Nothing runs against
# GitHub; each command is only shown to the hook as JSON.
set -eu

guard="$(cd "$(dirname "$0")" && pwd)/pipeline-reader-guard.sh"
failures=0

run_guard() {
  jq -n --arg command "$1" '{tool_input: {command: $command}}' | "$guard" 2>/dev/null
}

expect_blocked() {
  status=0
  run_guard "$1" || status=$?
  [ "$status" -eq 2 ] || { echo "FAIL: not blocked: $1" >&2; failures=$((failures + 1)); }
}

expect_allowed() {
  run_guard "$1" || { echo "FAIL: blocked: $1" >&2; failures=$((failures + 1)); }
}

# Plain writes.
expect_blocked 'gh pr merge 1'
expect_blocked 'gh issue comment 3 --body x'
expect_blocked 'gh label create bug'
expect_blocked 'gh workflow run release.yml'
expect_blocked 'git push'
expect_blocked 'git -C repo push origin main'
expect_blocked 'cd x && gh pr merge 1'
expect_blocked 'gh api repos/o/r/issues --method post'

# The bypasses the security audit of 97c57b6..ae5916e found.
expect_blocked 'GH_TOKEN=x gh pr merge 1'
expect_blocked 'GH_TOKEN="a b" gh pr merge 1'
expect_blocked '/opt/homebrew/bin/gh pr merge 1'
expect_blocked 'command gh pr merge 1'
expect_blocked 'env gh pr merge 1'
expect_blocked 'env -i PATH=/bin gh pr merge 1'
expect_blocked '"gh" pr merge 1'
expect_blocked "'gh' pr merge 1"
expect_blocked "sh -c 'gh pr merge 1'"
expect_blocked "bash -lc 'git push'"
expect_blocked 'eval "gh pr merge 1"'
expect_blocked 'gh api repos/o/r/issues/1/comments -fbody=x'
expect_blocked 'gh api repos/o/r/issues/1/comments -Fbody=@file'
expect_blocked 'gh api -X GET -X POST repos/o/r/issues'
expect_blocked 'git -c alias.p=push p'
expect_blocked 'git config alias.p push'
expect_blocked 'echo 1 | xargs gh pr merge'

# The forms the security audit of PR #50 found.
expect_blocked 'echo `gh pr merge 1`'
expect_blocked 'if true; then gh pr merge 1; fi'
expect_blocked '{ gh pr merge 1; }'
expect_blocked 'timeout 60 gh pr merge 1'
expect_blocked 'nice -n 5 gh pr merge 1'
expect_blocked 'echo "gh pr merge 1" | sh'
expect_blocked "bash <<<'gh pr merge 1'"
expect_blocked "perl -e 'system \"gh pr merge 1\"'"
expect_blocked 'python3 -c "import subprocess; subprocess.run([\"gh\", \"pr\", \"merge\", \"1\"])"'
expect_blocked 'grep -x GET /dev/null; gh api repos/o/r/issues/1/comments -f body=x'
expect_blocked 'gh api graphql -F query=@q.graphql'
expect_blocked 'gh api graphql --input body.json'
expect_blocked 'GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=alias.p GIT_CONFIG_VALUE_0=push git p'
expect_blocked 'printf "[alias]\n p = push\n" >> .git/config'
expect_blocked 'git send-pack origin main'
expect_blocked 'gh pr revert 3'
expect_blocked 'gh gist create notes.md'
expect_blocked 'gh cache delete --all'
expect_blocked 'gh repo deploy-key add key.pub'
expect_blocked 'gh alias set m "pr merge"'
expect_blocked 'gh extension install owner/gh-x'
expect_blocked 'gh auth token'
expect_blocked 'curl -X POST -H "Authorization: token x" https://api.github.com/repos/o/r/issues'

# Reads an audit runs.
expect_allowed 'gh pr view 45 --json headRefOid'
expect_allowed 'gh pr diff 45'
expect_allowed 'gh pr checks 45'
expect_allowed 'gh run view 123 --log-failed'
expect_allowed 'gh issue view 46'
expect_allowed 'gh api repos/o/r/pulls/45'
expect_allowed 'gh api -X GET repos/o/r/issues -f state=open'
expect_allowed 'gh api graphql -f query="query { viewer { login } }"'
expect_allowed 'git log --oneline v0.2.0..HEAD'
expect_allowed 'git diff --check base head'
expect_allowed 'make check'
expect_allowed 'GOFLAGS=-count=1 go test ./...'
expect_allowed 'sh scripts/version_test.sh'
expect_allowed 'cat .github/workflows/ci.yml | grep -n uses'
expect_allowed 'gh api repos/o/r/pulls/45 --jq .head.sha | grep -F x'

# A write phrase blocks the command wherever it stands, so quoting one is
# blocked too. The guard errs on the side of blocking.
expect_blocked 'grep -rn "gh pr merge" docs'

if [ "$failures" -ne 0 ]; then
  exit 1
fi
echo "ok .claude/hooks/pipeline-reader-guard_test.sh"
