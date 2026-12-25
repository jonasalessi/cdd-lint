# QA Plan: actionable error catalog for `cdd`

- Status: Approved 2026-12-25 · Executed 2026-12-25 ([report](QA-REPORT.md)) · Amended 2026-12-25 (TC-003: the stand-in `git` follows the locale; scripts and evidence are not committed)
- Mode: verify
- Source: the approved implementation plan, [task.md](../task.md) (REQ-1 to REQ-22 below; "plan:N" is its line N)
- Basis: `feat/cli-error-catalog` @ 7f09041 (after implementation), base e899fa3

## Objective

Show that fixable failures give a code, reason, hint and link, and that CI jobs and the released VS Code extension keep working.

## Requirements

| ID | Requirement | plan |
|---|---|---|
| REQ-1 | Text block: code, title and message on the `cdd: ` line, then hint and reference | 5-10, 43 |
| REQ-2 | Exit codes stay the same | 3 |
| REQ-3 | `E1001` configuration not found (`check`, `hook git`) | 14 |
| REQ-4 | `E1002` configuration is invalid: YAML, schema version, validation; a version mismatch keeps its `cdd init --force` advice | 15, 49 |
| REQ-5 | `E1003` invalid usage: bad flag or value, `--staged` with paths, path outside the project | 16 |
| REQ-6 | `E1004` configuration already exists (`init` without `--force`) | 17 |
| REQ-7 | `E1005` no language detected (`init --yes`) | 18 |
| REQ-8 | `E2001` permission denied: configuration, source, report or hook file | 21 |
| REQ-9 | `E2002` analysis timeout: still prints the partial report and exits 2 | 22 |
| REQ-10 | `E2003` not a git repository (`check --staged`, `hook git`) | 23 |
| REQ-11 | Other errors keep today's `cdd: <message>` line | 25 |
| REQ-12 | With `--format json`, `xml` or `markdown`, every failed `check` also writes the error to stdout in that format | 28 |
| REQ-13 | Text stays on stderr in every format; `console` uses stderr only | 34-35 |
| REQ-14 | No `code`, `title`, `hint` or `docs_url` outside the catalog | 36 |
| REQ-15 | A timeout adds no error document | 37 |
| REQ-16 | An unknown `--format` value is reported as text only | 38 |
| REQ-17 | Only the flag counts, not `reporter.format`; a configured `outputFile` is not touched | 39 |
| REQ-18 | The released extension still classifies failures | 34, 43 |
| REQ-19 | `docs/errors.md` matches the catalog; the README links to it | 44, 47 |
| REQ-20 | Control characters stay escaped | 48 |
| REQ-21 | `init` rejects bad flag values before scanning or prompting | 50 |
| REQ-22 | Docs are updated | 54 |

## Scope

In: REQ-1 to REQ-22, on `check`, `init`, `hook git`, the docs and extension v0.5.0.

Out:

- extension follow-up and its contract tests (plan:62-63)
- IntelliJ plugin (its source is not here)
- Windows (no machine; CI runs `go test ./...` there)
- live reference links (need the merge)

Assumptions, all confirmed with the approval:

- **F-1** plan:3 gives fixable failures a code, but plan:25 keeps other errors as they are. `docs/errors.md:3` repeats the wide promise, and `src/missing.ts` printed no code. → plan:25 decides, and that sentence must be narrowed.
- **F-2** Two sentences quote messages the change replaced: `docs/features/01-init/task2.md:144` ("`<path> exists; pass --force to overwrite`") and `docs/features/08-git-hook/task.md:98` ("can print `not a git repository`"). → The text must change.
- **F-3** plan:23 does not mention git's language. → `E2003` appears whatever language git uses.
- **F-4** `docs/errors.md:71-72` says the message holds the denied file or folder. → A temporary file name does not count.
- **F-5** plan:42 says the message always includes the reason, but its own example (plan:31) puts the reason in the title. → Title and message together state it.
- **F-6** No source limits the work per item id. → It grows in step with the number of ids.
- **F-7** plan:28 says every failed `check`, while `docs/editor-integration.md:191` excludes a bad flag that comes first. → The plan's "every" decides.
- **F-8** plan:63 accepts that missing-configuration and permission errors lose their "input error" handling. → Only the classification is judged.

Open questions: none.

- **Q-1** (REQ-21), answered **b** by the user on 2026-12-25: when must `init` reject a value that is wrong only for the chosen languages, such as `--languages go --points exception_handling=2`?
  - Options: a) before any question; b) after the questions, before the file is written.
  - Today: `cmd/init_write.go:32` reports it after the interview (matches b; not run in a terminal). The base also checks it in `Build`, after the interview.
  - Recommendation: b, because the interview can still change the languages, so the value could become valid.
  - Affected: TC-014.

## Risks

| ID | Failure mode and impact | Rating | Rationale | Coverage |
|---|---|---|---|---|
| R-1 | Could make the released extension misread a failure → wrong or missing notices for installed users | High | Eight inputs classified in a preliminary run; excluded file and bad YAML not run | TC-004, TC-009, TC-020 |
| R-2 | Could leave stdout empty, or with two documents → scripts that parse it break | High | `cmd/errors.go:58`; `--nope --format json` not run | TC-004 to TC-007, TC-020 |
| R-3 | Could change an exit code or an uncataloged message → CI behaves differently | Medium | `cmd/root.go:51-65` rewritten; base comparison not run | TC-001, TC-011, TC-015, TC-016 |
| R-4 | Could refuse an `init` value that worked before, or still scan or ask first | Medium | Validation moved to `internal/initcmd/check_values.go:15`; accepted limit values not run | TC-010 to TC-014 |
| R-5 | Could name a temporary file, or give no code, for a denied write | Medium | `internal/atomicfile/atomicfile.go:17`; not run | TC-002 |
| R-6 | Could miss `E2003` when git speaks another language | Low | `internal/git/git.go:90`; not run | TC-003 |
| R-7 | Could slow `init` with a very long item list | Low | `internal/initcmd/check_values.go:65`; not run | TC-019 |
| R-8 | Could leave docs that contradict the output | Low | The two sentences of F-2 | TC-017, TC-018 |

## Strategy

- Tier: Standard (two High risks)
- Approach: requirements-based, plus regression against the base
- Levels and types: command line with the real binary, automated. No manual cases: a pseudo-terminal covers the prompts.
- Existing vs new tests: the project's suite runs as it is (TC-015). New checks are one-off scripts, kept outside the repository. What the suite leaves to them:
  - `cmd/errors_test.go:69` runs nine bad `init` values, without a terminal.
  - `cmd/errors_test.go:109` runs four denied files, but no denied directory.
  - `cmd/init_test.go:240` runs `init --yes` in an empty folder and asserts `--languages`, not `E1005`.
- Limitations and trade-offs: see Out.

## Scenarios

| ID | File | Type | Covers | Priority |
|---|---|---|---|---|
| TS-001 | [Each failure explains itself](scenarios/TS-001-failures-explain-themselves.md) | happy | REQ-1 to REQ-10, R-3, R-5, R-6 | Medium |
| TS-002 | [Failed check follows `--format`](scenarios/TS-002-failed-check-follows-format.md) | edge | REQ-12 to REQ-17, REQ-20, R-1, R-2 | High |
| TS-003 | [Released extension](scenarios/TS-003-released-extension.md) | regression | REQ-18, R-1 | High |
| TS-004 | [`init` checks flags first](scenarios/TS-004-init-checks-flags-first.md) | edge | REQ-2, REQ-5, REQ-21, R-3, R-4 | Medium |
| TS-005 | [Nothing else moved](scenarios/TS-005-nothing-else-moved.md) | regression | REQ-2, REQ-11, REQ-19, REQ-22, R-1, R-2, R-3, R-7, R-8 | High |

## Test data and environment

- Data: each script builds its own binary and project in a `mktemp` folder, sets `HOME` to a scratch folder, and removes both.
- Environment: a separate git worktree on the feature branch, because another session uses the main checkout. The plan and report are committed there.
- Dependencies: Go, git, Python 3 and Node, all present. Without the sibling `cdd-lint-vs-code` checkout, TC-009 is Blocked.
- Evidence: command, stdout, stderr and exit code of each run, plus the base's output for the same inputs. Kept outside the repository.

## Execution order

1. TC-015 (existing suite; needs the build) → the parts of `make check`, then `bin/cdd check`
2. TC-004 to TC-007, TC-009 (High; command line) → one-off scripts, confirmed when they are written
3. TC-001 to TC-003, TC-008, TC-010 to TC-014 (command line; TC-011 and TC-014 in a pseudo-terminal) → same
4. TC-016 to TC-019 (regression, docs, cost) → same
5. TC-020 (the scripts of TC-001 to TC-011 on the base) → same scripts, given e899fa3

Stop rules: a failed build stops everything; any other failure stops only its own case. Retest: the failed case and the scenarios the fix can affect.

## Entry and exit criteria

- Entry: the branch builds, and the worktree is clean at the commit under test.
- Exit: every case is Passed; any Failed case leaves this unmet. A Blocked case allows Conditional at best.
