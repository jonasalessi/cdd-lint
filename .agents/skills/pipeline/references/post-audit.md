# Post-audit

Audit the final tree, not the sum of optimistic PR summaries. This is the
last gate before a release. It does not release.

## Phase 0: freeze the range

Read `START_SHA` and `LAST_CLEAN_AUDIT_SHA` from the `Run` section of the
run profile; a value `none` is unset.

```sh
git switch <default> && git pull --ff-only
git status --short --branch
BASE_SHA=${LAST_CLEAN_AUDIT_SHA:-$(git describe --tags --abbrev=0 2>/dev/null || echo "${START_SHA:-$(git rev-list --max-parents=0 HEAD)}")}
HEAD_SHA=$(git rev-parse HEAD)
RANGE="$BASE_SHA..$HEAD_SHA"
```

`LAST_CLEAN_AUDIT_SHA` is the `HEAD_SHA` of the newest clean post-audit
report, when there is one; then the last tag; then `START_SHA` when the
project has no tag yet. The root commit is the last resort, and the report then says the
range is unbounded. If `HEAD` moves during the audit, inspect the new
commits and rerun the affected phases.

**Pre-merge mode**, for a project whose release mechanism publishes on
every push to the default branch: run this phase inside the scratch
worktree whose path the pipeline gave you as the scope, with that branch's head as `HEAD_SHA` and the
default branch as `BASE_SHA`; in Phase 1 read "issue closed" as "PR open
and linked to the issue"; in Phase 5 the hosted checks on each PR head
plus the local gate on the scratch tree stand in for checks on `HEAD_SHA`,
and the report says so.

## Phase 1: provenance

```sh
git log --first-parent --format='%h %an %s' "$RANGE"
git log --no-merges --format='%h %an %s' "$RANGE"
git diff --stat "$RANGE"
git diff --name-status "$RANGE"
git diff --check "$RANGE"
```

With merge commits the first-parent log lists the PRs and any direct push;
with squash merges every commit is one PR, and with rebase merges a PR may
span several. Map each one to its PR and issue
(`gh api repos/{owner}/{repo}/commits/<sha>/pulls`, which answers for
merge, squash and rebase merges alike), and check that
no merge or direct commit escaped an audit, every referenced issue is
closed, and every commit message follows the project's convention.

## Phase 2: composition sweep

Read the merged code around the hunks, not the hunks alone:

1. Two changes that each keep a contract may break it together: exercise
   every machine-readable output, public API or schema the project
   documents against its doc.
2. A rule that lives in two places now disagrees: compare parallel
   implementations of the same behaviour when the range touched more than
   one.
3. Config composition: a new field plus a changed default may change what
   an existing configuration means; the project's own configuration and
   examples must still validate and pass.
4. Helper drift: duplicated normalisation, path handling, retry, error or
   permission logic across modules.
5. Test masking: a helper or fixture from one change lets another change's
   test pass without exercising production code.

## Phase 3: security sweep

Inspect the range for executable bits, symlinks, binaries, encoded blobs,
new dependencies, dependencies from git or path sources, workflow permission
changes and process execution in new places. Run the profile's
`Advisory tool`; when it is `none` or unset, use the stack's (`govulncheck`, `npm audit`, `cargo audit`, `pip-audit`,
`bundler-audit`, OWASP dependency-check for Gradle and Maven, or the
stack's equivalent); when none exists, the report says so.

The range needs `security-audit` when it touched authentication,
authorization, file or path handling, subprocesses, parsers of untrusted
input, hooks, or a workflow. Do not start it from here: fill
`Security audit needed` in the output with the range and the reason. The
pipeline runs it, and readiness stays `blocked` until it is clean. Any
credible malicious behaviour blocks the release.

## Phase 4: docs and release ledger

Build the list of user-visible surfaces from the diff, not from PR prose:
commands, flags, endpoints, config fields, formats, defaults, exit codes,
install steps. For each one confirm the README, the reference docs and any
contract doc still describe the current behaviour. With a hand-maintained
changelog, confirm each surface has its line under `Unreleased` in the
right category; an entry that landed under an already released heading,
or in an already released version's file, is a finding. With a
tool-generated changelog or none, confirm each commit subject classifies
its impact when the convention carries one; with a free-form convention,
note that the maintainer names the version.

Recommend the version from the ledger: entries under Fixed (or Security)
only give a patch; any entry under Added, Changed or Removed gives a
minor; any entry marked **Breaking** gives a major, or a minor while the
major is still 0. From commit subjects, classify the same way. When the
convention carries no impact, the recommendation is "maintainer names the
version". Name the single entry that forces the recommendation.

## Phase 5: gates on the exact SHA

```sh
<gate>
gh run list --branch <default> --commit "$HEAD_SHA" --json name,conclusion,url   # GitHub Actions
gh api "repos/{owner}/{repo}/commits/$HEAD_SHA/check-runs" --jq '.check_runs[] | "\(.name) \(.conclusion)"'   # any checks app
```

Both must be green on `HEAD_SHA` itself. A green run on a PR head does not
count for the merged tree. Never call a pending, skipped or cancelled job
green. A release candidate needs the full matrix the project runs, not only
the fast subset a merge gates on. A project without hosted CI has only the
local gate; the report says so instead of claiming hosted evidence.

## Phase 6: fix loop

Order findings by security and data loss, then correctness, then docs and
tests. Fix each through `resolve` as its own ticket and PR, then rerun this
audit over the extended range. Nothing is tagged while a blocking finding
is open.

## Output

```markdown
## Post-audit: <BASE_SHA>..<HEAD_SHA>

Commits audited: <n> (<#PR -> #issue> ...)
Gates: <gate> <result>; hosted checks <conclusion> <url>

### Findings
- [SEVERITY] path:line - impact and required fix (severities as in `pr-audit`)

### Security
- <sweep result, advisory tool result>
- Security audit needed: none | <range and reason>

### Docs and changelog ledger
- <complete | stale: file and surface>
- Version recommendation: patch | minor | major, forced by <entry> | maintainer names the version

Release readiness: ready | blocked by <findings or the pending security audit>
```

Return the block. The pipeline stores it as
`post-audit-<short HEAD_SHA>.md` in the run directory; a later audit and
the release find the last clean one there.
