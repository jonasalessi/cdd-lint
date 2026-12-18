# Unreleased

## Changed

- Building from source needs Go 1.27.5 or newer, raised from 1.26 because Go 1.27.0-1.27.4 carry GO-2026-7038; release binaries are built with 1.27.5 (#75)
- `cdd init` draws its prompts with huh v2, the maintained release of the form library. (#76)

## Fixed

- A Java, Kotlin or TypeScript file with tens of thousands of comments in one place, such as before an `else` or at the top level, no longer takes seconds to analyze or runs past the timeout (#70)
- A named pipe that replaces a file right after `cdd` checked it no longer hangs the run: the opened file is checked again before it is read. (#77)
- A TypeScript project whose `tsconfig.json` repeats references, or whose referenced configurations share one base, no longer uses memory in proportion to the repetition (#71)
- The console report spells control characters in file paths, unit names and warnings as escapes, so a hostile project can no longer drive the terminal that shows it (#72)
