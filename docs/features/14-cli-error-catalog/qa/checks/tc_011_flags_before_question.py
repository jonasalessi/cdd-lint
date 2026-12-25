"""TC-011: in a terminal, a bad value stops init before the first question."""
from lib import Check

c = Check()
QUESTION = r"already exists\. Overwrite\?"
print("\ncontrol: init over an existing file, then ctrl-c")
r, asked = c.terminal(["init"], c.project(), QUESTION)
c.expect("the control asks to overwrite", asked, True)
c.expect("exit code after ctrl-c", r.code, 130)
print("\ninit --limit -1 over an existing file")
r, asked = c.terminal(["init", "--limit", "-1"], c.project(), QUESTION)
c.expect("a question", asked, False)
c.expect("E1003 on the screen", "[E1003] Invalid usage: limit -1" in r.out, True)
c.expect("exit code", r.code, 1)
c.done()
