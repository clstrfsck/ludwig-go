"""Help with the reply to a prompt: matches, TAB, queries and recall."""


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


def test_matches_are_shown_as_the_reply_is_typed(editor):
    ed = editor(content="".join(f"line {n}\n" for n in range(1, 60)))
    ed.send("\\5A")
    for name in ("header", "heading"):
        ed.send("\\SA")
        ed.send(name + "\r")
        ed.send("text\r")
    before = ed.rows()

    ed.send("\\SC")
    ed.send("h")
    assert ed.row(1) == 'Spans: HEADER "text"  HEADING "text"  Frames: HEAP "text..."'
    ed.send("eadi")
    assert ed.row(1) == 'Spans: HEADING "text"'
    ed.send("x")
    assert ed.row(1) == "[No match]"
    for _ in "heading":
        ed.key("rubout")
    ed.send("\r")

    assert ed.waiting_for_key()
    assert [r for r in ed.rows() if "No such span" not in r][:20] == before[:20]


def test_files_are_listed_as_the_reply_is_typed(editor):
    ed = editor(content="".join(f"line {n}\n" for n in range(1, 60)))
    (ed.workdir / "src").mkdir()
    for name in ("one.c", "one.h", "src/two.c"):
        (ed.workdir / name).write_text("x\n")
    ed.send("\\5A")

    ed.send("\\FGO")
    assert "one.c  one.h  src/" in ed.row(1)
    ed.send("one.")
    assert ed.row(1) == "[New file]  one.c  one.h"
    ed.send("h")
    assert ed.row(1) == "[Replaces this file]  one.h"
    for _ in "one.h":
        ed.key("rubout")

    ed.send("src/t")
    assert ed.row(1) == "line 2", "only TAB reads another directory"
    ed.send("\t")
    assert ed.row(1) == "[Replaces this file]  two.c"


def test_up_arrow_brings_back_an_earlier_reply(editor):
    ed = editor(content="alpha\nbeta\nalpha\n")
    ed.command("EP'O=(-F)'")
    ed.send("\\G")
    ed.send("beta\r")
    ed.send("y")
    ed.send("\\G")
    ed.key("up-arrow")
    assert _row_with(ed, "Get    :") == "Get    :beta"
    ed.key("down-arrow")
    assert _row_with(ed, "Get    :") == "Get    :"


def test_a_mistaken_ep_reply_can_be_corrected_or_dropped(editor):
    ed = editor(content="alpha\n")
    ed.send("\\EP")
    ed.send("\r")
    ed.send("h=2x\r")
    assert _row_with(ed, "New Values:").endswith("New Values: h=2x")
    ed.key("down-arrow")
    assert _row_with(ed, "New Values:").endswith("New Values:")
    ed.send("\r")
    assert ed.settle_until(lambda: ed.row(0) == "alpha")


def test_help_topics_are_shown_and_completed(editor):
    ed = editor(content="".join(f"line {n}\n" for n in range(1, 60)))
    ed.send("\\5A")
    ed.send("\\H")
    ed.send("eo")
    assert ed.row(1) == "EO  EOF  EOL  EOP"
    ed.send("f")
    assert ed.row(1) == 'EOF "END OF FILE"'
    ed.send("\r")
    assert _row_with(ed, "END OF FILE").split() == ["EOF", "END", "OF", "FILE"]


def test_ep_settings_are_completed_and_shown(editor):
    ed = editor(content="alpha\n")
    ed.send("\\EP")
    assert "K= Keyboard Mode: Insert" in _row_with(ed, "K=")
    ed.send("\r")
    ed.send("o=")
    assert ed.row(23).startswith("[Editing options]  A Arrows for Tabs: Off  B Matching Brackets: On")
    ed.send("-w")
    assert ed.row(23).startswith("[Wrap at Right Margin: Off, now Off]  W")
    for _ in "-w":
        ed.key("rubout")
    ed.send("w\t")
    assert _row_with(ed, "New Values:").endswith("New Values: o=W")
    ed.send("\r")
    assert ",W)" in _row_with(ed, "Editing options")
    assert ed.row(23) == ""


def test_ff_options_are_completed_and_shown(editor):
    ed = editor(content="alpha\n", args=["-M", "-I", "f.txt"])
    ed.settle(1.0)
    ed.send("\\FF")
    ed.send("-e\t\t")
    assert _row_with(ed, "Options:").endswith("Options:-e lf")
    ed.send("\t")
    assert _row_with(ed, "Options:").endswith("Options:-e crlf")
    ed.send("\r")
    ed.send("\\FF")
    ed.send("-e")
    assert _row_with(ed, "Line breaks").startswith("[Line breaks, now CRLF]  -e")
    ed.send(" crlf\r")
    assert ed.quits_cleanly()
    assert (ed.workdir / "f.txt").read_bytes() == b"alpha\r\n"
