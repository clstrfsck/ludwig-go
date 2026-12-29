"""Bracketed paste: text pasted into the terminal arrives as text.

Without bracketing, a paste is indistinguishable from typing, so its line
breaks and any command introducer or interrupt character in it act as keys,
and in command mode the whole paste runs as commands.
"""

import time

import pytest

START, END = "\x1b[200~", "\x1b[201~"

# The typing paths differ with highlighting, and a paste must bypass both.
HIGHLIGHTING = pytest.mark.parametrize("args", [
    pytest.param(["-M", "-I", "f.txt"], id="highlighted"),
    pytest.param(["-M", "-I", "-H", "f.txt"], id="plain"),
])


def _paste(ed, text):
    ed._sending()
    ed.child.send(START + text + END)
    ed.settle()


@HIGHLIGHTING
def test_paste_inserts_lines_at_the_cursor(editor, args):
    ed = editor(args=args)
    ed.key("right")
    _paste(ed, "one\rtwo\r  three")
    assert [ed.row(i) for i in range(5)] == ["aone", "two", "  threelpha", "beta", "gamma"]
    assert (ed.screen.cursor.x, ed.screen.cursor.y) == (7, 2), "the cursor should follow the paste"
    assert ed.rows()[-1] == "Pasted 3 lines (13 characters).", ed.rows()

    ed.send("x")
    assert ed.row(2) == "  threexlpha", "typing should carry on after the paste"
    assert "Pasted" not in ed.rows()[-1], "the next key should clear the report"
    assert ed.quits_cleanly()
    assert (ed.workdir / "f.txt").read_text() == "aone\ntwo\n  threexlpha\nbeta\ngamma\n"


@HIGHLIGHTING
def test_paste_does_not_run_commands(editor, args):
    ed = editor(args=args)
    _paste(ed, "\\Q\r")
    assert ed.is_running(), "a command in a paste should not run"
    assert [ed.row(i) for i in range(2)] == ["\\Q", "alpha"]
    assert ed.quits_cleanly()
    assert (ed.workdir / "f.txt").read_text() == "\\Q\nalpha\nbeta\ngamma\n"


def test_paste_in_command_mode_is_inserted(editor):
    ed = editor()
    ed.send("\\-\\")
    _paste(ed, "K\rK")
    assert [ed.row(i) for i in range(3)] == ["K", "Kalpha", "beta"]

    ed.send("K")
    assert [ed.row(i) for i in range(2)] == ["K", "beta"], "command mode should carry on"
    ed.send("\\")
    assert ed.quits_cleanly()


def test_paste_at_a_prompt_gives_its_first_line(editor):
    ed = editor()
    ed.command("EP'O=(-F)'")
    ed.send("\\G")
    assert ed.rows()[-1] == "Get    :", ed.rows()
    _paste(ed, "gam\rK")
    assert ed.rows()[-1] == "Get    :gam", "the rest should be dropped, not typed"

    ed.send("\r")
    assert [ed.row(i) for i in range(3)] == ["alpha", "beta", "gamma"], "nothing should be killed"
    assert ed.rows()[-1] == "This one?", "the search should have found the pasted text"
    assert ed.screen.cursor.y == 2
    ed.send("y")
    assert ed.quits_cleanly()


def test_paste_within_a_command_is_part_of_it(editor):
    ed = editor()
    ed.send("\\EP'")
    _paste(ed, "O=L")
    ed.send("'\r")
    assert ed.row(0) == "   1│ alpha", "the pasted option should be set"
    assert ed.quits_cleanly()


def test_paste_without_its_end_does_not_lock_up(editor):
    ed = editor()
    ed._sending()
    ed.child.send(START + "abc")
    time.sleep(2.5)
    ed.settle()
    assert ed.row(0) == "abcalpha", "the paste should be taken as ended"
    assert ed.rows()[-1] == "Paste stalled after 1 line (3 characters).", ed.rows()

    ed.send("x")
    assert ed.row(0) == "abcxalpha", "keys should be typed again"
    assert ed.quits_cleanly()
