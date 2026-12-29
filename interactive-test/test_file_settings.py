"""File settings change what is saved, and the frame shows it."""


def _editor(editor, content, *options):
    ed = editor(content=content, args=["-M", "-I", "-H", *options, "f.txt"])
    ed.settle(1.0)
    return ed


def _run(ed, command):
    ed.send("\\" + command)


def _saved(ed):
    return (ed.workdir / "f.txt").read_bytes()


def test_the_frame_shows_what_was_saved(editor):
    ed = _editor(editor, "one   \n\ttwo\t\n\n\n", "-z", "-N", "-T", "-e", "crlf")
    ed.send("x")
    _run(ed, "FS")
    ed.settle(0.5)
    assert _saved(ed) == b"xone\r\n        two"
    assert [ed.row(i) for i in range(3)] == ["xone", "        two", "<End of File>   LUDWIG"]
    _run(ed, "EOL")
    assert ed.quits_cleanly()
    assert _saved(ed) == b"xone\r\n        two"


def test_opening_a_file_does_not_edit_it(editor):
    ed = _editor(editor, "one  \n", "-z")
    assert ed.quits_cleanly()
    assert _saved(ed) == b"one  \n"
