"""Line numbers in a gutter, turned on with EP O=L.

The numbers must stay right as lines come and go, which the screen's
incremental updates do not do by themselves, and typing must echo right of
the gutter, where the cursor is.
"""

import pytest

# Highlighting redraws the lines below an edit for their colours, which
# would hide numbers left wrong; without it, only the gutter's own upkeep
# keeps them right.
HIGHLIGHTING = pytest.mark.parametrize("args", [
    pytest.param(["-M", "-I", "f.txt"], id="highlighted"),
    pytest.param(["-M", "-I", "-H", "f.txt"], id="plain"),
])


def _numbered(editor, content="alpha\nbeta\ngamma\n", **kwargs):
    ed = editor(content=content, **kwargs)
    ed.command("EP'O=L'")
    return ed


def test_lines_are_numbered(editor):
    ed = _numbered(editor)
    assert [ed.row(i) for i in range(3)] == ["   1│ alpha", "   2│ beta", "   3│ gamma"]
    assert ed.quits_cleanly()


def test_typing_echoes_beside_the_gutter(editor):
    ed = _numbered(editor)
    ed.send("xy")
    assert ed.row(0) == "   1│ xyalpha"
    assert (ed.screen.cursor.x, ed.screen.cursor.y) == (8, 0)
    assert ed.quits_cleanly()


@HIGHLIGHTING
def test_numbers_follow_lines_inserted_and_removed(editor, args):
    # SL and K run as soon as they are typed; a RETURN would move Dot.
    ed = _numbered(editor, args=args)
    ed.send("\\SL")
    assert [ed.row(i) for i in range(4)] == ["   1│", "   2│ alpha", "   3│ beta", "   4│ gamma"]

    ed.send("\\2K")
    assert [ed.row(i) for i in range(2)] == ["   1│", "   2│ gamma"]
    assert ed.quits_cleanly()


@HIGHLIGHTING
def test_numbers_follow_lines_removed_off_the_top_of_the_screen(editor, args):
    content = "".join(f"line {n}\n" for n in range(1, 101))
    ed = _numbered(editor, content=content, args=args)
    ed.send("\\80A")
    assert "  81│ line 81" in ed.rows(), ed.rows()
    assert "  60│ line 60" not in ed.rows(), "line 60 should be above the screen"

    ed.send("\\-30K")
    assert "  51│ line 81" in ed.rows(), ed.rows()
    numbered = [(int(row[:4]), int(row.split()[-1])) for row in ed.rows() if row[:4].strip().isdigit()]
    assert len(numbered) > 10, ed.rows()
    assert all(nr == (n if n <= 50 else n - 30) for nr, n in numbered), numbered
    assert ed.quits_cleanly()


def test_numbers_take_the_theme_colour(editor):
    ed = editor(content="package main\n", filename="m.go",
                args=["-M", "-h", "-I", "m.go"], env={"TERM": "xterm-256color"})
    ed.command("EP'O=L'")
    assert ed.row(0) == "   1│ package main"
    row = ed.screen.buffer[0]
    assert row[3].fg == row[4].fg, "the rule should be in the number's colour"
    assert row[3].fg != row[6].fg, "the number should not be in the text's colour"
    assert ed.quits_cleanly()
