"""Blanks at the end of a line are text, which only an edit to them removes."""

import pytest


def _editor(editor, content, *commands, args=("-H",)):
    ed = editor(content=content, args=["-M", "-I", *args, "f.txt"])
    ed.settle(1.0)
    for command in commands:
        ed.command(command)
    return ed


def _saved(ed):
    assert ed.quits_cleanly()
    return (ed.workdir / "f.txt").read_text()


@pytest.mark.parametrize("args", [("-H",), ("-h",)], ids=["plain", "highlighting"])
def test_typed_blanks_are_saved(editor, args):
    ed = _editor(editor, "ab\nend \n", args=args)
    ed.send("\\>J")
    ed.send("c  ")
    ed.key("down-arrow")
    ed.send("x")
    assert _saved(ed) == "abc  \nend  x\n"


def test_an_interrupt_takes_back_typed_blanks(editor):
    ed = _editor(editor, "ab\nend\n")
    ed.send("\\>J")
    ed.send("cd  ")
    ed.interrupt_key()
    assert ed.row(0) == "ab"
    ed.key("down-arrow")
    ed.send("x")
    assert _saved(ed).startswith("ab\n")


@pytest.mark.parametrize("args", [("-H",), ("-h",)], ids=["plain", "highlighting"])
def test_wrapping_leaves_no_blank(editor, args):
    ed = _editor(editor, "\nend\n", "EP'M=(1,10)'", "EP'O=W'", args=args)
    ed.send("some words to wrap")
    assert [ed.row(i) for i in range(3)] == ["some words", "to wrap", "end"]
    assert _saved(ed) == "some words\nto wrap\nend\n"


def test_wrapping_in_the_middle_of_a_word_leaves_no_blank(editor):
    ed = _editor(editor, "\nend\n", "EP'M=(1,10)'", "EP'O=W'")
    ed.send("abc  defghijk")
    assert _saved(ed) == "abc\ndefghijk\nend\n"


@pytest.mark.parametrize("mode", ["I", "O"])
def test_rubbing_out_typed_text_leaves_no_blank(editor, mode):
    ed = _editor(editor, "ab\nend\n", f"EP'K={mode}'")
    ed.send("\\>J")
    ed.send("cde")
    for _ in range(3):
        ed.key("rubout")
    assert ed.row(0) == "ab"
    assert ed.screen.cursor.x == 2
    assert _saved(ed) == "ab\nend\n"


def test_trailing_blanks_are_shown_once_dot_leaves_them(editor):
    ed = _editor(editor, "ab\nend  \n\t\n")
    assert [ed.row(i) for i in range(3)] == ["ab", "end··", "→"]
    ed.send("\\>J")
    ed.send("c  ")
    assert ed.row(0) == "abc", "not while they are being typed"
    ed.key("down-arrow")
    assert ed.row(0) == "abc··"
    ed.key("up-arrow")
    ed.send("d")
    assert ed.row(0) == "abc  d"
    ed.command("EP'O=(-V)'")
    assert ed.row(1) == "end"


def test_trailing_blanks_are_shown_with_dot_after_them(editor):
    ed = _editor(editor, "ab  \nend\n")
    ed.send("\\>J")
    assert ed.row(0) == "ab··"
    ed.send("c")
    assert ed.row(0) == "ab  c"


def test_trailing_blanks_have_a_background_with_a_theme(editor):
    ed = _editor(editor, "ab  \nend\n", args=("-h", "-C", "dark-plus"))
    ed.key("down-arrow")
    assert ed.row(0) == "ab"
    cells = ed.screen.buffer[0]
    assert cells[2].bg == cells[3].bg
    assert cells[2].bg not in (cells[1].bg, cells[4].bg)


def test_ub_removes_the_blanks_of_a_whole_file(editor):
    content = "ab  \n\t\n  cd\t \r\nend  \nlast "
    ed = _editor(editor, content)
    ed.key("down-arrow")
    ed.send("\\(<UB>UB)")
    assert [ed.row(i) for i in range(5)] == ["ab", "", "  cd", "end", "last"]
    ed.send("\\UU")
    assert ed.row(0) == "ab··"
    ed.send("\\-UU")
    assert ed.quits_cleanly()
    assert (ed.workdir / "f.txt").read_bytes() == b"ab\n\n  cd\r\nend\nlast"
