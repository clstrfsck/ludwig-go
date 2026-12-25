"""Themes for syntax highlighting.

A theme is chosen with -C or LUD_COLORSCHEME, and its background fills the
screen. The colours are those of the xterm 256-colour palette nearest the
theme's, as pyte reports them.
"""

import json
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
    assert _blank(ed).bg == "1c1c1c", "Catppuccin Mocha's background"
    todo = ed.screen.buffer[2][3]
    assert (todo.data, todo.bold) == ("T", True), "a TODO is bold, by Ludwig's own rule"
    assert ed.quits_cleanly()


def test_option_chooses_a_theme(editor):
    ed = _editor(editor, args=["-C", "solarized-dark"])
    assert _blank(ed).bg == "262626"
    assert ed.screen.buffer[2][0].fg == "6c6c6c", "Solarized's comment colour"
    assert ed.quits_cleanly()


def test_environment_chooses_a_theme_and_the_option_overrides_it(editor):
    light = {"LUD_COLORSCHEME": "catppuccin-latte"}
    ed = _editor(editor, env=light)
    assert _blank(ed).bg == "eeeeee", "Catppuccin Latte's light background"
    assert ed.quits_cleanly()

    ed = _editor(editor, args=["-C", "solarized-dark"], env=light)
    assert _blank(ed).bg == "262626"
    assert ed.quits_cleanly()


def test_the_cursor_takes_the_theme_colour_until_the_editor_stops(editor):
    ed = _editor(editor, args=["-C", "catppuccin-latte"])
    assert b"\x1b]12;#dc8a78\x07" in ed.output, "OSC 12 sets the theme's cursor colour"
    ed.output = b""
    assert ed.quits_cleanly()
    assert b"\x1b]112\x07" in ed.output + ed.child.before, "OSC 112 puts the terminal's back"


def test_a_theme_without_a_cursor_colour_leaves_the_terminal_s(editor):
    ed = _editor(editor, args=["-C", "dracula"])
    assert b"\x1b]12;" not in ed.output
    assert ed.quits_cleanly()


def test_unknown_theme_is_reported_and_the_default_used(editor):
    ed = _editor(editor, args=["-C", "nosuch"])
    assert "Unknown theme (nosuch); using the default." in ed.rows()
    assert _blank(ed).bg == "1c1c1c"
    assert ed.quits_cleanly()


def test_old_scheme_name_without_a_theme_is_unknown(editor):
    ed = _editor(editor, args=["-C", "sunny-day"])
    assert "Unknown theme (sunny-day); using the default." in ed.rows()
    assert ed.quits_cleanly()


def test_old_scheme_name_chooses_its_theme(editor):
    ed = _editor(editor, args=["-C", "solarized-tc"])
    assert not any("Unknown theme" in row for row in ed.rows())
    assert _blank(ed).bg == "262626", "Solarized Dark's background"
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


def test_greenscreen_tells_its_greens_apart_by_weight_and_slant(editor):
    ed = _editor(editor, args=["-C", "greenscreen"])
    row = ed.screen.buffer
    assert _blank(ed).bg == "000000"
    keyword = row[0][0]
    assert (keyword.fg, keyword.bold, keyword.italics) == ("5fff5f", True, False)
    comment, todo = row[2][0], row[2][3]
    assert (comment.fg, comment.bold, comment.italics) == ("008700", False, True)
    assert (todo.data, todo.fg, todo.bold, todo.italics) == ("T", "afffaf", True, False), \
        "a TODO is bold, and not italic as the rest of the comment is"
    assert ed.quits_cleanly()


def test_greenscreen_underlines_a_function_where_it_is_defined(editor):
    ed = _editor(editor, args=["-C", "greenscreen"],
                 content="package main\n\nfunc main() {\n\tfmt.Println()\n}\n")
    row = ed.screen.buffer
    definition = [row[2][x] for x in range(5, 9)]
    assert "".join(c.data for c in definition) == "main"
    assert all(c.underscore and c.fg == "87ff87" for c in definition)
    call = [row[3][x] for x in range(12, 19)]
    assert "".join(c.data for c in call) == "Println"
    assert not any(c.underscore for c in call), "a call is not underlined"
    assert all(c.fg == "87ff87" for c in call)
    assert not row[3][8].underscore and row[3][8].fg == "00d700", "a package name is plain"
    assert ed.quits_cleanly()


def test_oblivion_draws_tokens_in_its_legend_colours(editor):
    ed = _editor(editor, args=["-C", "oblivion"],
                 content="package main\n\n// TODO fix\nfunc main() {\n\tx := \"s\"\n}\n")
    row = ed.screen.buffer
    assert _blank(ed).bg == "262626"
    assert row[0][0].fg == "ff5f00", "a keyword is red"
    comment, todo = row[2][0], row[2][3]
    assert (comment.fg, comment.italics) == ("8a8a8a", True)
    assert (todo.data, todo.fg, todo.bold, todo.italics) == ("T", "ffaf00", True, False)
    function = [row[3][x] for x in range(5, 9)]
    assert "".join(c.data for c in function) == "main"
    assert all(c.fg == "af87af" for c in function), "a function is lavender"
    string = [c for c in row[4].values() if c.data == "s"]
    assert string and string[0].fg == "87d75f", "a string is green"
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


def _list_themes(ludwig_exe, tmp_path):
    result = subprocess.run([str(ludwig_exe), "-C", "list", "new.txt"], cwd=tmp_path,
                            env={"XDG_CONFIG_HOME": str(tmp_path / "config")},
                            stdin=subprocess.DEVNULL, capture_output=True, text=True,
                            timeout=10)
    assert result.returncode == 0
    return result.stdout.split()


SHIPPED = sorted(path.stem for path in (ROOT / "themes").glob("*.json"))


def test_list_prints_the_theme_names_and_opens_nothing(ludwig_exe, tmp_path):
    names = _list_themes(ludwig_exe, tmp_path)
    assert names == sorted(names)
    assert names == SHIPPED
    assert {"basic", "simple", "catppuccin-mocha", "solarized-dark"} <= set(names)
    assert not {"solarized-tc", "gruvbox", "one-dark", "sunny-day"} & set(names), \
        "old scheme names are not listed"
    assert not (tmp_path / "new.txt").exists()


def test_plain_text_highlights_urls(editor):
    ed = _editor(editor, filename="notes.txt", content="See https://example.com now\n")
    row = ed.screen.buffer[0]
    plain, url, after = row[0].fg, row[4].fg, row[24].fg
    assert url != plain, "a URL stands out in a file of no known language"
    assert after == plain
    assert ed.quits_cleanly()


def test_eight_colour_terminal_draws_simple_for_a_converted_grammar(editor):
    # Ada's grammar is converted from micro's syntax file. simple gives a
    # TODO a bright yellow background, which eight colours fold to brown.
    ed = _editor(editor, args=["-C", "simple"], term="xterm", filename="hello.adb",
                 content="-- TODO later\nprocedure Hello is\n   N : Integer := 42;\n"
                         "begin\n   Put_Line (\"Hi\");\nend Hello;\n")
    row = ed.screen.buffer
    assert _blank(ed).bg == "default"
    assert row[0][0].fg == "blue", "a comment is blue"
    todo = row[0][3]
    assert (todo.data, todo.fg, todo.bg, todo.bold) == ("T", "default", "brown", True)
    assert row[1][0].fg == "brown", "a keyword is yellow"
    assert row[2][15].fg == "brown", "an operator is yellow"
    assert row[2][18].fg == "red", "a number is red"
    assert row[4][13].fg == "red", "a string is red"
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


MINE = {
    "name": "Mine",
    "type": "dark",
    "colors": {"editor.background": "#5f0000", "editor.foreground": "#d0d0d0"},
    "tokenColors": [{"scope": "comment", "settings": {"foreground": "#ffd700"}}],
}


def _user_themes(tmp_path, **themes):
    """Writes the user's themes, and returns the environment that finds
    them."""
    config = tmp_path / "config"
    directory = config / "ludwig" / "themes"
    directory.mkdir(parents=True)
    for name, theme in themes.items():
        text = theme if isinstance(theme, str) else json.dumps(theme)
        (directory / f"{name}.json").write_text(text)
    return {"XDG_CONFIG_HOME": str(config)}


def test_option_chooses_a_user_theme(editor, tmp_path):
    ed = _editor(editor, args=["-C", "mine"], env=_user_themes(tmp_path, mine=MINE))
    assert not any("theme" in row for row in ed.rows())
    assert _blank(ed).bg == "5f0000"
    todo = ed.screen.buffer[2][3]
    assert (todo.data, todo.fg, todo.bold) == ("T", "ffd700", True), \
        "the user's comment colour, and bold by Ludwig's own rule"
    assert ed.quits_cleanly()


def test_user_theme_replaces_a_shipped_one(editor, tmp_path):
    ed = _editor(editor, args=["-C", "dracula"], env=_user_themes(tmp_path, dracula=MINE))
    assert _blank(ed).bg == "5f0000"
    assert ed.quits_cleanly()


def test_user_theme_can_build_on_a_shipped_one(editor, tmp_path):
    mine = {"include": "./solarized-dark.json",
            "tokenColors": [{"scope": "comment", "settings": {"foreground": "#ffd700"}}]}
    ed = _editor(editor, args=["-C", "mine"], env=_user_themes(tmp_path, mine=mine))
    assert _blank(ed).bg == "262626", "Solarized Dark's background"
    assert ed.screen.buffer[2][0].fg == "ffd700"
    assert ed.quits_cleanly()


def test_list_includes_user_themes_once(ludwig_exe, tmp_path):
    _user_themes(tmp_path, mine=MINE, dracula=MINE, list=MINE)
    assert _list_themes(ludwig_exe, tmp_path) == sorted([*SHIPPED, "mine"])


def test_broken_user_theme_is_reported_and_the_default_used(editor, tmp_path):
    env = _user_themes(tmp_path, broken='{\n  "tokenColors": [\n  }\n}')
    ed = _editor(editor, args=["-C", "broken"], env=env)
    rows = ed.rows()
    assert "Cannot read theme (broken): line 3: invalid character '}' looking for beginning" in rows
    assert " of value; using the default." in rows
    assert _blank(ed).bg == "1c1c1c"
    assert ed.quits_cleanly()


def test_broken_replacement_falls_back_to_the_shipped_theme(editor, tmp_path):
    env = _user_themes(tmp_path, **{"solarized-dark": "{"})
    ed = _editor(editor, args=["-C", "solarized-dark"], env=env)
    rows = ed.rows()
    assert ("Cannot read theme (solarized-dark): line 1: unexpected end of JSON input; using"
            in rows)
    assert " the shipped one." in rows
    assert _blank(ed).bg == "262626", "Solarized Dark's background"
    assert ed.quits_cleanly()
