"""TC-005: the failures that stay on stderr only."""
from lib import Check

c = Check()
configured = c.project()
c.configure(configured, (r"^  format: .*$", "  format: json"))
print("\ncontrol: --format json puts a document on stdout")
c.expect("stdout has a document", len(c.run(["check", "--format", "json", "missing.ts"], configured).out) > 0, True)
for label, args, folder in (("console", ["check", "--format", "console"], c.project(config=False)),
                            ("reporter.format: json", ["check", "missing.ts"], configured),
                            ("unknown format", ["check", "--format", "yaml"], c.project())):
    print(f"\n{label}")
    r = c.run(args, folder)
    c.expect("stdout", r.out, "")
    c.expect("stderr", r.first, "cdd: <text>", r.first.startswith("cdd: "))
    c.expect("exit code", r.code, 1)
c.done()
