"""The inputs that several checks share."""
import os

from lib import OVER

TITLES = {
    "E1001": "Configuration file not found",
    "E1002": "Configuration file is invalid",
    "E1003": "Invalid usage",
    "E1004": "Configuration file already exists",
    "E1005": "No language detected",
    "E2001": "Permission denied",
    "E2002": "Analysis timeout",
    "E2003": "Not a git repository",
}


def code_inputs(c):
    """(code, exit code, label, folder, arguments) of every input of TC-001."""
    def config(pattern, line):
        path = c.project()
        c.configure(path, (pattern, line))
        return path

    repo = c.project(config=False)
    c.git_repo(repo)
    broken = c.project(config=False)
    c.write(broken, "cdd.config.yaml", "version: [\n")
    outside_repo = c.project()
    c.git_repo(outside_repo)
    elsewhere = os.path.join(c.project(), "cdd.config.yaml")
    return [
        ("E1001", 1, "check without a configuration", c.project(config=False), ["check"]),
        ("E1001", 1, "hook git without a configuration", repo, ["hook", "git"]),
        ("E1002", 1, "version: [", broken, ["check"]),
        ("E1002", 1, "version: 1", config(r"^version: 2.*$", "version: 1"), ["check"]),
        ("E1002", 1, "timeout: -5m", config(r"^timeout: .*$", "timeout: -5m"), ["check"]),
        ("E1003", 1, "unknown flag", c.project(), ["check", "--nope"]),
        ("E1003", 1, "flag of the wrong type", c.project(config=False), ["init", "--limit", "many"]),
        ("E1003", 1, "unknown format", c.project(), ["check", "--format", "yaml"]),
        ("E1003", 1, "staged with a path", c.project(), ["check", "--staged", "src"]),
        ("E1003", 1, "path outside the project", c.project(), ["check", "../x.ts"]),
        ("E1003", 1, "configuration outside the repository", outside_repo, ["hook", "git", "--config", elsewhere]),
        ("E1004", 1, "init over a file", c.project(), ["init", "--yes"]),
        ("E1005", 1, "init in an empty folder", c.folder("empty"), ["init", "--yes"]),
        ("E2002", 2, "timeout: 1ns", config(r"^timeout: .*$", "timeout: 1ns"), ["check"]),
        ("E2003", 1, "check --staged outside a repository", c.project(), ["check", "--staged"]),
        ("E2003", 1, "hook git outside a repository", c.project(), ["hook", "git"]),
    ]


def denied_inputs(c):
    """(label, accepted names in the message, folder, arguments) of TC-002."""
    def deny(path, name, mode=0):
        os.chmod(os.path.join(path, name), mode)
        return path

    def reporting(file):
        path = c.project()
        c.configure(path, (r"^  outputFile: .*$", f'  outputFile: "{file}"'))
        return path

    def repo():
        path = c.project()
        c.git_repo(path)
        os.makedirs(os.path.join(path, ".git", "hooks"), exist_ok=True)
        return path

    report = reporting("report.md")
    c.write(report, "report.md", "old")
    report_folder = reporting("out/report.md")
    os.makedirs(os.path.join(report_folder, "out"))
    hook = repo()
    c.write(hook, ".git/hooks/pre-commit", "#!/bin/sh\n")
    target = c.project(config=False)
    return [
        ("configuration", ["cdd.config.yaml"], deny(c.project(), "cdd.config.yaml"), ["check"]),
        ("source file", ["src/a.ts"], deny(c.project(), "src/a.ts"), ["check"]),
        ("existing report", ["report.md"], deny(report, "report.md"), ["check"]),
        ("report folder", ["out/report.md", "out"], deny(report_folder, "out", 0o555), ["check"]),
        ("existing hook", ["pre-commit"], deny(hook, ".git/hooks/pre-commit"), ["hook", "git"]),
        ("hooks folder", ["hooks/pre-commit", "hooks"], deny(repo(), ".git/hooks", 0o555), ["hook", "git"]),
        ("folder init writes to", ["cdd.config.yaml", "."], deny(target, ".", 0o555),
         ["init", "--yes", "--languages", "typescript"]),
    ]


def violating(c):
    return c.project({"src/order.ts": OVER})
