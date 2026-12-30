# Indentation, file settings and .editorconfig

> **Archived.** This plan is complete and kept as a historical record, not a
> list of work. All four stages are done, on the branch `indentation`. The
> stages below say what was built; "What was decided on the way" has what the
> plan left open or got wrong. `SPECIFICATION.md` has the exact rules.

**Aim:** separate what the TAB key does, what new white space is made of, and what is done to the bytes of a file. `EP` is for how a frame behaves while you edit; a new command, `FF`, is for what is written to its file.

## Stage 1: indentation (frame)
- Option `T`, now called "Tab Key Inserts Space", means only "TAB inserts white space up to the next stop". It is on by default in screen mode.
- New parameter `EP'I=T'`, `I=S` or `I=A`: tabs, spaces or automatic (the default), with `$I` for new frames. TAB and auto-indent both obey it. `UI` always inserts a real tab.
- Automatic uses the nearest indented line above Dot, or else below, within a limit; then the language (tabs for `makefile`, `go`, `gomod`, `gdscript`); then spaces. The language must be found with highlighting off too.
- TAB goes to the frame's own stops. With tabs, it uses as many as fit (`-w`) and fills the rest with spaces.
- Saving no longer turns leading spaces into tabs, except with `-t`, in batch mode too. A script that adds spaces to a file indented with tabs leaves it mixed, unless it uses `UI`, `-t` or `-T`; `NEW-FEATURES.md` says so. `-t` and `-T` still convert the whole file, and set `I` to match.

## Stage 2: file settings
- Options at start-up and in `FE`, `FO` and `FGO`: `-e lf|crlf|cr`, `-z`/`-Z` (trim trailing blanks or not), `-n`/`-N` (final line break or not), beside `-U`, `-t` and `-T`.
- `FF` takes the same options for a file already open. With none, it shows each setting and where it came from, as `EP` does, and each display mentions the other.
- `FF` marks the frame as edited only if saving would write different bytes. If part of the file is unread, assume it would. `UU` does not undo it.
- The settings apply where files are written, so that the unread rest of a large file gets them too. After saving, the frame shows what was saved.

## Stage 3: .editorconfig
- Tab width belongs to the frame and its file, not the session.
- Follow the standard (0.17.2): search upwards to `root = true`, closest file wins, full patterns, `unset`. Its published tests are run, but for those of a command's options. The package `internal/editorconfig` is our own.
- To the frame, by its input file (or output file if none): `indent_style`, `indent_size`. To the output file, by its name: `end_of_line`, `trim_trailing_whitespace`, `insert_final_newline`, `charset` (`utf-8` and `latin1` only). To both: `tab_width` (2 to 8).
- Order: your own options, `EP` or `FF`; `.editorconfig`; the file as read; Ludwig's defaults.
- Opening a file never marks it as edited. With no settings, files are still kept byte for byte. `-E` ignores `.editorconfig` altogether, and so does batch mode, where a procedure is to do the same whatever is in the directories above.

## Stage 4: help in choosing
- TAB completes settings and values at the `EP` and `FF` prompts, with names and current values.
- A note beside the prompt says what has been typed means, such as `[Tab Key Inserts Space: Off, now On]`: the new value, and then the present one.
- `EP` ends with the line that would keep the current options, indentation and regular tab stops, for `~/.ludwigrc`. It has only what differs from how Ludwig starts without that file, and nothing that came from `.editorconfig`, `-t` or `-T`.

## What was decided on the way
- **Padding.** Only what indents a line follows the parameter `I`: the start of a line that RETURN, `SL` or word wrap makes, and the first text typed or pasted on a blank line past its end, which is where RETURN leaves Dot. Anything else that pads a line does so with spaces, so that a procedure writes what it says.
- **Automatic indentation** looks at up to 1,000 lines in each direction. A line indented by a single space says nothing, as in a block comment.
- **BACKSPACE** deletes the whole of a tab that two presses of TAB made, when tab stops are closer together than the tabs of the file. No alternative was simple enough to be worth it.
- **`-t` and `-T` set `I`** when given with `FI` as well as with `FE` and `FO`.
- **Files whose lines end with CR.** New lines get a CR if every line of the file has one. A file that has any LF or CRLF uses that instead, as it can have a stray CR.
- **Undo after saving.** Undoing edits that have been saved leaves the frame modified. It did not before.
- **The end of a file.** With `-N` the empty lines at the end are left out, or the file would lose one each time it was saved. With `-n` or `insert_final_newline = true`, a file that would hold only a line break is left empty.
- **The Go library for `.editorconfig`** finds the right properties, but it rejects a whole file for one line it does not understand, and expands ranges such as `{1..3000000}` into lists, which took 765 MB. So the package is our own.
- **TAB completion reads replies on its own.** It has to make sense of half-typed text, and change nothing, while the code that sets parameters changes them as it reads. Both use one list of the parameters, in `parameters.go`.

## How it was checked
- Each step had its own commit, with the specification, both help files and `NEW-FEATURES.md`. The unit, system, interactive and window tests passed, and the system tests, which are for the original editor's behaviour, did not change.
- Speed and memory, on files of 66 to 104 MB, are as they were before, or slightly better: 0.14, 0.31 and 0.16 seconds to load the plain file, the one with tabs and the one with trailing blanks, and 0.38, 0.81 and 0.43 to edit and save them, with a peak of 316 MB.

## Left for later
- An empty `~/.ludwigrc` gives "Syntax error" and a pause at start-up, as it did before this work.
- Marking a frame as modified is still written out as the same two lines in 33 places.
