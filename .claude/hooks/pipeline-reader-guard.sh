#!/usr/bin/env bash
# PreToolUse hook of the pipeline-reader subagent. Blocks Bash commands that
# write to GitHub or push. It matches patterns, so it stops mistakes and
# injected commands in the forms it knows; it is not a sandbox. Only a
# read-only GH_TOKEN for the reader stops every write. Input it cannot read
# is blocked.
set -euo pipefail

COMMAND_START='(^|[;&|(]|&&|\|\||\$\()[[:space:]]*'
# Words that can stand before a program and still run it: variable
# assignments, wrappers such as env or command, and their flags.
ASSIGNMENT='[A-Za-z_][A-Za-z0-9_]*=("[^"]*"|'"'"'[^'"'"']*'"'"'|[^[:space:]]*)'
WRAPPER='(command|env|exec|builtin|nohup|time|xargs|-[^[:space:]]+)'
PREFIX="((${ASSIGNMENT}|${WRAPPER})[[:space:]]+)*"
ARGS='([[:space:]]+[^[:space:]|;&]+)*[[:space:]]+'
VERB_END='([[:space:]]|$)'

# program matches a command that runs $1, also through a path or in quotes.
program() {
  printf '%s' "${COMMAND_START}${PREFIX}[\"']?([^[:space:]\"']*/)?$1[\"']?"
}

GH=$(program gh)
GIT=$(program git)
SHELL_RUNNER=$(program '(sh|bash|zsh|dash|ksh)')

WRITE_PATTERNS=(
  "${GH}${ARGS}(pr|issue)${ARGS}(merge|comment|review|edit|close|reopen|create|ready|lock|unlock|delete|transfer|pin|unpin|develop|update-branch)${VERB_END}"
  "${GH}${ARGS}label${ARGS}(create|edit|delete|clone)${VERB_END}"
  "${GH}${ARGS}release${ARGS}(create|edit|delete|upload|delete-asset)${VERB_END}"
  "${GH}${ARGS}workflow${ARGS}(run|enable|disable)${VERB_END}"
  "${GH}${ARGS}run${ARGS}(cancel|rerun|delete)${VERB_END}"
  "${GH}${ARGS}repo${ARGS}(create|edit|delete|archive|rename|fork|sync|set-default)${VERB_END}"
  "${GH}${ARGS}(secret|variable)${ARGS}(set|delete)${VERB_END}"
  "${GIT}${ARGS}push${VERB_END}"
  # A git alias can name any command, push included.
  "${GIT}([[:space:]]+[^|;&]*)?alias\\."
  # A nested shell or eval runs text this hook cannot parse.
  "${SHELL_RUNNER}([[:space:]]+-[^[:space:]]+)*[[:space:]]+-[A-Za-z]*c"
  "${COMMAND_START}${PREFIX}eval${VERB_END}"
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
  grep -qE "${GH}${ARGS}api${VERB_END}" <<<"$1"
}

# methods lists every method that -X or --method names, upper case.
methods() {
  grep -oiE '(-X|--method)[[:space:]=]*[A-Za-z]+' <<<"$1" |
    sed -E 's/^(-X|--method)[[:space:]=]*//I' | tr '[:lower:]' '[:upper:]'
}

# is_api_write: any method other than GET is a write, even after a GET, and
# without a method a field or an input makes gh send a POST.
is_api_write() {
  local command="$1" named
  is_api_call "$command" || return 1
  named=$(methods "$command")
  if [ -n "$named" ]; then
    grep -qv '^GET$' <<<"$named"
    return
  fi
  if grep -qE '[[:space:]]graphql([[:space:]]|$)' <<<"$command"; then
    grep -qi 'mutation' <<<"$command"
    return
  fi
  grep -qE '[[:space:]](-[fF]|--field|--raw-field|--input)' <<<"$command"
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
