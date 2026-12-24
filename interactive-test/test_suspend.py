"""Suspending the editor with the suspend character (CTRL/Z).

The key reader switches the terminal's signal characters off while it waits
for a key, so CTRL/Z arrives as an ordinary key. Its default binding, UP,
suspends the editor, so suspending must still work. Typed while a command
runs, CTRL/Z arrives as a signal instead, which the editor acts on once the
command is over.
"""

import time

import pexpect


def test_suspend_key_suspends_and_resumes(job_control_shell):
    shell = job_control_shell()

    shell.sendcontrol("z")
    stopped = shell.expect([r"Stopped|stopped|Suspended", pexpect.TIMEOUT], timeout=5)
    assert stopped == 0, "CTRL/Z should suspend the editor"

    shell.expect(r"PROMPT\$ ", timeout=5)
    shell.sendline("fg")
    shell.expect(pexpect.TIMEOUT, timeout=1.5)

    shell.send("\\Q\r")
    back = shell.expect([r"PROMPT\$ ", pexpect.TIMEOUT], timeout=6)
    assert back == 0, "after fg the editor should respond and quit to the shell"


def test_suspend_typed_while_a_command_runs(job_control_shell):
    # An interrupt ends the command, a loop that would otherwise run for ever.
    shell = job_control_shell()
    shell.send("\\>(M)\r")
    time.sleep(1.0)
    shell.sendcontrol("z")
    time.sleep(0.5)
    shell.sendcontrol("c")
    stopped = shell.expect([r"Stopped|stopped|Suspended", pexpect.TIMEOUT], timeout=5)
    assert stopped == 0, "the editor should suspend once the command has stopped"

    shell.expect(r"PROMPT\$ ", timeout=5)
    shell.sendline("fg")
    shell.expect(pexpect.TIMEOUT, timeout=1.5)

    shell.send("\\Q\r")
    back = shell.expect([r"PROMPT\$ ", pexpect.TIMEOUT], timeout=6)
    assert back == 0, "after fg the editor should respond and quit to the shell"


def test_suspend_key_is_refused_without_a_job_control_shell(editor):
    # A process that pexpect spawns directly leads its own session, so once
    # stopped, nothing would continue it.
    ed = editor()
    ed.suspend_key()
    assert ed.waiting_for_key(), "the editor should not stop"
    assert ed.quits_cleanly()
