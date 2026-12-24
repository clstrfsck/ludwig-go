"""Shared fixtures for the interactive tests.

These tests drive Ludwig through a pseudo-terminal and read what it draws,
so they cover the things the system tests cannot: signals, the prompts that
read keys one at a time, and handing the terminal to another program.

They are specific to the Go port. The behaviour they check either did not
work in the published Pascal (the interrupt key) or is a stub there (the US
subshell command), so they are kept out of the shared system-test suite.
"""

import os
import shutil
import subprocess
import time
from datetime import datetime, timezone
from pathlib import Path

import pexpect
import pyte
import pytest

LUDWIG_ENVS = ["LUDWIG_EXE", "LUDWIG_PATH"]
SEARCH_SUFFIXES = ["bin/ludwig-debug", "bin/ludwig"]

COLUMNS = 80
ROWS = 24

# How long the editor's output must pause before the screen is taken to
# have caught up.
QUIET = 0.15

# Environment variables passed on to the editor from the tests' own
# environment. LUD_TERMINAL chooses the terminal library the editor draws
# with, so that the tests can be run against each.
PASSED_ON = ["LUD_TERMINAL"]


def passed_on() -> dict[str, str]:
    return {name: os.environ[name] for name in PASSED_ON if name in os.environ}


def _find_ludwig() -> Path:
    for name in LUDWIG_ENVS:
        if value := os.getenv(name):
            path = Path(os.path.expandvars(value)).expanduser().resolve()
            if not path.is_file() or not os.access(path, os.X_OK):
                raise FileNotFoundError(f"{name} is not an executable: {path}")
            return path
    root = Path(__file__).parent.parent
    for suffix in SEARCH_SUFFIXES:
        candidate = root / suffix
        if candidate.is_file() and os.access(candidate, os.X_OK):
            return candidate.resolve()
    raise FileNotFoundError(
        f"Ludwig executable not found under {root}; run 'task build' or set "
        f"one of {LUDWIG_ENVS}."
    )


@pytest.fixture(scope="session")
def ludwig_exe() -> Path:
    return _find_ludwig()


class _Screen(pyte.Screen):
    """A pyte screen that also scrolls with CSI S and CSI T, and repeats
    characters with CSI b.

    ncurses uses CSI S and CSI T to delete and insert lines at the top of a
    scroll region, such as when a command takes lines off the top of the
    screen. Where the terminfo entry has rep, as Linux's xterm entry does, it
    draws a run of one character as the character and CSI b. pyte ignores
    all three, which leaves text on its screen that a terminal would have
    scrolled away, and leaves out repeated characters.
    """

    _last_drawn = ""

    def draw(self, data):
        super().draw(data)
        if data:
            self._last_drawn = data[-1]

    def repeat_last(self, count=1, *args, **kwargs):
        if self._last_drawn:
            self.draw(self._last_drawn * max(count, 1))

    def scroll_up(self, count=1, *args, **kwargs):
        self._scroll(max(count, 1))

    def scroll_down(self, count=1, *args, **kwargs):
        self._scroll(-max(count, 1))

    def _scroll(self, count):
        top, bottom = self.margins or pyte.screens.Margins(0, self.lines - 1)
        rows = [self.buffer[y] for y in range(top, bottom + 1)]
        for y in range(top, bottom + 1):
            self.buffer.pop(y, None)
        for i, row in enumerate(rows):
            y = top + i - count
            if top <= y <= bottom:
                self.buffer[y] = row
        self.dirty.update(range(top, bottom + 1))


class _Stream(pyte.ByteStream):
    csi = {**pyte.ByteStream.csi, "S": "scroll_up", "T": "scroll_down", "b": "repeat_last"}


class Editor:
    """A running Ludwig, its pseudo-terminal, and what is on its screen.

    Output must be read continuously or the pseudo-terminal's buffer fills
    and the editor blocks writing to it, which looks exactly like a hang.
    Every method that waits does so by reading, so tests do not have to.
    """

    def __init__(self, exe: Path, workdir: Path, args, env, key_log: Path):
        self.workdir = workdir
        self.key_log = key_log
        self.input_sent = datetime.now(timezone.utc)
        self.screen = _Screen(COLUMNS, ROWS)
        self.stream = _Stream(self.screen)
        # Raw output since the last expect, for finding text that scrolls
        # off or is overdrawn before the screen can be read.
        self.output = b""
        self.child = pexpect.spawn(
            str(exe),
            list(args),
            cwd=str(workdir),
            env={**passed_on(), **env, "LUDWIG_KEY_LOG": str(key_log)},
            timeout=10,
            dimensions=(ROWS, COLUMNS),
        )
        # Wait for the frame to be drawn. Reading output is the only way to
        # know the editor is ready, and settle feeds everything it reads to
        # the screen, so nothing is lost the way expect's before/after can
        # lose it.
        self.settle_until(lambda: self.rows() != [], seconds=5)
        self.settle()

    def _read(self, timeout: float) -> bool:
        """Feed the screen whatever output arrives within timeout.

        Returns whether any did, and False once the editor has exited.
        """
        try:
            chunk = self.child.read_nonblocking(65536, timeout=timeout)
        except (pexpect.TIMEOUT, pexpect.EOF):
            return False
        self.stream.feed(chunk)
        self.output += chunk
        return True

    def settle(self, seconds: float = 2, quiet: float = QUIET) -> None:
        """Read output until there has been none for quiet seconds, so the
        screen has caught up, or until seconds have passed.

        The editor answers a key within milliseconds and has no timers of its
        own, so a pause in its output means it is waiting for the next key.
        Something slower, such as a shell starting, needs settle_until.
        """
        end = time.time() + seconds
        last = time.time()
        while time.time() < end and self.child.isalive():
            if self._read(0.02):
                last = time.time()
            elif time.time() - last >= quiet:
                return

    def settle_until(self, ready, seconds: float = 5) -> bool:
        """Read output until ready() is true, or the time runs out."""
        end = time.time() + seconds
        while time.time() < end:
            self.settle(0.1)
            if ready():
                return True
        return False

    def expect(self, text: str, timeout: float = 5) -> bool:
        """Read output until text has appeared in it, or the time runs out.

        This reads through settle, like every other wait, so all output
        reaches the screen. pexpect's own expect keeps only the text either
        side of the match, which loses whatever is drawn after it.
        """
        self.output = b""
        wanted = text.encode()
        end = time.time() + timeout
        while time.time() < end:
            self.settle(0.1)
            if wanted in self.output:
                return True
        return False

    def _sending(self) -> None:
        self.input_sent = datetime.now(timezone.utc)

    def send(self, keys: str) -> None:
        """Send keys one at a time, as someone typing would."""
        self._sending()
        for ch in keys:
            self.child.send(ch)
            time.sleep(0.02)
        self.settle()

    def command(self, text: str) -> None:
        """Type a Ludwig command: the introducer, the command, then RETURN."""
        self.send("\\" + text + "\r")

    def interrupt_key(self) -> None:
        """Type the interrupt character, as a user at the keyboard would."""
        self._sending()
        self.child.sendcontrol("c")
        self.settle()

    def interrupt_signal(self) -> None:
        """Send SIGINT from outside, as another program would."""
        self._sending()
        os.kill(self.child.pid, 2)
        self.settle()

    def suspend_key(self) -> None:
        self._sending()
        self.child.sendcontrol("z")
        self.settle()

    def row(self, n: int) -> str:
        return self.screen.display[n].rstrip()

    def rows(self) -> list[str]:
        """The non-blank screen rows, in order."""
        return [r.rstrip() for r in self.screen.display if r.strip()]

    def row_colours(self, n: int) -> set[str]:
        """The foreground colours used by the non-blank text of row n.

        Syntax highlighting is only visible as colour, so a test that checks
        it has to read the attributes rather than the characters.
        """
        row = self.screen.buffer[n]
        text = self.row(n)
        return {row[x].fg for x in range(len(text)) if row[x].data.strip()}

    def key(self, name: str) -> None:
        """Send one control key by name, and let the screen catch up."""
        codes = {"right": "\x12", "delete-char": "\x04", "left-arrow": "\x1bOD",
                 "rubout": "\x7f"}
        self._sending()
        self.child.send(codes[name])
        self.settle()

    def _last_key_event(self) -> tuple[datetime, str] | None:
        """The editor's latest entry in its key log, and when it was made."""
        if not self.key_log.exists():
            return None
        lines = self.key_log.read_text().splitlines(keepends=True)
        # A line still being written has no newline yet.
        complete = [line for line in lines if line.endswith("\n")]
        if not complete:
            return None
        stamp, event = complete[-1].rstrip("\n").split(" ", 1)
        return datetime.fromisoformat(stamp), event

    def waiting_for_key(self, seconds: float = 5) -> bool:
        """Whether the editor, within seconds, has finished with the input
        last sent to it and is waiting for another key.

        The editor logs each time it starts to wait for a key, so it is
        waiting once that is the latest entry and was made after the input
        was sent. A command that is still running, or a prompt that spins
        without waiting, makes no such entry. This does not depend on how
        busy the machine is, so these tests can run alongside others.
        """
        def waiting():
            last = self._last_key_event()
            return last is not None and last[1] == "wait" and last[0] > self.input_sent

        return self.settle_until(waiting, seconds)

    def is_running(self) -> bool:
        return self.child.isalive()

    def children(self) -> list[str]:
        """The commands of this editor's descendant processes."""
        out = subprocess.run(
            ["ps", "-A", "-o", "pid=,ppid=,comm="], capture_output=True, text=True
        ).stdout
        rows = [line.split(None, 2) for line in out.splitlines() if line.split()]
        wanted = {str(self.child.pid)}
        changed = True
        while changed:
            changed = False
            for pid, ppid, _ in rows:
                if ppid in wanted and pid not in wanted:
                    wanted.add(pid)
                    changed = True
        return [cmd.strip() for pid, _, cmd in rows if pid in wanted]

    def quits_cleanly(self) -> bool:
        """Whether the editor still responds well enough to quit."""
        self.command("Q")
        try:
            self.child.expect(pexpect.EOF, timeout=6)
        except (pexpect.TIMEOUT, pexpect.EOF):
            pass
        return not self.child.isalive()

    def close(self) -> None:
        if self.child.isalive():
            self.child.terminate(force=True)


@pytest.fixture
def editor(ludwig_exe, tmp_path):
    """Start Ludwig on a small file, in screen mode, on a pseudo-terminal."""
    started = []

    def start(content: str | bytes = "alpha\nbeta\ngamma\n", args=None, env=None,
              filename: str = "f.txt"):
        # The file's name matters for syntax highlighting, which picks the
        # language from the extension. Bytes are written as they are, for a
        # file in an encoding other than UTF-8.
        if isinstance(content, bytes):
            (tmp_path / filename).write_bytes(content)
        else:
            (tmp_path / filename).write_text(content)
        full_env = {"TERM": "xterm", "SHELL": "/bin/sh"}
        full_env.update(env or {})
        ed = Editor(
            ludwig_exe, tmp_path, args or ["-M", "-I", filename], full_env,
            tmp_path / f"keys-{len(started)}.log",
        )
        started.append(ed)
        return ed

    yield start
    for ed in started:
        ed.close()


def _job_control_shell() -> str:
    """A shell whose job control works on this pseudo-terminal.

    Not every build does. Homebrew's bash 5 on macOS does not suspend its
    foreground job under a pexpect pseudo-terminal - not even sleep or vi -
    so a test using it would report a Ludwig bug that is not there. Each
    candidate is tried on a plain sleep first, and the suite skips if none
    works.
    """
    for candidate in ("/bin/bash", "/bin/sh", shutil.which("bash")):
        if candidate and Path(candidate).exists() and _suspends_sleep(candidate):
            return candidate
    pytest.skip("no shell on this machine suspends its foreground job on a pty")


def _shell_args(shell: str) -> list[str]:
    """Interactive-shell arguments that the given shell understands.

    --norc keeps a developer's own startup files out of the test, but only
    bash takes it; a plain POSIX shell such as dash exits with a usage error
    instead.
    """
    if "bash" in Path(shell).name:
        return ["--norc", "-i"]
    return ["-i"]


def _suspends_sleep(shell: str) -> bool:
    probe = pexpect.spawn(
        shell, _shell_args(shell), timeout=8,
        env={"TERM": "dumb", "PS1": "PROMPT$ "}, dimensions=(ROWS, COLUMNS),
        encoding="utf-8",
    )
    try:
        probe.expect(r"PROMPT\$ ")
        probe.sendline("sleep 30")
        time.sleep(0.8)
        probe.sendcontrol("z")
        return probe.expect([r"Stopped|stopped|Suspended", pexpect.TIMEOUT], timeout=4) == 0
    except (pexpect.TIMEOUT, pexpect.EOF):
        return False
    finally:
        probe.terminate(force=True)


@pytest.fixture
def job_control_shell(ludwig_exe, tmp_path):
    """Run Ludwig under an interactive shell, so job control can be seen.

    A process that pexpect spawns directly is a session leader, and the
    kernel discards SIGTSTP sent to an orphaned process group, so suspending
    cannot be observed without a shell between the test and the editor.
    """
    bash = _job_control_shell()
    children = []

    def start(content: str = "alpha\nbeta\n"):
        (tmp_path / "f.txt").write_text(content)
        shell = pexpect.spawn(
            bash, _shell_args(bash), cwd=str(tmp_path), timeout=10,
            env={**passed_on(), "TERM": "xterm", "PS1": "PROMPT$ "},
            dimensions=(ROWS, COLUMNS), encoding="utf-8",
        )
        shell.expect(r"PROMPT\$ ")
        shell.sendline(f"{ludwig_exe} -M -I f.txt")
        # A key sent before the editor is reading the terminal can be lost,
        # so wait for the file to be drawn rather than for a fixed time.
        shell.expect(content.split("\n")[0])
        time.sleep(0.5)
        children.append(shell)
        return shell

    yield start
    for shell in children:
        if shell.isalive():
            shell.sendline("kill -9 %1 2>/dev/null; exit")
            shell.terminate(force=True)
