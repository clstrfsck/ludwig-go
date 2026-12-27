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
