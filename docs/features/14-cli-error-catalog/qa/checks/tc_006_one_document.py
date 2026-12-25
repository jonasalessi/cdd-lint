"""TC-006: a run with a report writes no error document, and an error leaves
outputFile alone."""
import json
import os
import xml.etree.ElementTree as ET

from inputs import violating
from lib import Check

c = Check()
slow = c.project()
c.configure(slow, (r"^timeout: .*$", "timeout: 1ns"))
for label, folder, code, key, value in (("violation", violating(c), 1, "blocked", True),
                                        ("timeout: 1ns", slow, 2, "partial", True)):
    print(f"\n{label}")
    r = c.run(["check", "--format", "json"], folder)
    try:
        doc = json.loads(r.out)
    except ValueError as err:
        doc = {"unreadable": str(err)}
    c.expect("json: one report", ("summary" in doc, "error" in doc), (True, False))
    c.expect(f"json: {key}", doc.get(key), value)
    c.expect("json: exit code", r.code, code)
    r = c.run(["check", "--format", "xml"], folder)
    try:
        root = ET.fromstring(r.out.encode())
        got = (root.tag, root.get(key), len(root.findall(".//error")))
    except ET.ParseError as err:
        got = str(err)
    c.expect("xml: one report", got, ("report", "true", 0))
    c.expect("xml: exit code", r.code, code)

print("\noutputFile")
folder = c.project()
c.configure(folder, (r"^  outputFile: .*$", '  outputFile: "report.json"'))
c.write(folder, "report.json", "old")
r = c.run(["check", "--format", "json", "missing.ts"], folder)
c.expect("an error document on stdout", '"error"' in r.out, True)
c.expect("the file", open(os.path.join(folder, "report.json")).read(), "old")
c.run(["check", "--format", "json"], folder)
c.expect("control: a run that works replaces the file",
         open(os.path.join(folder, "report.json")).read() != "old", True)
c.done()
