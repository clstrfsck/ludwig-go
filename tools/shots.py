"""Draw samples in colour schemes with micro's highlighter and with the
TextMate engine, side by side, to compare them by eye.

Run it from the repository's root after `task build`, with the interactive
tests' environment and Pillow:

    uv run --project interactive-test --with pillow python tools/shots.py OUT [SCHEME...]
    uv run --project interactive-test --with pillow python tools/shots.py --samples OUT SCHEME [LANGUAGE...]

The first draws a Go sample, and writes OUT/SCHEME.png for each scheme, or
for every scheme `-C list` gives if none are named.

The second draws the sample of each language in one scheme, or of the
languages named, and writes OUT/LANGUAGE.png. A real grammar's sample is in
grammars/testdata, and a converted one's in syntax/testdata. A language
only TextMate highlights has no picture from micro.

Either way, micro is on the left and TextMate on the right.
"""

import json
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
GAP = 20
ENGINES = [{}, {"LUD_TEXTMATE": "1"}]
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


def _shot(exe, src, scheme, options, engines):
    """Draws src with each of engines, or leaves a gap for None."""
    font = _font()
    width = COLUMNS * CELL_W
    img = Image.new("RGB", (len(engines) * width + GAP, ROWS * CELL_H), "#808080")
    for i, engine in enumerate(engines):
        if engine is None:
            continue
        with tempfile.TemporaryDirectory() as tmp:
            tmp = Path(tmp)
            (tmp / "p").write_text(src)
            env = {"TERM": "xterm-256color", "SHELL": "/bin/sh",
                   "LUD_COLORSCHEME": scheme, **engine}
            ed = Editor(exe, tmp, ["-M", "-I", *options, "p"], env, tmp / "keys.log")
            ed.settle(0.5)
            _draw(ed, img, i * (width + GAP), font)
            ed.close()
    return img


def _samples():
    """Returns each language with a sample, and the sample's path and
    whether micro highlights the language, by language."""
    table = json.loads((ROOT / "internal/grammar/data/languages.json").read_text())
    samples = {}
    for lang in table["languages"] + table["textMateOnly"]:
        micro = lang in table["languages"]
        if lang.get("converted"):
            path = ROOT / "syntax/testdata" / f"{lang['fileType']}.sample"
        else:
            path = ROOT / "grammars/testdata" / f"{lang['grammar']}.sample"
        if path.exists() and lang["grammar"] not in {s[2] for s in samples.values()}:
            samples[lang["fileType"]] = (path, micro, lang["grammar"])
    return samples


def main():
    args = sys.argv[1:]
    if args[:1] == ["--samples"]:
        if len(args) < 3:
            sys.exit(__doc__)
        out, scheme, wanted = Path(args[1]), args[2], args[3:]
        out.mkdir(parents=True, exist_ok=True)
        exe = _find_ludwig()
        for language, (path, micro, _) in sorted(_samples().items()):
            if wanted and language not in wanted:
                continue
            engines = [ENGINES[0] if micro else None, ENGINES[1]]
            img = _shot(exe, path.read_text(), scheme, ["-L", language], engines)
            img.save(out / f"{language}.png")
            print(language)
        return
    if not args:
        sys.exit(__doc__)
    out = Path(args[0])
    out.mkdir(parents=True, exist_ok=True)
    exe = _find_ludwig()
    schemes = args[1:] or subprocess.run(
        [exe, "-C", "list"], capture_output=True, text=True, check=True).stdout.split()
    for scheme in schemes:
        _shot(exe, SRC, scheme, ["-L", "go"], ENGINES).save(out / f"{scheme}.png")
        print(scheme)


if __name__ == "__main__":
    main()
