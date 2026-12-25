# Feature 13 — TypeScript counts `&&=` and `||=` as `logical_operator`: Test Cases

Companion to [task.md](task.md). Every case is a checked-in test that passes.
**Unit** tests run the analyzer in-process; **integration** tests run `cdd` at
the CLI boundary.

## FR-1 — Count `&&=` and `||=` as `logical_operator`

| Id | Kind | Input | Expected |
| --- | --- | --- | --- |
| TC-L1 | unit | `internal/analyze/typescript/operators_test.go`: `o.a &&= b; o.a ||= b;` with `logical_operator` configured | `logical_operator` count is 2; two occurrences have spans covering `&&=` and `||=`; no `logical_assignment` entry in `Uncovered`. |
| TC-L2 | unit | `internal/analyze/typescript/operators_test.go`: `o.a &&= b; o.a ||= b;` with `logical_operator` omitted from config | `logical_operator` count is 0; `Uncovered` lists `logical_assignment` with `reason = not_covered` and `count = 2`. |
| TC-L3 | integration | `cmd/acceptance_counting_ts_test.go`: `cdd check --all --explain` (JSON and console) on `o.a &&= b; o.a ||= b;` | `logical_operator` count is 2, `--explain` reports the token spans of `&&=` and `||=`, and no `logical_assignment` doubt appears. |

## FR-2 — Remove `logical_assignment` doubt

| Id | Kind | Input | Expected |
| --- | --- | --- | --- |
| TC-L4 | unit | `internal/analyze/typescript/doubts_test.go`: `TestEveryDoubtNamesTheItemItWouldCountAs` | Only `unresolved_import`, `function_argument`, and `nested_loop` are raised as doubts; `&&=` and `||=` raise no doubt. |
| TC-L5 | integration | `cmd/acceptance_typescript_fixes_test.go`: `TestAcceptanceTypeScriptDoubtIsListedOnlyWhenItsItemIsConfigured` | Only live TypeScript doubts (`unresolved_import`, `function_argument`, `nested_loop`) are listed when their item is configured; `logical_assignment` is never reported as a doubt. |

## FR-3 — Spec description, golden config, and docs

| Id | Kind | Input | Expected |
| --- | --- | --- | --- |
| TC-L6 | unit | `internal/analyze/typescript/spec_test.go`: TypeScript `Spec()` | `Spec().Description(config.ItemLogicalOperator)` is `"each &&, ||, &&= and ||=; not !, ?? or ?."` and `ItemLogicalOperator` covers `ConstructLogicalAssignment`. |
| TC-L7 | integration | `cmd/init_test.go`: `TestInitTypeScriptMatchesGolden` | `cdd init --yes --languages typescript` matches `cmd/testdata/golden/greenfield-typescript.yaml`, with only the `logical_operator` comment changed. |
