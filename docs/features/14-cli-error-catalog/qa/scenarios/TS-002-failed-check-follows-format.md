# TS-002: Failed check follows `--format`

- Objective: a script that reads stdout finds exactly one document, a report or an error.
- Covers: REQ-12 to REQ-17, REQ-20, R-1, R-2
- Shared setup: a new project in a `mktemp` folder for each input, `HOME` in a scratch folder.
- Cleanup: the script removes both folders.

| TC | Source | Priority | Mode | Steps | Expected | Evidence |
|---|---|---|---|---|---|---|
| TC-004 | REQ-12, REQ-13, REQ-14 | High | automated | Run `check --format` with `json`, `xml` and `markdown`, each with: no configuration, `timeout: -5m`, and the path `README.md`. Run the same three without the flag | One document that holds the error; json and xml parse. stderr is the same as without the flag. `README.md` has only a message | stdout, stderr and exit code of each input |
| TC-005 | REQ-13, REQ-16, REQ-17 | High | automated | Run `check --format console` without a configuration; `check missing.ts` with `reporter.format: json` and no flag; `check --format yaml` | Empty stdout, text on stderr | stdout and stderr of each input |
| TC-006 | REQ-12, REQ-15, REQ-17 | High | automated | (1) `--format json` and `xml` with a violation. (2) The same with `timeout: 1ns`. (3) `--format json missing.ts` with an `outputFile` that holds `old` | (1) and (2) give one report and no error. (3) gives an error document, and the file still holds `old` | stdout of each input; the file read after (3) |
| TC-007 | REQ-12, F-7 | High | automated | Run `check --format json --nope` and `check --nope --format json` | An `E1003` document on stdout for both | stdout, stderr and exit code of each input |
| TC-008 | REQ-20 | Low | automated | Run `check` with `--config` naming a file with an ESC character: as text, markdown, json and xml | No raw ESC in any output; json and xml parse | the outputs, with the byte count of ESC |
