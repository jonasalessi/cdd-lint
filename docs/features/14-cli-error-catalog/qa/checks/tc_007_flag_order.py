"""TC-007: the error document does not depend on the order of the flags."""
import json

from lib import Check

c = Check()
for args in (["check", "--format", "json", "--nope"], ["check", "--nope", "--format", "json"]):
    print()
    r = c.run(args, c.project())
    try:
        got = json.loads(r.out)["error"]["code"]
    except (ValueError, KeyError) as err:
        got = f"no document ({type(err).__name__}), stdout {len(r.out)} characters"
    c.expect("the document's code", got, "E1003")
    c.expect("stderr", r.first, "cdd: [E1003] Invalid usage: unknown flag: --nope")
    c.expect("exit code", r.code, 1)
c.done()
