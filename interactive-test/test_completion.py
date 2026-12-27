"""Completing the reply to a prompt with TAB."""


def _row_with(ed, text):
    return next((r for r in ed.rows() if text in r), "")


def test_tab_completes_a_file_name_a_directory_at_a_time(editor):
    ed = editor(content="alpha\n")
    (ed.workdir / "source" / "inner").mkdir(parents=True)
    (ed.workdir / "source" / "inner" / "notes.txt").write_text("from notes\n")

    ed.send("\\ED")
    ed.send("other\r")
    ed.send("\\FI")
    ed.send("sou\t")
    assert _row_with(ed, "File   :").endswith(":source/")
    ed.send("\t\t")
    assert _row_with(ed, "File   :").endswith(":source/inner/notes.txt")
    ed.send("\r")

    assert ed.row(0) == "from notes"


def test_tab_goes_through_span_names_and_back_tab_goes_back(editor):
    ed = editor(content="alpha\n")
    for name in ("one1", "one2"):
        ed.send("\\SA")
        ed.send(name + "\r")
        ed.send("text\r")

    ed.send("\\SC")
    ed.send("on\t")
    assert _row_with(ed, "Span   :").endswith(":ONE")
    ed.send("\t")
    assert _row_with(ed, "Span   :").endswith(":ONE1")
    ed.send("\t")
    assert _row_with(ed, "Span   :").endswith(":ONE2")
    ed.key("back-tab")
    assert _row_with(ed, "Span   :").endswith(":ONE1")
    ed.send("\r")

    assert ed.row(0) == "textalpha"


def test_an_unknown_name_is_queried_and_can_be_corrected(editor):
    ed = editor(content="alpha\n")
    ed.send("\\SA")
    ed.send("header\r")
    ed.send("text\r")

    ed.send("\\SC")
    ed.send("haeder\r")
    assert _row_with(ed, "Span   :") == (
        "Span   :haeder  No such span (HEADER?); RETURN again to use it")
    for _ in "aeder":
        ed.key("rubout")
    assert _row_with(ed, "Span   :") == "Span   :h"
    ed.send("eader\r")

    assert ed.row(0) == "textalpha"


def test_a_second_return_uses_an_unknown_name(editor):
    ed = editor(content="alpha\n")
    ed.send("\\SC")
    ed.send("zebra\r")
    assert "No such span;" in _row_with(ed, "Span   :")
    ed.send("\r")
    assert _row_with(ed, "No such span") == "No such span."


def test_an_unknown_key_is_queried_before_its_command_is_asked_for(editor):
    ed = editor(content="alpha\n")
    ed.send("\\UK")
    ed.send("page-dwon\r")
    assert "No such key (PAGE-DOWN?)" in _row_with(ed, "Key    :")
    assert _row_with(ed, "Command:") == ""
