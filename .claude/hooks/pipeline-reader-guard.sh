#!/usr/bin/env bash
# PreToolUse hook of the pipeline-reader subagent. Blocks Bash commands that
# write to GitHub or push. It matches patterns, so it stops mistakes and plain
# injected commands; it is not a sandbox. Input it cannot read is blocked.
set -euo pipefail

COMMAND_START='(^|[;&|(]|&&|\|\||\$\()[[:space:]]*'
ARGS='([[:space:]]+[^[:space:]|;&]+)*[[:space:]]+'
VERB_END='([[:space:]]|$)'

WRITE_PATTERNS=(
  "${COMMAND_START}gh${ARGS}(pr|issue)${ARGS}(merge|comment|review|edit|close|reopen|create|ready|lock|unlock|delete|transfer|pin|unpin|develop|update-branch)${VERB_END}"
  "${COMMAND_START}gh${ARGS}label${ARGS}(create|edit|delete|clone)${VERB_END}"
  "${COMMAND_START}gh${ARGS}release${ARGS}(create|edit|delete|upload|delete-asset)${VERB_END}"
  "${COMMAND_START}gh${ARGS}workflow${ARGS}(run|enable|disable)${VERB_END}"
  "${COMMAND_START}gh${ARGS}run${ARGS}(cancel|rerun|delete)${VERB_END}"
  "${COMMAND_START}gh${ARGS}repo${ARGS}(create|edit|delete|archive|rename|fork|sync|set-default)${VERB_END}"
  "${COMMAND_START}gh${ARGS}(secret|variable)${ARGS}(set|delete)${VERB_END}"
  "${COMMAND_START}git${ARGS}push${VERB_END}"
)

block() {
  echo "Blocked: $1" >&2
  exit 2
}

read_command() {
  jq -er '.tool_input.command // ""' | perl -0pe 's/\\\n//g'
}

matches_write_pattern() {
  local pattern
  for pattern in "${WRITE_PATTERNS[@]}"; do
    grep -qE "$pattern" <<<"$1" && return 0
  done
  return 1
}

is_api_call() {
  grep -qE "${COMMAND_START}gh${ARGS}api${VERB_END}" <<<"$1"
}

is_api_write() {
  local command="$1"
  is_api_call "$command" || return 1
  grep -qiE '(-X|--method)[[:space:]=]*GET([[:space:]]|$)' <<<"$command" && return 1
  grep -qiE '(-X|--method)[[:space:]=]*(POST|PUT|PATCH|DELETE)' <<<"$command" && return 0
  if grep -qE '[[:space:]]graphql([[:space:]]|$)' <<<"$command"; then
    grep -qi 'mutation' <<<"$command"
    return
  fi
  grep -qE '[[:space:]](-f|-F|--field|--raw-field|--input)([[:space:]=]|$)' <<<"$command"
}

main() {
  command -v jq >/dev/null || block "jq is required by the pipeline-reader guard"
  local command
  command=$(read_command) || block "the hook input is not readable JSON"
  if matches_write_pattern "$command" || is_api_write "$command"; then
    block "pipeline-reader is read-only: report the action instead of running it"
  fi
  exit 0
}

main
