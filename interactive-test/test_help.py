"""The help, which is laid out to fit the terminal."""

BACKSPACE = "\x7f"


def _help_on(editor, topic, **kwargs):
    ed = editor(**kwargs)
    ed.send("\\h")
    ed.send(topic + "\r")
    return ed


def test_the_title_stands_out(editor):
    ed = _help_on(editor, "sd", env={"TERM": "xterm-256color"})
    assert ed.row(0) == "  SD      SPAN DEFINE"
    title = ed.screen.buffer[0][2]
    text = ed.screen.buffer[2][2]
    assert title.bold and title.underscore
    assert not text.bold and not text.underscore
    assert title.fg != text.fg


def test_the_title_stands_out_without_colours(editor):
    ed = _help_on(editor, "sd", env={"TERM": "vt100"})
    title = ed.screen.buffer[0][2]
    assert title.bold and title.underscore


def test_backspace_goes_back_a_page(editor):
    ed = _help_on(editor, "3")
    first = ed.rows()
    assert ed.row(23).startswith("<space> for more, <return> to exit :")
    ed.send(" ")
    assert ed.rows()[:22] != first[:22]
    assert "<backspace> for back" in ed.row(23)
    ed.send(BACKSPACE)
    assert ed.rows() == first


def test_a_help_file_without_entries_cannot_be_opened(editor, tmp_path):
    path = tmp_path / "help.md"
    path.write_text("no headings\n")
    ed = editor(env={"LUD_HELPFILE": str(path), "LUD_NEWHELPFILE": str(path)})
    before = ed.rows()
    ed.send("\\h")
    ed.send("sd\r\r")
    assert "Can't open HELP file" in ed.row(0)
    ed.send("\r")
    assert ed.rows() == before
