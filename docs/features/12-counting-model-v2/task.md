# Feature 12 — Counting model v2

## Goal

Count ICP per unit of design, with one fixed rule per item and language,
and report what the configured items do not cover. The design decisions
are in [Design decisions](#design-decisions).

Before this feature, `cdd` gave other units, other counts and another
verdict than a count by hand on the same code. Each top-level function was its
own unit, module-level code was in no unit, imported functions counted as
coupling, same-package types did not, `a && b` was 2, `default` was free,
and there was no at-limit status and no list of uncovered constructs. Our
VS Code extension passed `cdd check` with 0 violations. With the same
points and the new unit rule, 17 units were over the limit.

Nobody uses cdd-lint yet, so this feature ships as one breaking release,
with no compatibility mode. [docs/upgrading.md](../../upgrading.md) maps a
version 1 configuration to version 2.

[test-cases.md](test-cases.md) lists the acceptance cases. The user stories
`US-n` are those of the spec; each test names the stories that it covers.

## Source of truth

- Every counting rule comes from the rules in
  [docs/cdd.md](../../cdd.md#how-to-count), the family table or the
  template of the language. Kotlin uses the Java defaults.
- "When in doubt, do not count" applies to every analyzer. A construct
  that an analyzer cannot classify for certain is a doubt: it is reported
  and never counted. A doubt names the item the construct counts as now,
  if any, and the item it would count as. It is listed only when that
  item is configured for the unit's file and the two give the unit
  different points.

## FR-1 — Units (US-1 to US-14)

- Each language has a required unit setting, `units.<language>`: `type`
  or `file`.
- `type`: a unit is a top-level type (class, interface, enum, record,
  annotation, object, type alias, struct, named type) with all its
  members. Nested, anonymous and local types belong to it.
- Code outside types forms one unit per file, `<file> (outside types)`:
  free functions, Kotlin extension functions, top-level statements, and
  module-level constants and variables. A type declared inside a free
  function belongs to it. A file without such code has no such unit.
- `file`: each file is one unit, named by its path.
- A type declared in more than one file of one directory, such as Go
  build-tag twins, is one unit, owned by the first declaration file.
- Go methods attach to their type across the files of the package. A
  method in a file of the other side, or in an excluded file, does not
  attach. A method of the other side counts in the `(outside types)` unit
  of its own file, with its type as coupling.
- A unit is a test unit when its declaration file matches `tests`.
- A unit lists all its files, the declaration file first, and each
  occurrence names its file.
- A unit name is qualified by package or module only when two units share
  a name.

## FR-2 — Two-phase analysis and narrowed runs (US-87 to US-89)

- The analyzer contract has two steps in the language package: `Collect`
  per file, in parallel, and `Resolve` per file with the project table.
- The core builds the project table (scope, name, kind, file), attaches
  members across files, scores, applies limits, sets side and status, and
  aggregates the uncovered list. It knows no language.
- With paths, `--staged` or `--agent`, the files in scope get a full
  `Collect`. Every other claimed file gets a declaration-only `Collect`,
  also in a full run when `exclude` or `include` leaves it out: such a
  file is part of the project and its types are project types, but it is
  never measured.
  An out-of-scope file that holds a member of a unit in scope gets a full
  `Collect`.
- The report lists every unit with code in a file in scope, and only these
  units, each counted whole. The timeout applies to the whole run,
  `Resolve` included.
- `cdd check --agent claude` gives the same verdict as CI.

## FR-3 — Coupling (US-48 to US-60)

- `contextual_coupling` counts 1 per distinct project type that the unit
  names, in any position. Project functions, constants and modules are
  not coupling.
- **TypeScript:** an import is internal when its path is relative,
  matches a `paths` entry or base URL of `tsconfig.json`, of the files its
  relative `extends` names or (`paths` only) of the configs it references,
  or starts with a configured prefix. Resolution tries the TypeScript
  extensions, the declaration files and index files, and follows
  re-exports; a project `export *` wins over a package one. A member of a
  namespace import or of `export * as ns` names its type.
- **Java and Kotlin:** a simple name resolves in this order: the unit and
  its nested types, single-type imports, the same package, on-demand
  imports, the default imports of the language. An inline fully qualified
  name counts when it names a project type. The table records nested
  types, so an on-demand import of nested types resolves, and an import
  of a member (`import a.Rates.rate`, a Java static import) adds no
  coupling to its owner.
- **Go:** an unqualified name resolves in the package scope; a qualified
  name through its import path inside the module. An import without an
  alias binds the package clause name. Embedding counts. A receiver of
  the unit's own type does not.
- **All:** a local, a parameter or a field is not a type reference. The
  unit and its nested types do not count. In `file` mode, a type of the
  same file is part of the unit. A static member or an enum constant names
  its type. `--explain` reports the first reference to each type.
- Standard-library and third-party types feed only the optional items
  `stdlib_coupling` and `framework_coupling`.
- An internal import that does not resolve is a doubt.

## FR-4 — Counting (US-15 to US-47)

The old metric ids (`code_branch`, `condition`, `lambda`,
`internal_coupling`, `external_coupling`) are removed. Each item below
implements one construct family. "Does not count" is part of the rule, and the
uncovered list uses it too.

| Item | Counts 1 per occurrence | Does not count |
| --- | --- | --- |
| `conditional_branch` | `if`, each `else if`, the final `else`; a Kotlin `if` expression | ternary; `switch`; in Go, an `if` that `error_check` counts |
| `switch_case` | each `case` keyword and `default` (Go: type switch and `select` too); each Kotlin `when` arm, `else` included | — |
| `conditional_expression` | each ternary, JSX included | — |
| `loop` | each loop of the language | higher-order iteration calls |
| `nested_loop` | one more for each loop inside another loop of the same function | a loop in a lambda inside a loop (a doubt) |
| `logical_operator` | each `&&` and `\|\|` | `!`; bitwise; `??`, `?.`, Elvis; `&&=`, `\|\|=` are doubts |
| `optional_chaining` | TypeScript `?.`, `??`, `??=`; Kotlin `?.`, `?:` | — |
| `exception_handling` | `try` (with resources too), each `catch` (multi-catch is 1), `finally` | `throw`, `throws`, Promise `.catch()` |
| `error_check` | a Go `if` without `else`, condition only an error `!= nil` (short assignment allowed), body one `return` | any other `if` about an error |
| `contextual_coupling` | each distinct project type named | see FR-3 |
| `function_argument` | each function passed as a call argument, a provable function name included (a function-typed parameter or local, a method value) | JSX props; the target of `go` and `defer`; a function that is not an argument |
| `inheritance` | each `extends` of a project class; Kotlin: a class supertype that the project table knows as a class, with or without a constructor call | `implements`; interface `extends`; embedding; library classes; anonymous classes |
| `framework_coupling` | each distinct framework or third-party type | — |
| `stdlib_coupling` | each distinct standard-library type | — |
| `local_variable` | locals and fields | — |

- In Go, `conditional_branch` excludes an error check only when
  `error_check` is configured for the unit's file, whatever its
  `applies_to`.
- A construct that two items describe counts in both.
- Comments, string literals and import lines never count. The code in a
  template-literal substitution counts.
- Doubts, never counted: `&&=` and `||=`; a name argument that the
  analyzer cannot prove is a function; an unresolved internal import; a
  loop in a function or lambda that a loop encloses; in Go, an `if` with
  the error-check shape on a name that cannot be proven an error, which
  counts as a `conditional_branch`.

## FR-5 — Configuration schema v2 (US-61 to US-71, US-76)

- `version: 2`. Version 1 is an error that says to run `cdd init` again.
- `units`: per language, `type` or `file`, required.
- `items` replaces `metrics`: per language and path pattern, item id →
  points, or item id → `{points, applies_to}`. Points are integers ≥ 0.
  `applies_to` is `production`, `test` or `both` (default).
- `icp-limits` is unchanged. `test-icp-limits` is new and optional; without
  it, `icp-limits` applies to tests.
- `tests`: a top-level glob list. A file that `exclude` and `tests` both
  match is excluded.
- The last matching pattern wins and merges over the earlier ones.
- Errors: an unknown, missing or duplicate key; points below 0; a limit
  below 1; an item that the language does not support; a language with no
  item; `test-icp-limits` or a side-only `applies_to` without `tests`. One
  item is enough.
- One configuration per run. A root run warns once per nested
  `cdd.config.yaml` in a directory that is not excluded.

## FR-6 — Defaults written by `cdd init` (US-59, US-72 to US-75)

| Language | Unit | Limit | Test limit | Tests | Exclude | Items (1 point unless shown) |
| --- | --- | --- | --- | --- | --- | --- |
| TypeScript | `file` | 7 | 10 | `**/*.test.ts`, `**/*.test.tsx`, `**/*.spec.ts`, `**/*.spec.tsx`, `**/*.test.mts`, `**/*.spec.mts`, `**/*.test.cts`, `**/*.spec.cts`, `**/__tests__/**` | `**/node_modules/**`, `**/dist/**`, `**/*.d.ts`, `**/*.d.mts`, `**/*.d.cts`, `**/generated/**` | conditional_branch, switch_case, conditional_expression, loop, exception_handling, logical_operator, optional_chaining (0), contextual_coupling, function_argument (production), inheritance |
| Java | `type` | 7 | 10 | `**/src/test/**` | `**/src/main/java/**/config/**`, `**/src/main/java/**/dto/**`, `**/generated/**`, `**/build/**`, `**/target/**` | conditional_branch, switch_case, conditional_expression, loop, nested_loop, exception_handling, logical_operator, contextual_coupling, function_argument, inheritance |
| Go | `type` | 7 | 10 | `**/*_test.go` | `**/vendor/**`, `**/*.pb.go`, `**/*_gen.go` | conditional_branch, error_check, switch_case, loop, logical_operator, contextual_coupling, function_argument |
| Kotlin | `type` | 7 | 10 | `**/src/test/**` | `**/build/**`, `**/target/**` | conditional_branch, switch_case, loop, nested_loop, exception_handling, logical_operator, contextual_coupling, function_argument, inheritance; optional_chaining at 0 |

- A mixed project gets one section per language. `tests` and `exclude`
  hold a glob that every selected language lists as it is. A glob that
  only some list is written once per extension of those languages, such
  as `**/src/test/**/*.java`, unless it already ends in one of them.
- The greenfield default limit is 7, in the band 7–14. The legacy default
  (25) and band (20–40) do not change. A legacy project gets no
  `test-icp-limits`.
- `init` flags: `--items` and `--points id=N` replace `--metrics` and
  `--weight`.

## FR-7 — Report (US-77 to US-86)

- A unit has: name, kind (the declaration kind, `outside_types` or
  `file`), files, line and column, side, limit, an integer total, status
  (`violation` when total > limit, `at_limit` when equal, `ok`), the item
  breakdown (id, count, points, subtotal) and, with `--explain`, the
  occurrences (item, file, span, count, points).
- A unit is listed under its declaration file.
- A run has an `uncovered` list: one entry per construct, with count, one
  example, reason (`not_covered` or `doubt`) and, for a doubt, the
  question. It counts every unit. The summary counts at-limit units too.
- Console and Markdown show violations, then at-limit units, worst first,
  then the uncovered list. JSON and XML carry all fields.
- Exit codes do not change. `at_limit` never fails a run, and `--agent`
  exits 2 only for a violation.

## Design decisions

- One configuration per run, with per-path patterns.
- Kotlin gets the Java defaults, test globs and test limit, with `optional_chaining` at 0.
- `framework_coupling`, `stdlib_coupling` and `local_variable` stay as
  optional items, off by default.
- A fixed vocabulary replaces free-text descriptions.
- Vendored code under `vendor` or `third_party` is never read. `build`,
  `target`, `out` and `dist` are skipped beside a build manifest only.

## Out of scope

The VS Code and IntelliJ plugins, a configuration per directory, new
languages, run-time item descriptions, hotspots and
extraction suggestions, coupling between units, type checking, `Result`
and `Either` detection, and a cache across runs.
