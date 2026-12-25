# Editor tests on the real terminal

This plan lets the editor's unit tests draw on the terminal Ludwig really
uses, the tcell terminal, running against tcell's in-memory mock terminal,
rather than on a fake written for the tests. None of the steps is done.
"Why" and "How the editor tests draw now" record the starting point;
"Design" describes what is to be built, and "Steps" the order to build it
in.

## Why

`internal/ludwig/faketerminal_test.go` implements `terminal.Terminal` for
the editor's tests, in 343 lines. Much of it repeats what the tcell
terminal does: where text goes at the right edge, how wide and zero-width
characters take cells, what drawing over half of a wide character does,
and how lines and characters are inserted and deleted. Each rule is written
twice, and the two copies are kept in step only by
`TestFakeTerminalDrawsAtTheEdgesLikeTcell`, a copy of a table in package
`terminal`.

The two have already drifted apart:

- The fake wrapped text at the right edge as ncurses did, and still did
  after ncurses was replaced, until it was rewritten to match tcell.
- Its key-name table gave UP-ARROW a code that no real terminal used.
- A suspend asked for while a command ran came back to a blank screen,
  because tcell forgets the screen's contents when it is suspended. The
  fake keeps its cells, so no editor test could have seen it; only an
  interactive test did, once one looked.

tcell's `vt.NewMockTerm` runs the real terminal with no terminal attached,
and `internal/terminal/tcell_test.go` already tests the tcell terminal that
way. The editor's tests could do the same.

## How the editor tests draw now

- `useFakeTerminal(tb, width, height)` installs a fake with `terminal.Use`
  for the length of a test, and is called from 54 places.
- Tests read the screen with `Row` and `Rows`, about 40 times, and the
  cursor with `CursorPos`.
- The fake records what a terminal would not show a test directly: the
  attribute each cell was drawn in, which about 15 checks read; the syntax
  style number of each cell; and how many times the terminal beeped and was
  lent to a shell.
- Keys are queued with `Type`. `ReadKey` returns them in order, runs the
  `idle` function, if a test set one, when the queue is empty, and then
  returns CTRL/C, so that a test that runs out of keys stops rather than
  hangs.
- `InitColors` returns no colours, so syntax highlighting draws with style
  numbers that the tests make up.

## Design

### Running the terminal on a mock

Package `terminal` exports one function for tests, which runs the tcell
terminal on any `tcell.Tty`, without opening `/dev/tty` and without
catching signals. A new package, `internal/terminal/terminaltest`, builds
on it:

- `terminaltest.Use(tb, width, height)` installs a tcell terminal on a
  `vt.MockTerm` of that size for the length of a test, and returns a handle.
- The handle's `Row`, `Rows` and `CursorPos` read the terminal's own cells,
  as `rows` does in `tcell_test.go`, so they need no flush.
- `AttrAt(x, y)` reads bold, dim and reverse from the cell's tcell style,
  in place of the fake's record of attributes. Style numbers become the
  cell's colours, under a small theme the package supplies.
- Counting beeps and lends is done by wrapping the terminal in a type that
  embeds it and counts, so the terminal itself gains nothing for tests.

### Keys

Keys that tests type go straight onto the terminal's key queue, not
through the mock as bytes. Decoding bytes into keys is tested in package
`terminal`, and queuing directly keeps the editor's tests free of the key
watcher's timing. The queue gains an idle hook, called when `ReadKey` would
block, which keeps the fake's two behaviours: a test's `idle` function runs
then, and with no key still queued, `ReadKey` returns CTRL/C.

## Steps

The steps are committed one by one on a single branch, and the tests pass
after each one.

1. **`terminaltest`.** Add the exported function in package `terminal` and
   the `terminaltest` package, with tests of their own. Nothing uses them
   yet.
   *Done when* `terminaltest` draws, reads attributes, counts beeps and
   lends, and queues keys with an idle hook, under its own tests.

2. **The editor's tests move over.** Change `useFakeTerminal` to install a
   `terminaltest` terminal, keeping its signature, and fix each test that
   relied on something only the fake did.
   *Done when* every test in `internal/ludwig` passes on the real terminal,
   and each change to a test's expectation is explained in its commit.

3. **The fake goes.** Delete the fake's drawing code and
   `faketerminal_edges_test.go`, and move this plan to `docs/archive/`.
   *Done when* no copy of the tcell terminal's drawing rules is left in the
   tests.

## Risks

- **Speed.** Each terminal starts a goroutine to watch its events, and
  tcell keeps two buffers of cells. The editor's tests take about 2.5
  seconds now; step 2 measures them again, and the mock is small enough
  that this should not matter.
- **Tests that check the fake.** Some checks may depend on what the fake
  does that the terminal does not, such as recording an attribute for a
  cell that is then drawn over. Step 2 changes the expectation only where
  the terminal's behaviour is the right one, and says so.
- **An export for tests.** The function that runs the terminal on a tty is
  part of package `terminal`'s API. It is small, and documented as being
  for tests, which is cheaper than a second implementation of the
  terminal.
