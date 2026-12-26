# CDD lint

[![CI](https://github.com/jonasalessi/cdd-lint/actions/workflows/ci.yml/badge.svg)](https://github.com/jonasalessi/cdd-lint/actions/workflows/ci.yml)
[![Coverage](https://codecov.io/gh/jonasalessi/cdd-lint/graph/badge.svg)](https://codecov.io/gh/jonasalessi/cdd-lint)
[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](LICENSE)

Complexity linter for **Java, Kotlin, TypeScript and Go**.

- Score types or files in Intrinsic Complexity Points (ICPs).
- Configure what counts, point values and limits by language and path.
- Inspect source locations with `--explain`; enforce limits in CI or Git hooks.

Based on **Cognitive-Driven Development (CDD)** by **Alberto Luiz Oliveira
Tavares de Souza** and **Victor Hugo Santiago Costa Pinto**:
[Toward a Definition of Cognitive-Driven Development, ICSME 2020](https://doi.org/10.1109/ICSME46990.2020.00087)
([PDF](https://conferences.computer.org/icsme/pdfs/ICSME2020-1oOutvkGTwF4GyVvNtr3Mm/561900a776/561900a776.pdf)).

## Usage

```sh
cdd init              # create cdd.config.yaml interactively
cdd check --explain   # check the project and show point contributions
```

Example: `src/order.ts` in a TypeScript project, whose default limit is 7.

```ts
export function shippingRate(kg: number, express: boolean, member: boolean): number {
  if (kg > 20 && express) {
    return 30;
  } else if (kg > 20 || express) {
    return 20;
  } else if (member && kg > 5 && !express) {
    return 8;
  } else {
    return 5;
  }
}
```

`cdd check --explain` prints:

```text
cdd check: FAIL violations=1 at_limit=0 units=1 blocked=true root=. elapsed=5ms

violation: src/order.ts:1:1 file src/order.ts icp=8 limit=7 over=1 side=production
  items: conditional_branch=4x1=4 logical_operator=4x1=4
  icp: src/order.ts:2:3-2:5 conditional_branch +1
  icp: src/order.ts:2:15-2:17 logical_operator +1
  icp: src/order.ts:4:10-4:12 conditional_branch +1
  icp: src/order.ts:4:22-4:24 logical_operator +1
  icp: src/order.ts:6:10-6:12 conditional_branch +1
  icp: src/order.ts:6:21-6:23 logical_operator +1
  icp: src/order.ts:6:31-6:33 logical_operator +1
  icp: src/order.ts:8:5-8:9 conditional_branch +1
```

Four branches + four logical operators = 8 ICPs. Limit: 7.
A unit at its limit passes; violations fail under strict enforcement.

```sh
cdd check src/order.ts --explain   # focus on units in a file
cdd check --all --format json      # include passing units; JSON output
cdd check --staged                 # check staged paths' working-tree content
cdd hook git                       # install the pre-commit check
```

To have a coding agent check its own work, add the instruction in
[Coding agents](docs/cli.md#coding-agents) to its project context, such as
`CLAUDE.md` or `AGENTS.md`.

Alternative initialization for an existing project, with report-only enforcement:

```sh
cdd init --yes --project-type legacy --legacy-mode measure_only
```

## VS Code extension

See the score while you code, before the review and before CI:
**[install CDD Lint from the Visual Studio Marketplace](https://marketplace.visualstudio.com/items?itemName=jonasalessi.cdd-lint-vscode)**.

- The ICP score of each unit above its declaration, such as `ICP: 12 / 10`.
- The points each line adds, on request, and the items behind a score on hover.
- Units over their limit in the Problems panel, updated on every save.

It reads the same `cdd.config.yaml` as CI, and offers to install `cdd` if it
finds none.

## Installation

**Homebrew** (macOS / Linux):

```sh
brew install jonasalessi/tap/cdd
```

**Install script** (macOS / Linux):

```sh
sh -c "$(curl -fsSL https://raw.githubusercontent.com/jonasalessi/cdd-lint/main/install.sh)"
```

**Go** (Go 1.27.5+ and a C compiler):

```sh
CGO_ENABLED=1 go install github.com/jonasalessi/cdd-lint/cmd/cdd@latest
```

[Prebuilt binaries](https://github.com/jonasalessi/cdd-lint/releases) for
Linux, macOS and Windows · [Build from source](docs/cli.md#build-from-source)

macOS says it could not verify `cdd`? See the
[macOS security warning](docs/cli.md#macos-security-warning).

## Documentation

- [Command reference](docs/cli.md): commands, flags, configuration and exit codes.
- [Error reference](docs/errors.md): what each error code means and how to fix it.
- [Language rules](docs/languages.md): supported constructs and analyzer limitations.
- [CDD method](docs/cdd.md): units, points and limits.
- [Upgrading](docs/upgrading.md): move a version 1 configuration to version 2.
- [Editor integration](docs/editor-integration.md): JSON/XML report contract.
- [Release notes](releases/): one file per version.
- [Bugs and feature requests](https://github.com/jonasalessi/cdd-lint/issues)

## Contributing

Contributions are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md) for how to
get started.

## How this project is maintained

`cdd` is a real tool, and also where I practise maintaining an open source
project with an AI agent doing the work. A GitHub issue is the unit of work:
the agent audits it, fixes it behind a test, opens the pull request and
prepares the release. I file issues, approve new functionality and every
merge, push the release tag and read the run report.
[docs/workflow.md](docs/workflow.md) describes every step and the gates that
never move.

## License

[Apache License 2.0](LICENSE).
