"""Fetch the TextMate themes that Ludwig vendors into themes/.

Run it from the repository's root:

    python3 tools/vendor_themes.py [ID...]

It fetches each theme of Shiki's tm-themes collection, or only those named,
from a pinned commit, and writes themes/ID.json, where ID is the theme's
Shiki ID. The collection's README gives each theme's source and licence.
Themes whose licence is not in LICENCES are left out.

JSON has no comments, so the theme's source and licence, with the licence's
text, go into its "information_for_contributors" field, which VS Code
ignores. The licence's text is fetched from the theme's source repository at
the commit the source is given at, and must be the licence the README
names. cmd/ludwiggrambld refuses a theme without these notes.

To update the themes, change COMMIT here and run it again.
"""

import json
import re
import sys
import urllib.error
import urllib.request
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
OUT = ROOT / "themes"

COMMIT = "8f1828ebccc57930cf0adde9b35ae929584fe191"
SHIKI = f"https://raw.githubusercontent.com/shikijs/textmate-grammars-themes/{COMMIT}/packages/tm-themes/"

# The licences Ludwig accepts, and a phrase each one's text contains.
LICENCES = {
    "MIT": "Permission is hereby granted, free of charge",
    "Apache-2.0": "Apache License",
}

LICENCE_FILES = ["LICENSE", "LICENSE.md", "LICENSE.txt", "License", "license"]

# Themes whose repository had no licence file at the source's commit: where
# the licence's text is instead, and why it applies.
LICENCE_OVERRIDES = {
    "poimandres": dict(
        licence_url=("https://raw.githubusercontent.com/drcmda/poimandres-theme/"
                     "13e85e5d69a8376c7656e40c6ef80f3893059307/LICENSE"),
        licence_note=("At the source's commit, the repository had no licence file, and its package.json "
                      "gave the licence as MIT. The MIT licence file was added later, in the commit "
                      "\"Add license file\".")),
}

ROW = re.compile(
    r"^\| [^|]+ \| `(?P<id>[^`]+)` \| \[[^]]+\]\((?P<source>[^)]+)\) \| "
    r"\[(?P<licence>[^]]+)\]\((?P<licence_url>[^)]+)\) \|")
BLOB = re.compile(r"^https://github\.com/(?P<repo>[^/]+/[^/]+)/blob/(?P<commit>[0-9a-f]{40})/")
RAW = re.compile(r"^https://raw\.githubusercontent\.com/[^/]+/[^/]+/[^/]+/(?P<path>.+)$")


def fetch(url):
    with urllib.request.urlopen(url, timeout=60) as response:
        return response.read().decode("utf-8")


def catalogue():
    """Returns each theme of the README, by ID: its source, its licence,
    and where the licence's text is at the source's commit."""
    themes = {}
    for line in fetch(SHIKI + "README.md").splitlines():
        row = ROW.match(line)
        if not row:
            continue
        blob, raw = BLOB.match(row["source"]), RAW.match(row["licence_url"])
        if not blob or not raw:
            sys.exit(f"{row['id']}: cannot read the source or licence of: {line}")
        themes[row["id"]] = dict(
            source=row["source"], licence=row["licence"],
            licence_url=(f"https://raw.githubusercontent.com/{blob['repo']}/{blob['commit']}/"
                         f"{raw['path']}"))
        themes[row["id"]].update(LICENCE_OVERRIDES.get(row["id"], {}))
    return themes


def fetch_licence(entry):
    """Returns the licence's text, and sets where it was found. The README
    names the licence file as it is now, so if that file was not at the
    source's commit, the usual names are tried."""
    base, _, readme_name = entry["licence_url"].rpartition("/")
    for name in dict.fromkeys([readme_name, *LICENCE_FILES]):
        url = f"{base}/{name}"
        try:
            text = fetch(url)
        except urllib.error.HTTPError:
            continue
        entry["licence_url"] = url
        return text
    raise ValueError(f"{entry['licence_url']}: no licence file at the source's commit")


def notes(entry):
    text = fetch_licence(entry)
    if LICENCES[entry["licence"]] not in text:
        raise ValueError(f"{entry['licence_url']} is not the {entry['licence']} licence")
    lines = [
        f"Source: {entry['source']}",
        f"Fetched from: {SHIKI}themes/",
        "Shiki's copy, built from the source.",
    ]
    if "licence_note" in entry:
        lines.append(entry["licence_note"])
    lines.append(f"Licence: {entry['licence']}, as given at {entry['licence_url']}:")
    lines.append("")
    lines.extend(text.strip("\n").splitlines())
    return lines


def vendor(name, entry):
    theme = json.loads(fetch(f"{SHIKI}themes/{name}.json"))
    theme.pop("information_for_contributors", None)
    out = {"information_for_contributors": notes(entry), **theme}
    path = OUT / f"{name}.json"
    path.write_text(json.dumps(out, indent="\t", ensure_ascii=False) + "\n", encoding="utf-8")
    print(f"{path.relative_to(ROOT)}: {entry['licence']}")


def main(names):
    themes = catalogue()
    unknown = [n for n in names if n not in themes]
    if unknown:
        sys.exit(f"unknown themes: {', '.join(unknown)}")
    OUT.mkdir(exist_ok=True)
    failed = []
    for name in names or sorted(themes):
        entry = themes[name]
        if entry["licence"] not in LICENCES:
            print(f"{name}: left out, as its licence is {entry['licence']}")
            continue
        try:
            vendor(name, entry)
        except ValueError as e:
            failed.append(f"{name}: {e}")
    if failed:
        sys.exit("\n".join(failed))


if __name__ == "__main__":
    main(sys.argv[1:])
