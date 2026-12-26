# Project profile

## Repository

| Fact | Value |
| --- | --- |
| Project | `github.com/jonasalessi/cdd-lint` (binary `cdd`) |
| Trusted instructions | `AGENTS.md`, `CONTRIBUTING.md`, `README.md` |
| Default branch | `main` |
| Branch protection | ruleset on `main`: no direct push, no force push, no deletion; a merge needs green `lint`, `test` and `test-platforms`, the approval of the maintainer on the last push and resolved conversations; ruleset on `v*` tags: only the maintainer can create a `v*` tag: give them the tag commands and wait; the bot account bypasses neither |
| Branch naming | `issue/<n>-<slug>`; without an issue `<type>/<slug>` (`build/bump-deps`, `docs/<slug>`, `fix/<slug>`) |
| Commit convention | `<type>: #<issue> <description>`, `<type>: <description>` without an issue; types `feat`, `fix`, `refactor`, `perf`, `docs`, `test`, `build`, `ci`; no trailers, no `Co-Authored-By` (`.githooks/commit-msg` rejects it) |
| Merge strategy | merge commit: `gh pr merge <n> --merge --delete-branch` after the maintainer approves |
| Labels | approval `approved`; decision `needs-decision`; question `question`; duplicate `duplicate`; wontfix `wontfix`; invalid `invalid`; bot PRs `dependencies`, `go`, `github_actions` |

## Build

| Fact | Value |
| --- | --- |
| Setup after clone | `make setup` |
| Gate | `make check` |
| Hosted CI | `.github/workflows/ci.yml` (jobs `lint`: `make lint`; `test`: `make cover`, `make test-scripts`, Codecov upload, `make build`, `./bin/cdd version`, `./bin/cdd check`; `test-platforms`: `go test ./...` on `macos-latest` and `windows-latest`) |
| Real entry point | `make build`; then in an empty temp dir: `<repo>/bin/cdd init --yes --languages go`, write `demo.go` with one `func` holding an `if`, run `<repo>/bin/cdd check --all --explain` (add `--format json` for the editor contract) |

## Dependencies

| Fact | Value |
| --- | --- |
| Manifests | `go.mod`, `go.sum`; action pins in `.github/workflows/*.yml` |
| Bot | `dependabot[bot]` (`.github/dependabot.yml`): `gomod` touches `go.mod`, `go.sum`, prefix `build`; `github-actions` touches `.github/workflows/*.yml`, prefix `ci` |
| Update commands | `go get <module>@<version>` for every module together, then `go mod tidy`; actions: edit the `uses:` pin |
| Registry check | `GOPROXY=https://proxy.golang.org go list -m -json <module>@<version>`; actions: `gh api repos/<owner>/<action>/git/ref/tags/<tag>` |
| Advisory tool | `go run golang.org/x/vuln/cmd/govulncheck@latest ./...`; `go mod verify` |

## Release

| Fact | Value |
| --- | --- |
| Changelog | one file per version in `releases/`, Keep a Changelog categories: one line in `releases/unreleased.md` under `## Fixed`, `## Added`, `## Changed` or `## Removed`, `**Breaking**` in front for a public-surface change; line ends with `(#<issue>)` or `(#<pr>)`; Fixed only = patch, Added/Changed/Removed = minor, Breaking = major (minor while major is 0); release runs `git mv releases/unreleased.md releases/vX.Y.Z.md`, sets its first line to `# vX.Y.Z - YYYY-MM-DD`, and writes a new `releases/unreleased.md` holding only `# Unreleased`; a released `releases/v*.md` is never edited |
| Release mechanism | commit `build: release vX.Y.Z` lands on `main` through a PR; annotated tag `vX.Y.Z` after CI is green on that SHA; only the maintainer can create a `v*` tag: give them the tag commands and wait; `.github/workflows/release.yml` on `v*` rejects a tag that is not strict SemVer (`scripts/check-semver.sh`), builds `cdd_<version without v>_<os>_<arch>` archives (linux amd64/arm64 statically linked against musl in the digest-pinned image `build/release/Dockerfile`, darwin amd64/arm64, windows amd64), `cdd_<version without v>_checksums.txt`, a build provenance attestation for every archive, and `gh release create` with `releases/<tag>.md` as notes, its title line dropped (`--prerelease` for a `-pre` tag, which takes `releases/unreleased.md` when it has no file of its own), then smoke-tests `go install github.com/jonasalessi/cdd-lint/cmd/cdd@<tag>`, which installs the binary `cdd`; for a release that is not a pre-release, job `homebrew` waits for the maintainer to approve the `release` environment, then writes `Formula/cdd.rb` in `jonasalessi/homebrew-tap` with `scripts/homebrew-formula.sh` and pushes it with the `HOMEBREW_TAP_TOKEN` secret (only a warning when the secret is missing) |

## Docs and contracts

| Fact | Value |
| --- | --- |
| Behaviour docs | `docs/cdd.md` (what a metric counts, how a limit is judged); known limitations: `docs/languages.md` |
| Specs | `docs/features/<nn>-<name>/task.md` (Goal, Current state, Scope, `FR-n` requirements) and `test-cases.md` (`TC-<letter><n>` cases grouped by `FR-n`, cited in test names or `// TC-..` comments) |
| Contracts | editor plugins: `cdd check [paths] --all --explain --format json`, `docs/editor-integration.md`, golden files `internal/report/testdata/golden/` (`go test ./internal/report -update`); console/md/xml reports: same golden dir; git hook block `# >>> cdd hook git >>>` written by `cdd hook git`, `internal/githook` |

## Security

| Surface | Where |
| --- | --- |
| Path resolution | `cmd/check.go` (`checkPaths`, `resolvedAbs`, `relativeTo`), `internal/analyze/walk.go`, `internal/analyze/walker.go` |
| Config parsing | `internal/config/config.go` (YAML, globs, `reporter.outputFile`, limits, timeout) |
| Report output | `cmd/check.go` `emitReport`, `internal/report` (writes only inside the config's project) |
| Process execution | `internal/git/git.go` (`exec.CommandContext(ctx, "git", args...)`, staged paths from `git diff --cached`) |
| Installed into the user's tree | `internal/githook` (pre-commit block), `internal/initcmd/write.go` (`cdd.config.yaml`), all through `internal/atomicfile` |
| Parsers of untrusted input | Tree-sitter analyzers through cgo: `internal/analyze/{typescript,kotlin,java}`; `go/parser`: `internal/analyze/golang` |
| Network calls | none in the binary; CI Codecov upload and release `go install` |
| Resource bounds | `internal/analyze/pool.go`, `internal/analyze/run.go` (worker pool, timeout, partial result) |
| CI permissions | `.github/workflows/ci.yml` (`contents: read`, `id-token: write` on `test`), `.github/workflows/release.yml` (write scopes only on `publish`, which runs only on a tag: `contents: write`, `id-token: write`, `attestations: write`, `artifact-metadata: write`; `HOMEBREW_TAP_TOKEN` only in job `homebrew`, in the `release` environment: `v*` tags, approval of the maintainer) |
| Dependency directives | `go.mod` (no `replace`; `go-tree-sitter` pin), action SHA pins in `.github/workflows/*.yml`, image digests in `build/release/Dockerfile` and the `release.yml` smoke test |

| Actor | Controls |
| --- | --- |
| Hostile repository under analysis | source files, symlinks, deep trees, huge files, `cdd.config.yaml` |
| Hostile config author | include and exclude globs, `reporter.outputFile`, limits, timeout |
| Hostile git checkout | `core.hooksPath`, an existing `pre-commit` file, staged paths, planted symlinks at scratch paths |
| Contributor | PR diffs, issue and PR text, workflow edits |
| Dependency maintainer | Go modules, Tree-sitter grammars, GitHub Actions |
