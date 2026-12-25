# QA Report: actionable error catalog for `cdd`

- Plan: [QA-PLAN.md](QA-PLAN.md) · approved 2026-12-25 · amended 2026-12-25 (stand-in of TC-003)
- Executed: 2026-12-25 · Claude (automated)
- Environment: macOS (arm64), Go 1.27.5, git 2.54.0, Python 3.12.8, Node v24.13.0, in a separate git worktree. TC-003 uses a stand-in `git`; its non-English message is made up.
- Builds: run 1 and run 2 = `feat/cli-error-catalog` @ 4db672f (its Go code is that of 7f09041) · run 3 = ba95fec (fixes of D-1 to D-4) · base = e899fa3
- Commands: line 1 of each file in [evidence/](evidence/), run from the project root. Scripts are in [checks/](checks/).

## Summary (latest status per case)

| Status | Count | Cases |
|---|---|---|
| Passed | 20 | TC-001 to TC-020 |
| Failed (open) | 0 | |
| Blocked | 0 | |
| Skipped | 0 | |
| Not run | 0 | |

## Conformance review (spec vs code)

As of ba95fec. Before the fixes, REQ-8, REQ-10, REQ-12 and REQ-22 were Divergent.

| Item | Result | Location | Follow-up |
|---|---|---|---|
| REQ-1 | Implemented | `internal/clierror/error.go:49`, `cmd/errors.go:22` | — |
| REQ-2 | Implemented | `cmd/root.go:51` | — |
| REQ-3 | Implemented | `cmd/check_config.go:38`, `cmd/hook.go:138` | — |
| REQ-4 | Implemented | `cmd/check_config.go:26`, `:41`, `:44` | — |
| REQ-5 | Implemented | `cmd/errors.go:48`, `cmd/check_paths.go:21`, `:48`, `cmd/hook.go:148` | — |
| REQ-6 | Implemented | `cmd/init_guard.go:26`, `cmd/init_write.go:40` | — |
| REQ-7 | Implemented | `cmd/init_answers.go:50` | — |
| REQ-8 | Implemented | `cmd/errors.go:38`, `internal/atomicfile/atomicfile.go:34` | D-2, fixed |
| REQ-9 | Implemented | `cmd/check_report.go:32` | — |
| REQ-10 | Implemented | `cmd/errors.go:41`, `internal/git/git.go:75` | D-3, fixed |
| REQ-11 | Implemented | `cmd/errors.go:43` | — |
| REQ-12 | Implemented | `cmd/errors.go:59`, `:69` | D-1, fixed |
| REQ-13 | Implemented | `cmd/root.go:64`, `cmd/errors.go:60` | — |
| REQ-14 | Implemented | `cmd/errors.go:89` | — |
| REQ-15 | Implemented | `cmd/root.go:57` | — |
| REQ-16 | Implemented | `cmd/errors.go:60` | — |
| REQ-17 | Implemented | `cmd/errors.go:59` | — |
| REQ-18 | Implemented | `cmd/errors.go:27` | — |
| REQ-19 | Implemented | `internal/clierror/catalog.go:11-18`, `README.md:119` | — |
| REQ-20 | Implemented | `cmd/errors.go:27` | — |
| REQ-21 | Implemented | `cmd/init_flags.go:30` | — |
| REQ-22 | Implemented | `docs/errors.md:3`, `docs/features/01-init/task2.md:144`, `docs/features/08-git-hook/task.md:98` | D-4, fixed |
| Extra | None found | | — |

## Results by scenario

### TS-001 Each failure explains itself: Passed

| Case | Attempt · build | Status | Actual vs expected | Evidence |
|---|---|---|---|---|
| TC-001 | 1 · run 1 | Passed | All 16 inputs gave the expected code, title, hint, link and exit code; `timeout: 1ns` exited 2 with `partial=true`; the `version: 1` hint names `cdd init --force` | [tc-001-run1](evidence/tc-001-run1.txt) line 232 |
| TC-001 | 2 · run 3 | Passed | Same | [tc-001-run3](evidence/tc-001-run3.txt) line 232 |
| TC-002 | 1 · run 1 | Failed | All seven inputs gave `E2001` and exit 1. Five named the denied file; the hooks folder and the folder `init` writes to gave a temporary file name | D-2, [tc-002-run1](evidence/tc-002-run1.txt) lines 75, 88 |
| TC-002 | 2 · run 2 | Failed | Same | D-2, [tc-002-run2](evidence/tc-002-run2.txt) lines 81-82, 94-95 |
| TC-002 | 3 · run 3 | Passed | The two inputs now give `write <hooks folder>/pre-commit` and `write cdd.config.yaml`; the other five are unchanged | [tc-002-run3](evidence/tc-002-run3.txt) lines 75, 88 |
| TC-003 | 1 · run 1 | Failed | English message: `E2003` for both commands. `fatal: kein Git-Repository`: `cdd: git: kein Git-Repository` for both, no code | D-3, [tc-003-run1](evidence/tc-003-run1.txt) lines 30, 38 |
| TC-003 | 2 · run 2 | Failed | Same | D-3, [tc-003-run2](evidence/tc-003-run2.txt) lines 31, 39 |
| TC-003 | 3 · run 3 | Passed | Script version 2, whose stand-in follows the locale: `E2003` for both commands with `LC_ALL=C`, `LC_ALL=de_DE.UTF-8` and `LANG=de_DE.UTF-8` | [tc-003-run3](evidence/tc-003-run3.txt) line 67 |

### TS-002 Failed check follows `--format`: Passed

| Case | Attempt · build | Status | Actual vs expected | Evidence |
|---|---|---|---|---|
| TC-004 | 1 · run 1 | Passed | Nine runs gave one document each, equal to the text on stderr; `README.md` gave only a message | [tc-004-run1](evidence/tc-004-run1.txt) line 190 |
| TC-004 | 2 · run 2 | Passed | Same, with script version 2 (see TC-020) | [tc-004-run2](evidence/tc-004-run2.txt) |
| TC-004 | 3 · run 3 | Passed | Same | [tc-004-run3](evidence/tc-004-run3.txt) line 190 |
| TC-005 | 1 · run 1 | Passed | The three inputs left stdout empty, with text on stderr | [tc-005-run1](evidence/tc-005-run1.txt) line 48 |
| TC-005 | 2 · run 3 | Passed | Same | [tc-005-run3](evidence/tc-005-run3.txt) line 48 |
| TC-006 | 1 · run 1 | Passed | The violation and `timeout: 1ns` gave one report and no error, in json and xml; `missing.ts` gave an error document and the file still held `old` | [tc-006-run1](evidence/tc-006-run1.txt) line 207 |
| TC-006 | 2 · run 3 | Passed | Same | [tc-006-run3](evidence/tc-006-run3.txt) line 207 |
| TC-007 | 1 · run 1 | Failed | `--format json --nope`: an `E1003` document. `--nope --format json`: empty stdout | D-1, [tc-007-run1](evidence/tc-007-run1.txt) lines 8, 25 |
| TC-007 | 2 · run 2 | Failed | Same | D-1, [tc-007-run2](evidence/tc-007-run2.txt) line 30 |
| TC-007 | 3 · run 3 | Passed | An `E1003` document for both | [tc-007-run3](evidence/tc-007-run3.txt) line 42 |
| TC-008 | 1 · run 1 | Passed | No raw ESC in the four outputs; json and xml parse | [tc-008-run1](evidence/tc-008-run1.txt) line 81 |
| TC-008 | 2 · run 3 | Passed | Same | [tc-008-run3](evidence/tc-008-run3.txt) line 81 |

### TS-003 Released extension: Passed

| Case | Attempt · build | Status | Actual vs expected | Evidence |
|---|---|---|---|---|
| TC-009 | 1 · run 1 | Passed | The ten inputs were classified as expected; the base gives the same ten | [tc-009-run1](evidence/tc-009-run1.txt) line 270 |
| TC-009 | 2 · run 3 | Passed | Same | [tc-009-run3](evidence/tc-009-run3.txt) line 270 |

### TS-004 `init` checks flags first: Passed

| Case | Attempt · build | Status | Actual vs expected | Evidence |
|---|---|---|---|---|
| TC-010 | 1 · run 1 | Passed | The nine bad values gave `E1003` before the scan; the control reached it (`E2001`) | [tc-010-run1](evidence/tc-010-run1.txt) line 123 |
| TC-010 | 2 · run 3 | Passed | Same | [tc-010-run3](evidence/tc-010-run3.txt) line 123 |
| TC-011 | 1 · run 1 | Passed | `--limit -1`: `E1003`, no question, exit 1. Control: asked to overwrite, exit 130 | [tc-011-run1](evidence/tc-011-run1.txt) line 26 |
| TC-011 | 2 · run 3 | Passed | Same | [tc-011-run3](evidence/tc-011-run3.txt) line 26 |
| TC-012 | 1 · run 1 | Passed | The six inputs exited 0 and wrote the same bytes as the base | [tc-012-run1](evidence/tc-012-run1.txt) line 83 |
| TC-012 | 2 · run 3 | Passed | Same | [tc-012-run3](evidence/tc-012-run3.txt) line 83 |
| TC-013 | 1 · run 1 | Passed | Both inputs gave `E1003`, exit 1 and no file | [tc-013-run1](evidence/tc-013-run1.txt) line 35 |
| TC-013 | 2 · run 3 | Passed | Same | [tc-013-run3](evidence/tc-013-run3.txt) line 35 |
| TC-014 | 1 · run 1 | Passed | The Languages question appeared | [tc-014-run1](evidence/tc-014-run1.txt) line 14 |
| TC-014 | 2 · run 3 | Passed | Same | [tc-014-run3](evidence/tc-014-run3.txt) line 14 |

### TS-005 Nothing else moved: Passed

| Case | Attempt · build | Status | Actual vs expected | Evidence |
|---|---|---|---|---|
| TC-015 | 1 · run 1 | Passed | Build, 20 test packages with `-race`, script tests, lint (0 issues), gofmt and `cdd check` (violations=0) passed, with the QA scripts in the tree | [build](evidence/tc-015-build-run1.txt), [test](evidence/tc-015-test-run1.txt), [test-scripts](evidence/tc-015-test-scripts-run1.txt), [lint](evidence/tc-015-lint-run1.txt), [gofmt](evidence/tc-015-gofmt-run1.txt), [cdd check](evidence/tc-015-cdd-check-run1.txt) |
| TC-015 | 2 · run 3 | Passed | Same | [build](evidence/tc-015-build-run3.txt), [test](evidence/tc-015-test-run3.txt), [test-scripts](evidence/tc-015-test-scripts-run3.txt), [lint](evidence/tc-015-lint-run3.txt), [gofmt](evidence/tc-015-gofmt-run3.txt), [cdd check](evidence/tc-015-cdd-check-run3.txt) |
| TC-016 | 1 · run 1 | Passed | The ten runs gave the same stderr and exit code as the base; the 16 inputs of TC-001 gave the same exit codes | [tc-016-run1](evidence/tc-016-run1.txt) line 157 |
| TC-016 | 2 · run 3 | Passed | Same | [tc-016-run3](evidence/tc-016-run3.txt) line 157 |
| TC-017 | 1 · run 1 | Failed | All three sentences are still there | D-4, [tc-017-run1](evidence/tc-017-run1.txt) |
| TC-017 | 2 · run 2 | Failed | Same | D-4, [tc-017-run2](evidence/tc-017-run2.txt) lines 2, 4, 6 |
| TC-017 | 3 · run 3 | Passed | None of the three is left | [tc-017-run3](evidence/tc-017-run3.txt) lines 2-4 |
| TC-018 | 1 · run 1 | Passed | The eight printed links and the six page links have a target in the working tree | [tc-018-run1](evidence/tc-018-run1.txt) line 30 |
| TC-018 | 2 · run 3 | Passed | Same | [tc-018-run3](evidence/tc-018-run3.txt) line 30 |
| TC-019 | 1 · run 1 | Passed | 6.0 ms for 40,000 ids; 3.8 times that for 160,000 | [tc-019-run1](evidence/tc-019-run1.txt) |
| TC-019 | 2 · run 3 | Passed | 7.5 ms for 40,000 ids; 2.5 times that for 160,000 | [tc-019-run3](evidence/tc-019-run3.txt) |
| TC-020 | 1 · base | Failed | Script defect, not a product one: two markdown checks of TC-004 held on the base because their expected value was empty | [tc-020-base-004-run1](evidence/tc-020-base-004-run1.txt) |
| TC-020 | 2 · base | Passed | With version 2 of that script, each check of changed text, documents and flag order fails on the base. The other scripts did so in attempt 1; TC-009 holds on the base, as a regression case | [tc-020-base-004-run2](evidence/tc-020-base-004-run2.txt), `evidence/tc-020-base-*-run1.txt` |
| TC-020 | 3 · base | Passed | Version 2 of the TC-003 script: its six checks of the code fail on the base | [tc-020-base-003-run3](evidence/tc-020-base-003-run3.txt) line 49 |

Retest scope of run 3: every case, because the fixes touch how each command reports a failure, how `init` and `hook git` write, and how git is run. On the base only the new TC-003 script ran again; neither the base nor the other scripts changed.

## Defects

Locations are those of 4db672f, before the fixes.

| ID | Case | Severity | Inputs → actual vs expected | Steps (evidence command) | Location | Base version | Status |
|---|---|---|---|---|---|---|---|
| D-1 | TC-007 | High (R-2) | `check --nope --format json` → empty stdout; expected an `E1003` document (REQ-12: "every failed `check`"; F-7). Failed 2 of 2 runs | `$ python3 -B docs/features/14-cli-error-catalog/qa/checks/tc_007_flag_order.py` | `cmd/errors.go:58` reads the parsed value of `--format`, still empty because parsing stopped at `--nope`. `docs/editor-integration.md:191` documented this behavior | Empty stdout → new | Fixed in 7605084 · retested |
| D-2 | TC-002 | Medium (R-5) | No write access to the hooks folder → `open <hooks folder>/.pre-commit.3557838198.tmp`; to the folder `init` writes to → `open ./.cdd.config.yaml.3447252817.tmp`; expected the file or its folder, as `docs/errors.md:71-72` says (F-4). Failed 2 of 2 runs | `$ python3 -B docs/features/14-cli-error-catalog/qa/checks/tc_002_denied.py` | `internal/atomicfile/atomicfile.go:17` creates the temporary file; line 19 returns its error unchanged | A temporary file name for both → new | Fixed in 5632dfc · retested |
| D-3 | TC-003 | Low (R-6) | `check --staged` and `hook git`, with a `git` that fails with `fatal: kein Git-Repository` → `cdd: git: kein Git-Repository`; expected `E2003` (rests on F-3). Failed 2 of 2 runs | `$ python3 -B docs/features/14-cli-error-catalog/qa/checks/tc_003_git_language.py` | `internal/git/git.go:90` looks for the English text `not a git repository` | The same line for both → new | Fixed in 2882dc0 (git runs with `LC_ALL=C`) · retested with script version 2 |
| D-4 | TC-017 | Low (R-8) | `docs/features/01-init/task2.md:144` quotes the old "exists; pass --force to overwrite"; `docs/features/08-git-hook/task.md:98` quotes the old `not a git repository`; `docs/errors.md:3` promises a code for every failure that you can fix, but `missing.ts` gives none (F-1, F-2) | `$ python3 -B docs/features/14-cli-error-catalog/qa/checks/tc_017_stale_sentences.py` | The three lines named on the left | Not run → new | Fixed in e663327 · retested |

## Findings outside the plan

| Finding | Probe and evidence | Proposed case (needs approval) |
|---|---|---|
| `cdd --nope check --format json`, with the bad flag before the word `check`, prints `E1003` on stderr with the hint `cdd --help`, and no document | [probe-flag-before-check-run1](evidence/probe-flag-before-check-run1.txt) | — |
| In XML, the ESC character of a file name becomes `�`; text, markdown and json show it as an escape | [tc-008-run1](evidence/tc-008-run1.txt) line 67 | — |

## Exit criteria

| Criterion | Status | Evidence |
|---|---|---|
| Every case is Passed | Met | TC-001 to TC-020, latest attempts |

## Residual risk and recommendation

- Windows was not run here → a path or permission message could differ there.
- The live reference links were not opened → a printed link could be dead until the merge.
- The IntelliJ plugin was not run → it could misread the new text.
- D-3 was retested with a stand-in, not with a translated git.

**Ready:** TC-001 to TC-020 passed and D-1 to D-4 are fixed and retested. Limits: TC-009, TC-012, TC-015 and TC-016 check that nothing moved, so their pass does not show that the change works; TC-013 and TC-014 were not run on the base. The release decision is the user's.
