"""UT: copying text to the terminal's paste buffer through OSC 52.

The terminal is asked to put the text on its clipboard; the editor cannot
see whether it does, so the test looks for the request in the output.
A command typed after the introducer runs as soon as it is complete, so
these send no RETURN after it, which would clear the report.
"""

import base64


def _osc52(text: str) -> bytes:
    return b"\x1b]52;c;" + base64.b64encode(text.encode()) + b"\x1b\\"


def test_ut_sends_the_text_to_the_terminal(editor):
    ed = editor()
    ed.output = b""
    ed.send("\\>UT")
    assert _osc52("alpha") in ed.output, ed.output
    assert ed.rows()[-1] == "Sent 1 line (5 characters) to the terminal.", ed.rows()
    assert ed.quits_cleanly()
    assert (ed.workdir / "f.txt").read_text() == "alpha\nbeta\ngamma\n", "copying should change nothing"


def test_ut_sends_lines_up_to_a_mark(editor):
    ed = editor(content="alpha\nbêta\ngamma\n")
    ed.send("\\M")
    ed.send("\\2A")
    ed.key("right")
    ed.output = b""
    ed.send("\\@1UT")
    assert _osc52("alpha\nbêta\ng") in ed.output, ed.output
    assert ed.rows()[-1] == "Sent 3 lines (10 characters) to the terminal.", ed.rows()
    assert ed.quits_cleanly()
