"""Terminals the editor cannot use.

Screen mode needs a terminal type that can position the cursor. Given any
other terminal, the editor says why it cannot run and stops, leaving the
file alone, rather than drawing a screen that cannot be read.
"""

import os

import pexpect
import pytest

from conftest import COLUMNS, ROWS, passed_on

ADVICE = "Ludwig needs a full-screen terminal, or input redirected for batch mode."


@pytest.mark.parametrize("term, reason", [
    ("dumb", 'Terminal type "dumb" cannot position the cursor.'),
    pytest.param("no-such-terminal", 'Terminal type "no-such-terminal" is unknown.',
                 marks=pytest.mark.skipif(os.environ.get("LUD_TERMINAL") == "tcell",
                                          reason="tcell draws an unknown terminal as xterm")),
    (None, "TERM is not set."),
])
def test_a_terminal_that_cannot_be_driven_is_refused(ludwig_exe, tmp_path, term, reason):
    (tmp_path / "f.txt").write_text("alpha\n")
    env = {**passed_on(), "SHELL": "/bin/sh"}
    if term is not None:
        env["TERM"] = term
    child = pexpect.spawn(str(ludwig_exe), ["-M", "-I", "f.txt"], cwd=str(tmp_path),
                          env=env, timeout=10, dimensions=(ROWS, COLUMNS))
    lines = child.read().decode().splitlines()
    child.close()

    assert lines == [reason, ADVICE]
    assert all(len(line) < COLUMNS for line in lines)
    assert child.exitstatus == 1
    assert [p.name for p in tmp_path.iterdir()] == ["f.txt"], "no output file is left behind"
    assert (tmp_path / "f.txt").read_text() == "alpha\n"
