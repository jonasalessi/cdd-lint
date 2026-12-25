# Feature 15 — `cdd init` offers `strict_all` to a legacy project

## Goal

List all four enforcement modes on the legacy page of the interactive
`cdd init`. `strict_all` is the only mode that makes `cdd check` fail, and the
page leaves it out, so someone who answers the questions cannot get a setup
that blocks CI. Resolves issue #103.

[test-cases.md](test-cases.md) is the companion to this file: every
requirement below has numbered test cases there.

## Current state (verified 2026-12-26, `main` at b72a521)

- `legacyModeGroup` in `internal/prompt/pages.go:55-66` hard-codes three
  options: `strict_on_new_only`, `boy_scout` and `measure_only`.
- `config.LegacyModes()` (`internal/config/vocabulary.go:149,215`) has four, in
  the order `strict_all`, `strict_on_new_only`, `boy_scout`, `measure_only`.
  `--legacy-mode` accepts all of them, and `docs/cli.md:135-136` lists them for
  the page.
- An interactive run with `--project-type legacy --legacy-mode strict_all`
  writes `strict_on_new_only` without a warning: the value matches no option,
  so accepting the page picks the first one.
- `withFormDefaults` (`internal/prompt/interview.go:60-68`) starts the page on
  `strict_on_new_only` when no mode is given.
- FR-4 of [feature 01](../01-init/task2.md) names only the three modes. This
  feature supersedes that list; the rest of FR-4 stands.

## Scope

In: `internal/prompt` (`pages.go`, `options.go` and tests), `cmd/init_test.go`,
the `--legacy-mode` row of `docs/cli.md` and `releases/unreleased.md`.

Out: enforcing `strict_on_new_only` or `boy_scout`, the default legacy mode,
the greenfield rules, and a pre-selected mode under `TERM=dumb`.

## Requirements

| Id | Requirement | Where |
| --- | --- | --- |
| FR-1 | The legacy enforcement mode page offers every value of `config.LegacyModes()` in that order, the first one labelled `strict_all: every unit must comply`. Under `TERM=dumb` the options are numbered in the same order, so `strict_all` is 1 and `measure_only` moves from 3 to 4. | `internal/prompt/options.go`, `internal/prompt/pages.go` |
| FR-2 | Without `--legacy-mode`, the page of a full terminal starts on `strict_on_new_only`. | `internal/prompt/interview.go` (unchanged) |
| FR-3 | With `--legacy-mode strict_all`, the page of a full terminal starts on `strict_all`, and accepting it keeps that mode. | `internal/prompt/pages.go` |

The page under `TERM=dumb` has no pre-selection, so FR-2 and FR-3 do not apply
to it.
