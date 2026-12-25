"""TC-016: messages outside the catalog and all exit codes match the base.
Both builds run in the same folder, so their paths compare."""
import os

from inputs import code_inputs, violating
from lib import BASE, Check

c = Check()
base = c.build(BASE)


def config(pattern, line, files=None):
    path = c.project(files)
    c.configure(path, (pattern, line))
    return path


def hooked(link=False):
    path = c.project()
    c.git_repo(path)
    os.makedirs(os.path.join(path, ".git", "hooks"), exist_ok=True)
    hook = os.path.join(path, ".git", "hooks", "pre-commit")
    c.write(path, "shared-hook", "#!/usr/bin/env node\n")
    os.symlink(os.path.join(path, "shared-hook"), hook) if link else c.write(
        path, ".git/hooks/pre-commit", "#!/usr/bin/env node\n")
    return path


skipped = config(r"^exclude:$", 'exclude:\n  - "src/skip/**"', {"src/skip/b.ts": "export const b = 1\n"})
for label, folder, args, failing in (
        ("file of no language", c.project(), ["check", "README.md"], True),
        ("excluded file", skipped, ["check", "src/skip/b.ts"], True),
        ("missing file", c.project(), ["check", "missing.ts"], True),
        ("unknown command", c.project(), ["nope"], True),
        ("extra argument", c.project(), ["init", "extra"], True),
        ("symlinked hook", hooked(link=True), ["hook", "git"], True),
        ("node hook", hooked(), ["hook", "git"], True),
        ("outputFile: ../x", config(r"^  outputFile: .*$", '  outputFile: "../x"'), ["check"], True),
        ("violation", violating(c), ["check"], False),
        ("clean run", c.project(), ["check"], False)):
    print(f"\n{label}")
    new, old = c.run(args, folder), c.run(args, folder, cdd=base)
    if failing:
        c.expect("stderr has something to judge", len(new.err) > 0, True)
    c.expect("stderr", new.err, old.err)
    c.expect("exit code", new.code, old.code)

print("\nexit codes of the TC-001 inputs")
for code, _, label, folder, args in code_inputs(c):
    c.expect(f"{code} {label}", c.run(args, folder, quiet=True).code, c.run(args, folder, cdd=base, quiet=True).code)
c.done()
