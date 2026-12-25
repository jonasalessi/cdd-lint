"""TC-019: the time of init grows with the number of ids, not faster. Four
times the ids for 16 times the time would be quadratic; the check draws the
line halfway, at 8."""
import os
import statistics
import subprocess

from lib import Check

c = Check()


def cpu(ids):
    """CPU seconds of one init with that many ids."""
    folder = c.project({"a.go": "package a\n"}, config=False)
    args = [c.cdd, "init", "--yes", "--languages", "go", "--items", ",".join(["loop"] * ids)]
    p = subprocess.Popen(args, cwd=folder, env=c.env, stdout=subprocess.DEVNULL, stderr=subprocess.PIPE)
    err = p.stderr.read()
    _, status, usage = os.wait4(p.pid, 0)
    p.returncode = os.waitstatus_to_exitcode(status)
    assert p.returncode == 0, err
    return usage.ru_utime + usage.ru_stime


rounds = {n: [cpu(n) for _ in range(9)] for n in (1, 40_000, 160_000)}
for n, times in rounds.items():
    print(f"  {n} ids: " + " ".join(f"{t * 1000:.1f}" for t in times) + " ms CPU")
start, small, large = (statistics.median(t) for t in rounds.values())
print(f"  medians: {start * 1000:.1f}, {small * 1000:.1f}, {large * 1000:.1f} ms")
c.expect("the small run is measurable above startup", round((small - start) * 1000, 1), "over 1 ms", small - start > 0.001)
growth = (large - start) / max(small - start, 1e-9)
c.expect("growth for 4 times the ids", round(growth, 1), "under 8", growth < 8)
c.done()
