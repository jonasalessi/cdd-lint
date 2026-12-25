"""TC-008: an ESC character in a file name never reaches the output raw."""
import json
import xml.etree.ElementTree as ET

from lib import Check

c = Check()
name = "bad\x1b[31m.yaml"
for fmt in (None, "markdown", "json", "xml"):
    print(f"\n{fmt or 'text'}")
    r = c.run(["check", "--config", name, *(["--format", fmt] if fmt else [])], c.project())
    c.expect("the name is in stderr", "[31m.yaml" in r.err, True)
    c.expect("raw ESC in stderr", r.err.count("\x1b"), 0)
    c.expect("raw ESC in stdout", r.out.count("\x1b"), 0)
    if fmt:
        c.expect("the name is in stdout", "[31m.yaml" in r.out, True)
    if fmt in ("json", "xml"):
        try:
            got = json.loads(r.out)["error"]["message"] if fmt == "json" else ET.fromstring(r.out.encode()).find("message").text
        except (ValueError, KeyError, AttributeError, ET.ParseError) as err:
            got = f"does not parse: {err}"
        c.expect("it parses", got, "<message with the name>", "[31m.yaml" in got)
c.done()
