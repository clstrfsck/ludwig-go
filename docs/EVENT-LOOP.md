# An event loop

**Follows `docs/archive/NO-CGO.md`.** With tcell, keys arrive on a channel, so
the wait described under "Waiting for a key or a task" becomes a `select`
with no timeout. That section is to be revised before step 1.

This plan lets Ludwig wait for something other than a key. Today the
editor's only wait is for a key, so nothing can happen between keys: a
command's output cannot appear as it is produced, work cannot be done while
the user pauses, and nothing can be noticed until the user next types. None
of the steps is done. "Why" and "How waiting works now" record the starting
point; "Design" describes what is to be built, and "Steps" the order to
build it in.

- **One goroutine still owns the editor.** Every change to frames, lines,
  marks and the screen happens on it. Other goroutines only gather data,
  such as a command's output, and hand it over as a task.
- **The wait for a key also runs tasks**, from other goroutines, from
  timers, and as idle work while no key comes.
- **A task that changes text runs only at a safe point**, where no command
  is part way done.
- **Batch mode does not change.** It runs no tasks and has no idle work, so
  its results stay deterministic.
- **The first uses** are highlighting ahead while idle, streaming a
  command's output into a frame, and noticing that a file has changed on
  disk. A language server, should Ludwig ever talk to one, would use the
  same machinery.

## Why

Three things that users notice cannot be done while the editor only waits
for keys:

- **`OX` freezes the editor.** `files.Command` reads the whole of a
  command's output before `execOpSysCommand` inserts it, so a long build or
  test run leaves the editor unusable until it ends, and shows nothing of
  its progress.
- **Jumping into a large file stalls.** A line's TextMate state depends on
  the line before it, so drawing the end of a file first tokenizes every
  line before it. The Go grammar takes about 15 µs a line, measured over
  `screen.go`, so the end of a 100,000-line Go file takes 1.5 s to appear.
  Heavier grammars, such as C++'s, take longer. Tokenizing ahead while the
  user pauses would hide this.
- **A file changed by another program goes unnoticed** until it is written
  out, when `files` reports that it "was modified by another process", and
  then writes over the change. After a `git checkout` or a formatter run,
  the user is editing stale text without knowing it.

Each needs the editor to do something while it would otherwise wait for a
key. None needs work done in parallel with the editor: the command runs in
its own process, and the highlighting and checking are cheap once they can
happen at the right time. So this plan adds a loop that waits for more than
keys, and keeps the editor single-threaded.

## How waiting works now

- Everything reads keys through `terminal.GetKey`, which is called from 16
  places in `internal/ludwig`: the command loop in `execimmed.go`, the
  typing loops, prompts through `terminal.GetInput`, and commands that read
  keys of their own, such as the arrow and case-edit commands.
- `ncursesTerminal.GetKey` returns 0 at once if an interrupt is pending,
  suspends the editor if one has been asked for, updates the screen, calls
  the `BeforeWait` key hook, then blocks in `wget_wch` with the driver's
  signal characters switched off. Switching them off makes CTRL/C and
  CTRL/Z arrive as keys, because a signal does not end a read that Go's
  `SA_RESTART` handlers resume. The interrupt character read as a key sets
  the interrupt flag.
- Interrupts are an atomic flag, set by a goroutine that catches `SIGINT`
  while a command runs, and by `GetKey`. Long operations poll
  `terminal.Interrupted`.
- `KeyPending` reads in no-delay mode and pushes a key back, which
  `typeTextLive` uses to put off highlighting while a paste is arriving.
  `TakeBackKey` pushes a key back with `ungetch`, so ncurses' queue can
  hold keys the operating system no longer has.
- With `LUDWIG_KEY_LOG` set, `cmd/ludwig/keylog.go` logs `wait` before each
  wait and `key N` after each read. The interactive tests count the editor
  as finished with their input when `wait` is the latest entry and was
  logged after the input was sent.
- Batch mode reads commands, not keys, and never waits.

## Design

### Tasks

A small package, `internal/eventloop`, holds the queue of tasks and the
work they are given to. The editor's goroutine runs every task. Three kinds
of work reach it:

- **Posted tasks.** `Post(task)` may be called from any goroutine. A
  goroutine reading a command's output posts the lines it has read.
- **Timers.** `After(d, task)` runs a task once the time has passed. The
  check for changed files is one.
- **Idle work.** `Idle(work)` registers a function that does a little work
  each time it is called, and reports whether it has more. Highlighting
  ahead is one. Idle work runs only while no key is waiting, and in slices
  short enough, a few milliseconds each, that a key is never kept waiting.

A task says whether it changes text, and in which frame. One that only
draws, such as showing a message, may run at any wait. One that changes
text waits for a safe point, as the next section describes.

A task must not wait for a key itself, as that would start a wait inside a
wait. In tests, the event loop panics if one does.

### Waiting for a key or a task

`GetKey` keeps its signature, so its 16 callers do not change. While it
waits, it reads with a timeout rather than blocking, and between reads
runs whatever tasks are due:

- With no task queued, no timer set and no idle work, it blocks as now, so
  an idle editor costs nothing.
- With idle work, it reads without waiting between slices of the work, and
  blocks once the work is done.
- With a timer set, it waits no longer than until the timer is due.
- While a goroutine that may post is running, such as a command's reader,
  it waits at most 50 ms at a time and checks the queue between waits. A
  task then waits at most 50 ms to run, which is soon enough for every use
  this plan has.

Reading with a timeout keeps ncurses in charge of the input. Waiting on the
terminal's file descriptor and a pipe with `poll` would wake a task
promptly, but ncurses buffers input of its own: keys pushed back by
`TakeBackKey`, and the rest of an escape sequence it has begun. `poll`
sees neither, and would wait while a key is ready. If 50 ms proves too
slow, a later step can wake the wait with a pipe and still read through
ncurses in no-delay mode first.

The signal characters stay switched off for the whole wait, tasks
included, as they are now for the wait. An interrupt or suspend asked for
while a task runs is seen by `GetKey` when the task ends, before it waits
again.

After running tasks, `GetKey` puts the cursor back where its caller left
it, flushes the screen, and calls the `BeforeWait` hook again. The key log
gains an `event` line before each batch of tasks, so a test sees `wait`
only once the editor has finished with what arrived as well as with what it
typed.

### Safe points

A task that changes text must not run while a command is part way done: a
search holding a mark, a prompt whose answer has not yet been used, or a
batch of typing that an interrupt would roll back. So the command loop
declares where it is safe:

- **Between commands**, at the top of `executeImmedScreen`'s loop, every
  task may run.
- **Between keys of a batch of typing**, in `typeTextLive` and
  `typeTextEchoed`, a task may run if it changes a frame other than the one
  being typed into. Most typing happens here, so waiting for the batch to
  end would hold output back for as long as the user types.
- **Every other wait**, in prompts and in commands that read keys, runs only
  tasks that change no text.

A task that cannot run yet stays queued, in order, and runs at the next
point where it may. A task that changes a frame which has since been
destroyed is dropped.

### Batch mode

Batch mode starts no event loop. `OX` reads a command's output before
going on, as it does now, timers never fire, and there is no idle work. A
batch run therefore does the same thing every time, which the system tests
depend on.

### Highlighting ahead

When the screen has been drawn, the frame on screen registers idle work
that highlights its lines past `highlightProgress.known`, a few hundred at a
time, to the end of the file. A jump after the user has paused finds the
lines already highlighted. Highlighting ahead changes no text and draws
nothing, as the lines are off screen, so it may run at any wait. An edit
marks lines dirty as now, and the next redraw highlights them again before
the idle work resumes.

Highlighting a whole large file costs memory as well as time: each line
keeps its runs and its state. The idle work stops at a limit, such as
200,000 lines, past which a jump still pays for what it skips.

### Streaming a command's output

A command may run in the background, with its output going into a frame of
its own. The command that starts it, and the frame's name, are to be
decided in the step that adds it; `OX` itself stays as it is, so that spans
that use it and expect its output to be there at once keep working.

- The command runs in its own process group, so that CTRL/C and CTRL/Z at
  the terminal reach the editor and not the command.
- A goroutine reads its output and posts lines in batches, at most a few
  hundred at a time, so that a command producing output quickly cannot
  monopolise the editor.
- Each batch is added at the end of the frame, which is redrawn if it is
  on screen. Dot and the marks stay where they are, unless Dot is at the
  end of the frame, in which case it follows the output.
- When the command ends, a message gives its exit status.
- A command stops when the user asks, with a command for it, and when the
  editor exits, which first asks whether to stop commands still running.

### Noticing changed files

A timer every few seconds, and the terminal's focus-in report where the
terminal sends one (xterm's mode 1004), check the modification time of
each frame's input file against `PreviousFileID`, as writing does now. A
file changed since it was read gives a message once, naming it. Offering
to read it again is left for later. The check only shows a message, so it
may run at any wait.

## Steps

The steps are committed one by one on a single branch, and the editor works
after each one.

1. **The event loop.** Add `internal/eventloop` with posted tasks, timers
   and idle work, and make `GetKey` run them while it waits. Nothing uses it
   yet. Add the `event` key-log line.
   *Done when* unit tests show a task posted from another goroutine run
   during a wait, the wait go on afterwards, a timer fire on time, and idle
   work give way to a key; and every interactive and system test passes
   unchanged.

2. **Safe points.** Mark the safe points in the command loop and the typing
   loops, and hold back tasks that change text elsewhere.
   *Done when* tests show a task that changes the current frame held during
   a prompt and a batch of typing and run straight after, and one that
   changes another frame run during typing.

3. **Highlighting ahead.**
   *Done when* jumping to the end of a 100,000-line Go file, after a pause
   of a few seconds, draws at once, and typing in the file stays as quick as
   before, measured with the key log.

4. **Streaming a command's output.** Decide the command, its frame and how
   to stop it, and document them in `ludwig.1`.
   *Done when* an interactive test runs a command that prints a line a
   second, sees the lines appear while it edits another frame, and stops
   the command; and stopping the editor with a command running asks first.

5. **Noticing changed files.**
   *Done when* an interactive test changes a file the editor has open, and
   the message appears without a key being pressed.

6. **Documentation.** Update `docs/architecture.md`, the README and
   `ludwig.1`, and move this plan to `docs/archive/`.

## Risks

- **Reading with a timeout.** A timeout must not split an escape sequence,
  nor a UTF-8 character, into keys. ncurses' own escape delay governs the
  first, and `wget_wch` returns a whole character or nothing, but both are
  tested, with function keys and with pastes, before anything else is
  built on step 1.
- **Interactive tests.** The tests take `wait` as meaning the editor has
  finished. Idle work runs after a `wait` is logged, but draws nothing, so
  what a test sees does not change. Tasks that draw log `event` first, and
  `wait` again when done.
- **Interrupts.** CTRL/C abandons the command being run, and does not stop
  a background command, which has a command of its own to stop it. A user
  may expect CTRL/C to stop the command; the step that adds it decides, and
  documents the choice.
- **Suspending with a command running.** CTRL/Z suspends the editor, but a
  command in its own process group keeps running and writing to its pipe.
  Its reader keeps reading, and posts what it reads when the editor
  resumes, so no output is lost.
- **Exiting.** Output still arriving when the editor exits is discarded,
  after the user has agreed to stop the command.

## Later

- **A language server**, whose replies are posted tasks, as in the
  discussion of semantic tokens.
- **Tree-sitter's first parse of a large file**, on another goroutine over
  a copy of the text, if `docs/TREE-SITTER.md`'s measurements show it is
  slow.
- **Reading a changed file again**, at the user's choice, keeping Dot where
  it was.
- **An auto-save journal**, written by a timer after a pause in typing, to
  recover from a crash.
- **Messages that clear themselves** after a few seconds.
