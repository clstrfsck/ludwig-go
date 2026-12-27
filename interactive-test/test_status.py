"""ES: a frame's file, Dot, unsaved edits and keyboard mode, in a message.

ES runs as soon as it is typed, so these send no RETURN after it, which
would clear the message.
"""


def _status(ed) -> str:
    ed.send("\\ES")
    return ed.row(-1)


def test_es_shows_a_message_that_the_next_key_clears(editor):
    ed = editor(args=["-M", "-I", "-H", "f.txt"])

    status = _status(ed)
    assert status.endswith("/f.txt: line 1, column 1, unmodified, insert"), ed.rows()
    assert ed.row(0) == "alpha", "the text stays on the screen"
    assert ed.waiting_for_key()

    ed.send("x")
    assert ed.row(0) == "xalpha", "the key that clears the message is typed"
    assert not any("column" in row for row in ed.rows()), ed.rows()
    assert ed.quits_cleanly()


def test_es_follows_edits_saving_and_the_mode(editor):
    ed = editor(args=["-M", "-I", "-H", "f.txt"])
    ed.send("x")
    assert _status(ed).endswith("line 1, column 2, modified, insert"), ed.rows()
    ed.send("\\FS")
    ed.send("\\O")
    assert _status(ed).endswith("line 1, column 2, unmodified, overtype"), ed.rows()
    assert ed.quits_cleanly()


def test_es_on_a_key(editor, tmp_path):
    (tmp_path / "init.lud").write_text("UK/function-2/ES/\n")
    ed = editor(args=["-M", "-i", "init.lud", "-H", "f.txt"])
    # In one write, as a terminal sends it.
    ed.child.send("\x1bOQ")
    ed.settle()
    assert ed.row(-1).endswith("/f.txt: line 1, column 1, unmodified, insert"), ed.rows()
    assert ed.quits_cleanly()


def test_es_cuts_a_long_name_to_one_row(editor):
    name = "long-" * 20 + "end.txt"
    ed = editor(filename=name, args=["-M", "-I", "-H", name])
    status = _status(ed)
    assert status.startswith("...") and len(status) == 79, status
    assert status.endswith("-end.txt: line 1, column 1, unmodified, insert"), status
    assert ed.row(-2) == "", ed.rows()
    assert ed.quits_cleanly()
