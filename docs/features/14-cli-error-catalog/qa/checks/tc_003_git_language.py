"""TC-003: E2003 whatever language git speaks. The stand-in's non-English
text is made up for this check; it is not a quote of a git translation."""
import os

from lib import Check

c = Check()
for label, text in (("control: English", "fatal: not a git repository (or any of the parent directories): .git"),
                    ("not English", "fatal: kein Git-Repository")):
    folder = c.folder("git-" + label.split(":")[0].replace(" ", "-"))
    git = os.path.join(folder, "git")
    c.write(folder, "git", f"#!/bin/sh\necho '{text}' >&2\nexit 128\n")
    os.chmod(git, 0o755)
    env = {**c.env, "PATH": folder + os.pathsep + c.env["PATH"]}
    for args in (["check", "--staged"], ["hook", "git"]):
        print(f"\n{label}: {text}")
        r = c.run(args, c.project(), env=env)
        c.expect("code", r.first, "cdd: [E2003] <text>", r.first.startswith("cdd: [E2003] "))
        c.expect("exit code", r.code, 1)
c.done()
