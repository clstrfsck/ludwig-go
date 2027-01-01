"""Quitting asks before it loses edits that have no output file to go to."""

import pytest

QUESTION = "This frame has no output file--are you sure you want to QUIT?"


def _asked(ed):
    return ed.settle_until(lambda: any(QUESTION in row for row in ed.rows()))


@pytest.mark.parametrize("args, keys", [
    (["-M", "-I", "new.txt"], ["\\FK", "a"]),
    (["-M", "-I"], ["a"]),
], ids=["a new file's output deleted", "no file"])
def test_quit_asks_about_edits_with_no_file(editor, args, keys):
    ed = editor(args=args)
    for typed in keys:
        ed.send(typed)

    ed.send("\\Q")
    assert _asked(ed)
    ed.send("n")
    ed.settle()
    assert ed.is_running()
    assert ed.row(0) == "a", "the text is still there"

    ed.send("\\Q")
    assert _asked(ed)
    ed.send("y")
    assert ed.settle_until(lambda: not ed.is_running())


def test_quit_does_not_ask_about_a_scratch_frame(editor):
    ed = editor(args=["-M", "-I", "f.txt"])
    ed.command("ED'scratch'")
    ed.send("a")
    assert ed.quits_cleanly()
