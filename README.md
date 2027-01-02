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

For the most part this is a direct translation of the original, with a good
deal added, such as undo, syntax highlighting, Unicode and mouse support.
[`NEW-FEATURES.md`](NEW-FEATURES.md) lists everything that is new or different.

## Building

Ludwig needs only Go to build: no C compiler, and no C libraries.

The easiest way to build is by using `task`.  The build is a multi-stage build
that first converts the grammars and themes that are embedded into the output
binary.  The online help, `internal/help/*.md`, is embedded too, so it is always
available.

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
# Report changes to a package or file that no unit test notices
task mutation -- internal/pattern
# Build bin/ludwigkeys, which shows the key name UK takes for each key typed
task build-keys
# See Taskfile.yml for more
```

The release build will produce a `ludwig` executable which can be copied to
your preferred directory for local binaries, eg `/usr/local/bin`.

If you would prefer to use a different help file than the embedded
documentation, you can set the environment variables `LUD_HELPFILE` and
`LUD_NEWHELPFILE` to point to the locations of the old and new command help
files respectively.  They are in a small part of Markdown, which the comment at
the top of [`internal/help/ludwighlp.md`](internal/help/ludwighlp.md) describes.
Such a file is used alone, so one that starts as a copy of Ludwig's own help needs
the entries in [`internal/help/sharedhlp.md`](internal/help/sharedhlp.md) added to
it, which are the same for both command sets.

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

Once in the editor, typing `\h` will bring up the help information.  Use `\q` to quit
the editor.

`ludwig-gui`, built by `task build-gui`, is the same editor in a window of its
own on macOS and Linux.
[`NEW-FEATURES.md`](NEW-FEATURES.md#ludwig-in-a-window) describes it.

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
[`docs/design-notes.md`](docs/design-notes.md) does the same for what has been
added since.

## Planned work

What is left to do is in the
[GitHub issues](https://github.com/clstrfsck/ludwig-go/issues), labelled by kind and
by what holds them up:

| Label | Meaning |
|---|---|
| [`bug`](https://github.com/clstrfsck/ludwig-go/labels/bug) | Something that does not work as it should |
| [`feature`](https://github.com/clstrfsck/ludwig-go/labels/feature) | Something Ludwig cannot do at all now |
| [`enhancement`](https://github.com/clstrfsck/ludwig-go/labels/enhancement) | An improvement to something it already does |
| [`internals`](https://github.com/clstrfsck/ludwig-go/labels/internals) | An improvement to the architecture |
| [`tech-debt`](https://github.com/clstrfsck/ludwig-go/labels/tech-debt) | Cleanup that leaves behaviour unchanged: duplication, dead code, workarounds |
| [`needs-decision`](https://github.com/clstrfsck/ludwig-go/labels/needs-decision) | Cannot start until something is decided |
| [`deferred`](https://github.com/clstrfsck/ludwig-go/labels/deferred) | Waiting on something else, which the issue names |

Ideas that were turned down or put on hold are closed as not planned, with the reasons.
