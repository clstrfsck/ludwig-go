# Ludwig without CGo

This plan replaces ncurses with tcell, a terminal library written in Go, so
that Ludwig builds with `CGO_ENABLED=0`. ncurses is the only C that Ludwig
uses, apart from a small helper that stops the process for CTRL/Z, which
plain Go can do as well. All six steps are done. "Why" and "How the
terminal is driven now" record the starting point; "Design" describes what
was built, and "Steps" what each step did and found.

- **tcell v3** (`github.com/gdamore/tcell/v3`, Apache-2.0) draws the screen
  and reads the keys, behind the `Terminal` interface the editor already
  uses.
- **Colours stop being ncurses attribute values.** A highlighting style
  becomes one tcell style, and a terminal with 24-bit colour is given a
  theme's exact colours.
- **Interrupts and suspends arrive as keys** at all times, read by a
  goroutine that watches the input, so the terminal's signal characters no
  longer have to be switched off and on around every wait.
- **Key names do not change**, so key bindings and spans that name keys
  keep working.

`docs/TREE-SITTER.md` is paused, as its bindings need CGo. `docs/EVENT-LOOP.md`
follows this plan, which makes its wait simpler: see "The event loop"
below.

## Why

- **Releases.** With CGo, each platform must be built on a machine of its
  own, and a Linux binary needs the glibc and `libncursesw.so.6` of the
  machine that built it, or newer. Without CGo, one runner can cross-compile
  every platform as a static binary that runs on any Linux of the same
  architecture.
- **ncurses differs between versions.** The macOS SDK's ncurses 6.0 and
  Ubuntu's newer one treat a colour pair past 255 differently, which broke a
  test in CI that passed on macOS. Each such difference is found only when it
  bites.
- **Colour.** ncurses draws 24-bit colour only through extended colour
  functions, a `-direct` terminal type, and on macOS, a newer ncurses than
  the system's. tcell sends 24-bit colour wherever `COLORTERM=truecolor` says
  the terminal has it.
- **Builds and tools.** A Go-only build needs no C compiler or ncurses
  headers, builds faster, and the editor's language server stops reporting
  CGo symbols such as `C.has_colors` as errors.

tcell suits Ludwig better than a terminal layer of its own would. Writing
escape sequences is easy; decoding the keys that terminals send is not:
function keys with modifiers, normal and application cursor modes, the
escape timeout and pastes. tcell has handled them for years in micro, aerc
and k9s. Its events arrive on a Go channel, which `docs/EVENT-LOOP.md` can
wait on alongside its own.

## How the terminal is driven now

- **CGo is in four files.** `internal/ncurses/ncurses.go` binds ncurses.
  `internal/terminal/ncurses.go` implements `Terminal` with it.
  `internal/highlight/colors.go` allocates colour pairs and builds ncurses
  attribute values. `internal/terminal/suspend.go` stops the process with
  `raise(SIGTSTP)`.
- **The `Terminal` interface** in `internal/terminal/vdu.go` has about 25
  methods, all in terms of a cursor: `MoveCursor`, `Print` and `PutChar` at
  the cursor, `ClearToEOL`, `InsertLines`, `DeleteLines`, `Scroll`,
  `InsertChars`, `DeleteChars`, `SetAttr` for bold, dim and reverse, and
  `StyleOn` and `StyleOff` for a highlighting style. Tests drive the editor
  through a fake terminal that implements it.
- **Styles are ints.** `highlight.Colors.Attr` turns a `Style` into an
  ncurses attribute value: a colour pair, set up on first use, with bold,
  italic and underline bits. The editor keeps these values in each line's
  `HlRuns` and passes them to `StyleOn`. `TerminalColor` maps a theme's RGB
  colours onto the 256-colour palette by OKLab distance.
- **Keys.** `massageKey` turns a character into its own code point and an
  ncurses key code into `SpecialKeyBase` plus its distance from code 257.
  `KeyNames` names them: control characters, `DELETE`, the arrows,
  `FUNCTION-0` to `FUNCTION-63`, `PAGE-DOWN`, `SHIFT-LEFT` and the rest of
  ncurses' keys. Key bindings and spans refer to keys by these names.
- **Interrupts and suspends.** Between keys the terminal is in cbreak mode,
  so CTRL/C and CTRL/Z typed while a command runs arrive as `SIGINT` and
  `SIGTSTP`. Goroutines catch both and set flags. While `GetKey` waits, it
  switches the signal characters off, reading them from the terminal's
  settings so that `stty` changes are honoured, and the characters arrive as
  keys.
- **Refused terminals.** `nc.CheckTerminal` refuses a terminal that is not
  set, is unknown to terminfo, or cannot position the cursor, and
  `interactive-test/test_terminal.py` checks the messages.
- **The interactive tests** run the editor in a pseudo-terminal through
  pyte, and check what it draws, including colours, interrupts, suspends,
  the subshell, typing and Unicode.

## Design

### A tcell terminal

`tcellTerminal` implements `Terminal` over a `tcell.Screen`. tcell draws
by position, into a buffer of cells that `Show` sends to the terminal, and
sends only the cells that changed. Ludwig draws at a cursor. So the terminal
keeps its own cursor and current style:

- `MoveCursor` and `CursorPos` set and read the cursor. `Print` and
  `PutChar` put each character at it with `Screen.Put`, and move it on by
  the width that `Put` returns.
- `ClearToEOL`, `ClearToEOS` and `ClearScreen` fill with spaces in the
  current background.
- `InsertLines`, `DeleteLines` and `Scroll` move rows of tcell's buffer,
  read with `Get` and written with `Put`, and `InsertChars` and
  `DeleteChars` move cells within a row. tcell has no insert-line or
  delete-line operations to send, so scrolling sends the rows that changed
  rather than one insert-line sequence. Locally this costs nothing; over a
  slow link, scrolling sends more. Step 4 measures how much more.
- `Flush` calls `Show`, and `Beep` calls `Beep`.
- `Start` creates and initialises the screen, `Stop` finishes it, and
  `Lend` calls `Suspend`, returning a function that calls `Resume`.
- `Size` and `NewSize` read `Screen.Size`. A resize event becomes the key
  `WINDOW-RESIZE-EVENT`, and sets `TtWinChanged`, as ncurses' `KEY_RESIZE`
  does now.

The screen is set up as Ludwig needs:

- **Legacy keyboard reporting**, with `OptKeyboardProtocol`. Ludwig's keys
  are characters and control codes, where CTRL/I is TAB. The kitty and
  xterm protocols that tcell can negotiate tell those apart, which Ludwig's
  key model has no room for.
- **No mouse and no bracketed paste.** A paste arrives as typed keys, as it
  does now, so `typeTextLive` can put off highlighting while it arrives.
  Pastes as one event are left for later.
- **The same screen on exit.** `Stop` leaves the screen as ncurses leaves
  it now, in or out of the alternate screen, which step 4 checks against
  `test_subshell.py` and the tests that quit to the shell.

### Refusing terminals

tcell v3 has no terminfo. It assumes that a terminal it does not recognise
is compatible with xterm, which nearly every terminal in use is. So Ludwig
refuses only what it can tell will not work: `TERM` unset, and `dumb`, with
the messages it gives now. An unknown terminal type is no longer refused,
and `test_terminal.py` drops that case.

### Character widths

tcell decides how many cells a grapheme cluster takes, and Ludwig decides
how many each character takes, with `terminal.CharWidth`, to place the
cursor and trim lines. If they disagree, the cursor drifts from the text on
lines with such characters.

They agree on every printable character but about a hundred: combining
marks newer than tcell's tables, a regional indicator alone, and one Ahom
letter. They disagree too on clusters that tcell measures as a whole, such
as an emoji with a variation selector or a skin tone, which Ludwig, like
ncurses, measures a character at a time. So the tcell terminal always moves
the cursor by Ludwig's widths. A cluster tcell measures otherwise is put a
character at a time, without its zero-width characters, and a character
tcell still measures otherwise is drawn as U+FFFD, padded to Ludwig's
width. Making Ludwig measure clusters is left for later.

### Styles

`highlight` stops importing `internal/ncurses`. A `Style` stays what the
theme says: colours, bold, italic and underline. The terminal turns it into
whatever it draws with:

- `InitColors` returns a `Colors` whose `Attr` asks the terminal for a style
  number, which the terminal allocates and keeps in a table. The editor
  goes on keeping numbers in `HlRuns` and passing them to `StyleOn`.
- The ncurses terminal, until it is removed, makes the number an attribute
  value with a colour pair, as `styleAllocator` does now; the allocator
  moves into `internal/terminal`.
- The tcell terminal makes the number an index into a table of
  `tcell.Style`s. `StyleOn` sets the current style; `SetAttr`'s bold, dim
  and reverse are added to it, so a stand-in character drawn in reverse
  keeps its colour, as now.

Colours are mapped by Ludwig, not tcell, so that what a theme looks like
does not change:

- With 24-bit colour, which tcell reports when `COLORTERM=truecolor` or the
  terminal type ends in `-direct`, an RGB colour is sent as it is, with
  `tcell.NewRGBColor`. Themes then look exactly as their authors drew them.
- Otherwise `TerminalColor` maps it onto the palette by OKLab distance, as
  now, and the palette index is sent with `tcell.PaletteColor`. tcell is
  given only colours the terminal has, so it never maps one itself.
- A theme's palette colours, in bat's convention for 8 and 16 colours, are
  sent as palette indices, and the default colour as `tcell.ColorDefault`.
- The theme's default background paints the screen through
  `Screen.SetStyle`, as `nc.BkColor` paints it now.

### Keys

Each tcell key event becomes a Ludwig key code:

- a character is its code point, and one typed with Alt is Escape and then
  the character, as the terminal sends it and ncurses reports it;
- CTRL with a letter, which tcell v3 reports as `KeyCtrlA` to `KeyCtrlZ`,
  is the control code, 1 to 26; Enter is CR, Tab is 9, Escape is 27, and
  Backspace is DEL, as ncurses' `KEY_BACKSPACE` becomes now;
- tcell reports CTRL/H as Backspace too, but Ludwig binds CTRL/H to move
  left and DEL to rub out. So the terminal reads its input through
  `ctrlHTty`, which passes on the byte CTRL/H as the CSI u sequence for
  CTRL with h, which tcell reports with CTRL; neither byte can occur inside
  an escape sequence or a UTF-8 character;
- a function key with Shift, CTRL, or both, is the higher function key
  that xterm's description names it, as ncurses reports it: Shift with F1
  is F13, so `SHIFT-FUNCTION-1`, and CTRL with F1 is F25;
- every other key is a special key, numbered as now: `SpecialKeyBase` plus
  the ncurses key code's distance from 257. The ncurses codes, such as
  `KEY_DOWN` (258) and `KEY_F0` (264), are fixed by the X/Open curses
  standard, so they become Go constants, and `massageKey` and `KeyNames`
  stop needing ncurses.

tcell reports some keys with modifiers that ncurses does not name, such as
CTRL with an arrow. Those that ncurses has names for, such as
`SHIFT-FUNCTION-1` and `SHIFT-LEFT`, keep them; the rest are dropped for
now, and may be given names later.

`UngetKey` and `KeyPending` work on a queue in the terminal, which the
goroutine that watches tcell's events fills, and `GetKey` reads.

### Interrupts and suspends

tcell keeps the terminal in raw mode throughout, so CTRL/C and CTRL/Z
never become signals. A goroutine started with the screen reads tcell's
event channel for as long as the editor runs:

- while a command runs, the interrupt character sets the interrupt flag at
  once, and the suspend character sets `suspendRequested`, which `GetKey`
  acts on, as `SIGINT` and `SIGTSTP` do now; neither is queued as a key;
- while `GetKey` waits, both are queued as keys, as they arrive now with
  the signal characters switched off;
- every other key is queued for `GetKey`, and a change of size is queued as
  `WINDOW-RESIZE-EVENT`.

The interrupt and suspend characters are still read from the terminal's
settings when the editor starts, with `golang.org/x/sys/unix`, so `stty`
changes are honoured. `SIGINT` and `SIGTSTP` sent by another process are
still caught, as now. `disableSignalChars`, `controlchars.go` and the
`termios_*.go` files go.

`Suspend` no longer needs C:

1. it returns false at once unless the editor's parent is in its session
   but another process group, as a job-control shell is, since otherwise
   nothing would continue the editor once stopped; and also if the editor
   was started with `SIGTSTP` ignored, by a parent that does not want it
   stopped;
2. it gives the terminal back, starts catching `SIGCONT`, and sends itself
   `SIGSTOP` with `syscall.Kill`;
3. it waits for `SIGCONT`, so it returns only once the shell has continued
   the editor, as now, whichever thread the stop reached first.

It stops with `SIGSTOP`, not `SIGTSTP`. Once Go has caught `SIGTSTP`, its
handler stays installed even after `signal.Reset`, so a `SIGTSTP` the
editor sent itself would only be caught again. A shell reports the job as
stopped by a signal, such as bash's `Stopped (signal)`, and `fg` continues
it as usual.

### The event loop

`docs/EVENT-LOOP.md` reads keys with an ncurses timeout, because waiting on
the terminal's file descriptor would miss keys that ncurses has buffered.
With tcell, keys arrive on a channel, so its wait becomes a `select` over
the key queue, its tasks and its timers, with no timeout. That plan is to
be revised when it starts.

### Builds and releases

`check.yml` builds and tests with `CGO_ENABLED=0` and no longer installs
`libncurses-dev`, so CGo cannot come back unnoticed. The release workflow
cross-compiles Linux and macOS, on amd64 and arm64, from one runner. The
README's build requirements lose ncurses and a C compiler.

## Steps

The steps are committed one by one on a single branch, and the editor works
after each one.

1. **Suspend in Go.** Replace `stop_process` with the steps above, still
   under ncurses, which must not install its own `SIGTSTP` handler, as
   `catchSuspends` ensures now.
   *Done when* `test_suspend.py` passes, and the editor started with
   `setsid` refuses to suspend rather than hanging.

   *Done.* `SIGTSTP` could not be used: once caught, Go's runtime keeps its
   handler even after `signal.Reset`, which restores the old disposition
   only for signals the runtime would not otherwise handle, so the editor
   stops itself with `SIGSTOP`. Instead of checking that the editor does
   not lead its session, `Suspend` checks that its parent could continue
   it, which also covers a parent that has gone. A new interactive test
   checks that CTRL/Z is refused, rather than hanging the editor, when
   pexpect starts the editor as a session leader.

2. **Styles behind the terminal.** Move `styleAllocator` into
   `internal/terminal`, have `Colors.Attr` ask the terminal for a style
   number, and stop `highlight` importing ncurses.
   *Done when* `internal/highlight` builds without CGo, and every test
   passes unchanged.

   *Done.* `highlight` keeps themes and colour matching, and gains
   `ChooseTheme`, which picks the theme for a terminal of so many colours.
   `Colors` moved to `internal/terminal`, where each terminal fills in how
   a style becomes a style number; the ncurses terminal's `pairAllocator`
   is the old `styleAllocator`, and paints the background as before.

3. **Key codes without ncurses.** Add the X/Open key codes as constants, and
   build `massageKey` and `KeyNames` from them.
   *Done when* `KeyNames` gives the same table as before, checked by a test
   against the ncurses build, and every test passes unchanged.

   *Done.* `keycodes.go` holds the four curses codes Ludwig needs now, with
   `specialKey` and the name table, `keyNames`, which no longer waits for
   ncurses to start to learn `KEY_MAX`. A test checks the codes against
   ncurses' while it is still linked. The table still stops one short of
   `KEY_MAX`, as it did, which names no key.

4. **The tcell terminal, behind a switch.** Add `tcellTerminal`, used when
   `LUD_TERMINAL=tcell`, with output, keys, resizing, `Lend`, styles and
   the refusal of unusable terminals. Interrupts and suspends still work as
   now, by reading the signal characters as keys during waits. Run the
   interactive tests with both terminals. Compare character widths and make
   Ludwig's agree. Measure what scrolling a screenful sends with each
   terminal, and what tcell adds to the binary.
   *Done when* every interactive test passes with both terminals, but for
   the unknown terminal type, which tcell accepts.

   *Done.* Under tcell the terminal is in raw mode throughout, so CTRL/C
   typed while a command runs is never a signal. The interrupt tests could
   pass only with the watcher of step 5, so it came in this step. Four
   things the design did not foresee:

   - tcell reads CTRL/H and DEL both as Backspace, hence `ctrlHTty`.
   - tcell cannot interrupt a read of standard input, as macOS will not set
     a deadline on it. The read left waiting while the subshell ran took
     the first keys typed afterwards. The terminal opens `/dev/tty`
     instead, as tcell does by default, which it closes to end the read.
   - tcell measures emoji clusters as a whole, so the cursor moves by
     Ludwig's widths, as "Character widths" describes.
   - ncurses' beep is a flash of the screen. tcell can only ring the bell,
     so the terminal flashes the screen itself, with DECSCNM.

   tcell is set not to query the terminal, so that no reply can arrive
   after the editor has stopped. The interactive tests pass on
   `LUD_TERMINAL` to the editor; with tcell, the unknown terminal type is
   skipped. Unit tests drive the tcell terminal over tcell's mock terminal.

   Measured on macOS: tcell adds 0.5 MB to the 6.2 MB release binary, while
   ncurses is still linked. Moving down 60 lines through a 300-line file
   sent 10.9 KB with ncurses and 11.1 KB with tcell; through `screen.go`,
   highlighted in Catppuccin Mocha on `xterm-256color`, 82 KB and 98 KB.

5. **Interrupts and suspends from the key watcher.** Start the goroutine
   that watches tcell's events, and drop the switching of signal characters
   from the tcell terminal.
   *Done when* `test_interrupt.py`, `test_prompt_interrupt.py`,
   `test_suspend.py` and `test_subshell.py` pass with tcell, including
   CTRL/C and CTRL/Z typed while a command runs.

   *Done in step 4*, which needed the watcher for the interrupt tests to
   pass. The tcell terminal never switched the signal characters off.

6. **tcell by default, and ncurses removed.** Remove `LUD_TERMINAL`,
   `internal/ncurses`, the ncurses terminal, `controlchars.go` and the
   `termios_*.go` files. Build and test with `CGO_ENABLED=0` in CI. Update
   the README, `docs/architecture.md`, `internal/highlight/README.md`,
   `ludwig.1`, which mentions 24-bit colour, and `THIRD_PARTY_NOTICES.md`,
   which gains tcell and the modules it brings. Move this plan to
   `docs/archive/`.
   *Done when* `CGO_ENABLED=0 task check` passes, and Ludwig runs on Linux
   and macOS built on the same machine.

   *Done.* `controlchars.go` and the `termios_*.go` files stay, cut down to
   reading the interrupt and suspend characters, which the key watcher
   needs: `golang.org/x/sys` has no portable name for the request that reads
   them. `NO_COLOR` now turns highlighting off, as tcell honours it.

   The fake terminal the unit tests draw on wrapped at the right edge, as
   ncurses does, and now draws as the tcell terminal does, which drops text
   past the edge. Both are checked against one table of cases at the edges,
   the tcell terminal's through tcell's mock terminal. Writing that table
   found three things to fix in the tcell terminal: drawing over the right
   half of a wide character left its left half, a combining mark printed on
   its own was dropped, and a wide character that did not fit left the
   cursor two columns past the edge. Without wrapping, the screen no longer
   has to avoid clearing to the end of a line that fills the width. The
   interactive tests' emulator stops handling CSI S, CSI T and CSI b, which
   tcell never sends, and the unknown terminal type is no longer refused.

   `CGO_ENABLED=0 task check` passes, and so does the interactive suite, on
   macOS and on Linux, in an Ubuntu 24.04 container, run against a static
   binary built on macOS.

## Risks

- **Widths.** A disagreement between Ludwig and tcell about a character's
  width leaves the cursor in the wrong place. Step 4 tests the classes of
  character that differ, but terminals differ among themselves too.
- **tcell changes quickly.** v3.4 to v3.6 took three months. Ludwig pins a
  release and upgrades on purpose, with the interactive tests run after
  each upgrade.
- **Negotiation.** tcell queries the terminal at start-up, and pyte, which
  the interactive tests use, may not answer every query. Legacy keyboard
  reporting needs no answers; if the remaining queries slow the tests or
  leave replies on screen, the tests set `TCELL_NEGOTIATE=disable`. In the
  end the editor turns negotiation off itself; see step 4.
- **Unusual terminals.** Without terminfo, a terminal that is not
  compatible with xterm is drawn as if it were. Physical VT220s and their
  emulators still work; a VT100's padding and a VT52 do not.
- **Output over slow links.** Scrolling sends changed rows rather than
  insert-line sequences. Step 4 measures it; if it matters, tcell's region
  locking or a scroll hint is the place to look.
- **The alternate screen and the subshell.** The screen the user sees after
  quitting, and while the subshell runs, must stay as it is now, which
  `test_subshell.py` and the quit tests check.

## Later

- **Windows.** tcell supports the Windows console, but `internal/files`
  uses Unix calls such as `Wait4` and `Umask`, which would need
  equivalents.
- **Pastes as one event**, with bracketed paste, inserted as one edit.
- **More keys**, such as CTRL with an arrow, given names.
- **The mouse**, to place Dot or scroll.
- **Tree-sitter**, resumed with a binding that needs no CGo, such as the C
  library compiled to WebAssembly and run by `wazero`.
