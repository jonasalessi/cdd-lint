# TS-004: `init` checks flags first

- Objective: a bad flag value stops `init` before it scans or asks, and accepted values still work.
- Covers: REQ-2, REQ-5, REQ-21, R-3, R-4
- Shared setup: a new project in a `mktemp` folder for each input, `HOME` in a scratch folder; TC-011 and TC-014 run in a pseudo-terminal.
- Cleanup: the script removes both folders.

| TC | Source | Priority | Mode | Steps | Expected | Evidence |
|---|---|---|---|---|---|---|
| TC-010 | REQ-21 | Medium | automated | In a folder with an unreadable subfolder, run `init --yes --force` plus each of: `--languages rust`, `--project-type brownfield`, `--legacy-mode strict`, `--limit -1`, `--items karma`, `--points loop`, `--points karma=1`, `--points loop=-1`, `--timeout -1ns`. Control: no bad flag | `E1003` for each; the control reaches the scan (`E2001`) | stderr and exit code of each input |
| TC-011 | REQ-2, REQ-21 | Medium | automated | In a terminal, over an existing file: `init --limit -1`. Control: `init`, then ctrl-C | `E1003` and no question; the control asks to overwrite and exits 130 | terminal output and exit code |
| TC-012 | regression | Medium | automated | Run `init --yes` with `--limit 0`, `--limit 1`, `--points loop=0`, `--timeout 0`, `--timeout 1ns` and `--languages " go ,go"`, on the branch and on the base | Exit 0, and the file is byte-identical to the one the base writes | exit codes, and a hash of each file |
| TC-013 | REQ-5 | Medium | automated | Run `init --yes --languages go` with `--points exception_handling=2`, and with `--items inheritance` | `E1003`, exit 1, no file written | stderr, exit code and a folder listing |
| TC-014 | REQ-21, Q-1 (b) | Medium | automated | In a terminal: `init --languages go --points exception_handling=2` | The first question appears | terminal output |
