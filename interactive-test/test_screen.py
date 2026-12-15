"""What is left on the screen after drawing and after commands that take
lines away.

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


def test_line_filling_the_width_leaves_the_next_line_shown(editor):
    # Highlighting is on by default, and draws lines in its own way.
    for args in (["-M", "-I", "f.txt"], ["-M", "-I", "-H", "f.txt"]):
        ed = editor(content="short\n" + "x" * 80 + "\nnext\nlast\n", args=args)
        shown = _shown(ed)
        assert shown[:4] == [(1, "short"), (2, "x" * 80), (3, "next"), (4, "last")], (args, shown)
        assert ed.quits_cleanly()
