"""File settings change what is saved, and the frame shows it."""

import subprocess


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


def test_ff_shows_and_sets_how_the_file_is_written(editor):
    ed = _editor(editor, "one  \r\ntwo\r\n", "-n")
    ed.command("FF")
    ed.settle(0.5)

    def row(name):
        return next(ed.row(i) for i in range(24) if ed.row(i).strip().startswith(name)).split("  ")

    assert row("Line breaks")[-1].strip() == "File as read"
    assert "CRLF" in [part.strip() for part in row("Line breaks")]
    assert row("Line break at the end")[-1].strip() == "Start-up option"
    ed.send("-z -e lf\r")
    ed.settle(0.5)
    assert "Trimmed" in [part.strip() for part in row("Blanks")]
    assert row("Line breaks")[-1].strip() == "FE, FO or FF"
    ed.send("-q\r")
    ed.settle(0.5)
    assert any("Only -e lf" in r for r in ed.rows())
    for _ in range(2):
        ed.key("rubout")
    ed.send("\r")
    ed.settle(0.5)
    assert ed.row(0).startswith("one")
    assert ed.quits_cleanly()
    assert _saved(ed) == b"one\ntwo\n"


def test_an_undo_after_saving_is_saved_too(editor):
    ed = _editor(editor, "one\n")
    ed.send("x")
    _run(ed, "FS")
    ed.settle(0.5)
    assert _saved(ed) == b"xone\n"
    _run(ed, "UU")
    assert ed.row(0) == "one"
    assert ed.quits_cleanly()
    assert _saved(ed) == b"one\n"


TIDY = "root = true\n[*.txt]\nend_of_line = crlf\ntrim_trailing_whitespace = true\n"


def test_a_file_is_saved_as_editorconfig_says(editor, tmp_path):
    (tmp_path / ".editorconfig").write_text(TIDY)
    ed = _editor(editor, "one  \n")
    ed.command("FF")
    ed.settle(0.5)
    assert [r.split()[-1] for r in ed.rows() if ".editorconfig" in r] == [".editorconfig"] * 2
    ed.send("\r")
    ed.settle(0.5)
    ed.send("x")
    _run(ed, "FS")
    ed.settle(0.5)
    assert ed.row(0) == "xone"
    assert ed.quits_cleanly()
    assert _saved(ed) == b"xone\r\n"


def test_batch_mode_ignores_editorconfig(ludwig_exe, tmp_path):
    (tmp_path / ".editorconfig").write_text(TIDY)
    (tmp_path / "f.txt").write_text("one  \n")
    subprocess.run([ludwig_exe, "-M", "-I", "f.txt"], input=b"I'x'\n", cwd=tmp_path, check=True, timeout=20)
    assert (tmp_path / "f.txt").read_bytes() == b"xone  \n"


def test_a_file_is_indented_as_editorconfig_says(editor, tmp_path):
    (tmp_path / ".editorconfig").write_text("root = true\n[*]\nindent_style = tab\nindent_size = 4\n")
    ed = _editor(editor, "\tone\n")
    assert ed.row(0) == "    one"
    ed.send("\t")
    ed.settle(0.5)
    assert ed.row(0) == "        one"
    assert ed.quits_cleanly()
    assert _saved(ed) == b"\t\tone\n"


def test_initialization_commands_beat_editorconfig(editor, tmp_path):
    (tmp_path / ".editorconfig").write_text("root = true\n[*]\nindent_style = space\nindent_size = 2\n")
    (tmp_path / "rc").write_text("EP'$I=T,$T=W8'\n")
    ed = editor(content="one\n", args=["-M", "-H", "-i", "rc", "-w", "4", "f.txt"])
    ed.settle(1.0)
    ed.send("\t")
    ed.settle(0.5)
    assert ed.row(0) == "        one"
    assert ed.quits_cleanly()
    assert _saved(ed) == b"\t\tone\n"
