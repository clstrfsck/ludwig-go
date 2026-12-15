"""The interrupt key (CTRL/C).

The editor polls an interrupt flag in the long-running operations, but for a
long time nothing set it, so a command that did not terminate could only be
escaped by killing the process. These check the two ways an interrupt now
arrives - as a key typed at the prompt, and as a signal from outside - and
that both the screen and a runaway command recover.
"""

import time

import pytest


def test_screen_redraws_when_interrupt_typed(editor):
    # Type text, which is echoed onto the line but not yet inserted, then
    # interrupt before any other key. The screen must show the real line at
    # once, not keep the echoed characters until the next keystroke.
    ed = editor(content="alpha\n")
    assert ed.row(0) == "alpha"

    ed.send("XYZ")
    assert ed.row(0) == "XYZalpha", "typed text is echoed onto the line"

    ed.interrupt_key()
    assert ed.row(0) == "alpha", "the interrupt should redraw the real line"
    assert ed.quits_cleanly()


def _runaway(ed):
    # \>(M) repeats "set mark", which always succeeds, for ever.
    ed.command(">(M)")
    time.sleep(1.0)


@pytest.mark.cpu
def test_interrupt_key_stops_a_runaway_command(editor):
    ed = editor()
    _runaway(ed)
    assert ed.cpu_busy() > 0.5, "the loop should be running"

    ed.interrupt_key()
    assert ed.cpu_busy() < 0.2, "the interrupt should stop the loop"
    assert ed.is_running()
    assert ed.quits_cleanly()


@pytest.mark.cpu
def test_interrupt_signal_stops_a_runaway_command(editor):
    ed = editor()
    _runaway(ed)
    assert ed.cpu_busy() > 0.5

    ed.interrupt_signal()
    assert ed.cpu_busy() < 0.2, "SIGINT should stop the loop too"
    assert ed.is_running(), "the editor must survive the signal, not die from it"
    assert ed.quits_cleanly()
