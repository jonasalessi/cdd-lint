# Unreleased

## Added

- A unit with an ICP equal to its limit has the status `at_limit`. It is
  listed with the violations and never fails the run. (#55)
- The report lists the constructs that appear in the code and that no
  configured item covers (`not_covered`), and the constructs that the
  analyzer could not classify (`doubt`), each with a count, one example
  and, for a doubt, a question. A doubt is never counted, and it is
  listed only when its answer could change the ICP of its unit: when the
  item it would count as is configured and gives other points than the
  item it counts as now. A loop in a function or lambda that a loop
  encloses is a `nested_loop` doubt. (#55)
- Test units are measured against `test-icp-limits`, or against
  `icp-limits` when it is not set, in place of being excluded. The new
  `tests` key holds the test globs, and `exclude` wins over it. (#55)
- An item can apply to one side only:
  `function_argument: {points: 1, applies_to: production}`. (#55)
- New items `conditional_branch`, `switch_case`, `conditional_expression`,
  `loop`, `nested_loop`, `logical_operator`, `optional_chaining`,
  `error_check` (Go), `contextual_coupling`, `function_argument` and
  `framework_coupling`. (#55)
- A root run warns once about each `cdd.config.yaml` in a subdirectory
  that `exclude` does not cover, and ignores it. (#55)
- Each unit in the report carries its kind, its files, its side, its limit
  and its status, and each occurrence carries its file. (#55)
- TypeScript follows a relative `extends` in `tsconfig.json` and reads the
  `paths` of the configs that `references` names, so `@/x` imports of Vite
  and Angular projects are project imports. Imports also resolve to
  `.d.ts`, `.d.mts` and `.d.cts` files. (#55)
- [docs/upgrading.md](../docs/upgrading.md) maps a version 1 configuration
  to version 2. (#55)

## Changed

- **Breaking:** the configuration has schema version 2. A version 1 file is
  refused with a message to run `cdd init --force`, and
  [docs/upgrading.md](../docs/upgrading.md) maps the old settings to the new.
  (#55)
- **Breaking:** each language has a required `units` setting, `type` or
  `file`. With `type`, a unit is a top-level type with all its members,
  also members in other files, such as Go methods. All code outside types
  in a file is one unit, `<file> (outside types)`, module-level constants,
  variables and statements included. A top-level function is no longer a
  unit by itself. (#55)
- **Breaking:** `items` replaces `metrics`. Each construct is its own item,
  with whole-number points of 0 or more. Float weights are refused. (#55)
- **Breaking:** new counting rules: `a && b` is 1,
  `default` counts 1, Java `case A: case B:` is 2, `??` and `?.` count
  only in `optional_chaining`, `&&=` and `||=` are doubts, and a Go
  `if err != nil { return err }` is an `error_check` when that item is
  configured. (#55)
- **Breaking:** `contextual_coupling` counts 1 per distinct project type
  that the unit names. Same-package types count without an import, Java
  and Kotlin types count across the two languages, an inline fully
  qualified Java name counts, and project functions and constants are not
  coupling. (#55)
- **Breaking:** `function_argument` counts a function passed as a call
  argument at the call site, also a name that provably holds a function:
  in Go, a function-typed parameter or local, a value of a named function
  type and a method value on a project type of any package.
  A lambda that is not an argument, a JSX prop and the target of Go `go`
  and `defer` do not count. (#55)
- **Breaking:** `inheritance` counts only `extends` of a project class,
  in Kotlin also a project class supertype written without a constructor
  call. `implements`, interface `extends`, Go embedding and anonymous
  classes do not count. (#55)
- **Breaking:** `cdd init` writes a new template for each language. The
  greenfield default limit is 7 in place of 10, and the test limit is 10.
  Test files are no longer excluded. Java excludes
  `**/src/main/java/**/config/**` and `**/src/main/java/**/dto/**`. In a
  mixed project, a test or exclude glob that only some languages list is
  written once per extension of those languages, such as
  `**/src/test/**/*.java`. (#55)
- A file that `exclude` matches or `include` leaves out stays part of the
  project: its types are project types in every run, but it is never
  measured and never warns. (#55)
- `third_party` directories are never analyzed, like `vendor` and
  `node_modules`. (#55)
- **Breaking:** `cdd init --items` and `--points id=N` replace `--metrics`
  and `--weight id=value`. (#55)
- **Breaking:** the JSON and XML reports have version 2 of the editor
  contract: integer totals, an `items` breakdown with points and
  subtotals, occurrences with `item`, `path` and `points`, a `status` per
  unit, an `uncovered` list and `at_limit` in the summary. The console
  report shows violations, then units at their limit, then the uncovered
  list. (#55)
- A run on some files reports every unit that has code in those files,
  counted whole, and lists the uncovered constructs of those units only,
  so it gives the same verdict as a full run. (#55)
- The release notes moved from `CHANGELOG.md` to one file per version in
  `releases/`, such as `releases/v0.4.0.md`. Each release archive ships
  that folder in place of `CHANGELOG.md`, and also `docs/cli.md`. (#55)
- A measured file larger than 16 MiB, which was analyzed before, fails
  the run with exit 1. (#62)
- A root `tsconfig.json` that is not a regular file, or is larger than
  16 MiB, fails `cdd init`, and `cdd check` when `auto_detect` is on, like
  one that cannot be read. (#66)

## Removed

- **Breaking:** the metric ids `code_branch`, `condition`, `lambda`,
  `internal_coupling` and `external_coupling`. (#55)
- **Breaking:** the minimum of three metrics per language. One item is
  enough. (#55)
- **Breaking:** `cdd hook claude` and `cdd check --agent`. A coding agent
  now runs `cdd check` because its project context asks it to; the
  instruction to add is in `docs/cli.md`, section "Coding agents". Before
  upgrading, run `cdd hook claude --remove`, or delete the
  `cdd check --agent claude` entry from `.claude/settings.json`: the new
  version rejects that flag on every edit. (#55)

## Fixed

- A run whose timeout elapses while a TypeScript, Java or Kotlin file is
  being parsed reports what it measured and exits 2. Before, it could
  stop with exit 1 and no report, naming the file being parsed. (#55)
- A decimal ICP limit such as `1.9` is refused, the way decimal points
  are, instead of being cut to `1`. (#55)
- `build`, `target`, `out` and `dist` directories are skipped only beside
  a build manifest such as `pom.xml`, `build.gradle` or `package.json`, so
  a Go package `internal/build` or a Java package `com/acme/build` is
  measured. (#55)
- A type declared in several files of one directory, such as Go
  build-tag twins, is one unit, and its methods join it. (#55)
- A deadline that passes while files are being resolved also ends the run
  with a partial report and exit 2. (#55)
- TypeScript coupling follows `export default` of an import and the
  members of `export * as ns`, prefers a project `export *` over a package
  one, and lets a type win over a value of the same name exported by
  another module. (#55)
- An unaliased Go import of a project package binds its package clause
  name, not the last segment of its path. (#55)
- A Kotlin file with a class body that closes on the line of its last
  member, such as `interface Repo { fun save(i: Invoice) }`, is measured.
  Before, the whole file was skipped with a syntax error, and a violation
  in it could pass unseen. (#55)
- A syntax-error warning gives the position of the first error, not
  `1:1`. (#55)
- A Kotlin import of a member (`import a.Rates.rate`, `import a.Plan.GOLD`)
  adds no coupling to its owner type, and an on-demand import of nested
  types (`import a.Outer.*`) resolves in Java and Kotlin. (#55)
- A Java lambda or method reference inside parentheses or a cast counts
  as a function argument. (#55)
- `cdd check` and `cdd init` read only regular files of at most 16 MiB,
  also through a symlink. A configuration file or a measured file that is
  a directory, a device or a named pipe is an error with exit 1, as is a
  configuration file larger than 16 MiB; any other such file, such as an
  excluded file or a `go.mod`, is passed over. (#62)
- Each configuration that a `tsconfig.json` extends or references is read
  only when it is a regular file of at most 16 MiB; any other adds
  nothing. (#66)
- The files one `tsconfig.json` leads to through `extends` and
  `references` are read up to 16 MiB together and keep at most 10,000
  `paths` entries. A file past the byte bound adds nothing, one past the
  entry bound adds no `paths`, and a file that several names lead to,
  symlinks included, is read once. (#68)
- Resolving a TypeScript import no longer tries every `paths` entry and
  internal prefix, and stops at the deadline between imports. `cdd init`
  drops repeated package prefixes in one pass. (#68)
- When the timeout elapses while files are being parsed, the files already
  parsed are resolved for up to a tenth of the timeout more, and the
  partial report includes those resolved in that time. (#65)
