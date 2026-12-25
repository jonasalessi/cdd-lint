"""TC-004: a failed check writes one document in the format of --format.

Version 2: an empty expected value fails. In version 1 it was "found" in any
output, so two markdown checks held on the base without judging anything."""
import json
import re
import xml.etree.ElementTree as ET

from inputs import TITLES
from lib import URL, Check

FIELDS = ("code", "title", "message", "hint", "docs_url")


def parse(fmt, text):
    """The fields of the only document in text, or why there is none."""
    try:
        if fmt == "json":
            doc = json.loads(text)
            return doc["error"] if list(doc) == ["error"] else f"keys {list(doc)}"
        root = ET.fromstring(text.encode())
        found = {e.tag: e.text for e in root}
        return {**({"code": root.get("code")} if root.get("code") else {}), **found} if root.tag == "error" else root.tag
    except (ValueError, KeyError, ET.ParseError) as err:
        return f"not a document: {err}"


c = Check()
invalid = c.project()
c.configure(invalid, (r"^timeout: .*$", "timeout: -5m"))
for label, code, folder, extra in (("no configuration", "E1001", c.project(config=False), []),
                                   ("timeout: -5m", "E1002", invalid, []),
                                   ("README.md", None, c.project(), ["README.md"])):
    print(f"\n{label}")
    text = c.run(["check", *extra], folder)
    c.expect("stderr has something to judge", len(text.err) > 0, True)
    want = {"message": text.err.removeprefix("cdd: ").rstrip("\n")}
    if code:
        m = re.fullmatch(r"cdd: \[\w+\] [^:]+: (.*)\n\n  Hint: (.*)\n  Reference: (.*)\n", text.err, re.S)
        c.expect("stderr is a text block", bool(m), True)
        parts = m.groups() if m else ("", "", "")
        want = dict(zip(FIELDS, (code, TITLES[code], parts[0], parts[1], URL + code.lower())))
    for fmt in ("json", "xml", "markdown"):
        r = c.run(["check", "--format", fmt, *extra], folder)
        c.expect(f"{fmt}: stderr same as without the flag", r.err == text.err, True)
        c.expect(f"{fmt}: exit code", r.code, 1)
        if fmt != "markdown":
            c.expect(f"{fmt}: the one document", parse(fmt, r.out), want)
            continue
        c.expect("markdown: documents", r.out.count("# cdd check\n"), 1)
        for name, value in want.items():
            shown = value.replace("\n", "\n    ") if name == "message" else value
            c.expect(f"markdown: {name}", bool(shown) and shown in r.out, True)
        if not code:
            c.expect("markdown: no hint or reference", "Hint:" in r.out or "Reference:" in r.out, False)
c.done()
