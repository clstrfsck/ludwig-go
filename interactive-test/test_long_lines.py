"""Lines too long for the editor.

A line over 400 characters is split into lines the editor can hold, and
saving the file would keep it split, so the user must be told when the file
is opened rather than find out later.
"""


def _squashed(text):
    return "".join(text.split())


def test_opening_a_file_with_a_long_line_warns_that_it_is_split(editor):
    content = "short\n" + "x" * 405 + "\nlast\n"
    ed = editor(content=content)
    # The message names the file by its full path, so it wraps over rows.
    shown = _squashed("".join(ed.screen.display))
    assert _squashed("f.txt) over 400 characters are split, the first at line 2.") in shown, ed.rows()
    assert ed.quits_cleanly()
    assert (ed.workdir / "f.txt").read_text() == content, "quitting without changes leaves the file alone"


def test_quitting_keeps_a_long_line_never_loaded_whole(editor):
    # With -s limiting the frame to a few thousand characters, the editor
    # loads only the start of the file; on quitting, it copies the rest
    # straight to the output.
    long = "y" * 450
    rest = "line\n" * 2000 + long + "\nend\n"
    ed = editor(content="first\n" + rest, args=["-M", "-I", "-s", "5000", "f.txt"])
    ed.send("x")
    assert ed.quits_cleanly()
    assert (ed.workdir / "f.txt").read_text() == "xfirst\n" + rest
