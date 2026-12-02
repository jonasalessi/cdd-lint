#!/usr/bin/env bash
# PreToolUse hook of the pipeline-reader subagent. Blocks Bash commands that
# write to GitHub or push. It matches text, so it stops mistakes and injected
# commands in the forms it knows; it is not a sandbox. Only a read-only
# GH_TOKEN for the reader stops every write. A write phrase anywhere in the
# command blocks it, also inside quotes or another interpreter, so a harmless
# command that quotes one is blocked too. Input it cannot read is blocked.
set -euo pipefail

# Where a word starts: the line start, or anything that is not part of a
# word, so gh inside backticks, quotes, braces or another program counts.
WORD_START='(^|[^[:alnum:]_.-])'
# Words that can stand before a program and still run it: variable
# assignments, wrappers and their flags and numbers, a path, quotes.
ASSIGNMENT='[A-Za-z_][A-Za-z0-9_]*=("[^"]*"|'"'"'[^'"'"']*'"'"'|[^[:space:]]*)'
WRAPPER='(command|env|exec|builtin|nohup|time|timeout|nice|stdbuf|xargs|sudo|-[^[:space:]]+|[0-9][^[:space:]]*)'
PREFIX="((${ASSIGNMENT}|${WRAPPER})[[:space:]]+)*"
ARGS='([[:space:]]+[^[:space:]|;&]+)*[[:space:]]+'
VERB_END='([[:space:]"'"'"'`);]|$)'

# program matches a word that runs $1, also through a path or in quotes.
program() {
  printf '%s' "${WORD_START}${PREFIX}[\"']?([^[:space:]\"'\`]*/)?$1[\"']?"
}

GH=$(program gh)
GIT=$(program git)
SHELLS='(sh|bash|zsh|dash|ksh)'

WRITE_PATTERNS=(
  "${GH}${ARGS}(pr|issue)${ARGS}(merge|comment|review|edit|close|reopen|create|ready|lock|unlock|delete|transfer|pin|unpin|develop|update-branch|revert)${VERB_END}"
  "${GH}${ARGS}label${ARGS}(create|edit|delete|clone)${VERB_END}"
  "${GH}${ARGS}release${ARGS}(create|edit|delete|upload|delete-asset)${VERB_END}"
  "${GH}${ARGS}workflow${ARGS}(run|enable|disable)${VERB_END}"
  "${GH}${ARGS}run${ARGS}(cancel|rerun|delete)${VERB_END}"
  "${GH}${ARGS}repo${ARGS}(create|edit|delete|archive|rename|fork|sync|set-default|deploy-key|autolink)${VERB_END}"
  "${GH}${ARGS}(secret|variable)${ARGS}(set|delete)${VERB_END}"
  "${GH}${ARGS}cache${ARGS}delete${VERB_END}"
  # Whole command groups that write, run code or hand out the token.
  "${GH}${ARGS}(gist|project|ssh-key|gpg-key|codespace|extension|alias|auth)${VERB_END}"
  "${GIT}${ARGS}(push|send-pack)${VERB_END}"
  # A git alias can name any command, push included.
  "${GIT}([[:space:]]+[^|;&]*)?alias\\."
  "GIT_CONFIG_(COUNT|KEY_[0-9]+|VALUE_[0-9]+|PARAMETERS)="
  ">>?[[:space:]]*[^[:space:]]*\\.git/config"
  # A nested shell or eval runs text this hook cannot parse: -c, a pipe
  # into a shell, a here-string or a here-document.
  "$(program "$SHELLS")([[:space:]]+-[^[:space:]]+)*[[:space:]]+-[A-Za-z]*c"
  "\\|[[:space:]]*${PREFIX}([^[:space:]]*/)?${SHELLS}${VERB_END}"
  "$(program "$SHELLS")[^|;&]*<<"
  "${WORD_START}eval${VERB_END}"
  # The GitHub API without gh.
  "(curl|wget|http)[^|;&]*(api|uploads)\\.github\\.com"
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

# api_calls prints each gh api call up to the end of its command, so a flag
# of another command on the same line cannot speak for it.
api_calls() {
  grep -oE "${GH}${ARGS}api${VERB_END}[^;&|]*" <<<"$1" || true
}

# methods lists every method that -X or --method names, upper case.
methods() {
  grep -oiE '(-X|--method)[[:space:]=]*[A-Za-z]+' <<<"$1" |
    sed -E 's/^(-X|--method)[[:space:]=]*//I' | tr '[:lower:]' '[:upper:]' || true
}

# is_api_write: any method other than GET is a write, even after a GET.
# Without a method, a field or an input makes gh send a POST, and a graphql
# call is a write unless its query is written out and is no mutation.
is_api_write() {
  local call named
  while IFS= read -r call; do
    [ -n "$call" ] || continue
    named=$(methods "$call")
    if [ -n "$named" ]; then
      grep -qv '^GET$' <<<"$named" && return 0
      continue
    fi
    if grep -qE '[[:space:]]graphql([[:space:]]|$)' <<<"$call"; then
      grep -qiE 'mutation|--input|query=@' <<<"$call" && return 0
      continue
    fi
    grep -qE '[[:space:]](-[fF]|--field|--raw-field|--input)' <<<"$call" && return 0
  done <<<"$(api_calls "$1")"
  return 1
}

# as_words turns quotes, commas, brackets and backslashes into spaces, so an argument
# list such as ["gh", "pr", "merge"] in another language reads as words.
as_words() {
  tr "\"',[]\\\\" '      ' <<<"$1"
}

main() {
  command -v jq >/dev/null || block "jq is required by the pipeline-reader guard"
  local command
  command=$(read_command) || block "the hook input is not readable JSON"
  if matches_write_pattern "$command" || matches_write_pattern "$(as_words "$command")" ||
    is_api_write "$command"; then
    block "pipeline-reader is read-only: report the action instead of running it"
  fi
  exit 0
}

main
