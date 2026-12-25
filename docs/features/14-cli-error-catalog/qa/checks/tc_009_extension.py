"""TC-009: extension v0.5.0 classifies each outcome as it should. It reads
the extension from its tag, in the checkout beside the main cdd-lint one."""
import json
import os
import subprocess

from lib import ROOT, Check

c = Check()
common = subprocess.check_output(["git", "rev-parse", "--path-format=absolute", "--git-common-dir"], cwd=ROOT, text=True)
ext = os.path.join(os.path.dirname(os.path.dirname(common.strip())), "cdd-lint-vs-code")
source = c.folder("extension")
archive = subprocess.run(["git", "-C", ext, "archive", "v0.5.0", "src"], check=True, capture_output=True).stdout
subprocess.run(["tar", "-x", "-C", source], input=archive, check=True)
bundle = os.path.join(c.tmp, "classify.cjs")
subprocess.run([os.path.join(ext, "node_modules", ".bin", "esbuild"), "src/analysis/classifyRun.ts", "--bundle",
                "--platform=node", "--format=cjs", "--outfile=" + bundle, "--log-level=error"], cwd=source, check=True)
SCRIPT = ("const {classifyRun}=require(process.argv[1]);const i=JSON.parse(require('fs').readFileSync(0,'utf8'));"
          "console.log(classifyRun(i.run,i.path).kind)")


def classify(r, path):
    run = {"stdout": r.out, "stderr": r.err, "exitCode": r.code, "wasKilled": False}
    return subprocess.run(["node", "-e", SCRIPT, bundle], input=json.dumps({"run": run, "path": path}),
                          capture_output=True, text=True, check=True).stdout.strip()


def config(pattern, line, files=None):
    path = c.project(files)
    c.configure(path, (pattern, line))
    return path


broken = c.project(config=False)
c.write(broken, "cdd.config.yaml", "version: [\n")
skipped = config(r"^exclude:$", 'exclude:\n  - "src/skip/**"', {"src/skip/b.ts": "export const b = 1\n"})
for label, folder, path, want in (
        ("clean file", c.project(), "src/a.ts", "measured"),
        ("excluded file", skipped, "src/skip/b.ts", "not-applicable"),
        ("README.md", c.project(), "README.md", "not-applicable"),
        ("../x.ts", c.project(), "../x.ts", "not-applicable"),
        ("missing source", c.project(), "src/missing.ts", "failed"),
        ("missing configuration", c.project(config=False), "src/a.ts", "failed"),
        ("version: [", broken, "src/a.ts", "config-error"),
        ("version: 1", config(r"^version: 2.*$", "version: 1"), "src/a.ts", "config-error"),
        ("timeout: -5m", config(r"^timeout: .*$", "timeout: -5m"), "src/a.ts", "config-error"),
        ("timeout: 1ns", config(r"^timeout: .*$", "timeout: 1ns"), "src/a.ts", "not-measured")):
    print(f"\n{label}")
    r = c.run(["check", "--all", "--explain", "--format", "json", "--", path], folder)
    c.expect("classified as", classify(r, path), want)
c.done()
