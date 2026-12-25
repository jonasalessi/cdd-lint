# Unreleased

## Added

- `cdd check --format json`, `xml` or `markdown` also writes a failure to stdout in that format, with its code, hint and reference, when the run ends before it has a report (#121)

## Changed

- A missing, invalid or already existing configuration, a project without a detected language, wrong flags or paths, a denied permission, an elapsed analysis timeout and a missing git repository are reported with a stable code, the next step and a link to the new [error reference](https://github.com/jonasalessi/cdd-lint/blob/main/docs/errors.md) (#121)
- `cdd init` rejects an unknown or out-of-range flag value before it scans the project or asks a question (#121)
- TypeScript counts `&&=` and `||=` as `logical_operator` instead of reporting a `logical_assignment` doubt; units using those operators can score higher and exceed their ICP limit (#96)

## Fixed

- Error messages, command receipts and the Markdown report spell control characters in project paths, configuration keys and hook paths as escapes, matching the console report (#89)
- Interactive `cdd init` prompts synchronize shared answers across pages, removing data races when editing the ICP limit, switching the project type or toggling languages (#97)
- `cdd init` under `TERM=dumb` no longer prints raw color escape codes or asks pages that do not apply (#104)
- `cdd init` no longer continuously redraws idle prompts that are taller than the terminal (#93)
- `cdd init` shows all languages (with detected ones visible) and complete wrapped item descriptions on multi-select pages (#94)
- `cdd init` queries the terminal background and renders unselected options in dark gray on light terminals instead of light gray (#102)
- Interactive `cdd init` no longer warns about `strict_on_new_only` when a greenfield project keeps the default settings (#99)
- Kotlin files with a block or KDoc comment on the same line before a declaration, statement or closing brace are measured instead of failing with a `syntax error` warning (#91)
- Kotlin files with five or more one-line class or enum bodies are measured instead of skipped with a `syntax error` warning (#100)
- Comments inside TypeScript, Java and Kotlin constructs (such as between `else` and `if`, after `extends`, or inside imports, modifiers and argument lists) no longer change ICP scores, unit locations or sightings (#106)
- TypeScript files with a line break between `export` and `default` (or a following declaration) are measured instead of failing with a `syntax error` warning (#95)
- Generated Go files larger than 16 MiB are passed over instead of failing `cdd check` (#98)
- A root `go.mod` that is not a regular file or is larger than 16 MiB is passed over instead of failing `cdd check` and `cdd init` (#92)
- `cdd check --help` lists unreadable measured files and usage errors alongside blocking violations and configuration errors as causes of exit code `1`, matching `docs/cli.md` (#101)
- `cdd init` and `cdd hook git` name the file they could not write instead of a temporary file beside it (#121)
- `cdd check --staged` and `cdd hook git` recognize a missing repository also when git speaks another language than English (#121)
- Error messages on stderr start every line after the first with `  | `, so a line break in a configuration key or file name cannot imitate the hint, the reference or another error (#123)
- The Markdown report fences backticks inside inline code spans so file paths, roots and unit names containing backticks cannot break out into Markdown links or formatting
