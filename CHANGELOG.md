# Changelog

Every user-visible change to `cdd` is recorded here, in the format of
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), under versions that
follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

The `Unreleased` section is the ledger a release reads: entries under Fixed
alone call for a patch, an entry under Added, Changed or Removed calls for a
minor, and an entry marked **Breaking** calls for a major (a minor while the
major is still 0). Each entry ends with the issue or PR it came from.

## [Unreleased]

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
