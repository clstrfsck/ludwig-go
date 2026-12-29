"""Tabs keep to their tab stops as the text before them is edited.

The text after a tab stays where it is while the tab has room to narrow or
widen, and moves by a whole tab stop when it has not.
"""

import pytest

ARGS = ["-M", "-I", "-H", "f.txt"]


def _editor(editor, content, args=ARGS):
    ed = editor(content=content, args=args)
    ed.settle(1.0)
    return ed


def _saved(ed):
    assert ed.quits_cleanly()
    return (ed.workdir / "f.txt").read_text()


def _run(ed, command):
    ed.send("\\" + command)


@pytest.mark.parametrize("args", [ARGS, ["-M", "-I", "-h", "f.txt"]], ids=["plain", "highlighting"])
def test_typing_before_a_tab_uses_it_up(editor, args):
    ed = _editor(editor, "a\tb\tc\n", args)
    assert ed.row(0) == "a       b       c"

    for i, ch in enumerate("123456", 1):
        ed.send(ch)
        assert ed.row(0) == ("123456"[:i] + "a").ljust(8) + "b       c", "the text should stay put"
        assert ed.screen.cursor.x == i
    ed.send("7")
    assert ed.row(0) == "1234567a        b       c", "a used up tab should go on to the next stop"
    assert ed.screen.cursor.x == 7

    assert _saved(ed) == "1234567a\tb\tc\n"


def test_deleting_again_and_again_widens_the_tab(editor):
    ed = _editor(editor, "abcdefgh\tx\n")
    for left in ("bcdefgh", "cdefgh", "defgh"):
        ed.key("delete-char")
        assert ed.row(0) == left.ljust(8) + "x"

    _run(ed, "UU")
    assert ed.row(0) == "abcdefgh        x"
    _run(ed, "-UU")
    assert ed.row(0) == "defgh   x"
    assert _saved(ed) == "defgh\tx\n"


def test_backspacing_typed_text(editor):
    ed = _editor(editor, "abc\tx\n")
    ed.send("12345")
    assert ed.row(0) == "12345abc        x"
    ed.key("rubout")
    assert ed.row(0) == "1234abc x"
    ed.key("rubout")
    assert ed.row(0) == "123abc  x"
    assert _saved(ed) == "123abc\tx\n"


def test_typing_inside_a_tab(editor):
    ed = _editor(editor, "\tx\n")
    for _ in range(3):
        ed.key("right")
    ed.send("ab")
    assert ed.row(0) == "   ab   x"
    assert _saved(ed) == "   ab\tx\n"


def test_an_interrupt_takes_back_typing_in_a_tab(editor):
    ed = _editor(editor, "a\tb\tc\nend\n")
    for _ in range(3):
        ed.key("right")
    ed.send("123456")
    assert ed.row(0) == "a  123456       b       c"

    ed.interrupt_key()
    assert ed.row(0) == "a       b       c"
    assert ed.screen.cursor.x == 3

    # An edit to another line has the file saved.
    ed.key("down-arrow")
    ed.send("X")
    assert _saved(ed) == "a\tb\tc\nendX\n"


def test_an_interrupt_takes_back_deletions(editor):
    ed = _editor(editor, "abc\tb\n")
    ed.key("delete-char")
    ed.key("delete-char")
    assert ed.row(0) == "c       b"

    ed.interrupt_key()
    assert ed.row(0) == "abc     b"
    assert ed.screen.cursor.x == 0


def test_a_command_line_adjusts_tabs_when_it_ends(editor):
    ed = _editor(editor, "a\tb\nnext\n")
    # The X moves the b to column 10, where it stays until the line ends.
    ed.command("(I/X/8JI/Y/)")
    assert ed.row(0) == "Xa      Yb"
    assert _saved(ed) == "Xa\tYb\nnext\n"


def test_saving_inside_a_command_line_keeps_the_tabs(editor):
    ed = _editor(editor, "a\tb\n")
    ed.command("(I/X/FS)")
    assert (ed.workdir / "f.txt").read_text() == "Xa\tb\n"
    assert ed.row(0) == "Xa      b"
