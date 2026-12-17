"""Themes for syntax highlighting.

A theme is chosen with -C or LUD_COLORSCHEME, and its background fills the
screen. The colours are those of the xterm 256-colour palette nearest the
theme's, as pyte reports them.
"""

import subprocess
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent

SRC = "package main\n\n// TODO fix\nfunc main() {}\n"


def _editor(editor, args=(), env=None, term="xterm-256color",
            content=SRC, filename="m.go"):
    ed = editor(content=content, filename=filename, args=[*args, filename],
                env={"TERM": term, **(env or {})})
    ed.settle(1.0)
    return ed


def _blank(ed):
    """A cell below the text, which only the background colours."""
    return ed.screen.buffer[10][5]


def test_default_theme_paints_its_background(editor):
    ed = _editor(editor)
    assert _blank(ed).bg == "262626", "Catppuccin Mocha's background"
    todo = ed.screen.buffer[2][3]
    assert (todo.data, todo.bold) == ("T", True), "a TODO is bold, by Ludwig's own rule"
    assert ed.quits_cleanly()


def test_option_chooses_a_theme(editor):
    ed = _editor(editor, args=["-C", "solarized-dark"])
    assert _blank(ed).bg == "1c1c1c"
    assert ed.screen.buffer[2][0].fg == "6c6c6c", "Solarized's comment colour"
    assert ed.quits_cleanly()


def test_environment_chooses_a_theme_and_the_option_overrides_it(editor):
    light = {"LUD_COLORSCHEME": "catppuccin-latte"}
    ed = _editor(editor, env=light)
    assert _blank(ed).bg == "eeeeee", "Catppuccin Latte's light background"
    assert ed.quits_cleanly()

    ed = _editor(editor, args=["-C", "solarized-dark"], env=light)
    assert _blank(ed).bg == "1c1c1c"
    assert ed.quits_cleanly()


def test_unknown_theme_is_reported_and_the_default_used(editor):
    ed = _editor(editor, args=["-C", "nosuch"])
    assert "Unknown theme (nosuch); using the default." in ed.rows()
    assert _blank(ed).bg == "262626"
    assert ed.quits_cleanly()


def test_old_scheme_name_without_a_theme_is_unknown(editor):
    ed = _editor(editor, args=["-C", "greenscreen"])
    assert "Unknown theme (greenscreen); using the default." in ed.rows()
    assert ed.quits_cleanly()


def test_old_scheme_name_chooses_its_theme(editor):
    ed = _editor(editor, args=["-C", "solarized-tc"])
    assert not any("Unknown theme" in row for row in ed.rows())
    assert _blank(ed).bg == "1c1c1c", "Solarized Dark's background"
    assert ed.quits_cleanly()


def test_eight_colour_terminal_uses_basic_and_keeps_its_own_background(editor):
    ed = _editor(editor, term="xterm")
    row = ed.screen.buffer
    assert _blank(ed).bg == "default"
    assert (row[0][0].fg, row[0][0].bg) == ("brown", "default"), "a keyword is yellow"
    assert row[0][8].fg == "blue", "a package name is blue, as a type is"
    assert row[2][0].fg == "cyan", "a comment is cyan"
    todo = row[2][3]
    assert (todo.data, todo.fg, todo.bold) == ("T", "white", True), \
        "a TODO is white, and bold by Ludwig's own rule"
    assert ed.quits_cleanly()


def test_without_highlighting_the_terminal_keeps_its_own_colours(editor):
    ed = _editor(editor, args=["-H", "-C", "dracula"])
    for cell in (_blank(ed), ed.screen.buffer[0][0], ed.screen.buffer[2][0]):
        assert (cell.fg, cell.bg) == ("default", "default")
    assert ed.quits_cleanly()


def test_underline(editor):
    ed = _editor(editor, args=["-C", "dracula"], filename="m.md",
                 content="See <https://example.com> now\n")
    row = ed.screen.buffer[0]
    assert [row[x].underscore for x in (2, 4, 5, 23, 24, 26)] == \
        [False, False, True, True, False, False], "only the URL is underlined"
    assert ed.quits_cleanly()


def test_italic(editor):
    ed = _editor(editor, args=["-C", "dracula"],
                 content="package main\n\nvar n int\n")
    row = ed.screen.buffer[2]
    assert [row[x].italics for x in (0, 4, 6, 7, 8)] == [False, False, True, True, True], \
        "Dracula draws Go's types in italic"
    assert ed.quits_cleanly()


def test_list_prints_the_theme_names_and_opens_nothing(ludwig_exe, tmp_path):
    result = subprocess.run([str(ludwig_exe), "-C", "list", "new.txt"], cwd=tmp_path,
                            stdin=subprocess.DEVNULL, capture_output=True, text=True,
                            timeout=10)
    assert result.returncode == 0
    names = result.stdout.split()
    assert names == sorted(names)
    assert names == sorted(path.stem for path in (ROOT / "themes").glob("*.json"))
    assert {"basic", "simple", "catppuccin-mocha", "solarized-dark"} <= set(names)
    assert not {"solarized-tc", "gruvbox", "one-dark", "greenscreen"} & set(names), \
        "old scheme names are not listed"
    assert not (tmp_path / "new.txt").exists()


def test_plain_text_highlights_urls(editor):
    ed = _editor(editor, filename="notes.txt", content="See https://example.com now\n")
    row = ed.screen.buffer[0]
    plain, url, after = row[0].fg, row[4].fg, row[24].fg
    assert url != plain, "a URL stands out in a file of no known language"
    assert after == plain
    assert ed.quits_cleanly()


def test_patch_lines_are_drawn_in_basics_diff_colours(editor):
    # basic draws removed lines brightred and added ones brightgreen, which
    # on eight colours are red and green. The diff grammar gives context
    # lines no scope, so they are plain.
    ed = _editor(editor, args=["-C", "basic"], term="xterm", filename="fix.patch",
                 content="@@ -1 +1 @@\n-old\n+new\n context\n")
    removed, added, context = (ed.screen.buffer[y][1].fg for y in (1, 2, 3))
    assert removed == "red"
    assert added == "green"
    assert context == "default"
    assert ed.quits_cleanly()
