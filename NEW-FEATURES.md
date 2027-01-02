# New features

This is what Ludwig in Go has that the
[Pascal version](https://github.com/cjbarter/ludwig) does not.  The commands
of the original are all still here, in both the old and the new command sets,
and the new commands have the same names in both.  The examples here use the
old command set, the default, in which `D`, `J`, `I` and `UK` are what the new
one calls `DC`, `AC`, `TI` and `KM`.

The built-in help (`\h`) and `man ./ludwig.1` describe how to use most of
these, and [`SPECIFICATION.md`](SPECIFICATION.md) gives the details.

- [At a glance](#at-a-glance)
- [Editing](#editing)
- [Searching and patterns](#searching-and-patterns)
- [Display](#display)
- [Syntax highlighting](#syntax-highlighting)
- [Mouse, paste and clipboard](#mouse-paste-and-clipboard)
- [Prompts](#prompts)
- [Keys](#keys)
- [Files and directories](#files-and-directories)
- [Unicode](#unicode)
- [Ludwig in a window](#ludwig-in-a-window)
- [Help](#help)
- [Building and installing](#building-and-installing)
- [Restored from older versions](#restored-from-older-versions)
- [Behaviour that differs](#behaviour-that-differs)

## At a glance

New commands:

| Command | What it does |
|---|---|
| `ES` | [Shows the status](#display) of the frame: its file, line, column and mode |
| `FD` | [Lists a directory](#browsing-directories), to open files from |
| `FF` | [Shows or sets how the file is saved](#how-files-are-saved) |
| `UB` | [Removes trailing blanks](#trailing-blanks) |
| `UI` | [Inserts a tab](#tabs) |
| `UM` | [Moves Dot](#moving-by-line-and-column) by line and column at once |
| `UT` | [Copies text](#mouse-paste-and-clipboard) to the terminal's clipboard |
| `UU` | [Undoes and redoes](#undo-and-redo) changes; it was "Not implemented" in the original |

New marks, for any command that takes a mark:

| Mark | Where it is |
|---|---|
| `@(` | On the bracket that opens the group ending just before Dot |
| `@)` | Just after the bracket that closes the group starting at Dot |

New editor parameters.  Options `B`, `F`, `G`, `H`, `T` and `V` are on to start with, and
`EP'O=(-B)'`, for example, turns one off:

| Parameter | What it does |
|---|---|
| `EP'O=A'` | Shows where [tabs](#tabs) are |
| `EP'O=B'` | Marks [matching brackets](#matching-brackets) |
| `EP'O=F'` | Finds the target of `G` [as it is typed](#searching-and-patterns) |
| `EP'O=G'` | Marks the [other matches](#searching-and-patterns) of a search |
| `EP'O=H'`, `EP'O=(-H)'` | Turns [syntax highlighting](#syntax-highlighting) on or off for the frame |
| `EP'I=T'`, `EP'I=S'`, `EP'I=A'` | Says what new [indentation](#tabs) is made of: tabs, spaces or, as at first, whichever the file has |
| `EP'O=L'` | Shows [line numbers](#display) |
| `EP'O=(-V)'` | Stops showing [trailing blanks](#trailing-blanks) |
| `EP'P=ON'`, `EP'P=OFF'` | Turns the [mouse](#mouse-paste-and-clipboard) on or off |
| `EP'O=T'` | Makes the TAB key [insert white space](#tabs) |
| `EP'T=Wn'` | Sets a tab stop every `n` columns |

`EP` on its own shows them all, and ends with the command to put in `~/.ludwigrc`
to keep the options, indentation and tab stops you have chosen, such as
`EP'$O=(-N,W),$I=T'`.

New command-line options:

| Option | What it does |
|---|---|
| `-C name` | Chooses the [theme](#themes); `-C list` lists them |
| `-h`, `-H` | Turns [syntax highlighting](#syntax-highlighting) on (the default) or off |
| `-L name` | Gives the language to highlight; `-L list` lists them |
| `-p`, `-P` | Turns the [mouse](#mouse-paste-and-clipboard) on (the default) or off |
| `-e lf`, `-e crlf`, `-e cr` | Sets the [line breaks](#how-files-are-saved) of files |
| `-z`, `-Z`, `-n`, `-N` | Sets how [lines and files end](#how-files-are-saved) |
| `-E` | Ignores [`.editorconfig`](#editorconfig) files |
| `-U` | Writes the output file as [UTF-8](#unicode) |
| `-w n` | Sets the [tab width](#tabs), from 2 to 8 |
| `-F font`, `-G size` | `ludwig-gui` only: the [window's](#ludwig-in-a-window) font and size |

## Editing

### Undo and redo

`UU` undoes the last step, `nUU` the last `n` and `>UU` all of them.  `-UU`,
`-nUU` and `<UU` redo them.  CTRL/_ undoes a step and CTRL/Y redoes one; most
terminals send CTRL/_ for CTRL and `/` too.  A step is a command line, a key's
command, a paste or a run of typed text.  Each frame has a history of its own,
which is cleared when `FP` or closing the file writes lines out.  `FS` keeps it,
and undoing past a save counts as an edit to save.  Marks and spans that a step
moved go back too, unless they have been set since.

### Matching brackets

- Option `B`, on by default, marks the bracket on the screen that matches
  the one at Dot, or the one just typed.
- The marks `@(` and `@)` are the two ends of a bracketed group, for any
  command that takes a mark.  With Dot on an opening bracket, `@)D` deletes
  the whole group, `@)SD'name'` makes it a span, and `@)J` jumps past its end;
  `@(J` then jumps back.  They work whether or not option `B` is set, and find
  a match anywhere in the frame.

### Moving by line and column

`UM/+2,5/` moves Dot down two lines, to column 5, and sets the Equals mark to
where Dot was, as a click does.  A number with a sign counts from Dot, and one
without is a line of the frame or a column.  As it is one jump, a command that
takes the Equals mark can follow: `UM/+3,1/ =D` deletes from Dot to the start of
the third line down.

### Procedures that fail

When a procedure run by a typed `EX`, `EN`, `FX` or `^` fails, a message says where,
such as `Stopped at line 3 of FIX: G/foo/`.  A failure that an exit handler deals with
says nothing.  `>EX/fix/` repeats until it fails, so its message shows whether it
ended where it should.

### Joining lines

With option `N` set, as it is by default, BACKSPACE at the start of a line in insert mode joins it
to the line before, as RETURN there splits it.

### Tabs

A tab in a file stays a tab.  It is drawn as spaces up to the next tab stop, and
Dot can move through its columns.  Edit the text before it and it gets narrower
or wider, so what you see is what is saved.

- `EP'O=A'` shows each tab by a `→` where it starts, to tell tabs from spaces.
- `UI` inserts a tab, and `3UI` inserts three.
- Option `T`, on by default, makes the TAB key insert white space up to the next
  tab stop in insert mode.  With `EP'O=(-T)'` TAB moves Dot there, as it used to.
- `EP'I=T'` has the TAB key insert tabs, as many as fit, and `EP'I=S'` spaces.
  At first it is `EP'I=A'`, automatic: whichever the nearest indented line has, or
  if there is none, what is usual for the language.  `EP` shows which that is.
  Auto-indent, option `I`, indents a new line in the same way.
- BACKSPACE just after a tab deletes the whole tab.
- `-w 4` puts the tab stops of files every four columns rather than eight, and
  the default stops for the TAB key too.  `EP'T=W4'` sets only the TAB key's.
  An [`.editorconfig`](#editorconfig) file can set both, for one file.
- Saving changes neither tabs nor spaces, unless you ask: `-T` writes every tab as
  spaces, and `-t` writes all indentation as tabs.  They set `EP'I=...'` to match.
- A command procedure that inserts spaces in a file indented with tabs leaves it
  with both.  Have it use `UI`, or give `-t` or `-T`.

### Lines you do not edit

A line you do not edit is saved exactly as it was read, with its own kind of
line break, or none if it is the last and had none.  The one exception is a line
of more than 32,000 characters, which is still split.

A form feed or vertical tab no longer ends a line.  It is a character like any
other, drawn as `␌` or `␋`, so line numbers agree with those of other programs.
A line with nothing else on it still separates paragraphs, and so does one of
other white space, such as no-break spaces.

### How files are saved

Options at start-up, or before the file name in `FE` and `FO`, change a whole
file as it is saved, whether or not its lines are edited:

- `-e lf`, `-e crlf` or `-e cr` gives every line that line break.
- `-z` takes the blanks off the ends of lines, and `-Z` keeps them.
- `-n` ends the file with a line break, unless there would be nothing else in it.
  `-N` ends it with none, so it leaves out any empty lines at the end.
- `-t`, `-T` and `-U` are for [tabs](#tabs) and [UTF-8](#unicode).

So `FE'-z -n notes.txt'` tidies `notes.txt` when you save it, and after `FS` the
frame shows it as it was saved.  A file you do not
edit is not written, so opening one changes nothing.

`FF` takes the same options for a file that is already open: `FF'-e lf'` changes
its line breaks when you save it.  That counts as an edit only if the saved file
would differ, and `UU` does not undo it.  `FF` with no options shows each setting
and where it came from.

### .editorconfig

Ludwig follows the `.editorconfig` files that many projects have, in the directory of
the file you open and those above it.  When you save it:

- `end_of_line`, `trim_trailing_whitespace` and `insert_final_newline` do what `-e`,
  `-z` or `-Z`, and `-n` or `-N` do [above](#how-files-are-saved).
- `charset` can be `utf-8` or `latin1`.  Other values are ignored.

And while you edit it:

- `indent_style` says whether new [indentation](#tabs) is tabs or spaces, as `EP'I=T'`
  and `EP'I=S'` do.
- `indent_size` sets the stops for the TAB key, as `EP'T=Wn'` does.
- `tab_width` is how wide a tab is, from 2 to 8, as `-w` is.

What you set yourself comes first, with options, `FF` or `EP`.  Opening a file still changes nothing,
and `FF` shows which settings came from `.editorconfig`.  `-E` ignores these files,
either at start-up or for one file, as in `FE'-E notes.txt'`.  Batch mode always does.

### Trailing blanks

Spaces and tabs at the end of a line are text like any other, and stay until you
delete them.  Commands that lay out text, such as `YF`, remove them from the
lines they work on, and wrapping leaves none behind.

`UB` removes them from the line, `nUB` from `n` lines, and `(<UB>UB)` from the
whole frame.

They are shown by a background colour or, without a theme, as `·` for a space and
`→` for a tab.  Those you have just typed are not until you do something else, so
they do not flicker as you type.  `EP'O=(-V)'` stops showing them in a frame.  To never show them, put
`EP'$O=(-V)'` in your initialization file.

## Searching and patterns

- Option `F`, on by default, finds the target of `G` as it is typed.  TAB
  goes to the next match and BACK-TAB to the one before.  At the end of the
  target BACKSPACE takes back the last key, TAB included.  RETURN accepts the match shown, and CTRL/C goes
  back to where Dot was.  `\G` and then TAB carries on the last search.
- Option `G`, on by default, marks every match on the screen of the
  target of `G`.  The marks stay while `G` is repeated or the window moves.
  The next other command, or the first character typed, removes them.  `R`'s
  matches are marked too, while it asks about each.
- Searches that ignore case, and pattern sets such as `A` and `P`, work on all
  of [Unicode](#unicode).
- Patterns can be far larger: up to 100,000 NFA and 10,000 DFA states, where
  the original allowed 200 and 255.  A literal of 200 characters, or 20
  alternatives, used to be too complex.

## Display

- [Syntax highlighting](#syntax-highlighting) in colour.
- Option `L`, set with `EP'O=L'`, numbers the lines in a gutter at the left of
  the window.
- `ES` shows the frame's file, Dot's line and column, whether there are unsaved
  edits, and the keyboard mode, in a message that the next key clears.  No key
  is bound to it, but `UK/function-2/ES/` binds one.
- A failed command rings the terminal's bell, so that the terminal's settings
  decide whether that is a sound, a flash or nothing.  The original flashed
  the screen.

## Syntax highlighting

Highlighting is on by default, and `-H` starts Ludwig with it off.
`EP'O=H'` and `EP'O=(-H)'` turn it on and off for the current frame, and with
`$O` for new frames as well.  More than 200 languages
are highlighted with
[TextMate grammars](https://macromates.com/manual/en/language_grammars), the
format VS Code uses, through
[textmate-go](https://github.com/eugenioenko/textmate-go).  A language with no
suitable grammar uses one converted, when Ludwig is built, from the syntax file
of the [micro text editor](https://micro-editor.github.io/).

The language is detected from the file's name and first lines.  `-L name` gives
it instead, and `ludwig -L list` lists the languages.  A frame of more than
2,000,000 characters is highlighted only if `-L` is given, as highlighting a
large file takes time.

### Themes

The colours come from
[TextMate themes](https://code.visualstudio.com/api/extension-guides/color-theme),
as VS Code uses them.  Those included are from the
[Shiki](https://github.com/shikijs/textmate-grammars-themes) project's
collection, along with Ludwig's own:

- `basic` and `simple`, in the terminal's palette colours
- `greenscreen`, in shades of green on black
- `oblivion`, in the colours of the Oblivion keycap set

[`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md) gives the licences of the
themes and the grammars.

Choose a theme with `-C name` or the `LUD_COLORSCHEME` environment variable;
`ludwig -C list` lists them.  Without one, Ludwig uses `catppuccin-mocha` on
terminals with 256 colours and `basic` on terminals with 8.  The names of
micro's colour schemes that a theme replaced, such as `solarized-tc` or
`one-dark`, still work.  A theme that gives a cursor colour colours the cursor
too, on terminals that allow it, until Ludwig stops.

Your own themes go in `~/.config/ludwig/themes`, or
`$XDG_CONFIG_HOME/ludwig/themes` if that is set, as `name.json` for `-C name`:

- A VS Code theme file can be copied there.
- One named after an included theme replaces it.
- One can build on another by `"include": "./other.json"`, or on an included
  theme, such as `"include": "dracula.json"`.

## Mouse, paste and clipboard

- **Mouse.** A click moves Dot, setting the Equals mark to where Dot was, and
  the wheel scrolls.  A drag selects text, from the Equals mark to Dot, so `=D`
  deletes it and `=UT` copies it.  Hold the drag at the top or bottom of the
  screen to scroll.  Backspace and Delete delete it too, and a paste replaces
  it.  Typing leaves the selected text alone, and stops it being shown as
  selected.  Dragging with the terminal's modifier key, Shift in most terminals
  and Option in iTerm2, still selects text for the terminal to copy.  `-P`, or
  `EP'P=OFF'` while editing, leaves the mouse to the terminal altogether.  The
  published Pascal source had a handler for clicks, but neither of its
  Makefiles enabled it.
- **Copy and paste with the mouse.** Right-click to copy what is selected, then
  right-click where it is to go.  In a terminal this pastes only what was copied
  in Ludwig, as few terminals let their clipboard be read.  Some keep the right
  button for a menu of their own: in iTerm2, turn on Settings > Pointer > "Right
  click reported to apps, does not open menu".
- **Paste.** Text pasted from the terminal is inserted as one block, just as it
  was copied, in every keyboard mode.  Auto-indent and auto-wrap do not alter
  it, and nothing in it runs as a command.  Tabs are kept, when copying too, so
  a table can go to and from a spreadsheet.
- **Copy.** `UT` copies text to the terminal's clipboard, using OSC 52, which
  works over ssh too if the terminal supports it.  It takes the same leading
  parameters as `D`, but deletes nothing: `>UT` copies to the end of the line,
  and `@1UT` copies from Dot to mark 1.

## Prompts

- A reply can be changed anywhere along it: the left and right arrows, HOME and END
  move the cursor, DELETE-CHAR deletes the character at it, and typing and
  pastes go in there.
- TAB completes the name of a span, frame, file, directory, key or help topic,
  and the language after `-L`.  TAB again goes through the matches, and
  BACK-TAB goes back.
- At the prompts of `EP` and `FF`, TAB completes settings and their values, which
  are shown with their names and what they are now.
- The names that match are shown beside the prompt as you type, spans and
  frames with the start of their text.  Where it matters, the prompt also says
  what the reply would do, such as `[New frame]`, `[Replaces this file]` or
  `[Tab Key Inserts Space: Off, now On]`.
- RETURN on a name that the command could not use says why, with the name most
  like it, and lets you correct it.  RETURN again uses it anyway.
- UP-ARROW and DOWN-ARROW go through earlier replies.
- A reply too long for the screen scrolls sideways with the cursor, rather than
  ending at the edge.

## Keys

- Keys that most terminals do not tell apart can be bound separately with `UK`,
  on a terminal that reports them: CTRL and Shift with a letter, SHIFT-RETURN,
  CONTROL-RETURN and CONTROL-TAB.  Until one is bound it acts as the plainer
  key.  Set `TCELL_KEYBOARD_PROTOCOL` to `legacy` if a terminal handles this
  badly.
- Function keys with CTRL, Shift or both have names of their own, such as
  CONTROL-FUNCTION-1.
- So do the arrows and editing keys, such as CONTROL-LEFT and SHIFT-PAGE-UP.
- A key can be bound directly to `I` or `O` with text, as in
  `UK/function-5/I"text"/`, and puts the text in.
- `ludwigkeys`, built by `task build-keys`, shows the name of each key typed.

## Files and directories

### Browsing directories

`FD` lists a directory in the frame `FILEDIR`, as does starting Ludwig with a
directory's name, as in `ludwig src/`.  With no name, `FD` lists the directory
of the current file.  Directories come before files.  In the listing:

| Key | What it does |
|---|---|
| RETURN | Edits the file at Dot, or lists the directory at Dot |
| BACKSPACE | Lists the parent directory |
| `n` | Starts a new file in the directory |
| `g` | Reads the directory again |
| `.` | Shows hidden files, or hides them again |

`ER` goes back to the listing from a file.

### Large files and long lines

- A frame reads in up to 100,000,000 characters of its file by default, and
  `EP'S=n'` or `-s` sets up to 1,000,000,000.  The original's default was
  500,000 and its most 1,000,000, beyond which a file had to be paged with
  `FP`.
- A line can be 32,000 characters long, where the original allowed 400.  Ludwig
  says so if it has to split a longer line.

### Saving work when the editor is killed

If the terminal goes away (SIGHUP), or Ludwig is told to terminate (SIGTERM) or
has an internal error, unsaved edits are kept in the files' temporary outputs,
named with `-lw` on the end, and the originals are left as they were.  Ludwig
lists the files kept, if it still has a terminal.

### Options and names in file commands

- A file name in `FI`, `FO`, `FE`, `FX`, `FGI` or `FGO` can contain spaces.
- `-U` can be given in the parameter of `FO`, `FE` and `FGO`, and `-L` in that
  of `FI` and `FE`, as in `FO/-U my file.txt/`.

## Unicode

The original kept only ASCII: it dropped the top bit of each character as it
read a file, and then any control characters.  Now:

- A file is read as UTF-8, or as Latin-1 if it is not UTF-8, and written back
  in the same encoding.  A Latin-1 file that gains a character Latin-1 lacks is
  written as UTF-8, and Ludwig says so.  `-U` always writes UTF-8.
- Control characters and invalid bytes are shown in reverse video and written
  back unchanged.
- Each column holds one character, whatever its size in bytes.  Wide
  characters, such as CJK and most emoji, and combining marks are drawn
  correctly.
- Every Unicode space separates words, so `YA` stops at the `km` of `10 km` even
  if the space is a no-break space.  `YF` does not break a line there, nor does
  auto-wrap unless there is nowhere else to break it.
- Changing case, searching without regard to case, and the character sets in
  patterns use Unicode's rules.

## Ludwig in a window

`ludwig-gui` is the same editor in a window of its own, on macOS and Linux,
rather than in a terminal.  `task build-gui` builds it.  It takes the same
options and the same commands, and every key reaches it, such as CTRL with
Shift and a letter, or CTRL with RETURN, whatever the terminal would do with
them.  Copy, cut and paste
with Cmd-C, Cmd-X and Cmd-V on a Mac, or with Ctrl-Shift elsewhere.

On Linux it needs an X11 display, OpenGL and glibc, and `xclip`, `xsel` or
`wl-clipboard` to use the clipboard.  `ludwig` needs none of them.

### Font, size and theme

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

### As an application

`task build-app` makes `bin/Ludwig.app`, to put in the Applications folder of a
Mac.  On Linux, `task install-desktop` installs `ludwig-gui` in `~/.local`, with
an entry in the applications menu.  Started from either without a file, it edits
the last file edited, as `ludwig` does.

Files dropped on the window each get a frame of their own in the one window, as
do those opened with Ludwig in the Finder, or dropped on its icon in the Dock,
on a Mac.  `ED` moves between frames.  A directory dropped on the window is
listed.

Closing the window asks whether to save any unsaved edits.  A window has no
shell to go back to or to lend, so `UP` and `US` (`OP` and `OS` in the new
command set) fail in one.

The icon is drawn in `packaging/icon.svg`; after changing it, run
`task build-icon`.

## Help

- The help is laid out to fit the screen, whatever its size, with headings,
  labels and names of keys in the theme's colours.
- Help that does not fit scrolls: a screenful with <kbd>Space</kbd> or
  <kbd>Page Down</kbd>, and back with <kbd>Backspace</kbd> or
  <kbd>Page Up</kbd>; a row with the up and down arrows; and to the start or the
  end with <kbd>Home</kbd> and <kbd>End</kbd>.  The prompt's row shows how far
  through it the screen is, as a percentage.
- The help files are in a small part of Markdown.  `LUD_HELPFILE` and
  `LUD_NEWHELPFILE` name others to use instead; the indexed `.idx` files that
  they used to name no longer work.

## Building and installing

- Ludwig is a single executable that needs no other files.  The help for both
  command sets, the grammars and the themes are embedded in it.
- It needs only Go to build: no C compiler, and no C libraries such as ncurses.
- `ludwig -u`, or `-?`, describes each option.

## Restored from older versions

An older Unix version of Ludwig had these, but the published Pascal source had
lost them:

- The interrupt key (normally CTRL/C) works.  It stops a command that would
  otherwise run for ever, and abandons a prompt.  In the published source the
  ncurses screen code never caught the interrupt, so the only way out of a
  runaway command was to kill the editor.
- The `US` command (`OS` in the new command set) runs an interactive shell,
  `$SHELL` or `/bin/sh`, and returns to the editor when it exits.  In the
  published source it was a stub.

## Behaviour that differs

A few things that worked one way in the Pascal version work another way here:

- Options `I`, `N` and `T` are on by default, except in batch mode.  In insert mode
  RETURN splits the line, and starts the new one under the indentation of the old,
  and TAB inserts white space.  `I` and `N` also change what `ZC` and `SL` do in a command procedure.  To have every
  option as it was, put `EP'$O=(-B,-F,-G,-I,-N,-T,-V)'` in your initialization
  file.
- Tabs are kept when a file is edited.  The Pascal version turned them all into
  spaces, and wrote back only indentation as tabs, with `-t`.  What you type
  is indented with tabs in a file that is, but the spaces that a command procedure
  inserts stay spaces, unless `-t` is given.
- Blanks at the end of a line are kept.  The Pascal version removed them from
  every line it read or changed, so `>J` and `EOL` now find the end of the
  blanks, and deleting the last word of a line leaves the space before it.
- A file with CRLF line breaks reads as the lines it has, and keeps its CRLFs
  when it is edited.  The Pascal version added an empty line after each line,
  and wrote LFs.
- Saving a file through a symbolic link changes the file it leads to, and keeps
  the link.
- `YJ` widens the gap before a last word of one character, as it does the
  others.  The Pascal version left it as it was.
- `YF` indents a line of one character to the left margin, as it does longer
  lines.  The Pascal version could leave it where it was.
- `YF` splits a line after a word that ends at the left margin or before it, such
  as a first word of one letter, if the next word starts past the margin and does
  not fit.  The Pascal version failed, and left the line too long.
- Auto-wrap splits a line in the same places as `YF`, so a word typed after a first
  word of one letter moves whole to the next line.  The Pascal version broke it in
  two at the right margin, as happens here only if auto-indent would leave the word
  no further left.
- `-BR` stops at the start of a line, unless the set has a space in it.  The
  Pascal version went past the end of the line above, and did not move at all if
  every character back to the start of the frame was in the set.
- `"` and `'` with a negative count copy only the characters that the other line
  has.  The Pascal version put blanks where Dot was past its end.
- A command that changes nothing, such as `0D`, or `D` past the end of a line, does
  not mark the frame as modified, so the file is not written again.  The Pascal
  version marked it.
- `>YD` in the last paragraph deletes to the end of the frame and adds no empty
  line there.  The Pascal version added one, or if the deletion started in
  column 1, said that it could not split the null line.
- In the new command set, `DP`, `0AP` and `-AP` with Dot in the indentation of a
  paragraph's first line start from that paragraph, and `@1AP` and `@1DP` treat
  a mark there in the same way.  The Pascal version started from the one before
  it, so `DP` deleted the paragraph above.
- The file commands take one file name.  The Pascal version split the parameter
  at spaces, so `FE` also accepted an input and an output name.
- `Q` asks before it loses edits in frame LUDWIG, or in any frame that has had a
  file.  The Pascal version asked only if the frame still had its input file.
- The pattern set `P` is Unicode's punctuation.  It now also matches
  ``#%&*-/@[\]_{}``, and no longer matches the backquote.
- `UK` uses different names for some keys.  Section 6 of the built-in help lists
  them.
- There is no hardcopy mode, for terminals that print on paper.
