# TS-001: Each failure explains itself

- Objective: each cataloged failure prints its code, reason, hint and link, with the right exit code.
- Covers: REQ-1 to REQ-10, R-3, R-5, R-6
- Shared setup: a new project in a `mktemp` folder for each input, `HOME` in a scratch folder.
- Cleanup: the script removes both folders.

| TC | Source | Priority | Mode | Steps | Expected | Evidence |
|---|---|---|---|---|---|---|
| TC-002 | REQ-8, F-4 | Medium | automated | Take away access to one of these at a time and run the command that needs it: configuration, source file, existing report, report folder, existing hook, hooks folder, folder `init` writes to | `E2001`, exit 1. The message names that file or its folder, not a temporary file | stderr and exit code of each input |
| TC-003 | REQ-10, F-3 | Low | automated | Run `check --staged` and `hook git` under a non-English locale, with a stand-in `git` that fails with exit 128 and a message in the language of the locale it gets. Control: the same stand-in under `LC_ALL=C`, which gives the English message | `E2003` each time | stderr and exit code of each input |

## TC-001: every code outside the permission cases

- **Source:** REQ-1 to REQ-7, REQ-9, REQ-10
- **Priority / Mode:** Medium · automated
- **Steps:** run each input.
  - `E1001`: `check` and `hook git` without a configuration
  - `E1002`: `check` with `version: [`, with `version: 1`, and with `timeout: -5m`
  - `E1003`: `check --nope`, `init --limit many`, `check --format yaml`, `check --staged src`, `check ../x.ts`, `hook git --config` with a file outside the repository
  - `E1004`: `init --yes` over an existing file
  - `E1005`: `init --yes` in an empty folder
  - `E2002`: `check` with `timeout: 1ns`
  - `E2003`: `check --staged` and `hook git` outside a repository
- **Expected:**
  - Line 1 is `cdd: [code] title: message`, then the hint, then the link ending in that code.
  - Exit 1. `E2002` exits 2 with `partial=true` on stdout.
  - The `version: 1` hint names `cdd init --force`.
- **Evidence:** stdout, stderr and exit code of each input
