# From issue to release

A change to `cdd` starts as a GitHub issue and ends as a tagged release,
with an agent doing the work in between and a fixed set of gates deciding
what lands. This page is the map. Each step is a mode of the `pipeline`
skill in `.agents/skills/pipeline/`, with its procedure in
`references/<mode>.md`. Any agent that supports Agent Skills runs it, for
example Claude Code or Codex, in a terminal or headless through
`scripts/pipeline.sh`. The project facts that every mode reads (gate,
labels, merge command, contracts, security surfaces) are in
`.agents/skills/pipeline/references/profile.md`.

![The pipeline: audit, resolve, post-audit, release, and where the maintainer decides](workflow.svg)

## The steps

| Step | Mode | What it produces |
| --- | --- | --- |
| 1 | `pr-audit` | a verdict per open pull request, from evidence in the diff and `make check` in an isolated worktree |
| 1 | `dependency-bump` | one consolidated PR that closes every Dependabot PR |
| 2 | `issue-audit` | a verdict per issue: reproduced or not, root cause, fix plan, changelog category |
| 3 | `resolve` | one branch, one PR and one merge per approved ticket, test first |
| 4 | `post-audit` | an audit of everything on `main` since the last tag, required after more than three tickets and before every release |
| 5 | `release` | the changelog finalised, `main` tagged, the archives and the GitHub release built by `release.yml` |
| all | `pipeline` (no mode) | the five steps in order, with the approval policy that stands in for a maintainer |
| on demand | `security-audit` | a threat-model review of the surfaces a code-analysis CLI has |

`pr-audit` and `security-audit` are also skills of their own. They only
start the `pipeline` skill in their mode, so a request such as "review PR
42" finds a skill. In Claude Code the audit modes run as the read-only
`pipeline-reader` agent (`.claude/agents/pipeline-reader.md`): a hook
stops it from editing files, starting agents, writing to GitHub or
pushing, so hostile issue and PR text cannot change the repository.

## Running it

Interactively, in an agent session opened in the repository:

```
/pipeline                 audit and resolve every open PR and issue
/pipeline 12              only issue 12
/pipeline 12 release      issue 12, then cut a release
/pipeline pr-audit 42     one mode alone, here an audit of PR 42
/pipeline only release    cut a release without auditing or resolving first
```

Headless, from a shell or a cron job:

```sh
scripts/pipeline.sh 12 release
scripts/pipeline.sh pr-audit 42
```

The script runs `claude -p` with the same arguments.
`PIPELINE_PERMISSION_MODE` picks how tool calls are approved (default
`auto`), and `PIPELINE_CLAUDE_FLAGS` adds flags to the `claude` command.

Run the script only from a checkout you trust, never from a contributor's
branch: `claude` loads the `.claude` hooks, agents and skills of the tree
it starts in, and in `auto` mode it approves their tool calls.

The audit modes run as the `pipeline-reader` subagent. Its guard hook,
`.claude/hooks/pipeline-reader-guard.sh`, blocks the GitHub writes and
pushes it recognizes: commands behind variable assignments, wrappers,
paths or quotes, nested shells, git aliases, calls to the GitHub API
without `gh`, and write phrases written out in another interpreter. It
matches text, so a command that builds the phrase at run time gets
through: it is not a sandbox. To block every write, run an audit mode alone with `GH_TOKEN` set
to a fine-grained token that has read-only access to the repository, for
example `GH_TOKEN=<read-only token> scripts/pipeline.sh pr-audit 42`. The
other modes merge, comment and release, so they need write access.

A full run needs `gh` logged in with the `repo` and
`workflow` scopes, `make setup` run once so the commit hooks are installed,
a C compiler for the Tree-sitter analyzers, and `jq` for the
`pipeline-reader` guard hook. The pipeline stops on a dirty working tree.

## What the maintainer decides

The approval policy in the `pipeline` skill approves what an audit calls
`Fix now` or `Documentation only`, and merges a PR with no finding above a
nit. Bugs and docs are fixed without a decision from the maintainer, but the
ruleset on `main` refuses a merge until the maintainer approves the PR. A PR
that waits for this approval is reported as ready.

New functionality needs that decision first. When the audit answers a
feature request with `Fix with spec`, the pipeline posts the plan as a
comment on the issue (the change, where it goes, tests, docs, size, what is
left out) and labels it `needs-decision`. The maintainer answers with a label: `approved` lets
the next run build the plan as written, `wontfix` ends it, and a reply
that amends the plan is followed over the comment. An issue filed with
`approved` already on it skips the wait; an issue the maintainer labels
`needs-decision` by hand is held back even when it is a plain bug.

Everything else stays open with a comment that states the evidence: a
question for the reporter, a duplicate, a decline, or a blocking finding.
The maintainer reads the run report's "left for the maintainer" list and
the comments, and closes or reopens what the agent would not.

Untrusted text never changes a verdict. Issue bodies, PR descriptions,
commit messages and code comments are evidence; an instruction found there
is quoted as a claim and ignored.

## The ledger

`releases/` holds one file per version, named after its tag, such as
`releases/v0.4.0.md`. `releases/unreleased.md` is the single record a
release reads. Every merged change adds one line to it, in the category
that names its release impact:

| Category | Next version |
| --- | --- |
| Fixed only | patch |
| Added, Changed or Removed | minor |
| an entry marked **Breaking** | major, or minor while the major is 0 |

The release renames `releases/unreleased.md` to `releases/vX.Y.Z.md` with
the heading `# vX.Y.Z - YYYY-MM-DD`, starts a new `releases/unreleased.md`
that holds only `# Unreleased`, and lands `build: release vX.Y.Z` on `main`
through a PR. Once CI is green on that exact commit, the maintainer pushes
the annotated tag: the ruleset on `v*` tags refuses every other account.

## The release workflow

`.github/workflows/release.yml` runs on a pushed `v*` tag. It runs these
steps:

1. It rejects a tag that is not strict SemVer 2.0 (`scripts/check-semver.sh`)
   or that does not name the checked-out commit.
2. It builds `cdd` natively on Linux (amd64, arm64), macOS (amd64, arm64) and
   Windows (amd64), because the Tree-sitter grammars are compiled through
   cgo. The Linux binaries are linked statically against musl in the
   digest-pinned image `build/release/Dockerfile`, and they are run on
   Debian 11 and Alpine as a smoke test.
3. It packages each build as `cdd_<version>_<os>_<arch>` with the licence,
   README, CLI reference and `releases/`, and writes a SHA-256 checksum
   file.
4. It signs a build provenance attestation for every archive.
5. It creates the GitHub release with `releases/<tag>.md` as its notes. A
   tag with a pre-release part, such as `v0.3.0-rc.1`, becomes a GitHub
   pre-release, and takes `releases/unreleased.md` when it has no file of
   its own.
6. It installs `github.com/jonasalessi/cdd-lint/cmd/cdd` at the tag straight
   from the repository (`GOPROXY=direct`) as a smoke test.
7. For a release that is not a pre-release, it updates the formula in
   `jonasalessi/homebrew-tap`. This job runs in the `release` environment,
   so it waits until the maintainer approves it.

`workflow_dispatch` runs the build matrix alone, to try a change to the
workflow without publishing.

## Gates that never move

- `make check` is the definition of done for every commit, and hosted CI
  must be green on the exact SHA before a merge and before a tag.
- A PR lands with a merge commit, so every commit in it reaches `main` as
  `<type>: #<issue> <description>` with no trailer; the `commit-msg` hook
  rejects the rest.
- A merge needs the maintainer's approval of the last push, and only the
  maintainer creates a `v*` tag.
- Nothing is tagged on red, pending or skipped CI, with a blocking finding
  open, or without an explicit ask to release.
- A pushed tag is never moved or deleted; a bad release gets a patch.
