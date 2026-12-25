"""TC-001: every code outside the permission cases explains itself."""
import re

from inputs import TITLES, code_inputs
from lib import URL, Check

c = Check()
for code, exit_code, label, folder, args in code_inputs(c):
    print(f"\n{code} {label}")
    r = c.run(args, folder)
    lines = r.err.rstrip("\n").split("\n")
    c.expect("stderr has something to judge", len(r.err) > 0, True)
    c.expect("line 1", lines[0], f"cdd: [{code}] {TITLES[code]}: <message>",
             bool(re.match(rf"cdd: \[{code}\] {TITLES[code]}: \S", lines[0])))
    c.expect("the hint is on the line before the last", lines[-2] if len(lines) > 1 else "(no such line)",
             "  Hint: <text>", len(lines) > 2 and lines[-2].startswith("  Hint: ") and len(lines[-2]) > 10)
    c.expect("the link is the last line", lines[-1], f"  Reference: {URL}{code.lower()}")
    c.expect("exit code", r.code, exit_code)
    if code == "E2002":
        c.expect("partial=true on stdout", "partial=true" in r.out, True)
    if label == "version: 1":
        c.expect("the hint names cdd init --force", "`cdd init --force`" in "".join(lines[-2:-1]), True)
c.done()
