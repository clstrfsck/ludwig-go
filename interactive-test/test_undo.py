"""Undo: UU undoes a step of the frame's history, and -UU redoes one.

In screen mode each command line or key is a step, and so is a run of typed
text, even one that wraps onto new lines.
"""

ARGS = ["-M", "-I", "-H", "f.txt"]


def _run(ed, command):
    # UU runs as soon as it is typed; a RETURN after it would move Dot.
    ed.send("\\" + command)


def _cursor(ed):
    return (ed.screen.cursor.x, ed.screen.cursor.y)


def test_a_run_of_typing_is_one_step(editor):
    ed = editor(args=ARGS)
    ed.send("abc")
    assert ed.row(0) == "abcalpha"

    _run(ed, "UU")
    assert ed.row(0) == "alpha"
    assert _cursor(ed) == (0, 0), "the cursor goes back to where the typing began"

    _run(ed, "-UU")
    assert ed.row(0) == "abcalpha"
    assert _cursor(ed) == (3, 0), "and forward to where it ended"
    assert ed.quits_cleanly()
    assert (ed.workdir / "f.txt").read_text() == "abcalpha\nbeta\ngamma\n"


def test_a_command_ends_a_run_of_typing(editor):
    ed = editor(args=ARGS)
    ed.send("ab")
    ed.key("right")
    ed.send("cd")
    assert ed.row(0) == "abacdlpha"

    _run(ed, "UU")
    assert ed.row(0) == "abalpha"
    _run(ed, "UU")
    assert ed.row(0) == "alpha"
    assert ed.quits_cleanly()
    assert (ed.workdir / "f.txt").read_text() == "alpha\nbeta\ngamma\n", "undone, the text is unmodified"


def test_typing_that_wraps_is_one_step(editor):
    ed = editor(content="start\n", args=ARGS)
    ed.command("EP'O=W'")
    ed.command("EP'M=(1,10)'")
    before = [ed.row(i) for i in range(4)]
    ed.send("one two three four ")
    assert ed.row(1) != before[1], "the typing should wrap onto new lines"

    _run(ed, "UU")
    assert [ed.row(i) for i in range(4)] == before
    assert ed.quits_cleanly()


def test_control_underscore_undoes_and_control_y_redoes(editor):
    ed = editor(args=ARGS)
    ed.send("ab")
    ed.key("right")
    ed.send("cd")
    assert ed.row(0) == "abacdlpha"

    ed.send("\x1f")
    assert ed.row(0) == "abalpha"
    ed.send("\x1f")
    assert ed.row(0) == "alpha"
    ed.send("\x19")
    assert ed.row(0) == "abalpha"
    ed.send("\x19")
    assert ed.row(0) == "abacdlpha"
    assert ed.quits_cleanly()
    assert (ed.workdir / "f.txt").read_text() == "abacdlpha\nbeta\ngamma\n"


def test_the_keys_end_a_run_of_typing(editor):
    ed = editor(args=ARGS)
    ed.send("ab\x1fcd")
    assert ed.row(0) == "cdalpha", "the undo key takes back the typing before it"

    ed.send("\x1f")
    assert ed.row(0) == "alpha", "and the typing after it is a step of its own"
    ed.send("\x19")
    assert ed.row(0) == "cdalpha"
    ed.send("\x19")
    assert ed.row(0) == "cdalpha", "typing after an undo drops what could be redone"
    assert ed.quits_cleanly()


def test_a_change_too_large_to_undo_says_so(editor):
    ed = editor(content="alpha\n" * 100, args=["-M", "-I", "-H", "-s", "5000", "f.txt"])
    message = "Change too large to undo."
    ed.send("x")
    assert not any(message in row for row in ed.rows())

    _run(ed, ">A")
    _run(ed, "=*U")
    assert message in ed.row(23)
    assert ed.row(0) == "xALPHA", "the window moves without asking for RETURN"

    ed.key("right")
    assert not any(message in row for row in ed.rows()), "the next key takes it away"
    assert ed.quits_cleanly()
