# CDD CLI: Cognitive-Driven Development Analyzer

[![CI](https://github.com/jonasalessi/cdd-lint/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/jonasalessi/cdd-lint/actions/workflows/ci.yml)
[![Coverage](https://codecov.io/gh/jonasalessi/cdd-lint/graph/badge.svg)](https://codecov.io/gh/jonasalessi/cdd-lint)
[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](https://opensource.org/licenses/Apache-2.0)

`cdd` measures how much of your code a reader has to hold in their head at
once. It scores every code unit in Intrinsic Complexity Points (ICPs) and
flags the ones above the limit your team picked.

CDD is based on Cognitive Load Theory: human working memory holds only a
handful of items at a time, roughly seven, plus or minus two. Every
construct a reader must track while reading a unit spends part of that
budget, so CDD bounds each unit to what fits in one head. [docs/cdd.md](docs/cdd.md)
lays out the theory in full.

> The method comes from a 2020 ICSME paper:
>
> Tavares de Souza, A. L. O., Costa Pinto, V. H. S. 2020.
> Toward a Definition of Cognitive-Driven Development. 2020 IEEE
> International Conference on Software Maintenance and Evolution (ICSME),
> pp. 776-778. https://doi.org/10.1109/ICSME46990.2020.00087

## What CDD measures

Every `if`, `case`, loop, `&&`, `catch`, function passed as an argument and
type of the project that a unit names adds points to that unit. The team
picks which of these items count and how many points each one costs. Then
the team sets one limit. A unit over the limit fails the way a compile
error fails, and someone refactors it before it merges. A unit equal to the
limit is "at limit": it passes, and the report shows it.

The counting rules are in [docs/cdd.md](docs/cdd.md#how-to-count).
`cdd init` writes a template for each language. The default limit is 7 for a new project and 10 for tests.
Legacy code starts higher, between 20 and 40, and comes down as the code
improves.

## Installation

On macOS and Linux, install the prebuilt binary with
[Homebrew](https://brew.sh):

```sh
brew install jonasalessi/tap/cdd
```

Upgrade it with `brew upgrade cdd`.

Or run the install script. It downloads the binary for your system,
verifies its checksum and puts it in `~/.local/bin`. Use the command for
the download tool you have:

```sh
sh -c "$(curl -fsSL https://raw.githubusercontent.com/jonasalessi/cdd-lint/main/install.sh)"
sh -c "$(wget -qO- https://raw.githubusercontent.com/jonasalessi/cdd-lint/main/install.sh)"
sh -c "$(fetch -o - https://raw.githubusercontent.com/jonasalessi/cdd-lint/main/install.sh)"
```

Run it again to upgrade. Set `CDD_VERSION=v0.3.0` to install one version,
and `CDD_INSTALL_DIR` to install into another folder.

Or build it with Go:

```sh
go install github.com/jonasalessi/cdd-lint/cmd/cdd@latest
```

That build needs Go 1.26 or newer and a C compiler. The TypeScript, Kotlin
and Java analyzers embed Tree-sitter through cgo, so you need
`CGO_ENABLED=1` and a working toolchain:

| Platform | Toolchain |
| --- | --- |
| macOS | clang, from the Xcode command line tools: `xcode-select --install` |
| Debian / Ubuntu | gcc, from the `build-essential` package |
| Windows | gcc, from MSYS2 or MinGW-w64 |

Or from a clone:

```sh
make build      # writes bin/cdd with version, commit and date injected
./bin/cdd version
```

Each [release](https://github.com/jonasalessi/cdd-lint/releases) also ships
a prebuilt archive for Linux, macOS and Windows with a SHA-256 checksum
file, and [CHANGELOG.md](CHANGELOG.md) lists what changed in it. Archives
are named `cdd_<version>_<os>_<arch>`, for example
`cdd_0.3.0_linux_amd64.tar.gz`. The Linux binaries are statically linked,
so they run on any distribution, glibc or musl. Each archive has a signed
build provenance; check that GitHub Actions built it from this repository
with:

```sh
gh attestation verify cdd_0.3.0_linux_amd64.tar.gz -R jonasalessi/cdd-lint
```

**macOS: "Apple could not verify “cdd” is free of malware"**

If macOS shows this message when you run `cdd`, run this command in the
folder that contains `cdd`, then run `cdd` again:

```sh
xattr -d com.apple.quarantine ./cdd
```

macOS shows the message because the binary is not signed with an Apple
Developer ID, and the browser marked the downloaded file. To avoid the
message, install with Homebrew or the install script, or download with
`curl`, `wget` or `gh release download`. These do not mark the file.

## Usage

Every command reads `cdd.config.yaml` from the working directory. Pass
`--config path/to/file.yaml` when it lives somewhere else.

```sh
cdd --help      # the command list
cdd version     # version, plus commit and date when the build has them
cdd init        # Initialize the configuration
cdd check       # Measure the project against the configuration
cdd hook git    # Install a pre-commit hook that checks what is staged
cdd hook claude # Install a Claude Code hook that checks every file the agent edits
```

### cdd init

`init` writes the configuration file, so a project starts here. It does the
first two steps of CDD: agree on the items that count as ICPs, and agree on
the limit. Each language starts from its template: its unit setting,
items, test globs, test limit and excludes. A mixed
project gets one section per language. In `tests` and `exclude`, a glob
that only some of the languages list is narrowed to their extensions, so
Java's `**/src/test/**` does not make TypeScript files tests.

With no flags, `init` asks one question at a time:

1. Which languages to configure. `cdd` scans the project first and selects
   the languages it finds, so usually you press enter.
2. Greenfield or legacy. Greenfield keeps the limit strict from the first
   commit. Its default is 7, in a band of 7 to 14, and tests get a limit of
   10. Legacy measures the code that exists. Its default is 25, in a band of
   20 to 40, and the same limit applies to tests.
3. For legacy only, the enforcement mode: `strict_all`,
   `strict_on_new_only`, `boy_scout` or `measure_only`.
4. The limit. A value outside the band prints a warning and is accepted,
   so a team that wants 6 can pick 6.
5. Which items to count, once for each language. `init` offers only the
   items that the language supports, and selects the items of its template.
6. Which package prefixes are internal to the project, and whether to
   exclude generated code and build output.

The answers become commented YAML that explains every key, with the rule
of each item next to it. [cdd.config.yaml](cdd.config.yaml) is the file
that this repository uses on itself.

#### Without the questions

Every answer is also a flag. `--yes` skips the questions and uses the
defaults for the rest. Use it in CI or in a setup script.

```sh
cdd init --yes \
  --languages go,typescript \
  --project-type legacy \
  --legacy-mode strict_on_new_only \
  --limit 25 \
  --items conditional_branch,switch_case,loop,logical_operator,contextual_coupling \
  --points contextual_coupling=2
```

| Flag | What it sets |
| --- | --- |
| `--languages` | Languages to configure: `go`, `java`, `kotlin`, `typescript`. |
| `--project-type` | `greenfield` or `legacy`. |
| `--legacy-mode` | Enforcement mode, legacy projects only. |
| `--limit` | ICP limit for every language. `0` takes the default of the project type: 7 for greenfield, 25 for legacy. |
| `--items` | Item ids to count in place of the template items. Each language keeps the ids that it supports; a language left with no item is an error. |
| `--points id=N` | Points of one selected item, a whole number of 0 or more. Repeat the flag, or separate the pairs with commas. |
| `--packages` | Package prefixes that are internal to the project. |
| `--no-default-excludes` | Writes an empty `exclude` list, so generated code is analyzed. Directories named `.git`, `node_modules`, `vendor` or `third_party` are never analyzed, nor are `build`, `target`, `out` or `dist` beside a build manifest (`pom.xml`, `build.gradle`, `package.json`, ...). |
| `--timeout` | Analysis budget written to the file. Default `5m`. |
| `--scan-timeout` | Budget for detecting languages and packages. Default `4s`. |
| `--force` | Overwrites an existing configuration file. |
| `--output` | Writes the file here instead of the path in `--config`. |
| `--yes` | Skips every question. |

`init` never overwrites a `cdd.config.yaml` by accident. In a terminal it
asks first. With `--yes` or in CI it fails with `cdd.config.yaml exists;
pass --force to overwrite`. Pass `--force` to overwrite without a question.

#### The item vocabulary

Each item is one construct of the method, with its own whole-number points
per occurrence. The table gives the default that `cdd init` writes for each
language: a number is the points, `off` means that the language supports
the item but the template does not write it, and `—` means that the
language does not support it. A configuration that sets an unsupported
item is invalid.

| Item id | Counts 1 per occurrence | TypeScript | Java | Kotlin | Go |
| --- | --- | --- | --- | --- | --- |
| `conditional_branch` | Each `if`, each `else if` and the final `else`, so if-else is 2. A Kotlin `if` expression too. Not the ternary, not `switch`. | 1 | 1 | 1 | 1 |
| `switch_case` | Each `case` keyword and each `default`; each Kotlin `when` arm, `else` included. Java `case A, B ->` is 1, `case A: case B:` is 2. | 1 | 1 | 1 | 1 |
| `conditional_expression` | Each ternary operator, JSX included. | 1 | 1 | — | — |
| `loop` | Each loop of the language: `for` in every form, for-each, `while`, `do-while`, Go `range`. Not `map`, `filter`, `forEach` or other iteration calls. | 1 | 1 | 1 | 1 |
| `nested_loop` | One more point for each loop inside another loop of the same function. A loop in a lambda inside a loop does not count. | off | 1 | 1 | off |
| `logical_operator` | Each `&&` and each `\|\|`. Not `!`, not bitwise operators, not `??`, `?.` or `?:`. `&&=` and `\|\|=` are doubts. | 1 | 1 | 1 | 1 |
| `optional_chaining` | TypeScript: each `?.`, `??` and `??=`. Kotlin: each `?.` and each Elvis `?:`. | 0 | — | 0 | — |
| `exception_handling` | The `try`, each `catch` and the `finally`, so try-catch-finally is 3. A multi-catch is 1. Not `throw`, `throws` or a Promise `.catch()`. | 1 | 1 | 1 | — |
| `error_check` | A Go `if` without `else` whose condition is only an error `!= nil` and whose body is one `return`. Such an `if` is then not a `conditional_branch`. | — | — | — | 1 |
| `contextual_coupling` | Each distinct project type that the unit names, in any position. Not project functions or constants, not library types. | 1 | 1 | 1 | 1 |
| `function_argument` | Each function passed as a call argument: a lambda, an arrow function, a function expression, a method reference, a Java anonymous class, a Kotlin trailing lambda, a Go func literal, or a name that provably holds a function. Not a JSX prop, not the target of Go `go` or `defer`. | 1, production only | 1 | 1 | 1 |
| `inheritance` | Each `extends` of a project class; in Kotlin, a class supertype with a constructor call. Not `implements`, not `extends` between interfaces, not a library class. | 1 | 1 | 1 | — |
| `framework_coupling` | Each distinct framework or third-party type or package that the unit names. | off | off | off | off |
| `stdlib_coupling` | Each distinct standard-library type or package that the unit names. | off | off | off | off |
| `local_variable` | Each local variable and field, by the rules of the language. | off | off | off | off |

A construct that two items describe counts in both. Example: `extends` of
another unit counts in `inheritance` and in `contextual_coupling`.
[docs/languages.md](docs/languages.md) gives the exact rule of each item
for each language, and what each analyzer cannot see.

#### The configuration file

The file has schema version 2. A file of another version is refused, with
a message that tells you to run `cdd init` again.

```yaml
version: 2
project_type: greenfield
units:
  typescript: file
items:
  typescript:
    ".*":
      conditional_branch: 1
      switch_case: 1
      optional_chaining: 0
      contextual_coupling: 1
      function_argument: {points: 1, applies_to: production}
    ".*/dto/.*":
      contextual_coupling: 0
icp-limits:
  typescript:
    ".*": 7
    ".*/adapters/.*": 8
test-icp-limits:
  typescript:
    ".*": 10
tests: ["**/*.test.ts", "**/*.spec.ts", "**/__tests__/**"]
enforcement: {block_on_ci: true, legacy_mode: strict_all}
timeout: 5m
reporter: {format: console, outputFile: null}
internal_coupling: {auto_detect: true, packages: []}
include: []
exclude: ["**/node_modules/**", "**/dist/**", "**/*.d.ts", "**/generated/**"]
```

| Key | Meaning |
| --- | --- |
| `version` | Must be `2`. |
| `project_type` | `greenfield` or `legacy`. It selects the band that a limit is checked against. |
| `units` | Per language, `type` or `file`. Required for each configured language. See [Units](#units). |
| `items` | Per language and path pattern, item id → points (`conditional_branch: 1`), or item id → points and side (`function_argument: {points: 1, applies_to: production}`). `applies_to` is `production`, `test` or `both`; the default is `both`. Points are whole numbers of 0 or more. An item that is absent is not counted. One item is enough. |
| `icp-limits` | Per language and path pattern, the limit of a unit: a whole number of 1 or more. |
| `test-icp-limits` | Optional. The same shape, for test units. Without it, `icp-limits` applies to tests. |
| `tests` | Globs of the test files. A unit is a test unit when the file that declares it matches. |
| `enforcement` | `block_on_ci` and `legacy_mode`: when a violation fails the run. |
| `timeout` | Budget of one run, in Go duration syntax. `0s` means no limit. |
| `reporter` | `format` (`console`, `json`, `xml`, `markdown`) and `outputFile` (`null` for stdout). |
| `internal_coupling` | `auto_detect` and `packages`: the package prefixes of the project, so that an import under them resolves to a project file. |
| `include`, `exclude` | Globs (`glob:` prefix optional) or regular expressions (`regex:` prefix). `exclude` wins over `include` and over `tests`. A file they leave out is not measured, but it stays part of the project: its types are project types. |

The pattern keys of `items`, `icp-limits` and `test-icp-limits` are regular
expressions on the path relative to the configuration file. The first
pattern must be `".*"`. When several patterns match, the last one wins, and
its values merge over the earlier ones. A unit uses the patterns of the
file that declares it.

These are errors: an unknown key, a missing required key, a duplicate key,
points below 0, a limit below 1, an item that the language does not
support (for example `error_check` in TypeScript), a language without
items, and `test-icp-limits` or an `applies_to` other than `both` without
`tests`.

One run uses one configuration. A root run warns once about each
`cdd.config.yaml` in a subdirectory that `exclude` does not cover, and
ignores it. Use per-path patterns or `--config` instead.

#### Units

The `units` setting of a language says what one unit is:

- `type`: each top-level type (class, interface, enum, record, annotation,
  object, type alias, struct, named type) is one unit, with all its
  members, also members in other files, such as Go methods. Nested,
  anonymous and local types count in the type that contains them. All
  code outside types in one file, such as free functions, top-level
  statements and module-level constants, is one more unit:
  `<file> (outside types)`.
- `file`: each file is one unit, named by its path.

The templates use `file` for TypeScript and `type` for Java, Kotlin and Go.
[docs/cdd.md](docs/cdd.md#2-units-and-counting-rules) explains the rules.

### cdd check

`check` does the last two steps of CDD: it computes the ICP of every unit
and compares each one with its limit. It analyzes the tree under the
directory of the configuration file, so a configuration in a subdirectory
measures only that subdirectory.

```
$ cdd check
cdd check: FAIL violations=1 at_limit=0 units=5 blocked=true root=. elapsed=2ms

violation: src/order-service.ts:1:1 file src/order-service.ts icp=14 limit=7 over=7 side=production
  items: conditional_branch=4x1=4 loop=1x1=1 logical_operator=3x1=3 optional_chaining=2x0=0 exception_handling=2x1=2 contextual_coupling=2x1=2 function_argument=2x1=2

doubt: typescript logical_assignment count=1 example=src/flags.ts:2 question="Is &&= or ||= a logical operator? No item says, so it is not counted."
```

Each unit has a status:

| Status | When | Fails the run |
| --- | --- | --- |
| `violation` | The ICP is above the limit. | Yes, when the enforcement blocks. |
| `at_limit` | The ICP is equal to the limit. | Never. |
| `ok` | The ICP is below the limit. | Never. |

By default the report lists the violations and the units at their limit,
worst first, because these are the units to look at. Each record gives the
place of the unit, its ICP, its limit, the amount over the limit and its
side (`production` or `test`). The `items` line is the breakdown as
`id=count x points=subtotal`: `optional_chaining=2x0=0` counts two
occurrences at 0 points. A unit with files in more than one place has a
`files` line. The headline counts the whole run, so `units=5` includes the
units that are not listed. The headline is `PASS` when there are no
violations, `WARN` when violations do not block the run, and `FAIL` when
they block it.

After the units come the **uncovered** lines:

- `not_covered`: a construct that appears in the code and that no
  configured item covers, with its count and one example. Example: a
  TypeScript decorator.
- `doubt`: a construct that the analyzer could not classify, with a
  question for the team. A doubt is never counted.

The uncovered list counts every unit of the run, also the units under the
limit. It is what the team has not decided yet: add an item, or accept the
construct as free.

`--all` adds the units under their limit. `--explain` adds one `icp` line
for each counted occurrence of a listed unit, with its file and its span:

```
$ cdd check --all --explain src/greeter.ts src/money.ts
cdd check: PASS violations=0 at_limit=0 units=2 blocked=false root=. elapsed=1ms

ok: src/greeter.ts:1:1 file src/greeter.ts icp=1 limit=7 side=production
  items: conditional_branch=1x1=1
  icp: src/greeter.ts:3:5-3:7 conditional_branch +1

ok: src/money.ts:1:1 file src/money.ts icp=1 limit=7 side=production
  items: conditional_expression=1x1=1
  icp: src/money.ts:2:38-2:72 conditional_expression +1
```

For `contextual_coupling`, the `icp` line is the first reference to each
type.

Paths narrow the run to the named files and directories. An editor uses
this to check again the files that were saved:

```sh
cdd check src/order/service.ts,src/order/repository.ts --explain --format json
```

A narrowed run reads the declarations of the other files of the project.
It reports every unit that has code in the named files, and it counts each
of these units whole, also its members in other files. So the result for a
unit is the same as in a full run.

The paths are resolved from the working directory and must be under the
directory of the configuration. A named file must belong to a configured
language and pass `include` and `exclude`. A file that the run would skip
is an error, not an empty report. The `json` and `xml` formats are the
contract that editor plugins read;
[docs/editor-integration.md](docs/editor-integration.md) describes it.

| Argument or flag | What it does |
| --- | --- |
| `[path...]` | Files or directories to report on instead of the whole tree, separated by spaces or commas. Must be under the directory of the configuration. |
| `--all` | Lists every unit, not only the violations and the units at their limit. |
| `--explain` | Lists every counted occurrence of each listed unit, with its file, its span and its points. |
| `--format` | Renders the report as `console`, `json`, `xml` or `markdown`, and ignores the configured `reporter.format`. |
| `--staged` | Analyzes the files staged in git instead of `[path...]`. Files that no configured language claims, files that `exclude` matches and files outside the directory of the configuration are dropped. When nothing is left, the command prints nothing and exits `0`. |
| `--agent` | Reads the hook event of the named coding agent (`claude`) from stdin and analyzes the file that the event names. A file outside the directory of the configuration, or a file that no language claims, is silent. A violation puts the report on stderr and exits `2`, whatever the enforcement says. A unit at its limit does not. |
| `--config` | Path to the configuration file. Default `cdd.config.yaml`. |

`--staged` is what the hook of [`cdd hook git`](#cdd-hook-git) runs. It
analyzes the working-tree content of the staged paths, so a partially
staged file is judged on edits that are not in the commit.

Only `strict_all` blocks today. `strict_on_new_only` and `boy_scout` report
their violations and say that they are not enforced.

#### Exit codes

| Code | When |
| --- | --- |
| `0` | No unit is over its limit, or the enforcement only reports violations. A unit at its limit never changes the exit code. |
| `1` | A unit is over its limit while `block_on_ci` is true and `legacy_mode` is `strict_all`. |
| `2` | The timeout elapsed. The report printed first covers the files analyzed in time. |
| `2` | With `--agent`, a unit of the edited file is over its limit; the report is on stderr for the agent. |
| `1` | Usage error, missing configuration file, or a configuration that fails validation. |

### cdd hook git

`hook git` writes a block into the repository's `pre-commit` hook that runs
`cdd check --staged` on every commit. A commit is blocked exactly when a CI
run would fail: `block_on_ci: true` with `legacy_mode: strict_all`. Any other
enforcement prints the report and lets the commit through.

```
$ cdd hook git
installed pre-commit hook at .git/hooks/pre-commit
```

The hook file is the one git reads, so `core.hooksPath` and linked worktrees
are honored. The command needs a `cdd.config.yaml`; run `cdd init` first.

- A missing hook file is created.
- An existing `sh`, `bash` or `zsh` script keeps its content: the block goes
  right after the shebang, so a script that ends in `exit 0` cannot skip it.
- Running the command again replaces the block in place, which is how an
  upgrade of `cdd` refreshes it.
- A hook of another interpreter, or a symlink a hook manager owns, is left
  untouched and reported with exit `1`.
- A configuration away from the default location is baked in as
  `--config`, relative to the repository root.

The block finds `cdd` on `PATH` at commit time and blocks the commit when it
is missing, naming the fix. Skip the hook once with `git commit --no-verify`.

`cdd hook git --remove` takes the block out again, deletes the file when
nothing else was in it, and exits `0` whether or not a block was there.

Projects on husky, lefthook or the pre-commit framework do not need this
command: add `cdd check --staged` as a pre-commit step in their own
configuration.

| Flag | What it does |
| --- | --- |
| `--remove` | Removes the block from the hook instead of installing it. |
| `--config` | Configuration the hook checks. Default `cdd.config.yaml`. |

Exit `0` after an install, update or removal; exit `1` outside a git
repository, without a configuration file, or when the existing hook cannot
take the block.

### cdd hook claude

`hook claude` writes a `PostToolUse` entry into the project's
`.claude/settings.json` that runs `cdd check --agent claude` after every
file Claude Code edits or writes. When a unit with code in that file is
over its limit, the report is shown to the agent as something to fix, before it
moves on. The hook is a reviewer, not a gate: it reports whatever the
enforcement says, so a `measure_only` project gets the feedback too, while
commits and CI keep their own rules.

```
$ cdd hook claude
installed claude hook at .claude/settings.json
```

The project is the working directory, which is where Claude Code reads its
settings and runs its hooks; no git repository is needed. The command needs
a `cdd.config.yaml`; run `cdd init` first.

- A missing settings file is created; other settings and other hooks in an
  existing one are preserved.
- Running the command again replaces the entry in place, which is how an
  upgrade of `cdd` refreshes it.
- A file that is not a JSON object, or a symlink a dotfiles manager owns,
  is left untouched and reported with exit `1`.
- A configuration away from the default location is baked in as
  `--config`, relative to the project.

What the agent sees is the console report on stderr with exit `2`, only
when a unit with code in the edited file is over its limit. The unit is
counted whole, with its members in other files, so the agent gets the same
verdict as CI. A unit at its limit does not trigger the hook. An edit to a file no
configured language claims, or to a file outside the configuration's
directory, is silent. `cdd hook claude --remove` takes the entry out again
and deletes the file when nothing else was in it.

| Flag | What it does |
| --- | --- |
| `--local` | Writes `.claude/settings.local.json`, the personal, untracked file, instead. |
| `--remove` | Removes the entry from the settings file instead of installing it. |
| `--config` | Configuration the hook checks. Default `cdd.config.yaml`. |

Exit `0` after an install, update or removal; exit `1` without a
configuration file or when the existing settings file cannot take the
entry.

## Language support

TypeScript, Kotlin, Java and Go. All four use the same item vocabulary, so
a mixed project reads as one report. Each analyzer sees the whole project:
it attaches members to their type across files, finds the project types of
the same package without an import, and tells imported types from imported
functions.

| Language | Files read | Default unit | Notes |
| --- | --- | --- | --- |
| TypeScript | `.ts`, `.tsx`, `.mts`, `.cts` | `file` | Imports resolve through relative paths, `tsconfig.json` `paths` and `baseUrl`, index files and re-exports. |
| Java | `.java` | `type` | A fully qualified name written inline counts when it names a project type. |
| Kotlin | `.kt` | `type` | The Java defaults, plus `optional_chaining` at 0, with the Java test globs and test limit. A few layouts that the compiler accepts do not parse. |
| Go | `.go` | `type` | Methods join their type across the files of the package. Generated files are skipped. |

No analyzer does type checking. A construct that needs types to classify is
a doubt, not a count. The full counting rules and every known limitation
are in [docs/languages.md](docs/languages.md).

## Support

Bugs and feature requests go in the [issue tracker](https://github.com/jonasalessi/cdd-lint/issues).

## Contributing

Contributions are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md) for how to
get started.

## How this project is maintained

`cdd` is a real tool, and also where I practise maintaining an open source
project with an AI agent doing the work. A GitHub issue is the unit of work:
the agent audits it, fixes it behind a test, opens the pull request and cuts
the release. I file issues, approve new functionality and read the run
report. [docs/workflow.md](docs/workflow.md) describes every step and the
gates that never move.

## License

Apache License 2.0. See [LICENSE](LICENSE).
