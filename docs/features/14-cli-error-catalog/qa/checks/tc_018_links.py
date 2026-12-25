"""TC-018: every printed link and every link of the two pages has a target."""
import os
import re

from inputs import code_inputs, denied_inputs
from lib import ROOT, Check

SITE = "https://github.com/jonasalessi/cdd-lint/blob/main/"


def slug(heading):
    """GitHub's anchor of a heading."""
    return re.sub(r"[^\w\- ]", "", heading.strip().lower()).replace(" ", "-")


def target(path, anchor):
    full = os.path.join(ROOT, path)
    if not os.path.exists(full):
        return f"no file {path}"
    if anchor and anchor not in [slug(h) for h in re.findall(r"^#+ (.+)$", open(full).read(), re.M)]:
        return f"no heading #{anchor} in {path}"
    return "found"


c = Check()
printed = set()
runs = [(f, a) for _, _, _, f, a in code_inputs(c)] + [(f, a) for _, _, f, a in denied_inputs(c)]
for folder, args in runs:
    printed |= set(re.findall(r"Reference: (\S+)", c.run(args, folder, quiet=True).err))
print("\nprinted links")
c.expect("links printed", len(printed), 8)
for url in sorted(printed):
    path, _, anchor = url.removeprefix(SITE).partition("#")
    c.expect(url, target(path, anchor) if url.startswith(SITE) else "another site", "found")
for page in ("docs/errors.md", "docs/editor-integration.md", "README.md"):
    print(f"\n{page}")
    links = [x for x in re.findall(r"\]\(([^)]+)\)", open(os.path.join(ROOT, page)).read()) if "://" not in x]
    if page == "README.md":
        links = [x for x in links if "errors.md" in x]
    c.expect("links to judge", len(links) > 0, True)
    for link in links:
        path, _, anchor = link.partition("#")
        path = os.path.normpath(os.path.join(os.path.dirname(page), path)) if path else page
        c.expect(link, target(path, anchor), "found")
c.done()
