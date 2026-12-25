"""Winding up when the terminal hangs up or the editor is told to terminate.

The edits must survive in the temporary output file, beside the original,
which is left alone, as the signal may have cut a command short.
"""

import os
import signal
import time

import pytest

# Text being typed is kept in the line as it is typed when the file is
# highlighted, and only echoed until the run of typing ends when it is not;
# either way, a run cut short by the signal must be saved.
TYPING = pytest.mark.parametrize("args", [
    pytest.param(["-M", "-I", "f.txt"], id="highlighted"),
    pytest.param(["-M", "-I", "-H", "f.txt"], id="plain"),
])


def _wait_for_exit(ed, seconds=10, reading=True):
    end = time.time() + seconds
    while time.time() < end:
        if not ed.child.isalive():
            return True
        if reading:
            ed._read(0.05)
        else:
            time.sleep(0.05)
    return False


def _edited(editor, args=None):
    ed = editor(args=args)
    ed.send("xy")
    assert ed.row(0) == "xyalpha"
    return ed


def _assert_edits_kept(ed):
    assert (ed.workdir / "f.txt").read_text() == "alpha\nbeta\ngamma\n", "the original should be untouched"
    assert (ed.workdir / "f.txt-lw").read_text() == "xyalpha\nbeta\ngamma\n", "the edits should be kept"
    assert not (ed.workdir / "f.txt~1").exists(), "nothing should be renamed"


@TYPING
def test_terminate_keeps_the_edits(editor, args):
    ed = _edited(editor, args)
    os.kill(ed.child.pid, signal.SIGTERM)
    assert _wait_for_exit(ed)
    assert ed.child.exitstatus == 1
    _assert_edits_kept(ed)
    assert b"the edits have been kept in:\r\n  f.txt-lw\r\n" in ed.output, "the user should be told where the edits are"


@TYPING
def test_hangup_keeps_the_edits(editor, args):
    ed = _edited(editor, args)
    # Closing the pseudo-terminal's master side hangs it up, as a dropped
    # connection does: the editor gets SIGHUP and its terminal is gone.
    os.close(ed.child.child_fd)
    assert _wait_for_exit(ed, reading=False)
    assert ed.child.exitstatus == 1
    _assert_edits_kept(ed)


def test_hangup_at_a_prompt_keeps_the_edits(editor):
    ed = _edited(editor)
    ed.key("right")
    ed.send("\\")
    os.kill(ed.child.pid, signal.SIGHUP)
    assert _wait_for_exit(ed)
    _assert_edits_kept(ed)


def test_unchanged_file_leaves_nothing_behind(editor):
    ed = editor()
    os.kill(ed.child.pid, signal.SIGTERM)
    assert _wait_for_exit(ed)
    assert (ed.workdir / "f.txt").read_text() == "alpha\nbeta\ngamma\n"
    assert not (ed.workdir / "f.txt-lw").exists()
    assert b"there were no edited files to keep" in ed.output
