"""TC-002: a denied file or folder gives E2001 and is named."""
import os
import re

from inputs import TITLES, denied_inputs
from lib import Check

c = Check()
print(f"user id {os.getuid()} (0 could open anything)")
c.expect("the user can be denied", os.getuid() != 0, True)
for label, names, folder, args in denied_inputs(c):
    print(f"\n{label}")
    r = c.run(args, folder)
    c.expect("code", r.first, "cdd: [E2001] Permission denied: <message>",
             r.first.startswith(f"cdd: [E2001] {TITLES['E2001']}: "))
    c.expect("exit code", r.code, 1)
    named = any(re.search(rf"(^|[ /]){re.escape(n)}(?=$|[ :])", r.first) for n in names)
    c.expect("the message names it", r.first.replace(c.tmp, "<tmp>"), " or ".join(names), named)
    c.expect("no temporary file name", ".tmp" in r.first, False)
c.done()
