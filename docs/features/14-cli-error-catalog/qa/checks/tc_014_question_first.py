"""TC-014 (Q-1: b): a value that the interview could still make valid does
not stop init before its first question."""
from lib import Check

c = Check()
folder = c.project({"a.go": "package a\n"}, config=False)
r, asked = c.terminal(["init", "--languages", "go", "--points", "exception_handling=2"], folder, r"\bLanguages\b")
c.expect("the screen has something to judge", len(r.out) > 0, True)
c.expect("the first question, Languages, appears", asked, True)
c.done()
