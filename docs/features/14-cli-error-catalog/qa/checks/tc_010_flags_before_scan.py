"""TC-010: init rejects a bad value before it scans. An unreadable subfolder
stops every run that gets as far as the scan."""
import os

from lib import Check

c = Check()


def locked():
    path = c.project()
    os.makedirs(os.path.join(path, "locked"))
    os.chmod(os.path.join(path, "locked"), 0)
    return path


print("\ncontrol: no bad flag")
r = c.run(["init", "--yes", "--force"], locked())
c.expect("the control reaches the scan", r.first, "cdd: <...> locked <...>", "locked" in r.first)
c.expect("the control's code", r.first, "cdd: [E2001] <text>", r.first.startswith("cdd: [E2001] "))
for flag, value in (("--languages", "rust"), ("--project-type", "brownfield"), ("--legacy-mode", "strict"),
                    ("--limit", "-1"), ("--items", "karma"), ("--points", "loop"), ("--points", "karma=1"),
                    ("--points", "loop=-1"), ("--timeout", "-1ns")):
    print(f"\n{flag} {value}")
    r = c.run(["init", "--yes", "--force", flag, value], locked())
    c.expect("stopped before the scan", "locked" in r.err, False)
    c.expect("code", r.first, "cdd: [E1003] <text>", r.first.startswith("cdd: [E1003] "))
    c.expect("exit code", r.code, 1)
c.done()
