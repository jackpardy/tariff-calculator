#!/usr/bin/env python3
"""Checks the documents' links: every link between them leads to a file, and
to a heading that's there. CI runs it (.github/workflows/deploy.yml, the
"changes" job), so moving or renaming a section can't leave links behind.

    python3 scripts/check-docs.py

A heading's link is as GitHub makes it: lower case, punctuation gone, spaces
as hyphens, and -1, -2 for the same heading again. An <a id="..."></a> counts
too. The log's new lines (knowledge/log/) link as from knowledge/log.md, where
they end up. Every page of knowledge/ must be listed in its folder's index.md.
"""
import os
import re
import subprocess
import sys

LINK = re.compile(r"\[(?:[^\[\]]|\[[^\]]*\])*\]\(([^)\s]+)\)")


def documents():
    out = subprocess.run(["git", "ls-files", "--cached", "--others", "--exclude-standard", "*.md"],
                         capture_output=True, text=True, check=True).stdout
    return [f for f in out.splitlines() if os.path.exists(f) and not f.startswith(".claude/")]


def prose(text):
    """The text without its code, which can hold what looks like a link."""
    text = re.sub(r"^```.*?^```", lambda m: "\n" * m[0].count("\n"), text, flags=re.S | re.M)
    return re.sub(r"`[^`\n]*`", "", text)


def slug(heading):
    heading = re.sub(r"\[([^\]]*)\]\([^)]*\)", r"\1", heading)
    heading = re.sub(r"[`*]", "", heading).strip().lower()
    return re.sub(r"[^\w\- ]", "", heading).replace(" ", "-")


def anchors(path):
    text = re.sub(r"^```.*?^```", "", open(path, encoding="utf-8").read(), flags=re.S | re.M)
    seen, out = {}, set(re.findall(r'<a id="([^"]+)"', text))
    for heading in re.findall(r"^#{1,6} +(.*)$", text, flags=re.M):
        s = slug(heading)
        n = seen.get(s, 0)
        seen[s] = n + 1
        out.add(f"{s}-{n}" if n else s)
    return out


def base(path):
    """The folder a document's links are from."""
    folder = os.path.dirname(path)
    if folder == "knowledge/log" and os.path.basename(path) != "README.md":
        return "knowledge"
    return folder


def problems():
    found, known = [], {}
    docs = documents()
    for doc in docs:
        text = prose(open(doc, encoding="utf-8").read())
        for m in LINK.finditer(text):
            link = m[1]
            if re.match(r"[a-z]+:", link):
                continue
            path, _, frag = link.partition("#")
            target = os.path.normpath(os.path.join(base(doc), path)) if path else doc
            line = text[:m.start()].count("\n") + 1
            if not os.path.exists(target):
                found.append(f"{doc}:{line}: {link}: no such file")
            elif frag and target.endswith(".md"):
                if target not in known:
                    known[target] = anchors(target)
                if frag not in known[target]:
                    found.append(f"{doc}:{line}: {link}: no such heading")
    for doc in docs:
        folder, name = os.path.split(doc)
        if not folder.startswith("knowledge") or folder == "knowledge/log" or name in ("index.md", "log.md"):
            continue
        index = os.path.join(folder, "index.md")
        if not os.path.exists(index):
            found.append(f"{folder}: no index.md")
        elif f"({name})" not in open(index, encoding="utf-8").read():
            found.append(f"{doc}: not listed in {index}")
    return found


if __name__ == "__main__":
    bad = problems()
    for p in bad:
        print(p)
    print(f"{len(bad)} problems" if bad else "The documents' links are fine")
    sys.exit(1 if bad else 0)
