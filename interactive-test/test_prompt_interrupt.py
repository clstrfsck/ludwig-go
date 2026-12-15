"""Interrupting the prompts that read keys one at a time.

Each of these prompts loops until it sees a terminating key. Because the key
reader returns at once while an interrupt is pending, a loop that waits only
for its terminator spins for ever and the editor never returns to the
command prompt. Typing the interrupt character at the help index did exactly
that.

The checks are about recovery rather than what is on the screen: the editor
must stop working, stay alive, and still take commands.
"""

import pytest

# Every test here checks the prompt has stopped by measuring CPU use.
pytestmark = pytest.mark.cpu

# Each case is the keys that reach a prompt, and text the prompt shows, so
# the test can confirm it is really at the prompt before interrupting.
# Without that check a sequence that failed to reach its prompt would pass
# without testing anything.
PROMPTS = {
    # ScreenHelpPrompt, the one reported hanging.
    "help_index": (["h", "\r"], "Command or Section"),
    "help_topic": (["h"], "Topic"),
    # GetInput, through GetLineP's trailing-parameter prompts.
    "frame_name": (["EK"], "Frame"),
    "get_pattern": (["G"], "Get"),
    "equal_string": (["EQS"], "Equal"),
    "replace": (["R"], "Replace"),
}


def _reach(ed, keys):
    for part in keys:
        if part == "\r":
            ed.send("\r")
        else:
            ed.send("\\" + part)


@pytest.mark.parametrize("keys,shown", PROMPTS.values(), ids=PROMPTS.keys())
def test_interrupt_at_prompt_returns_to_the_editor(editor, keys, shown):
    ed = editor(content="alpha beta alpha\n")
    _reach(ed, keys)
    assert any(shown in r for r in ed.rows()), f"should be at the {shown!r} prompt"

    ed.interrupt_key()
    assert ed.cpu_busy() < 0.2, "the prompt should not be spinning"
    assert ed.is_running(), "the editor should still be alive"
    assert ed.quits_cleanly(), "the editor should still accept commands"


def test_help_index_interrupt_leaves_the_file_on_screen(editor):
    # The reported bug: at the help index, the interrupt character hung the
    # editor at full CPU. Afterwards the file should be back on screen.
    ed = editor(content="alpha\n")
    _reach(ed, ["h", "\r"])
    assert any("Help for Ludwig" in r for r in ed.rows()), "the index should be shown"

    ed.interrupt_key()
    assert ed.cpu_busy() < 0.2
    assert ed.row(0) == "alpha", "the file should be redrawn"
    assert ed.quits_cleanly()
