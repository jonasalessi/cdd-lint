"""TC-013: a value wrong only for the chosen language is still E1003."""
import os

from lib import Check

c = Check()
for args in (["--points", "exception_handling=2"], ["--items", "inheritance"]):
    print(f"\n{args}")
    folder = c.project({"a.go": "package a\n"}, config=False)
    r = c.run(["init", "--yes", "--languages", "go", *args], folder)
    c.expect("code", r.first, "cdd: [E1003] Invalid usage: <text>", r.first.startswith("cdd: [E1003] Invalid usage: "))
    c.expect("exit code", r.code, 1)
    c.expect("the folder", sorted(os.listdir(folder)), ["a.go"])
print("\ncontrol: an accepted value writes the file")
folder = c.project({"a.go": "package a\n"}, config=False)
c.run(["init", "--yes", "--languages", "go", "--points", "loop=2"], folder)
c.expect("the folder", sorted(os.listdir(folder)), ["a.go", "cdd.config.yaml"])
c.done()
