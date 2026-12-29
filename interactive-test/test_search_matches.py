"""The other matches of G, shown with option G.

After G, every match of its target on the screen is marked, on a background
tinted with the text's colour, or in reverse video where there is no theme
to mix colours from. The marks stay while G is repeated and while the window
moves, and go with the next other command or the first character typed.
G typed at the keyboard asks for its target, then asks "This one?" of the
match it finds, which the other matches are already marked for. Option F, which
shows the match as the target is typed instead of asking, is turned off here.
"""


def _marked(ed, row: int) -> list[int]:
    """The columns of row drawn in reverse video."""
    line = ed.screen.buffer[row]
    return [x for x in range(len(ed.row(row))) if line[x].reverse]


def _get(ed, target: str) -> None:
    """Type G, its target, and Y to the "This one?" it asks."""
    ed.send("\\G")
    ed.send(target + "\r")
    assert ed.rows()[-1] == "This one?", ed.rows()
    ed.send("Y")


def _searching(content: str):
    # Without highlighting there is no theme, so the marks are reverse video.
    return dict(content=content, args=["-M", "-I", "-H", "f.txt"])


def test_g_marks_the_other_matches(editor):
    ed = editor(**_searching("x ab ab\nab\nnone\n"))
    ed.command("EP'O=(-F)'")
    _get(ed, "ab")
    assert ed.row(0) == "x ab ab", "the text is drawn as it was"
    assert _marked(ed, 0) == [2, 3, 5, 6]
    assert _marked(ed, 1) == [0, 1]
    assert _marked(ed, 2) == []
    assert ed.quits_cleanly()


def test_this_one_shows_the_other_matches(editor):
    ed = editor(**_searching("x ab ab\nab\n"))
    ed.command("EP'O=(-F)'")
    ed.send("\\G")
    ed.send("ab\r")
    assert ed.rows()[-1] == "This one?"
    assert _marked(ed, 0) == [2, 3, 5, 6]
    assert _marked(ed, 1) == [0, 1]
    ed.send("Y")
    assert ed.quits_cleanly()


def test_without_the_option_nothing_is_marked(editor):
    ed = editor(**_searching("x ab ab\n"))
    ed.command("EP'O=(-F,-G)'")
    _get(ed, "ab")
    assert _marked(ed, 0) == []
    assert ed.quits_cleanly()


def test_the_marks_stay_while_the_window_moves(editor):
    ed = editor(**_searching("ab\n" * 60))
    ed.command("EP'O=(-F)'")
    _get(ed, "ab")
    ed.send("\\WF")
    top = ed.row(0)
    assert top == "ab"
    assert _marked(ed, 0) == [0, 1], "lines drawn as the window moves are marked too"
    assert ed.quits_cleanly()


def test_a_cursor_key_clears_the_marks(editor):
    ed = editor(**_searching("x ab ab\n"))
    ed.command("EP'O=(-F)'")
    _get(ed, "ab")
    assert _marked(ed, 0) == [2, 3, 5, 6]
    ed.key("right")
    assert _marked(ed, 0) == []
    assert ed.quits_cleanly()


def test_typing_clears_the_marks(editor):
    ed = editor(**_searching("x ab ab\n"))
    ed.command("EP'O=(-F)'")
    _get(ed, "ab")
    ed.send("z")
    assert ed.row(0) == "x abz ab"
    assert _marked(ed, 0) == []
    assert ed.quits_cleanly()


def test_a_failed_g_clears_the_marks(editor):
    ed = editor(**_searching("x ab ab\n"))
    ed.command("EP'O=(-F)'")
    _get(ed, "ab")
    ed.send("\\G")
    ed.send("zz\r")
    assert _marked(ed, 0) == []
    assert ed.quits_cleanly()


def test_with_a_theme_the_matches_are_tinted(editor):
    ed = editor(content="func f() {}\nfunc g() {}\n", filename="m.go",
                args=["-M", "-h", "-I", "m.go"], env={"TERM": "xterm-256color"})
    plain = ed.screen.buffer[1][0]
    ed.command("EP'O=(-F)'")
    _get(ed, "func")
    marked = ed.screen.buffer[1][0]
    assert marked.bg != plain.bg, "the match on the second line is marked"
    assert marked.fg == plain.fg, "in its own colour"
    assert not marked.reverse
    assert ed.quits_cleanly()
