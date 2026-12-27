# Ludwig in a window of its own

> **Archived.** This plan is complete, but for building for Windows, and is
> kept as a historical record. "Later" lists what was left out.

This plan gives Ludwig a native window on macOS and Linux, as an
alternative to a terminal. The window shows the same character grid a
terminal does. Commands, frames, highlighting and themes do not change.
Every step is done but building for Windows, which is left for
later: a window opens and shows the editor, takes every key,
the mouse and pastes, can be resized and closed, and has settings.

- **Ebitengine** (`github.com/hajimehoshi/ebiten/v2`, Apache-2.0) opens the
  window, draws the text and reads the keys. Since version 2.10 it needs
  no C on any desktop platform, so Ludwig still builds with
  `CGO_ENABLED=0`. It needs Go 1.25 or later; Ludwig uses 1.26.
- **A cell grid behind the `Terminal` interface** holds what the window
  shows. It knows nothing of Ebitengine, and is tested without a window.
- **A second program, `ludwig-gui`.** `ludwig` keeps the terminal and
  batch mode, untouched, and so are their tests. Ebitengine cannot be
  linked into `ludwig` itself: on Linux it makes the binary need glibc,
  and `ludwig` would stop running on Alpine.

## Why

A terminal stands between Ludwig and the keyboard. Many key combinations
reach Ludwig only if the terminal and Ludwig agree on a keyboard protocol,
and some never do. Fonts, colours and the clipboard are the terminal's
choice, not Ludwig's. And Ludwig cannot be started like other
applications, from a dock or a file manager. A window of its own fixes all
of these.

A browser front end was considered and rejected: it would still be a
terminal, in a browser tab, behind a local web server that has to be
secured.

## How the screen is driven now

- The editor draws and reads keys only through the `Terminal` interface in
  `internal/terminal/vdu.go`. Its 28 methods move the cursor, write
  characters, clear, scroll, insert and delete lines, and read keys.
- Keys are ints. Special keys are numbered after the curses key codes, in
  `keycodes.go`. A paste and a mouse event each arrive as one key,
  `PasteKey` or `MouseKey`, with `Pasted` and `Mouse` giving the details.
- Styles are ints too. `InitColors` turns a theme into style numbers, and
  `SetStyle` selects one.
- `tcellTerminal` (`tcell.go`) is the only real terminal. `Use` installs
  another, which only the tests do now, with a fake in
  `internal/ludwig/faketerminal_test.go`.
- Its key reader runs in a goroutine and fills a queue that `ReadKey`
  waits on. It records CTRL/C with `Interrupt`, and a resize as a key.
- `Lend` gives the terminal to the shell. Two things use it: `Shell` in
  `files/sys.go`, and `Suspend` for CTRL/Z.
- `OnHangup` sets what the editor does on SIGHUP or SIGTERM.

## Design

### A cell grid

`gridTerminal` implements `Terminal` over a grid of cells. Each cell holds
a grapheme cluster, its width, an attribute and a style number. A wide
character fills two cells, as in a terminal. The drawing methods change
the grid under a mutex. `Flush` takes a copy, which never changes, and asks
the window to draw that, so the window never shows half-drawn text.
The key queue is the one `tcellTerminal` already uses.

The grid is plain Go with no window, so its unit tests check what each
method leaves in the grid. The test fake could later be replaced by it.

### The window

- **Threads.** Ebitengine's `RunGame` must have the main goroutine. The
  editor runs in a goroutine of its own, and `ReadKey` blocks on the
  queue as it does now. When the editor ends, the window closes.
- **Drawing.** Text is drawn in the font the settings choose, or else in
  Go Mono, from `golang.org/x/image` (BSD), embedded in the binary. The
  cell size comes from the font's metrics. Colours
  are always the theme's exact RGB. The cursor is a block in the theme's
  cursor colour.
- **Fallback fonts.** Go Mono lacks CJK, emoji and many combining marks.
  go-text's `fontscan` finds a system font for a character, in plain Go.
  Each cell's cluster is drawn from the first font that has all of its
  characters, so a letter and its marks come from one font. Ebitengine's
  `MultiFace` splits a cluster between fonts and misplaces the marks.
  Fonts are opened as files, not read into memory, and found only when a
  character first needs one. The emoji font costs 200 MB once loaded, so
  it is loaded only when an emoji is drawn.
- **Box drawing.** The line-drawing characters are drawn as lines filling
  the cell, as terminals do, since a font's glyphs leave gaps between
  rows.
- **Redrawing.** Ebitengine redraws every frame unless told otherwise.
  The window draws only after a `Flush` or an input event, so an idle
  editor uses no CPU.
- **Keys.** Typed characters come from Ebitengine's input characters,
  which carry the system's key repeat and dead keys. Other keys arrive
  once, when pressed, with their modifiers, and become Ludwig's key codes,
  including the control-shift, control-return and control-tab codes.
  Ludwig repeats a held key itself, at the system's repeat rate. A key
  that also gives a character, such as Option-x giving `≈`, is taken as
  the character. CTRL/C also calls `Interrupt`, as the tcell reader does.
- **Mouse.** Clicks and the wheel become `MouseKey`, in cells. A
  trackpad's wheel moves in fractions of a line, which are added up into
  whole lines.
- **Clipboard.** `github.com/atotto/clipboard` (BSD) reads and writes the
  system clipboard without C. It uses `pbcopy` on macOS and the Windows
  API, but needs `xsel`, `xclip` or `wl-copy` installed on Linux.
  `SetClipboard` writes it. Cmd-V, or Ctrl-Shift-V off macOS, reads it and
  queues a `PasteKey`.
- **Resizing.** A new window size becomes a new grid size and a resize
  key, as a terminal's does.
- **Closing.** Closing the window asks what to do with any unsaved edits,
  and then quits. If the window itself fails, the editor winds up as it
  does on SIGHUP, through the same `OnHangup` path.

### What a window cannot lend

There is no shell behind the window to suspend to. `Suspend` refuses, as
it does now when no job-control shell started the editor. `Shell` reports
that it cannot run in a window. Opening a terminal window for it is left
for later.

### Starting

`cmd/ludwig-gui` takes the same arguments as `ludwig`, installs the grid
terminal with `terminal.Use`, and runs the editor in a goroutine. With no
window system, Ebitengine returns an error, which `ludwig-gui` reports
before it exits. Ebitengine drops whatever is written to standard error
once its window code starts, so messages must be shown in the window or
before it opens.

### Settings

The font, its size and the window's size are settings of `ludwig-gui`
alone. A program started from the Dock or a file manager does not see
the shell's environment, so they are kept in a file, and command-line
options override the file for one run.

The file is `ludwig-gui.toml` in Ludwig's configuration directory, beside
`themes/`. TOML allows comments, gives values types, and is read by
`github.com/pelletier/go-toml/v2` (MIT).

```toml
theme = "catppuccin-mocha"

[font]
family = "JetBrains Mono"
size = 14       # points

[window]
width = 120     # characters
height = 40     # lines
```

- **`family`** is the family name of an installed font, found with
  `fontscan`. Without one, or if it is not installed, Go Mono is used,
  and the fallback fonts still fill in what the font lacks. A font that
  is not monospaced is reported, and used on the grid of its widest
  letter.
- **`size`** is in points. Ebitengine sizes fonts in pixels, so a point
  is one logical pixel on macOS and 4/3 of one on Windows and Linux, as
  other applications there count them. The screen's scale multiplies it.
- **`width`** and **`height`** are in characters and lines, as a
  terminal's 80 by 24 are. The window's pixel size follows from the
  font. `EP`'s `W` and `H` keep their meaning within the window.
- **`theme`** names a theme as `-C` does, since `LUD_COLORSCHEME` is not
  seen from the Dock either. It is used in preference to that variable,
  and `-C` in preference to both.
- **Unknown keys** and values of the wrong type are reported, with their
  line, in the window once it opens, as nothing before it can be seen from
  the Dock. An unknown key is ignored. A file with a value of the wrong
  type, or that is not TOML, is not used at all.

The options are `-F "JetBrains Mono 14"` for the font and its size, or
`-F 14` for the size alone, and `-G 120x40` for the window's size. Both
letters are unused by `ludwig`. `-F list` prints the installed
monospaced fonts, as `-C list` prints the themes.

### Windows

Windows is left for later, as there is no one to test it.
`ludwig` does not build for Windows. `internal/files` uses umask and
wait4, and `internal/terminal` uses termios and job control. The window
build needs those behind build tags, with Windows versions or none. A
terminal `ludwig` for Windows is a separate question, left for later.

## Steps

The steps are committed one by one on a single branch, `gui`, and the
editor works after each one.

1. **Spike.** A small throwaway program on its own branch, never merged,
   answers these questions. The answers are recorded here.
   - Does text draw correctly: combining marks, wide characters, and the
     stand-ins for characters that cannot be drawn?
   - Does an idle window use no CPU when it redraws only on demand?
   - Do typed keys arrive with the system's key repeat? Do control-shift
     letters, control-return, alt and the function keys arrive
     distinctly? Do dead keys and an input method compose characters?
   - Can the clipboard be read and written, without C?
   - Does a binary that includes Ebitengine start in a terminal on Linux
     with no display and no graphics libraries?
   - How much bigger does the binary get?
   *Done when* each question has an answer. If typing or the clipboard
   cannot be made to work, the plan stops, and Gio is weighed instead.
   Gio would bring C back, for the window build only.

   *Done*, with the spike in `cmd/guispike` on the branch `gui-spike`.
   - It builds without C for macOS, Linux and Windows.
   - Text draws correctly with the fallback fonts above, including
     combining marks, CJK and colour emoji. Box-drawing glyphs leave gaps
     between rows.
   - An idle window used no CPU over 15 seconds. With Go Mono alone it
     used 74 MB; with the CJK and Korean fallbacks, 99 MB; with the emoji
     font, 304 MB. Finding the fallback fonts took 0.12 to 0.22 seconds.
   - Typed text, key repeat and the dead key Option-e then `e` all
     arrived as characters. Ctrl-A, Ctrl-Shift-A, Ctrl-Return, Ctrl-Tab,
     Shift-Tab, Option-x, Cmd-x, Escape, Home, End, Page Up, Page Down,
     forward Delete and F5 all arrived distinctly. Control keys gave no
     character, so nothing is typed twice. Not yet checked: an input
     method, a held arrow key, a right-click, and resizing.
   - The clipboard round-trips Unicode and several lines on macOS.
   - Without a display, opening the window returns an error. A binary
     with Ebitengine starts in a terminal on Debian, but not at all on
     Alpine, so the window is a second program.
   - Ebitengine and the font code add about 10.5 MB to a stripped binary:
     `ludwig` is 6.6 to 7.3 MB.
   - `ludwig` does not build for Windows; see "Windows" above.
2. **The grid terminal.** `gridTerminal`, with unit tests for every
   method, and no window yet.

   *Done*, in `internal/terminal/grid.go`. What it asks of the window is
   the interface `GridWindow`: open, redraw, beep, set the clipboard and
   close. The window calls `PressKey`, `Paste`, `PostMouse`, `Resize`,
   `RequestClose` and `HangUp`. A resize queues a key, and
   the grid changes size only when the editor calls `NewSize`. Signals
   are caught since step 6.
3. **A window that draws the grid.** A first `cmd/ludwig-gui`, with
   typed text only. It opens a file, and the text can be edited.

   *Done*, in `internal/window`. The start-up code both programs share
   moved from `cmd/ludwig` to `internal/app`.
   - The window opens when the editor starts its terminal, so `-C list` and
     mistakes on the command line need no window. If it cannot open, the
     editor reports why, as for any terminal it cannot use.
   - RETURN and BACKSPACE are taken as well as text, since a prompt cannot
     be answered without them.
   - Straight box-drawing characters and rounded corners are drawn as
     lines. Dashes, diagonals and blocks still come from a font.
   - A window of 80 by 24 used 60 MB, or 114 MB with CJK and 334 MB with
     emoji, by macOS's physical footprint. The resident size is higher, as
     it counts memory already given back.
   - Beep is silent, as Ebitengine cannot ring the system's bell.
4. **Every key.** The full key mapping, with a test for each key code.

   *Done*, in `internal/window/keys.go`. The window turns each press into
   tcell's name for it, and `PressKey` gives the code that the terminal
   editor gives, so the two programs cannot differ.
   - CTRL with a letter follows the keyboard layout. A key whose letter is
     not ASCII, such as a Cyrillic one, is taken as the US key in its
     place.
   - Alt with a key gives Escape and then the key, as in a terminal. On a
     Mac, Option with a character key only types characters. Elsewhere the
     right Alt key does, as AltGr.
   - CTRL with a key that has no control character, such as CTRL-1, does
     nothing, where a terminal types the character. Combinations with
     Command or the Windows key are ignored.
   - A held key repeats at the rate in the Mac's keyboard settings. On
     other systems it is 500 ms and then 30 a second, whatever the
     settings.
   - The order of keys pressed within one frame, about 16 ms, is not
     known. Characters are taken first. The same key pressed twice in one
     frame counts once, which no one types fast enough to meet.
   - Checked with real key events on Linux, under Xvfb with `xdotool`, and
     by hand on macOS: Option-e then `e` gives an accented letter, a held
     arrow key repeats, and Control-Tab and F1 can be bound with `UK`.
   - Not done: an input method. While one is composing, RETURN and the
     arrow keys reach the editor as well.
5. **Mouse, clipboard and paste.**

   *Done*, in `internal/window/mouse.go` and `clipboard.go`.
   - On a Mac the window runs `pbcopy` and `pbpaste` itself, with a UTF-8
     locale. Started from the Dock there is none, and they then lose every
     character but ASCII. Elsewhere it uses `atotto/clipboard`, which on
     Linux needs `xclip`, `xsel` or `wl-clipboard`.
   - A paste waits for the clipboard, for 2 seconds at most, so that keys
     typed after it come after it. A paste or copy that fails does so
     without a message, and `UT` still reports what it sent, "to the
     terminal".
   - A click counts when the button is let go, inside the window.
   - Checked with real events on Linux, under Xvfb: clicks, the wheel,
     Ctrl-Shift-V and `UT`. On macOS a test reads and writes a pasteboard;
     the mouse and Cmd-V there need a person to try them.
6. **Resizing, closing, and what cannot be lent.**

   *Done.*
   - The grid has as many whole cells as fit in the window, which can be
     made no smaller than 20 by 5.
   - SIGHUP, SIGTERM and SIGINT wind the editor up, unless the program was
     started ignoring them, as by `nohup`. The original files are left
     alone, and the edits are kept beside them in `-lw` files. If the window
     fails, the same happens. Closing the window did too, until step 6a.
   - On a Mac, a request to quit from the Dock or a logout does not wake
     Ebitengine, which would also refuse it. `quit_darwin.go` handles it
     instead.
   - `US` says that a shell cannot be run in a window. `UP` and CTRL/Z fail
     without a message, and Beep is silent.
   - Two faults of the terminal editor were mended. When the screen shrank
     above Dot's row, Dot was left off it. And a message that a shell could
     not be run was wiped at once.
   - Checked with real events on Linux, under Xvfb: resizing, and closing
     while idle, at a prompt and during a command. On macOS the request to
     quit was checked; dragging the window's edge and its close button need
     a person to try them.
6a. **Asking before closing.** Added after step 6, as the message about
   `-lw` files is not seen when the program was started from the Dock.

   *Done*, in `internal/ludwig/close.go`.
   - Closing the window, or quitting from the Dock or by logging out, asks
     whether to save the edited files, discard the edits or cancel. With
     nothing to save it quits at once, as `Q` does.
   - Text in a frame with no output file is asked about first, frame by
     frame, as it can only be discarded. Cancelling leaves the user in that
     frame. `Q` still discards text in a frame with no file at all without
     asking.
   - Files are saved as `FS` saves them, before the window closes, so if one
     cannot be saved the window stays open and says so.
   - The request is a key, `CloseKey`, so text being typed is kept. A prompt
     is abandoned. A command that is running is left to finish; closing
     again interrupts it.
   - On a Mac, a request to quit brings a hidden or minimised window into
     view, so that the question is seen.
7. **Settings.** `ludwig-gui.toml`, `-F` and `-G`, as "Settings"
   describes. Unit tests read settings files, good and bad, and convert
   point sizes, without a window.

   *Done*, in `internal/window/settings.go`, with the font chosen in
   `fonts.go`.
   - `go-toml` reads the file rather than `BurntSushi/toml`, which does not
     say what line an unknown key is on.
   - A font is drawn at weight 400, or 700 for bold, if it is a variable
     font. Several of those are light or thin unless told otherwise.
   - What the chosen font lacks comes from Go Mono if it can, and then from
     the system's fonts.
   - The window opens no larger than the screen, whatever its settings.
   - A number at the end of `-F` is part of the font's name if it cannot be
     a size, as in "IBM 3270".
   - Mended as well: the window could stay blank until the first key or
     movement of the mouse, as Ebitengine loses a request for a frame made
     while it is still opening the window. It is now asked again until the
     frame comes.
   - Checked on Linux, under Xvfb: the settings file, good and bad, the
     options, a font that is not monospaced, and that the window is not
     blank.
8. **Building for Windows.** Moved to "Later".
9. **Documentation and CI.** README, `SPECIFICATION.md` and both help
   files. CI builds `ludwig-gui` on macOS and Linux.

   *Done.*
   - The manual page describes `ludwig-gui` too, and
     `THIRD_PARTY_NOTICES.md` covers the libraries that only it has.
   - `task check` already built `ludwig-gui`, so CI did on Linux. A second
     job runs the checks on macOS, whose parts of the window are otherwise
     never built or tested. The system tests need not run there.
   - A task, `window-test`, opens the window under Xvfb without touching
     it and checks that its text is drawn, and that closing it saves what
     was typed when told to. CI runs it on Linux.

10. **An application.** Not planned, but found to be needed on trying the
    result.

    *Done.*
    - `task build-app` makes `Ludwig.app`, and `task install-desktop` a
      desktop entry on Linux. The icon is drawn in `packaging/icon.svg`.
    - Files opened from the Finder, or dropped on the Dock's icon or the
      window, are edited in frames of their own.
    - The title names the file and marks unsaved edits, and a margin keeps
      the text clear of a Mac window's rounded corners.
    - In a Mac application, Ebitengine moves to the `Resources` directory
      before `main`, which has to be undone.
    - On a Mac, Ebitengine sleeps through a dropped file and through its
      window being uncovered. It has to be woken for both, and more than
      once for a drop, as macOS discards an event sent while a drag is
      ending.

## Risks

- **Ebitengine is a game engine.** The spike found text input and keys
  good enough, but an input method is not yet tried, and the clipboard
  comes from another library.
- **Memory.** Fonts dominate it. The emoji font alone costs 200 MB once
  loaded.
- **Linux libraries.** Without C, Ebitengine loads the window system's
  libraries when it runs. A machine without them must still run the
  terminal editor.
- **No end-to-end tests.** The system and interactive tests drive a
  terminal. The window's own code is only the drawing and the key
  mapping, and those have unit tests.
- **Accessibility.** A grid drawn as pixels is invisible to screen
  readers, as a terminal's grid is to most of them.

## Later

- Windows. `ludwig-gui` needs the Unix-only parts of `internal/files` and
  `internal/terminal` behind build tags, and someone with a Windows
  machine to test it. Saving is the part to look at first, as `Save`
  renames a file that is still open, which Windows may refuse.
- Changing the font size while editing, such as with Cmd-plus and
  Cmd-minus.
- Opening a terminal window for `Shell`.
- Menus.
- Input methods, as for typing Japanese or Chinese. Ebitengine's
  `textinput` package composes text; while it does, RETURN and the arrow
  keys must not reach the editor.
