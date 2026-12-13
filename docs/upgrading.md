# Upgrading a version 1 configuration

`cdd` reads only version 2 of `cdd.config.yaml`. A version 1 file, which
`cdd init` wrote up to v0.4.0, is refused with a message to run
`cdd init --force`. That command replaces the file and carries none of its
settings over, so write down what you changed before you run it.

## Steps

1. Note the settings you changed by hand: limits, per-path patterns,
   `legacy_mode`, `include`, `exclude` and `internal_coupling.packages`.
2. Run `cdd init --force` and answer the questions, or pass the same
   answers as flags (`cdd init --help`).
3. Carry your notes over with the table below, then run `cdd check --all`
   and read the uncovered list it prints.
4. If a git hook or CI job runs `cdd`, upgrade every copy at once: v0.4.0
   refuses a version 2 file.

## What maps to what

| Version 1 | Version 2 |
| --- | --- |
| `metrics.<lang>.<pattern>.code_branch` | `conditional_branch`, `switch_case`, `conditional_expression` and `loop`, each its own item. Go adds `error_check`. |
| `condition` | `logical_operator`. `??` and `?.` move to `optional_chaining`. |
| `exception_handling` | `exception_handling` |
| `internal_coupling` (the metric) | `contextual_coupling` |
| `external_coupling` | `framework_coupling` |
| `stdlib_coupling` | `stdlib_coupling` |
| `lambda` | `function_argument`: a function passed as a call argument. |
| `inheritance` | `inheritance`: only `extends` of a project class. |
| `local_variable` | `local_variable` |
| A weight such as `0.5` | Whole-number `points`. An item at `0` is counted and shown, and adds nothing. |
| Test globs in `exclude` | `tests`, measured against `test-icp-limits`. `exclude` wins over `tests`. |
| Units chosen by the analyzer | `units: {<lang>: type}` or `file`. |
| `icp-limits` | Unchanged. Limits are whole numbers, and `test-icp-limits` is new. |
| `enforcement`, `timeout`, `reporter`, `internal_coupling.packages`, `include` | Unchanged. |

The counting rules changed as well: `a && b` counts 1, and `default`
counts 1. [cdd.md](cdd.md) and [languages.md](languages.md) give the rule
of each item. The unit totals of a project therefore move. Compare a
`cdd check --all` before and after the upgrade before you tighten a limit.
