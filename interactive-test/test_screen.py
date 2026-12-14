"""What is left on the screen after commands that take lines away.

ncurses removes lines at the top of the screen by scrolling, with CSI S, so
these tests also check that the emulator the tests read the screen through
follows that scrolling.
"""


def _shown(ed):
    return [(y + 1, row.rstrip()) for y, row in enumerate(ed.screen.display) if row.strip()]


def test_closing_the_output_takes_its_lines_off_the_screen(editor):
    ed = editor(content="abc\nnext\n")
    ed.send("x")
    ed.key("right")
    # -FO runs as soon as it is typed; a RETURN after it would be a key of
    # its own, and would clear the messages.
    ed.send("\\-FO")
    ed.settle(1.0)
    shown = _shown(ed)
    assert shown[0] == (1, "<End of File>   LUDWIG"), shown
    assert all("abc" not in row and "next" not in row for _, row in shown), shown
    assert (ed.workdir / "f.txt").read_text() == "xabc\nnext\n"
    assert ed.quits_cleanly()
