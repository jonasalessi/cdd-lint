"""Shared by the QA checks: builds cdd, makes throwaway projects, compares.

Every check runs from the project root as `python3 -B <check> [commit]`. It
builds the working tree, or the given commit. Everything it makes lives in
one temporary folder, which it removes.
"""
import atexit
import fcntl
import os
import pty
import re
import select
import shutil
import signal
import struct
import subprocess
import sys
import tempfile
import termios
import time

ROOT = subprocess.check_output(["git", "rev-parse", "--show-toplevel"], text=True).strip()
BASE = "e899fa3"
URL = "https://github.com/jonasalessi/cdd-lint/blob/main/docs/errors.md#"
CLEAN = "export class Greeter {\n  greet(n: string): string {\n    if (n) { return n; }\n    return 'hi';\n  }\n}\n"
OVER = ("export class Order {\n  price(a: number, b: number): number {\n"
        + "".join(f"    if (a > {i} && b > {i}) {{ return a + {i}; }}\n" for i in range(6))
        + "    return 0;\n  }\n}\n")


class Run:
    def __init__(self, out, err, code):
        self.out, self.err, self.code = out, err, code

    @property
    def first(self):
        return self.err.split("\n")[0]


def visible(text):
    """Text for the evidence file: control characters spelled out."""
    return "".join(c if c == "\n" or c.isprintable() else repr(c)[1:-1] for c in text)


class Check:
    def __init__(self):
        self.failed = self.passed = self.count = 0
        self.tmp = os.path.realpath(tempfile.mkdtemp(prefix="cdd-qa-"))
        atexit.register(self.remove)
        self.home = self.folder("home")
        self.env = {**os.environ, "HOME": self.home, "TERM": "xterm-256color"}
        ref = sys.argv[1] if len(sys.argv) > 1 else None
        self.cdd = self.build(ref)

    def remove(self):
        for parent, folders, _ in os.walk(self.tmp):
            for f in folders:
                if not os.path.islink(os.path.join(parent, f)):
                    os.chmod(os.path.join(parent, f), 0o755)
        shutil.rmtree(self.tmp)

    def folder(self, name):
        path = os.path.join(self.tmp, name)
        os.makedirs(path)
        return path

    def build(self, ref):
        """Builds with the user's Go caches; only cdd itself gets the scratch HOME."""
        source, name = ROOT, "tree"
        if ref:
            name, source = ref, self.folder("source-" + ref)
            archive = subprocess.run(["git", "archive", ref], cwd=ROOT, check=True, capture_output=True).stdout
            subprocess.run(["tar", "-x", "-C", source], input=archive, check=True)
        binary = os.path.join(self.tmp, "cdd-" + name)
        subprocess.run(["go", "build", "-trimpath", "-buildvcs=false", "-o", binary, "./cmd/cdd"],
                       cwd=source, check=True)
        head = subprocess.check_output(["git", "rev-parse", "--short", ref or "HEAD"], cwd=ROOT, text=True).strip()
        dirty = "" if ref else subprocess.check_output(
            ["git", "status", "--porcelain", "--", "*.go", "go.mod"], cwd=ROOT, text=True).strip()
        print(f"build under test: {head}{' + local Go changes' if dirty else ''} ({name})")
        return binary

    def git_repo(self, path):
        subprocess.run(["git", "init", "-q", path], check=True, env=self.env)

    def project(self, files=None, config=True):
        """A TypeScript project with a strict limit of 7, in a new folder."""
        self.count += 1
        path = self.folder(f"project-{self.count}")
        for name, text in (files or {"src/a.ts": CLEAN, "README.md": "docs\n"}).items():
            self.write(path, name, text)
        if config:
            made = subprocess.run([self.cdd, "init", "--yes", "--languages", "typescript"], cwd=path, env=self.env,
                                  capture_output=True, text=True)
            assert made.returncode == 0, made.stderr
        return path

    def write(self, path, name, text):
        full = os.path.join(path, name)
        os.makedirs(os.path.dirname(full), exist_ok=True)
        with open(full, "w") as f:
            f.write(text)

    def configure(self, path, *changes):
        """Replaces whole lines of the configuration; each must be there."""
        full = os.path.join(path, "cdd.config.yaml")
        text = open(full).read()
        for pattern, line in changes:
            text, n = re.subn(pattern, lambda _: line, text, count=1, flags=re.M)
            assert n == 1, f"the configuration has no line {pattern}"
        open(full, "w").write(text)

    def run(self, args, cwd, cdd=None, env=None, quiet=False):
        try:
            p = subprocess.run([cdd or self.cdd, *args], cwd=cwd, env=env or self.env, stdin=subprocess.DEVNULL,
                               capture_output=True, timeout=30)
        except subprocess.TimeoutExpired:
            print(f"  cdd {visible(' '.join(args))[:200]}: stopped after 30 s")
            return Run("", "stopped after 30 s", -1)
        r = Run(p.stdout.decode("utf-8", "replace"), p.stderr.decode("utf-8", "replace"), p.returncode)
        if not quiet:
            self.show(args, r)
        return r

    def show(self, args, r):
        print(f"  $ cdd {visible(' '.join(args))[:200]}\n    exit {r.code}")
        for name, text in (("stdout", r.out), ("stderr", r.err)):
            shown = visible(text).replace(self.tmp, "<tmp>").rstrip("\n")
            print(f"    {name}: " + ("(empty)" if not text else shown.replace("\n", "\n      | ")))

    def terminal(self, args, cwd, question, limit=20):
        """Runs cdd in a pseudo-terminal; ctrl-c once the question is on it."""
        pid, fd = pty.fork()
        if pid == 0:
            fcntl.ioctl(0, termios.TIOCSWINSZ, struct.pack("HHHH", 40, 120, 0, 0))
            os.chdir(cwd)
            os.execve(self.cdd, [self.cdd, *args], self.env)
        seen, asked, end = b"", False, time.time() + limit
        while time.time() < end:
            if select.select([fd], [], [], 0.2)[0]:
                try:
                    data = os.read(fd, 65536)
                except OSError:
                    break
                if not data:
                    break
                seen += data
            elif not asked and re.search(question, plain(seen)):
                asked = True
                os.write(fd, b"\x03")
        else:
            os.kill(pid, signal.SIGKILL)
            print(f"  stopped after {limit} s")
        _, status = os.waitpid(pid, 0)
        os.close(fd)
        r = Run(plain(seen), "", os.waitstatus_to_exitcode(status))
        print(f"  [terminal] $ cdd {' '.join(args)}\n    exit {r.code}, question on screen: {asked}")
        lines = [s for s in dict.fromkeys(x.rstrip() for x in r.out.split("\n")) if s.strip()]
        print("    screen:\n      | " + "\n      | ".join(visible(x) for x in lines[:40]))
        return r, asked

    def expect(self, label, got, want, ok=None):
        good = got == want if ok is None else ok
        self.passed, self.failed = self.passed + good, self.failed + (not good)
        print(f"  {'ok  ' if good else 'FAIL'} {label}: got {short(got)}, want {short(want)}")

    def done(self):
        print(f"\n{self.passed} held, {self.failed} failed")
        sys.exit(1 if self.failed or not self.passed else 0)


def short(value):
    text = value if isinstance(value, str) else repr(value)
    text = visible(text).replace("\n", "\\n")
    return text if len(text) <= 260 else f"{text[:200]}... ({len(text)} characters)"


def plain(data):
    """Terminal output without its escape sequences."""
    text = data.decode("utf-8", "replace")
    text = re.sub(r"\x1b\][^\x07\x1b]*(\x07|\x1b\\)", "", text)
    text = re.sub(r"\x1b\[[0-9;?<>=]*[ -/]*[@-~]", "", text)
    return re.sub(r"\x1b.", "", text).replace("\r", "\n")
