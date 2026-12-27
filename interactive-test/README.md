# Interactive tests

These tests drive Ludwig through a pseudo-terminal and read what it draws.
They cover what the system tests in `system-test/` cannot: signals, the
prompts that read keys one at a time, and handing the terminal to another
program.

They are specific to the Go port. The behaviour they check either did not
work in the published Pascal (the interrupt key) or is a stub there (the `US`
subshell command), so they are kept here rather than in the shared
`system-test` suite, which must still run against the Pascal port.

## Running

```sh
task interactive-test
```

This builds the editor and runs the suite with [uv], which creates the
environment from `pyproject.toml` and `uv.lock` on first use. Extra arguments
go to pytest:

```sh
task interactive-test -- -v -k subshell
```

The editor is found under `bin/`, or set `LUDWIG_EXE` to test another build.

The tests spend most of their time waiting for the editor, so pytest runs
them in parallel with [pytest-xdist], one worker for each CPU, however it is
started. Add `-n 0` to run them one at a time, which keeps a single test's
output in order when debugging:

```sh
task interactive-test -- -n 0 -k subshell
```

The suite is not part of `task check`. Pseudo-terminal tests depend on timing
in a way the system tests do not, so a slow machine can make one fail without
anything being wrong, and that should not block a commit.

CI runs it as its own `interactive-test` job, so that a failure there is
reported apart from the other checks.

## What is covered

| File | Checks |
|---|---|
| `test_brackets.py` | With option B, typing a closing bracket marks its opener, in reverse video without a theme; an opening bracket at Dot marks its closer on a background tinted with its colour |
| `test_colors.py` | `-C` and `LUD_COLORSCHEME` choose a theme whose background fills the screen; the theme's cursor colour, set and put back, unknown themes and old scheme names, 8-colour terminals, text attributes, and `-C list` |
| `test_completion.py` | Prompts show and complete the names that match, ask about one the command could not use, and bring back earlier replies; a refused `EP` reply can be corrected |
| `test_find_typed.py` | With option F, `G` moves the window to its target as it is typed; TAB, BACK-TAB, BACKSPACE, RETURN and CTRL/C at its prompt |
| `test_highlight.py` | Go's grammar gives comments, plain text, function names and strings colours of their own; undoing an edit that opens a multi-line Go raw string puts the highlighting back |
| `test_interrupt.py` | CTRL/C redraws the line at once; CTRL/C and SIGINT both stop a runaway command |
| `test_language.py` | The language to highlight comes from the file's name or `-L`, including for a new file; unknown languages and `-L list` |
| `test_long_lines.py` | Lines of 1,000 characters are edited and saved whole; opening a file with lines over 32,000 characters warns that they are split; lines never loaded are saved whole |
| `test_mouse.py` | Mouse reporting on by default, and off with `-P` or `EP P=OFF`; a click moves Dot and ends a typed run first; the wheel scrolls down and back up |
| `test_prompt_interrupt.py` | CTRL/C at each kind of key-reading prompt returns to the editor instead of spinning |
| `test_screen.py` | Closing the output takes its lines off the screen |
| `test_status.py` | `ES` shows the file, line, column, unsaved edits and mode in one row, typed or from a key; the next key clears it and is still typed |
| `test_subshell.py` | `US` runs `$SHELL` with a real terminal, redraws afterwards, and leaves CTRL/C to the shell |
| `test_suspend.py` | CTRL/Z suspends the editor and it resumes with `fg` |
| `test_terminal.py` | An unset or `dumb` `TERM` is refused with the reason, and no output file is left behind |
| `test_typing.py` | Typing, rubout and delete in a highlighted file keep the colours up to date, while a run of typing stays one edit for CTRL/C and the Equals mark |
| `test_unicode.py` | Characters beyond ASCII and wide characters are shown, typed and stored whole; Latin-1 files are written back as Latin-1 or switch to UTF-8 |

## Writing tests

Use the `editor` fixture, which starts Ludwig on a small file and returns an
`Editor` (see `conftest.py`). Three things matter:

- **Keep reading the output.** If nothing reads the pseudo-terminal, its
  buffer fills and the editor blocks writing to it, which looks exactly like
  a hang. Every waiting method on `Editor` reads as it waits, so use those
  rather than `time.sleep` on its own.
- **Check that you reached the state you meant to test.** Assert the prompt
  is on screen before interrupting it, for instance. A sequence that misses
  its prompt otherwise passes without testing anything.
- **Use `waiting_for_key` to tell whether the editor is idle, not its CPU
  use.** The fixture sets `LUDWIG_KEY_LOG`, which makes the editor append a
  line, stamped with the UTC time, each time it starts to wait for a key
  (`wait`) and each time it reads one (`key` and the key's code).
  `waiting_for_key` is true once the latest line is a `wait` made after the
  test's last input, so a runaway command or a spinning prompt shows up as
  one that never comes. CPU use varies with how busy the machine is, which
  made such checks fail on the CI runners and kept them from running in
  parallel. The log is left in the test's temporary directory as
  `keys-0.log`, which helps when a test fails.

Suspending needs a shell between the test and the editor, because the kernel
discards a stop signal sent to a process that pexpect spawns directly. The
`job_control_shell` fixture provides one, choosing a shell that is known to
suspend its foreground job on a pseudo-terminal: Homebrew's bash 5 on macOS
does not, even for `sleep`, and the test is skipped if no shell works.

[uv]: https://docs.astral.sh/uv/
[pytest-xdist]: https://pytest-xdist.readthedocs.io/
