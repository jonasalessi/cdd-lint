"""TC-012: values that init accepts give the file that the base writes."""
import hashlib
import os

from lib import BASE, Check

c = Check()
base = c.build(BASE)


def written(cdd, args):
    folder = c.project({"src/a.go": "package a\n", "go.mod": "module example.com/a\n\ngo 1.27\n"}, config=False)
    r = c.run(["init", "--yes", *args], folder, cdd=cdd)
    file = os.path.join(folder, "cdd.config.yaml")
    data = open(file, "rb").read() if os.path.exists(file) else b""
    return r.code, len(data), hashlib.sha256(data).hexdigest()[:16]


for args in (["--limit", "0"], ["--limit", "1"], ["--points", "loop=0"], ["--timeout", "0"], ["--timeout", "1ns"],
             ["--languages", " go ,go"]):
    print(f"\n{args}")
    tree, old = written(c.cdd, args), written(base, args)
    c.expect("a file was written", tree[1] > 0, True)
    c.expect("exit code", tree[0], 0)
    c.expect("exit code, size and hash, against the base", tree, old)
c.done()
