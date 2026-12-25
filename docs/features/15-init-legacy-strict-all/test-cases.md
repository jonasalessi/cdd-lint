# Feature 15 — `cdd init` offers `strict_all` to a legacy project: Test Cases

Companion to [task.md](task.md). Every case is a checked-in test that passes.
**Unit** tests run the form in-process on scripted keys; **integration** tests
run `cdd` at the CLI boundary.

## FR-1 — Every mode is offered

| Id | Kind | Input | Expected |
| --- | --- | --- | --- |
| TC-M1 | unit | `internal/prompt/init_form_test.go`: the options of the page | The values equal `config.LegacyModes()`, in order, and each label is the mode followed by its rule. |
| TC-M2 | unit | `internal/prompt/interview_test.go`: a `TERM=dumb` run that answers `1` on the page | The answer is `strict_all`. |
| TC-M3 | unit | `internal/prompt/interview_test.go`: a `TERM=dumb` run that answers `4` on the page | The answer is `measure_only`. |

## FR-2 — The default stays `strict_on_new_only`

| Id | Kind | Input | Expected |
| --- | --- | --- | --- |
| TC-M4 | unit | `internal/prompt/interview_test.go`: legacy project, no mode given, enter on every page | The answer is `strict_on_new_only`. |

## FR-3 — `--legacy-mode strict_all` is kept

| Id | Kind | Input | Expected |
| --- | --- | --- | --- |
| TC-M5 | unit | `internal/prompt/interview_test.go`: legacy project, `strict_all` given, enter on every page | The answer is `strict_all`. |
| TC-M6 | integration | `cmd/init_test.go`: `cdd init --yes --project-type legacy --legacy-mode strict_all` | The file holds `legacy_mode: strict_all` and `block_on_ci: true`. |
