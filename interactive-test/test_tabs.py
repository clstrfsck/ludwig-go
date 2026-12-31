"""Tabs keep to their tab stops as the text before them is edited.

The text after a tab stays where it is while the tab has room to narrow or
widen, and moves by a whole tab stop when it has not.
"""

import base64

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
    _run(ed, "(I/X/8JI/Y/)")
    assert ed.row(0) == "Xa      Yb"
    assert _saved(ed) == "Xa\tYb\nnext\n"


def test_saving_inside_a_command_line_keeps_the_tabs(editor):
    ed = _editor(editor, "a\tb\n")
    _run(ed, "(I/X/FS)")
    assert (ed.workdir / "f.txt").read_text() == "Xa\tb\n"
    assert ed.row(0) == "Xa      b"


def test_the_tab_key_inserts_white_space_with_option_t(editor):
    ed = _editor(editor, "ab\nend\n")
    ed.command("EP'O=(-T)'")
    ed.send("\t")
    assert ed.row(0) == "ab", "without the option the key only moves"
    ed.key("back-tab")
    assert ed.screen.cursor.x == 0
    ed.command("EP'O=T,I=T'")

    ed.send("\t")
    assert ed.row(0) == "        ab"
    ed.send("x\ty")
    assert ed.row(0) == "        x       yab"
    assert _saved(ed) == "\tx\tyab\nend\n"


@pytest.mark.parametrize("content, saved", [
    ("ab\nif\n\tx\n", "\tab\nif\n\tx\n"),
    ("ab\nif\n    x\n", "        ab\nif\n    x\n"),
    ("ab\n", "        ab\n"),
], ids=["tabs", "spaces", "neither"])
def test_the_tab_key_indents_as_the_file_does(editor, content, saved):
    ed = _editor(editor, content)
    ed.command("EP'O=T'")
    ed.send("\t")
    assert ed.row(0) == "        ab"
    assert ed.screen.cursor.x == 8
    assert _saved(ed) == saved


def test_the_tab_key_makes_a_tab_of_two_short_stops(editor):
    ed = _editor(editor, "ab\n")
    ed.command("EP'O=T,I=T,T=W4'")
    ed.send("\t")
    assert ed.row(0) == "    ab"
    ed.send("\t")
    assert ed.row(0) == "        ab"
    _run(ed, "UU")
    assert ed.row(0) == "    ab"
    _run(ed, "-UU")
    assert _saved(ed) == "\tab\n"


@pytest.mark.parametrize("args", [ARGS, ["-M", "-I", "-h", "f.txt"]], ids=["plain", "highlighting"])
def test_return_indents_as_the_file_does(editor, args):
    ed = _editor(editor, "\tone two\nend\n", args)
    _run(ed, ">J")
    ed.send("\rx")
    assert ed.row(1) == "        x"
    assert ed.screen.cursor.x == 9
    ed.send("y")
    _run(ed, "-A")
    _run(ed, "11J")
    ed.send("\r")
    assert [ed.row(i) for i in range(4)] == ["        one", "         two", "        xy", "end"]
    assert _saved(ed) == "\tone\n\t two\n\txy\nend\n"


def test_an_interrupt_takes_back_typing_at_the_indentation(editor):
    ed = _editor(editor, "\tone\nend\n", ["-M", "-I", "-h", "f.txt"])
    _run(ed, ">J")
    ed.send("\rxy")
    ed.interrupt_key()
    assert ed.row(1) == ""
    assert ed.screen.cursor.x == 8
    ed.send("z")
    assert _saved(ed) == "\tone\n\tz\nend\n"


def test_wrapping_indents_as_the_file_does(editor):
    ed = _editor(editor, "\tone\nend\n")
    ed.command("EP'O=W,M=(1,20)'")
    _run(ed, ">J")
    ed.send(" three fourth")
    assert _saved(ed) == "\tone three\n\tfourth\nend\n"


def _at_the_end_of_ab(editor):
    ed = _editor(editor, "ab\nend\n")
    ed.command("EP'O=T,I=T'")
    for _ in range(2):
        ed.key("right")
    return ed


def test_a_tab_after_an_arrow_key_is_inserted(editor):
    ed = _at_the_end_of_ab(editor)
    ed.send("\tx")
    assert ed.row(0) == "ab      x"
    assert _saved(ed) == "ab\tx\nend\n"


def test_a_tab_at_the_end_of_a_line_waits_for_text(editor):
    ed = _at_the_end_of_ab(editor)
    ed.send("\t")
    assert ed.screen.cursor.x == 8
    ed.send("\t")
    assert ed.screen.cursor.x == 16

    ed.send("xy")
    ed.interrupt_key()
    assert ed.row(0) == "ab"
    assert ed.screen.cursor.x == 16
    ed.send("z")
    assert _saved(ed) == "ab\t\tz\nend\n"


def test_arrows_show_where_tabs_are(editor):
    ed = _editor(editor, "\ta\tb\n        c\n")
    ed.command("EP'O=A'")
    assert ed.row(0) == "→       a→      b"
    assert ed.row(1) == "        c"
    ed.command("EP'O=(-A)'")
    assert ed.row(0) == "        a       b"


def test_a_tab_at_the_end_of_a_line_stays(editor):
    ed = _at_the_end_of_ab(editor)
    ed.send("\t")
    ed.key("down-arrow")
    ed.key("up-arrow")
    assert _saved(ed) == "ab\t\nend\n"


def test_replacing_the_text_after_a_tab_keeps_it(editor):
    ed = _editor(editor, "a\told\n")
    for _ in range(11):
        ed.key("right")
    for _ in range(3):
        ed.key("rubout")
    assert ed.row(0) == "a→"
    ed.send("new")
    assert ed.row(0) == "a       new"
    assert _saved(ed) == "a\tnew\n"


def test_undo_of_a_tab_at_the_end_of_a_line(editor):
    ed = _at_the_end_of_ab(editor)
    ed.send("\t")
    _run(ed, "UU")
    assert ed.screen.cursor.x == 2
    _run(ed, "-UU")
    assert ed.screen.cursor.x == 8
    ed.send("x")
    assert _saved(ed) == "ab\tx\nend\n"


def test_unedited_lines_are_saved_exactly(editor):
    content = "edit\nblanks \t \n\ttab\n        spaces\ncrlf\r\ncr\rff\x0c\nlast \t"
    ed = _editor(editor, content)
    ed.send("X")
    ed.key("down-arrow")
    ed.key("down-arrow")
    ed.key("up-arrow")
    # Editing a line and undoing it leaves it as it was.
    ed.send("Y")
    _run(ed, "UU")
    assert ed.quits_cleanly()
    assert (ed.workdir / "f.txt").read_bytes() == b"X" + content.encode()


def test_a_table_is_pasted_and_copied_with_its_tabs(editor):
    ed = _editor(editor, "x\ty\n")
    ed.child.send("\x1b[200~name\tqty\t\rnuts\t12\r\x1b[201~")
    ed.settle()
    assert [ed.row(i) for i in range(3)] == ["name    qty→", "nuts    12", "x       y"]
    assert ed.rows()[-1] == "Pasted 2 lines (16 characters)."

    assert _saved(ed) == "name\tqty\t\nnuts\t12\nx\ty\n"


def test_a_drag_copies_tabs(editor):
    ed = _editor(editor, "a\tb\nc\td\n")
    ed.child.send("\x1b[<0;1;1M\x1b[<32;10;2M\x1b[<0;10;2m")
    ed.settle()
    ed.output = b""
    ed.child.send("\x1b[<2;1;1M\x1b[<2;1;1m")
    ed.settle()
    copied = base64.b64encode(b"a\tb\nc\td")
    assert b"\x1b]52;c;" + copied in ed.output
    ed.child.send("\x1b[<2;1;3M\x1b[<2;1;3m")
    ed.settle()
    assert _saved(ed) == "a\tb\nc\td\na\tb\nc\td\n"


def test_backspace_deletes_a_whole_tab(editor):
    ed = _editor(editor, "ab\t\tx\ncd\t\n")
    _run(ed, "16J")
    ed.key("rubout")
    assert ed.row(0) == "ab      x"
    assert ed.screen.cursor.x == 8
    ed.key("rubout")
    assert ed.row(0) == "abx"
    assert ed.screen.cursor.x == 2
    _run(ed, "UU")
    assert ed.row(0) == "ab" + " " * 14 + "x"
    _run(ed, "-UU")

    ed.key("down-arrow")
    _run(ed, ">J")
    ed.key("rubout")
    assert _saved(ed) == "abx\ncd\n"


def test_a_form_feed_is_a_character_on_its_line(editor):
    ed = _editor(editor, "a\n\x0c\nb\x0bc\n")
    assert [ed.row(i) for i in range(3)] == ["a", "␌", "b␋c"]
    ed.key("down-arrow")
    ed.key("delete-char")
    assert [ed.row(i) for i in range(3)] == ["a", "", "b␋c"]
    assert _saved(ed) == "a\n\nb\x0bc\n"
