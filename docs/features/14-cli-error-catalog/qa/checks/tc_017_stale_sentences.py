"""TC-017: no document still makes a statement that the change made false."""
import os

from lib import ROOT

failed = 0
for path, words in (("docs/features/01-init/task2.md", "exists; pass --force to overwrite"),
                    ("docs/features/08-git-hook/task.md", "so a command can print `not a git repository`"),
                    ("docs/errors.md", "A failure that you can fix has a stable code.")):
    lines = open(os.path.join(ROOT, path)).read().split("\n")
    assert len(lines) > 10, path
    hits = [(n, s.strip()) for n, s in enumerate(lines, 1) if words in s]
    failed += bool(hits)
    print(f"{'FAIL' if hits else 'ok  '} {path} ({len(lines)} lines): \"{words}\" found {len(hits)} times, want 0")
    for n, s in hits:
        print(f"     {path}:{n}: {s}")
print(f"\n{3 - failed} held, {failed} failed")
raise SystemExit(1 if failed else 0)
