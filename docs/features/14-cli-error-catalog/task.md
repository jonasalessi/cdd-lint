# Actionable errors for `cdd`

Failures a user can fix get a stable code, a hint and a docs link. Exit codes stay the same.

```text
cdd: [E1001] Configuration file not found: cdd.config.yaml

  Hint: Run `cdd init` to create one, or pass `--config <path>`.
  Reference: https://github.com/jonasalessi/cdd-lint/blob/main/docs/errors.md#e1001
```

## Catalog
Input:
- `E1001` configuration not found (`check`, `hook git`)
- `E1002` configuration is invalid: YAML, schema version, validation
- `E1003` invalid usage: bad flag or value, `--staged` with paths, path outside the project
- `E1004` configuration already exists (`init` without `--force`)
- `E1005` no language detected (`init --yes`)

Environment:
- `E2001` permission denied: configuration, source, report or hook file
- `E2002` analysis timeout: still prints the partial report and exits 2
- `E2003` not a git repository (`check --staged`, `hook git`)

Other errors keep today's `cdd: <message>` line.

## `cdd check --format`
With `--format json`, `xml` or `markdown`, every failed `check` also writes the error to stdout in that format:

```json
{"error": {"code": "E1001", "title": "Configuration file not found", "message": "cdd.config.yaml", "hint": "…", "docs_url": "…"}}
```

- The text block stays on stderr in every format. The released extension always passes `--format json` and reads failures from stderr; it ignores a stdout document that is not a report.
- `console` writes to stderr only, so the error is not shown twice.
- Errors outside the catalog have no `code`, `title`, `hint` or `docs_url`.
- A timeout adds no error document: stdout already holds the report, with `partial` true.
- An unknown `--format` value is reported as text only.
- Only the flag counts, not `reporter.format`, because the configuration may be what failed. A configured `outputFile` is not touched.

## Choices to check
- **Dropped from the generic task:** a separate `--json` flag, auth and network codes, and `--verbose`. The message always includes the reason, so there is no hidden cause to reveal.
- **Title and message share the `cdd: ` line.** The released VS Code extension classifies failures from the last stderr line starting with `cdd: `, and looks for `is invalid:` in it.
- **The reference is `docs/errors.md`**, linked from the README like the other docs.

## Steps, one commit each
1. **Add `internal/clierror`:** definitions, constructors, docs URL, `Unwrap` and the block renderer. Add `docs/errors.md`, with a test that its headings match the catalog.
2. **Render in `cmd/root.go`** with `errors.AsType`, keeping control-character escaping. The timeout path in `cmd/check_report.go` uses the same renderer.
3. **Migrate configuration errors** (`E1001`, `E1002`, `E1004`, `E1005`). A version mismatch keeps its `cdd init --force` advice.
4. **Migrate usage errors** (`E1003`), including cobra's through `SetFlagErrorFunc`. `cdd init` rejects bad flag values before scanning or prompting.
5. **Migrate environment errors** (`E2001` to `E2003`), matching `fs.ErrPermission`, `analyze.ErrTimeout` and `git.ErrNotRepository`.
6. **Follow `--format` in `check`:** add the error document to `internal/report`, beside the report renderers, and write it from `cmd`. Document its fields in `docs/editor-integration.md`.

Each step updates its tests, docs (`cli.md`, `editor-integration.md`, the feature 08 spec) and `releases/unreleased.md`.

## Verification
- CLI tests check stderr and the exit code for each code. Unit tests cover formatting, URLs and unwrapping.
- For each format, a failed `check` writes one parseable document to stdout and the text block to stderr. A timeout writes only the report.
- A test pins the `cdd: ` line and the texts the extension matches.
- `make check` and `bin/cdd check` pass.

## Follow-up in `cdd-lint-vs-code`, not in this work
- Read `error.code` from stdout instead of matching text. Until then, missing-configuration and permission errors lose their "input error" handling, and its contract tests need new patterns when they move to this release, including the one that expects empty stdout on failure.
