"""Long lines.

A line can be up to MAX_LINE characters long. A longer one is split into
lines the editor can hold, and saving the file would keep it split, so the
user must be told when the file is opened rather than find out later.
"""

MAX_LINE = 32000


def _squashed(text):
    return "".join(text.split())


def test_editing_a_long_line_keeps_it_whole(editor):
    long = "y" * 1000
    ed = editor(content=long + "\nlast\n")
    ed.send("x")
    assert ed.quits_cleanly()
    assert (ed.workdir / "f.txt").read_text() == "x" + long + "\nlast\n"


def test_opening_a_file_with_a_line_too_long_warns_that_it_is_split(editor):
    content = "short\n" + "x" * (MAX_LINE + 5) + "\nlast\n"
    ed = editor(content=content)
    # The message names the file by its full path, so it wraps over rows.
    shown = _squashed("".join(ed.screen.display))
    warning = f"f.txt) over {MAX_LINE} characters are split, the first at line 2."
    assert _squashed(warning) in shown, ed.rows()
    assert ed.quits_cleanly()
    assert (ed.workdir / "f.txt").read_text() == content, "quitting without changes leaves the file alone"


def test_quitting_keeps_a_line_too_long_but_never_loaded_whole(editor):
    # With -s limiting the frame to a few thousand characters, the editor
    # loads only the start of the file; on quitting, it copies the rest
    # straight to the output.
    long = "y" * (MAX_LINE + 50)
    rest = "line\n" * 2000 + long + "\nend\n"
    ed = editor(content="first\n" + rest, args=["-M", "-I", "-s", "5000", "f.txt"])
    ed.send("x")
    assert ed.quits_cleanly()
    assert (ed.workdir / "f.txt").read_text() == "xfirst\n" + rest
