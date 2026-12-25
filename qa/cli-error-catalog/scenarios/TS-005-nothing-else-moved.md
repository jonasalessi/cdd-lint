# TS-005: Nothing else moved

- Objective: other messages, exit codes and docs still hold, and the checks can tell the old behavior from the new.
- Covers: REQ-2, REQ-11, REQ-19, REQ-22, R-1, R-2, R-3, R-7, R-8
- Shared setup: a new project in a `mktemp` folder for each input, `HOME` in a scratch folder; the base is built from e899fa3.
- Cleanup: the script removes the folders.

| TC | Source | Priority | Mode | Steps | Expected | Evidence |
|---|---|---|---|---|---|---|
| TC-015 | plan:60 | Medium | automated (existing) | Run every part of `make check`, then `bin/cdd check` | All pass | output and exit code of each part |
| TC-016 | REQ-2, REQ-11 | Medium | automated | On the branch and on the base, run: `check README.md`, an excluded file, `missing.ts`, `cdd nope`, `init extra`, `hook git` over a symlinked hook and over a `node` hook, `outputFile: ../x`, a violation, a clean run. Compare the exit codes of the TC-001 inputs too | Same stderr and exit code for the listed runs; same exit codes for the TC-001 inputs | both outputs of each input |
| TC-017 | REQ-22, F-1, F-2 | Low | automated | Read `docs/features/01-init/task2.md:144`, `docs/features/08-git-hook/task.md:98` and `docs/errors.md:3` | None still makes its false statement | the three sentences |
| TC-018 | REQ-19 | Low | automated | Follow every link printed in TC-001 and TC-002, the relative links in `docs/errors.md` and `docs/editor-integration.md`, and the README link, in the working tree | Each target heading or file exists | each link with its target |
| TC-019 | F-6 | Low | automated | Time `init --yes --items` with 40,000 and with 160,000 ids, and subtract the startup time | Time grows about as much as the input | the times of every round |
| TC-020 | REQ-1, REQ-3 to REQ-10, REQ-12, REQ-21 | High | automated | Run the scripts of TC-001 to TC-011 on base e899fa3 | Checks of changed text, documents and flag order fail there because of the old output; the output shows what the base returned for every input | output of each script on the base |
