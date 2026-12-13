# Changelog

Every user-visible change to `cdd` is recorded here, in the format of
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), under versions that
follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

The `Unreleased` section is the ledger a release reads: entries under Fixed
alone call for a patch, an entry under Added, Changed or Removed calls for a
minor, and an entry marked **Breaking** calls for a major (a minor while the
major is still 0). Each entry ends with the issue or PR it came from.

## [Unreleased]

### Added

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
- [docs/upgrading.md](docs/upgrading.md) maps a version 1 configuration
  to version 2. (#55)

### Changed

- **Breaking:** the configuration has schema version 2. A version 1 file is
  refused with a message to run `cdd init --force`, and
  [docs/upgrading.md](docs/upgrading.md) maps the old settings to the new.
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
  so it gives the same verdict as a full run.
  `cdd check --agent claude` gives the same verdict as CI. (#55)

### Removed

- **Breaking:** the metric ids `code_branch`, `condition`, `lambda`,
  `internal_coupling` and `external_coupling`. (#55)
- **Breaking:** the minimum of three metrics per language. One item is
  enough. (#55)

### Fixed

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

## [0.4.0] - 2026-12-03

### Added

- Install on macOS and Linux with `brew install jonasalessi/tap/cdd`. A
  Homebrew install runs on macOS without the Gatekeeper warning that a
  browser download of the unsigned binary gets. Each release updates the
  formula. (#52)
- Install on macOS and Linux with one command and no Homebrew:
  `sh -c "$(curl -fsSL https://raw.githubusercontent.com/jonasalessi/cdd-lint/main/install.sh)"`,
  or the same with `wget` or `fetch`. The script verifies the checksum
  and installs into `~/.local/bin`. (#52)

## [0.3.0] - 2026-12-03

### Added

- Each release archive has a signed SLSA build provenance; check it with
  `gh attestation verify <archive> -R jonasalessi/cdd-lint`. A tag with a
  pre-release part, such as `v0.3.0-rc.1`, is published as a GitHub
  pre-release, and a tag that is not strict SemVer 2.0 fails the release. (#45)

### Changed

- **Breaking:** release archives drop the `v` from the version in their
  names: `cdd_0.3.0_linux_amd64.tar.gz` and `cdd_0.3.0_checksums.txt`.
  Scripts that build download URLs from the old names must change. (#45)
- **Breaking:** the entry point moved to `cmd/cdd`, so `go install` gives
  the binary `cdd`, the same name as in the release archives, in place of
  `cdd-lint`. Install with
  `go install github.com/jonasalessi/cdd-lint/cmd/cdd@latest`. (#45)
- A build that is not a release reports a SemVer version that sorts after
  the last tag, such as `v0.2.1-dev.3+gabc1234`, in place of `dev-abc1234`
  or the `git describe` output. The build date is the commit time, so two
  builds of one commit report the same version line. (#45)

### Fixed

- The Linux binaries are statically linked against musl. Before, they
  needed glibc 2.34 or newer and did not start on Debian 11, Ubuntu 20.04,
  RHEL 8 or Alpine. (#45)
- On Windows, `cdd init` writes `cdd.config.yaml` with LF line endings, the
  same as on Linux and macOS. The release built the Windows binary from a
  checkout with CRLF line endings, so the config template embedded in it
  had them too. (#46)

## [0.2.0] - 2026-10-27

### Added

- `cdd hook claude` installs a Claude Code `PostToolUse` hook into the
  project's `.claude/settings.json` (`--local` for the personal file,
  `--remove` to take it out), and `cdd check --agent claude` is what it
  runs: it reads the event on stdin, analyzes the edited file and, when a
  unit is over its limit, reports it on stderr with exit `2` so the agent
  fixes it. Agents are strategies behind a registry in
  `internal/agenthook`, one file each. (#30)

### Changed

- Building from source needs Go 1.26 or newer, raised from 1.25 because
  `golang.org/x/sync` v0.24.0, `golang.org/x/term` v0.47.0 and
  `golang.org/x/sys` v0.49.0 require it. (#34, #35)
- `?.` no longer counts as a `code_branch` in TypeScript and Kotlin.
  `docs/cdd.md` counts `if`/`else`, `switch`, ternaries and loops, and a
  `?.` only guards one access against null, so null-safe code scores
  lower. (#32)

### Fixed

- `cdd init`, `cdd hook git` and `cdd hook claude` no longer write through
  a symlink a repository plants at the scratch path next to the file they
  replace, which let a cloned repository overwrite any file the user can
  write. `cdd hook claude` also refuses a `.claude` directory that is a
  symlink. (#39)
- `cdd check --staged` no longer fails with `symlinked directory is not
  supported` when a symlink to a directory is staged; the link is skipped
  like any other file no language claims. (#29)

## [0.1.0] - 2026-09-24

### Added

- `cdd init` writes `cdd.config.yaml` for a project, interactively or with
  `--yes`, `--languages` and `--packages`, and detects the languages present.
- `cdd check` scores every code unit in Intrinsic Complexity Points and lists
  the units above their limit, with `--all`, `--explain`, comma-separated
  paths, and the `console`, `json`, `xml` and `markdown` formats.
- `cdd check --staged` analyzes the files staged in git, and `cdd hook git`
  installs or removes the pre-commit hook that runs it.
- Analyzers for Go, Java, Kotlin and TypeScript, with per-language metric
  weights, limits per path pattern, and standard-library coupling rules.
- Enforcement modes for greenfield and legacy projects, `block_on_ci`, and a
  run timeout that reports a partial result instead of hanging.
- `cdd version` prints the version, commit and build date.

### Fixed

- `reporter.outputFile` is written only inside the project: an absolute path,
  a path that leaves the configuration's directory through `..`, or a symlink
  on the way are refused, so a repository under analysis cannot make `cdd
  check` write outside itself.
- `cdd check` names a path that does not exist the way its other path errors
  do, instead of printing the raw `lstat` error. (#12)

[Unreleased]: https://github.com/jonasalessi/cdd-lint/compare/v0.4.0...HEAD
[0.4.0]: https://github.com/jonasalessi/cdd-lint/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/jonasalessi/cdd-lint/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/jonasalessi/cdd-lint/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/jonasalessi/cdd-lint/releases/tag/v0.1.0
