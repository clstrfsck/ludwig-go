"""Colour schemes for syntax highlighting.

A scheme is chosen with -C or LUD_COLORSCHEME, and its background fills the
screen. The colours are those of the xterm 256-colour palette nearest the
scheme's, as pyte reports them.
"""

import subprocess
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parent.parent

SRC = "package main\n\n// TODO fix\nfunc main() {}\n"

THEMES = {"LUD_THEMES": "1"}


def _editor(editor, args=(), env=None, term="xterm-256color",
            content=SRC, filename="m.go"):
    ed = editor(content=content, filename=filename, args=[*args, filename],
                env={"TERM": term, **(env or {})})
    ed.settle(1.0)
    return ed


def _blank(ed):
    """A cell below the text, which only the background colours."""
    return ed.screen.buffer[10][5]


def test_default_scheme_paints_its_background(editor):
    ed = _editor(editor)
    assert _blank(ed).bg == "262626", "Catppuccin Mocha's background"
    todo = ed.screen.buffer[2][3]
    assert (todo.data, todo.bold) == ("T", True), "a TODO is drawn bold, as the scheme says"
    assert ed.quits_cleanly()


def test_option_chooses_a_scheme(editor):
    ed = _editor(editor, args=["-C", "solarized-tc"])
    assert _blank(ed).bg == "1c1c1c"
    assert ed.screen.buffer[2][0].fg == "6c6c6c", "Solarized's comment colour"
    assert ed.quits_cleanly()


def test_environment_chooses_a_scheme_and_the_option_overrides_it(editor):
    light = {"LUD_COLORSCHEME": "catppuccin-latte"}
    ed = _editor(editor, env=light)
    assert _blank(ed).bg == "eeeeee", "Catppuccin Latte's light background"
    assert ed.quits_cleanly()

    ed = _editor(editor, args=["-C", "solarized-tc"], env=light)
    assert _blank(ed).bg == "1c1c1c"
    assert ed.quits_cleanly()


def test_unknown_scheme_is_reported_and_the_default_used(editor):
    ed = _editor(editor, args=["-C", "nosuch"])
    assert "Unknown colour scheme (nosuch); using the default." in ed.rows()
    assert _blank(ed).bg == "262626"
    assert ed.quits_cleanly()


def test_eight_colour_terminal_keeps_its_own_background(editor):
    ed = _editor(editor, term="xterm")
    assert _blank(ed).bg == "default"
    assert ed.screen.buffer[2][0].fg == "cyan", "the basic scheme's comment colour"
    assert ed.quits_cleanly()


def test_without_highlighting_the_terminal_keeps_its_own_colours(editor):
    ed = _editor(editor, args=["-H", "-C", "greenscreen"])
    for cell in (_blank(ed), ed.screen.buffer[0][0], ed.screen.buffer[2][0]):
        assert (cell.fg, cell.bg) == ("default", "default")
    assert ed.quits_cleanly()


def test_reverse_and_bold(editor):
    ed = _editor(editor, args=["-C", "greenscreen"],
                 content="package main\n\nvar r = 'ab'\n")
    quote, a, b = (ed.screen.buffer[2][x] for x in (8, 9, 10))
    assert (quote.data, quote.reverse) == ("'", False)
    for cell in (a, b):
        assert (cell.reverse, cell.bold, cell.fg) == (True, True, "00ff00"), \
            "greenscreen's error style, for a rune literal of two characters"
    assert ed.quits_cleanly()


def test_underline(editor):
    ed = _editor(editor, args=["-C", "greenscreen"], filename="m.md",
                 content="See <https://example.com> now\n")
    row = ed.screen.buffer[0]
    assert [row[x].underscore for x in (2, 5, 23, 26)] == [False, True, True, False], \
        "only the URL is underlined"
    assert ed.quits_cleanly()


def test_italic(editor):
    ed = _editor(editor, args=["-C", "dracula-tc"],
                 content="package main\n\nvar n int\n")
    row = ed.screen.buffer[2]
    assert [row[x].italics for x in (0, 4, 6, 7, 8)] == [False, False, True, True, True], \
        "dracula-tc draws types in italic"
    assert ed.quits_cleanly()


def test_list_prints_the_scheme_names_and_opens_nothing(ludwig_exe, tmp_path):
    result = subprocess.run([str(ludwig_exe), "-C", "list", "new.txt"], cwd=tmp_path,
                            stdin=subprocess.DEVNULL, capture_output=True, text=True,
                            timeout=10)
    assert result.returncode == 0
    names = result.stdout.split()
    assert names == sorted(names)
    assert {"basic", "catppuccin-mocha", "greenscreen", "sunny-day"} <= set(names)
    assert len(names) == 30
    assert not (tmp_path / "new.txt").exists()


def test_plain_text_highlights_urls(editor):
    ed = _editor(editor, filename="notes.txt", content="See https://example.com now\n")
    row = ed.screen.buffer[0]
    plain, url, after = row[0].fg, row[4].fg, row[24].fg
    assert url != plain, "a URL stands out in a file of no known language"
    assert after == plain
    assert ed.quits_cleanly()


def test_patch_lines_are_drawn_in_the_colours_they_are_named_for(editor):
    # Diffs take the colours micro's patch syntax file gives them, which no
    # scheme styles: removed lines are brightred and added ones brightgreen,
    # which on eight colours are red and green. The diff grammar gives
    # context lines no scope, so they are plain.
    ed = _editor(editor, args=["-C", "basic"], term="xterm", filename="fix.patch",
                 content="@@ -1 +1 @@\n-old\n+new\n context\n")
    removed, added, context = (ed.screen.buffer[y][1].fg for y in (1, 2, 3))
    assert removed == "red"
    assert added == "green"
    assert context == "default"
    assert ed.quits_cleanly()


def _cells(ed):
    return [[(cell.data, cell.fg, cell.bg)
             for cell in (ed.screen.buffer[y][x] for x in range(ed.screen.columns))]
            for y in range(ed.screen.lines)]


@pytest.mark.parametrize("scheme", ["basic", "simple"])
@pytest.mark.parametrize("filename,sample", [
    ("m.go", "grammars/testdata/source.go.sample"),
    ("m.md", "grammars/testdata/text.html.markdown.sample"),
    ("fix.patch", "grammars/testdata/source.diff.sample"),
    ("m.adb", "syntax/testdata/ada.sample"),
], ids=["go", "markdown", "diff", "ada"])
def test_palette_theme_draws_as_micros_scheme_did(editor, scheme, filename, sample):
    # Under LUD_THEMES, basic and simple are themes written in palette
    # colours to draw what micro's schemes of those names drew, for real
    # and converted grammars alike.
    content = (ROOT / sample).read_text()
    micro = _editor(editor, args=["-C", scheme], term="xterm", filename=filename,
                    content=content)
    want = _cells(micro)
    assert micro.quits_cleanly()
    theme = _editor(editor, args=["-C", scheme], env=THEMES, term="xterm",
                    filename=filename, content=content)
    assert _cells(theme) == want
    assert theme.quits_cleanly()


def test_basic_theme_on_eight_colours(editor):
    ed = _editor(editor, args=["-C", "basic"], env=THEMES, term="xterm")
    row = ed.screen.buffer
    assert _blank(ed).bg == "default"
    assert (row[0][0].fg, row[0][0].bg) == ("brown", "default"), "a keyword is yellow"
    assert row[0][8].fg == "blue", "a package name is blue, as a type is"
    assert row[2][0].fg == "cyan", "a comment is cyan"
    todo = row[2][3]
    assert (todo.data, todo.fg, todo.bold) == ("T", "white", True), \
        "a TODO is white, and bold by Ludwig's own rule"
    assert ed.quits_cleanly()


def test_theme_defaults_to_basic_on_eight_colours(editor):
    ed = _editor(editor, env=THEMES, term="xterm")
    assert _blank(ed).bg == "default"
    assert ed.screen.buffer[2][0].fg == "cyan", "the basic theme's comment colour"
    assert ed.quits_cleanly()


def test_theme_defaults_to_catppuccin_mocha_on_256_colours(editor):
    ed = _editor(editor, env=THEMES)
    assert _blank(ed).bg == "262626", "Catppuccin Mocha's background"
    assert ed.quits_cleanly()


def test_old_scheme_name_chooses_its_theme(editor):
    ed = _editor(editor, args=["-C", "solarized-tc"], env=THEMES)
    assert not any("Unknown colour scheme" in row for row in ed.rows())
    assert _blank(ed).bg == "1c1c1c", "Solarized Dark's background"
    assert ed.quits_cleanly()


def test_theme_list_leaves_out_old_scheme_names(ludwig_exe, tmp_path):
    result = subprocess.run([str(ludwig_exe), "-C", "list", "new.txt"], cwd=tmp_path,
                            stdin=subprocess.DEVNULL, capture_output=True, text=True,
                            timeout=10, env={**THEMES, "PATH": "/usr/bin:/bin"})
    assert result.returncode == 0
    names = result.stdout.split()
    assert {"basic", "simple", "solarized-dark", "catppuccin-mocha"} <= set(names)
    assert not {"solarized-tc", "gruvbox", "one-dark"} & set(names)
