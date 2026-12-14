"""The US command, which runs an interactive shell.

The editor hands the terminal to $SHELL, keeps the terminal's signals off
itself while the shell has it, then takes the terminal back and redraws.
"""


def test_shell_runs_and_the_editor_redraws(editor):
    ed = editor(content="alpha\nbeta\ngamma\n")
    assert ed.rows()[:3] == ["alpha", "beta", "gamma"]

    ed.command("US")
    ed.child.sendline("echo FROM_THE_SHELL")
    assert ed.expect("FROM_THE_SHELL"), "the shell should run the command"

    ed.child.sendline("exit")
    redrawn = ed.settle_until(lambda: ed.rows()[:3] == ["alpha", "beta", "gamma"])
    assert redrawn, "the frame should be redrawn"
    assert ed.quits_cleanly()


def test_shell_honours_the_shell_variable(editor, tmp_path):
    # $SHELL chooses the shell, and it must get a real terminal on its
    # standard input, not a pipe.
    marker = tmp_path / "ran"
    fake = tmp_path / "fake-shell"
    fake.write_text(
        "#!/bin/sh\n"
        f'[ -t 0 ] && echo tty > "{marker}" || echo notty > "{marker}"\n'
    )
    fake.chmod(0o755)

    ed = editor(env={"SHELL": str(fake)})
    ed.command("US")

    assert ed.settle_until(marker.exists), "the shell named by $SHELL should have run"
    assert marker.read_text().strip() == "tty", "the shell should get a terminal"
    assert ed.quits_cleanly()


def test_interrupt_in_the_shell_reaches_the_shell_not_the_editor(editor):
    # The editor ignores the terminal's signals while the shell runs, but must
    # not do it in a way the shell inherits. An ignored (SIG_IGN) signal
    # survives exec, so a command run from the shell could not be
    # interrupted, and the shell would wait on it for ever.
    ed = editor()

    def sleeping():
        return any("sleep" in c for c in ed.children())

    ed.command("US")
    ed.child.sendline("sleep 30")
    assert ed.settle_until(sleeping), "sleep should be running"

    ed.interrupt_key()
    assert ed.settle_until(lambda: not sleeping()), "the interrupt should stop sleep"
    assert ed.is_running(), "the editor should be unaffected"

    ed.child.sendline("echo STILL_IN_THE_SHELL")
    assert ed.expect("STILL_IN_THE_SHELL"), "the shell should still be running"

    ed.child.sendline("exit")
    assert ed.settle_until(lambda: ed.rows()[:3] == ["alpha", "beta", "gamma"])
    assert ed.quits_cleanly()
