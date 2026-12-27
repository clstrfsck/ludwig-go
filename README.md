# The Ludwig Editor

```text
{**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************}
```

[![Check](https://github.com/clstrfsck/ludwig-go/actions/workflows/check.yml/badge.svg)](https://github.com/clstrfsck/ludwig-go/actions/workflows/check.yml)

## About

Ludwig is a text editor developed at the University of Adelaide.
It is an interactive, screen-oriented text editor.
It may be used to create and modify computer programs, documents
or any other text which consists only of printable characters.

Ludwig may also be used non-interactively, but it is primarily
an interactive screen editor.

This is a Golang port of the Ludwig code. The original Pascal code is
available here: [cjbarter/ludwig](https://github.com/cjbarter/ludwig).
There is also a C++ port available here:
[clstrfsck/ludwig-c](https://github.com/clstrfsck/ludwig-c).

## Building

Ludwig needs only Go to build: no C compiler, and no C libraries.

The easiest way to build is by using `task`.  The build is a multi-stage build
where the indexed helpfile is embedded into the output binary.  This means the
online help is always available.  The minor downside is that the build process
is slightly more complicated.

Using `task`:

```sh
# Build debug binary
task build
# Build release binary (no symbols)
task build-release
# Run unit tests
task test
# Run unit tests under the race detector (slower; not part of check)
task test-race
# Check formatting, and run go vet, staticcheck and revive
task lint
# Build bin/ludwig-gui, the editor in a window of its own
task build-gui
# Open ludwig-gui under Xvfb and check it (Linux, or in a container)
task window-test
# Build everything, lint, and run all available tests
task check
# Report known vulnerabilities in code the editor calls (needs network)
task vulncheck
# Build bin/ludwigkeys, which shows the key name UK takes for each key typed
task build-keys
# See Taskfile.yml for more
```

The release build will produce a `ludwig` executable which can be copied to
your preferred directory for local binaries, eg `/usr/local/bin`.

If you would prefer to use a different help file than the embedded
documentation, you can set the environment variables `LUD_HELPFILE` and
`LUD_NEWHELPFILE` to point to the locations of the old and new command help
files respectively.

## Coverage

The unit tests and the system tests cover different parts of the code, so
the useful figure is the two combined: currently about 79%, against about
65% for the unit tests alone.

```sh
# Unit test coverage, opened as HTML
task coverage
# Unit and system test coverage combined, with a per-file table
task coverage-all
```

`task coverage-all` builds a coverage-instrumented binary and runs the system
tests against it, so it needs the system tests set up as described below. It
writes the merged profile to `coverage-all.out`, which you can view with
`go tool cover -html=coverage-all.out`.

## System Tests

There is reasonable system test coverage.  The system tests leverage
Ludwig's batch mode, where a command string is provided on stdin.  The
general approach is:

- The test provides a selection of initial filenames and contents, together
  with expected output files and contents and a command string
- The test framework creates a temporary directory and populates it with the
  supplied files
- The command string is piped into a Ludwig process running in the temporary
  directory
- Once the process completes, the files in the temporary directory are
  collected and compared against expectations

You can clone the
[system tests](https://github.com/clstrfsck/ludwig-system-test) using:

```sh
git clone https://github.com/clstrfsck/ludwig-system-test system-test
# Assuming you have python, pytest and pexpect installed
./system-test/run-system-test.sh
```

The intention is that the system tests are cloned into a subdirectory of
the main `ludwig-go` project.  If you would like to arrange things differently,
you can use the environment variable `LUDWIG_EXE` to point the tests to
your executable.  Note that this path will need to be an absolute path.

Once the tests are running, you should see a bunch of dots, followed by
something like:

```text
407 passed, 7 skipped in 4.43s
```

Of the seven skipped tests, four check behaviour that was a bug in the
original and has been fixed in the Rust port, two are cases where regular
expression alternation doesn't match candidate strings in the way I think it
should, and one is a window command that is not available in batch mode.

I have checked that the system tests run as expected using the original Pascal
version as an oracle, as well as running them against this port.

### More tips on setting up Python

You can use `virtual-env` to easily set up an environment without adding to
your global python packages:

```sh
python3 -m venv .venv
source ./.venv/bin/activate
pip install pytest
pip install pexpect
```

**Please be aware** that the `run-system-test.sh` script included in the
system tests will automatically source `./.venv/bin/activate` if it is found
in the current directory.

## Usage

There is a `man` file in `ludwig.1`.  You can read it without copying it
anywhere by typing:

```sh
man ./ludwig.1
```

Once in the editor, typing `\h` will bring up the help information, assuming
you have installed the help file in the appropriate spot.  Use `\q` to quit
the editor.

At a prompt for a name, such as that of a file, a span or a help topic, TAB
completes what you have typed.  At those and most other prompts, UP-ARROW
brings back earlier replies.

## Ludwig in a window

`ludwig-gui` is the same editor in a window of its own, on macOS and Linux,
rather than in a terminal.  `task build-gui` builds it.  It takes the same
options and the same commands, and every key reaches it, such as CTRL with
Shift and a letter, or CTRL with RETURN, whatever the terminal would do with
them.  Paste with Cmd-V on a Mac, or Ctrl-Shift-V elsewhere.

On Linux it needs an X11 display, OpenGL and glibc, and `xclip`, `xsel` or
`wl-clipboard` to use the clipboard.  `ludwig` needs none of them.

`-F "JetBrains Mono 14"` sets the font and its size in points, and
`-G 120x40` the size of the window in characters and lines.  `-F list` lists
the monospaced fonts.  To set them for good, put them in
`~/.config/ludwig/ludwig-gui.toml`, or `$XDG_CONFIG_HOME/ludwig/ludwig-gui.toml`
if that is set.  Every setting may be left out:

```toml
theme = "catppuccin-mocha"

[font]
family = "JetBrains Mono"  # Monaspace Neon Var, which is built in, if left out
size = 14                  # points

[window]
width = 120                # characters
height = 40                # lines
```

`task build-app` makes `bin/Ludwig.app`, to put in the Applications folder of a
Mac.  On Linux, `task install-desktop` installs `ludwig-gui` in `~/.local`, with
an entry in the applications menu.  Started from either without a file, it edits
the last file edited, as `ludwig` does.  Files dropped on the window, and on a Mac
those opened with Ludwig in the Finder or dropped on its icon in the Dock, each get a frame of their own in the
one window; `ED` moves between frames.  A directory dropped on the window is listed.  The icon is drawn in
`packaging/icon.svg`; after changing it, run `task build-icon`.

Closing the window asks whether to save any unsaved edits.  A window has no
shell to go back to or to lend, so `UP` and `US` fail in one.

## Divergence from the original

For the most part, this is a fairly direct translation of the original Pascal
version into Go.  There are a couple of noteworthy differences:

- The help files for both the old and new command sets are embedded into the
  executable using the Go `embed` package.  This makes the executable completely
  stand-alone.
- The Go version includes syntax highlighting, which is enabled by default and
  can be disabled with the `-H` option.  More than 200 languages are
  highlighted with [TextMate grammars](https://macromates.com/manual/en/language_grammars),
  the format VS Code uses, through
  [textmate-go](https://github.com/eugenioenko/textmate-go).  A language with
  no suitable grammar uses one converted, when Ludwig is built, from the
  syntax file of the [micro text editor](https://micro-editor.github.io/).
  The colours come from [TextMate themes](https://code.visualstudio.com/api/extension-guides/color-theme),
  as VS Code uses them, from the
  [Shiki](https://github.com/shikijs/textmate-grammars-themes) project's
  collection, along with Ludwig's own `basic` and `simple` themes in the
  terminal's palette colours, `greenscreen`, in shades of green on
  black, and `oblivion`, in the colours of the Oblivion keycap set.
  `THIRD_PARTY_NOTICES.md` gives the licences of these and the grammars.
  Choose a theme with `-C name` or the `LUD_COLORSCHEME` environment
  variable; `ludwig -C list` lists them.  Without one, Ludwig uses
  `catppuccin-mocha` on terminals with 256 colours and `basic` on terminals
  with 8.  The names of micro's colour schemes that a theme replaced, such
  as `solarized-tc` or `one-dark`, still work.  A theme that gives a
  cursor colour colours the cursor too, on terminals that allow it, until
  Ludwig stops.  Your own themes go in
  `~/.config/ludwig/themes`, or `$XDG_CONFIG_HOME/ludwig/themes` if that is
  set, as `name.json` for `-C name`: a VS Code theme file can be copied there,
  one named after a shipped theme replaces it, and one can build on another
  by `"include": "./other.json"`, or on a shipped theme, such as
  `"include": "dracula.json"`.  The language is detected from the file's
  name and first lines; `-L name` gives it instead, and `ludwig -L list`
  lists the languages.
- The Go version also has an option to set the width of tabstops on startup.
  For example, if you use option `-w 4`, tabs in input files will be converted
  to four spaces and vice-versa when writing entabbed files.  The default tabs
  will also be set to be spaced at the interval specified.
- A file indented with tabs keeps its tabs when it is edited: its output is
  entabbed unless `-T` is given, where the Pascal version entabbed only with
  `-t`.
- The interrupt key (normally CTRL/C) works.  It stops a command that would
  otherwise run for ever, and abandons a prompt.  The published Pascal source
  had lost this: its ncurses screen code never caught the interrupt, so the
  only way out of a runaway command was to kill the editor.  The behaviour is
  restored from an older Unix version of Ludwig.
- The `US` command runs an interactive shell, `$SHELL` or `/bin/sh`, and
  returns to the editor when it exits.  In the published Pascal source this
  was a stub; it is likewise restored from the older Unix version.
- The mouse works: a click moves Dot, setting the Equals mark to where Dot
  was, and the wheel scrolls.  The published Pascal source had a mouse
  handler for clicks, but neither of its Makefiles built it.  Dragging with
  the terminal's modifier key, Shift in most terminals and Option in iTerm2,
  still selects text for the terminal to copy; `-P`, or `EP'P=OFF'` while
  editing, leaves the mouse to the terminal altogether.
- `UT` copies text to the terminal's paste buffer, using OSC 52.  A
  terminal that supports it puts the text on its clipboard, over ssh too.
  `UT` takes the same leading parameters as `D`, but deletes nothing.  For
  example, `>UT` copies to the end of the line, and `@1UT` copies from Dot
  to mark 1.  To bring text back in, use the terminal's paste.
- Option `G`, set with `EP'O=G'`, shows the other matches of a search.
  After `G`, every match of its target on the screen is marked.  The marks
  stay while `G` is repeated or the window moves.  The next other command,
  or the first character typed, removes them.

## History

[`docs/architecture.md`](docs/architecture.md) has five diagrams of the
internals: the package layers, how the lower layers call back up into the
editor, how a frame stores its text, how a keystroke becomes a command, and
how an interrupt reaches a command that is already running.

The port began as a direct translation of the Pascal and has since been
reworked towards idiomatic Go.  The plan for that work, and the record of what
was measured and deliberately not done, are archived in
[`docs/archive/`](docs/archive/): `MIGRATION.md` for the overall plan and
`ENCAPSULATION.md` for the global-variable work.  They explain why the code is
shaped as it is, and are worth reading before restructuring it further.
