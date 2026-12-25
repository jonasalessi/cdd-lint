"""TC-003: E2003 whatever language the user reads. Version 2: like a git with
translations, the stand-in chooses its language from the locale; the one of
version 1 ignored it. Its non-English text is made up."""
import os
import subprocess

from lib import Check

STAND_IN = """#!/bin/sh
case "${LC_ALL:-${LC_MESSAGES:-$LANG}}" in
  C | POSIX | "") echo "fatal: not a git repository (or any of the parent directories): .git" >&2 ;;
  *) echo "fatal: kein Git-Repository" >&2 ;;
esac
exit 128
"""

c = Check()
folder = c.folder("stand-in")
c.write(folder, "git", STAND_IN)
git = os.path.join(folder, "git")
os.chmod(git, 0o755)
clean = {k: v for k, v in c.env.items() if k not in ("LC_ALL", "LC_MESSAGES", "LANG", "LANGUAGE")}
clean["PATH"] = folder + os.pathsep + clean["PATH"]
for label, locale, says in (("control: LC_ALL=C", {"LC_ALL": "C"}, "fatal: not a git repository"),
                            ("LC_ALL=de_DE.UTF-8", {"LC_ALL": "de_DE.UTF-8"}, "fatal: kein Git-Repository"),
                            ("LANG=de_DE.UTF-8", {"LANG": "de_DE.UTF-8"}, "fatal: kein Git-Repository")):
    env = {**clean, **locale}
    print(f"\n{label}")
    said = subprocess.run([git], env=env, capture_output=True, text=True).stderr.strip()
    c.expect("the stand-in on its own says", said, says, said.startswith(says))
    for args in (["check", "--staged"], ["hook", "git"]):
        r = c.run(args, c.project(), env=env)
        c.expect("code", r.first, "cdd: [E2003] <text>", r.first.startswith("cdd: [E2003] "))
        c.expect("exit code", r.code, 1)
c.done()
