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
