# Feature 13 — TypeScript counts `&&=` and `||=` as `logical_operator`

## Goal

Count TypeScript's short-circuit logical assignment operators `&&=` and `||=`
as `logical_operator` (1 occurrence each) instead of scoring 0 ICP and raising
a `logical_assignment` doubt. The expanded forms `a.x = a.x && b` and
`a.y = a.y || b` already count 1 `logical_operator`; counting the shorthand
forms the same way removes the inconsistency and resolves issue #96.

[test-cases.md](test-cases.md) is the companion to this file: every
requirement below has numbered test cases there.

## Current state (verified 2026-12-25, `main` at e035346)

- `internal/analyze/typescript/handlers.go:27-28` dispatches
  `kindTokenAndAssign` (`&&=`) and `kindTokenOrAssign` (`||=`) to
  `c.operators.logicalAssignment`.
- `internal/analyze/typescript/operators.go:32-35` calls
  `o.ledger.doubt(logicalAssignment, treesitter.SpanOf(n))`
  (`internal/analyze/typescript/doubts.go:30-35`), counting 0
  `logical_operator`.
- `internal/analyze/typescript/spec.go:88-91` already lists
  `config.ConstructLogicalAssignment` under
  `covers()[config.ItemLogicalOperator]`; line 116 describes
  `ItemLogicalOperator` as
  `"each && and ||; not !, ?? or ?.; &&= and ||= are doubts"`.
- `cmd/testdata/golden/greenfield-typescript.yaml:63` embeds that description
  comment.
- `docs/cdd.md:117`, `docs/cli.md:198,415`, `docs/languages.md:75,185,192`,
  and `docs/editor-integration.md:79-81,145` document `&&=` and `||=` as a
  `logical_assignment` doubt.

## Scope

In: `internal/analyze/typescript` (`operators.go`, `doubts.go`, `spec.go` and
unit tests), CLI acceptance tests (`cmd/acceptance_counting_ts_test.go`,
`cmd/acceptance_typescript_fixes_test.go`),
`cmd/testdata/golden/greenfield-typescript.yaml`, user documentation
(`docs/cdd.md`, `docs/cli.md`, `docs/languages.md`,
`docs/editor-integration.md`), and `releases/unreleased.md`.

Out: `??=` (stays in `optional_chaining`), Java/Kotlin/Go (which have no
`&&=` or `||=`), `config.ConstructLogicalAssignment` in
`internal/config/vocabulary.go`, synthetic report fixtures and golden files
(`internal/analyze/uncovered_test.go`, `internal/report/*`), and historical
records (`docs/features/12-counting-model-v2/task.md`, `releases/v0.5.0.md`).

## Requirements

| Id | Requirement | Where |
| --- | --- | --- |
| FR-1 | Count each TypeScript `&&=` and `||=` token as 1 `logical_operator` at its token span, sighting `logical_assignment` (covered when `logical_operator` is configured; reported `not_covered` when `logical_operator` is omitted). | `internal/analyze/typescript/operators.go` |
| FR-2 | Stop raising the `logical_assignment` doubt in TypeScript and remove its doubt definition. | `internal/analyze/typescript/operators.go`, `internal/analyze/typescript/doubts.go` |
| FR-3 | Update `descriptions()[config.ItemLogicalOperator]` to `"each &&, ||, &&= and ||=; not !, ?? or ?."`, regenerate `cmd/testdata/golden/greenfield-typescript.yaml`, update user docs (`docs/cdd.md`, `docs/cli.md`, `docs/languages.md`, `docs/editor-integration.md`), and add one `Changed` line to `releases/unreleased.md` noting that TypeScript units using `&&=` or `||=` can score higher and exceed their ICP limit. | `internal/analyze/typescript/spec.go`, `cmd/testdata/golden/greenfield-typescript.yaml`, `docs/`, `releases/unreleased.md` |
