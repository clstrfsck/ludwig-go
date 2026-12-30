"""The initialization file, with and without commands in it."""

import subprocess

import pytest

NO_COMMANDS = {
    "empty": "",
    "blank lines": "\n   \n\t\n",
    "comments": "! one\n\n  ! two\n",
}
MISTAKE = "! options\nEP'$O=W\n"

no_commands = pytest.mark.parametrize("commands", NO_COMMANDS.values(), ids=NO_COMMANDS.keys())


def _start(editor, tmp_path, commands):
    rc = tmp_path / "rc"
    rc.write_text(commands)
    ed = editor(content="one\n", args=["-M", "-i", str(rc), "-H", "f.txt"])
    ed.settle(1.0)
    return ed


def _batch(ludwig_exe, tmp_path, commands):
    (tmp_path / "rc").write_text(commands)
    (tmp_path / "f.txt").write_text("one\n")
    result = subprocess.run([str(ludwig_exe), "-M", "-i", "rc", "f.txt"], input="I'x'\n", cwd=tmp_path,
                            capture_output=True, text=True, check=True, timeout=20)
    assert (tmp_path / "f.txt").read_text() == "xone\n"
    return result.stdout + result.stderr


def _shows(ed, text):
    return any(text in row for row in ed.rows())


@no_commands
def test_no_commands_start_in_the_file(editor, tmp_path, commands):
    ed = _start(editor, tmp_path, commands)
    assert not _shows(ed, "Syntax error")
    assert not _shows(ed, "Pausing")
    assert ed.row(0) == "one"
    ed.send("x")
    assert ed.row(0) == "xone"
    assert ed.quits_cleanly()
    assert (tmp_path / "f.txt").read_text() == "xone\n"


@no_commands
def test_no_commands_say_nothing_in_batch_mode(ludwig_exe, tmp_path, commands):
    assert "Syntax error" not in _batch(ludwig_exe, tmp_path, commands)


def test_a_mistake_is_reported(editor, tmp_path):
    ed = _start(editor, tmp_path, MISTAKE)
    assert _shows(ed, "Syntax error.")
    assert _shows(ed, "Pausing until RETURN pressed:")
    ed.send("\r")
    assert _shows(ed, "! Missing trailing delimiter"), "it shows frame COMMAND"


def test_a_mistake_is_reported_in_batch_mode(ludwig_exe, tmp_path):
    assert "Syntax error." in _batch(ludwig_exe, tmp_path, MISTAKE)


def test_a_file_it_executes_must_have_commands(ludwig_exe, tmp_path):
    (tmp_path / "empty").write_text("")
    assert "Syntax error." in _batch(ludwig_exe, tmp_path, "FX'empty'\n")


def test_fx_still_needs_commands(editor, tmp_path):
    (tmp_path / "empty").write_text("! nothing\n")
    ed = _start(editor, tmp_path, "")
    assert not _shows(ed, "Syntax error.")
    ed.send("\\FXempty\r")
    assert _shows(ed, "Syntax error.")


def test_ex_still_needs_commands(editor, tmp_path):
    ed = _start(editor, tmp_path, "")
    ed.send("\\SAnothing\r! nothing\r")
    assert not _shows(ed, "Syntax error.")
    ed.send("\\EXnothing\r")
    assert _shows(ed, "Syntax error.")
