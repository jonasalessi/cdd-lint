# TS-003: Released extension

- Objective: installed users of the VS Code extension keep the right notice for each outcome.
- Covers: REQ-18, R-1
- Shared setup: `classifyRun` of extension v0.5.0, bundled from its tag in the sibling `cdd-lint-vs-code` checkout; a new project in a `mktemp` folder; `HOME` in a scratch folder.
- Cleanup: the script removes the folders.

## TC-009: classification of each outcome

- **Source:** REQ-18, F-8
- **Priority / Mode:** High · automated
- **Preconditions and data:** the sibling checkout with its v0.5.0 tag; without it the case is Blocked.
- **Steps:** run `check --all --explain --format json -- <file>` for each input and pass stdout, stderr and the exit code to `classifyRun`.
- **Expected:**

| Input | Classified as |
|---|---|
| clean file | measured |
| excluded file | not-applicable |
| `README.md` | not-applicable |
| `../x.ts` | not-applicable |
| missing source | failed |
| missing configuration | failed |
| `version: [` | config-error |
| `version: 1` | config-error |
| `timeout: -5m` | config-error |
| `timeout: 1ns` | not-measured |

- **Evidence:** for each input, the exit code, the first stderr line and the classification
