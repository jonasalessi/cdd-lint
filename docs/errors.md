# Error reference

Each failure on this page has a stable code. `cdd` prints it on stderr, with
the reason, the next step and a link to this page:

```text
cdd: [E1001] Configuration file not found: cdd.config.yaml

  Hint: Run `cdd init` to create one, or pass `--config <path>`.
  Reference: https://github.com/jonasalessi/cdd-lint/blob/main/docs/errors.md#e1001
```

Any other failure is one message without a code. When a message has more
than one line, each further line starts with `  | `, so a name from your
project cannot pass for the hint or the reference. The
[exit codes](cli.md#exit-codes) are in the command reference.

## Input

### E1001

**Configuration file not found**

- **Cause:** there is no file at the default path, `cdd.config.yaml`, or at
  the path that `--config` names. `cdd` does not search parent directories.
- **Fix:** run `cdd init` to create the file, change to the directory that
  holds it, or pass `--config <path>`.

### E1002

**Configuration file is invalid**

- **Cause:** the file is not valid YAML, was written for another schema
  version, or has a setting that `cdd` does not accept. The message lists
  what is wrong.
- **Fix:** correct the settings listed, using
  [the configuration reference](cli.md#the-configuration-file). For a
  version 1 file, see [Upgrading](upgrading.md).

### E1003

**Invalid usage**

- **Cause:** a flag is unknown or has a value that `cdd` does not accept,
  `--staged` was given together with paths, or a path is outside the project.
- **Fix:** run the command with `--help` to see its flags and their values.
  Paths given to `cdd check` must be under the directory of the
  configuration.

### E1004

**Configuration file already exists**

- **Cause:** `cdd init` would replace a file, and there is no terminal to ask
  on.
- **Fix:** pass `--force` to overwrite it, or `--output <path>` to write
  another file.

### E1005

**No language detected**

- **Cause:** `cdd init` ran without questions and found no source file of a
  supported language.
- **Fix:** run it in the project's root directory, or pass `--languages`.

## Environment

### E2001

**Permission denied**

- **Cause:** your user may not read or write the file or directory in the
  message: the configuration, a source file, the report or the git hook.
- **Fix:** change its permissions or its owner. A source file that you do not
  want to measure can go in `exclude`.

### E2002

**Analysis timeout**

- **Cause:** the `timeout` of the configuration elapsed. The report covers
  the files analyzed before that, and the exit code is `2`.
- **Fix:** raise `timeout`, exclude generated code, or check fewer paths.

### E2003

**Not a git repository**

- **Cause:** `cdd check --staged` and `cdd hook git` need a git repository
  around the working directory.
- **Fix:** run the command inside a repository, or create one with
  `git init`.
