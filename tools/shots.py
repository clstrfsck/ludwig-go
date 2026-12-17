"""Draw samples in colour schemes, to check the highlighting by eye.

Run it from the repository's root after `task build`, with the interactive
tests' environment and Pillow:

    uv run --project interactive-test --with pillow python tools/shots.py [--beside SCHEME] OUT [SCHEME...]
    uv run --project interactive-test --with pillow python tools/shots.py [--beside SCHEME] --samples OUT SCHEME [LANGUAGE...]

The first draws a Go sample, and writes OUT/SCHEME.png for each scheme, or
for every scheme `-C list` gives if none are named.

The second draws the sample of each language in one scheme, or of the
languages named, and writes OUT/LANGUAGE.png. A real grammar's sample is in
grammars/testdata, and a converted one's in syntax/testdata.

The schemes are micro's colour schemes, or TextMate themes if LUD_THEMES is
set. With --beside, they are themes, and each is drawn on the right of the
micro scheme SCHEME, with the name of each above it, to compare a theme
with the scheme it replaces.
"""

import json
import os
import subprocess
import sys
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT / "interactive-test"))

from conftest import Editor, _find_ludwig  # noqa: E402
from PIL import Image, ImageDraw, ImageFont  # noqa: E402

SRC = '''package main

import (
	"fmt"
	"os"
)

// Point is a place on the screen. TODO: 3D
type Point struct {
	X, Y int
}

/* distance returns how far p is
   from the origin. */
func (p Point) distance() float64 {
	if p.X < 0 || p.Y == 0x1F {
		return -1.5
	}
	s := fmt.Sprintf("%d,%d\\n", p.X, 'x')
	fmt.Fprintln(os.Stderr, s, `raw`, nil, true)
	return float64(len(s))
}
'''

COLUMNS, ROWS = 60, 24
CELL_W, CELL_H = 9, 17
NAMED = {"black": "#000000", "red": "#cd0000", "green": "#00cd00",
         "brown": "#cdcd00", "blue": "#0000ee", "magenta": "#cd00cd",
         "cyan": "#00cdcd", "white": "#e5e5e5"}


def _font():
    try:
        return ImageFont.truetype("/System/Library/Fonts/Menlo.ttc", 14)
    except OSError:
        return ImageFont.load_default()


def _colour(name, default):
    if name == "default":
        return default
    if len(name) == 6:
        return "#" + name
    return NAMED.get(name, "#ff00ff")


def _draw(ed, img, left, font):
    d = ImageDraw.Draw(img)
    for y in range(ROWS):
        row = ed.screen.buffer[y]
        for x in range(COLUMNS):
            cell = row[x]
            fg, bg = _colour(cell.fg, "#dddddd"), _colour(cell.bg, "#111111")
            if cell.reverse:
                fg, bg = bg, fg
            box = [left + x * CELL_W, y * CELL_H, left + (x + 1) * CELL_W, (y + 1) * CELL_H]
            d.rectangle(box, fill=bg)
            if cell.data.strip():
                d.text((box[0], box[1]), cell.data, fill=fg, font=font)
                if cell.bold:
                    d.text((box[0] + 1, box[1]), cell.data, fill=fg, font=font)


def _pane(exe, src, scheme, options, themes):
    img = Image.new("RGB", (COLUMNS * CELL_W, ROWS * CELL_H), "#808080")
    with tempfile.TemporaryDirectory() as tmp:
        tmp = Path(tmp)
        (tmp / "p").write_text(src)
        env = {"TERM": "xterm-256color", "SHELL": "/bin/sh", "LUD_COLORSCHEME": scheme}
        if themes:
            env["LUD_THEMES"] = "1"
        ed = Editor(exe, tmp, ["-M", "-I", *options, "p"], env, tmp / "keys.log")
        ed.settle(0.5)
        _draw(ed, img, 0, _font())
        ed.close()
    return img


def _shot(exe, src, scheme, options, beside):
    """Draws src in scheme, or, given beside, in the theme scheme to the
    right of the micro scheme beside, each with its name above it."""
    if beside is None:
        return _pane(exe, src, scheme, options, bool(os.environ.get("LUD_THEMES")))
    left = _pane(exe, src, beside, options, False)
    right = _pane(exe, src, scheme, options, True)
    gap = CELL_W
    img = Image.new("RGB", (left.width + gap + right.width, CELL_H + left.height), "#ffffff")
    d = ImageDraw.Draw(img)
    font = _font()
    d.text((0, 0), f"micro: {beside}", fill="#000000", font=font)
    d.text((left.width + gap, 0), f"theme: {scheme}", fill="#000000", font=font)
    img.paste(left, (0, CELL_H))
    img.paste(right, (left.width + gap, CELL_H))
    return img


def _samples():
    """Returns the path of each language's sample, by language. Of the
    languages that share a grammar, only the first is given."""
    table = json.loads((ROOT / "internal/grammar/data/languages.json").read_text())
    samples, grammars = {}, set()
    for lang in table["languages"] + table["textMateOnly"]:
        if lang.get("converted"):
            path = ROOT / "syntax/testdata" / f"{lang['fileType']}.sample"
        else:
            path = ROOT / "grammars/testdata" / f"{lang['grammar']}.sample"
        if path.exists() and lang["grammar"] not in grammars:
            samples[lang["fileType"]] = path
            grammars.add(lang["grammar"])
    return samples


def main():
    args = sys.argv[1:]
    beside = None
    if args[:1] == ["--beside"]:
        if len(args) < 2:
            sys.exit(__doc__)
        beside, args = args[1], args[2:]
    if args[:1] == ["--samples"]:
        if len(args) < 3:
            sys.exit(__doc__)
        out, scheme, wanted = Path(args[1]), args[2], args[3:]
        out.mkdir(parents=True, exist_ok=True)
        exe = _find_ludwig()
        for language, path in sorted(_samples().items()):
            if wanted and language not in wanted:
                continue
            img = _shot(exe, path.read_text(), scheme, ["-L", language], beside)
            img.save(out / f"{language}.png")
            print(language)
        return
    if not args:
        sys.exit(__doc__)
    out = Path(args[0])
    out.mkdir(parents=True, exist_ok=True)
    exe = _find_ludwig()
    env = dict(os.environ, LUD_THEMES="1") if beside is not None else None
    schemes = args[1:] or subprocess.run(
        [exe, "-C", "list"], capture_output=True, text=True, check=True, env=env).stdout.split()
    for scheme in schemes:
        _shot(exe, SRC, scheme, ["-L", "go"], beside).save(out / f"{scheme}.png")
        print(scheme)


if __name__ == "__main__":
    main()
