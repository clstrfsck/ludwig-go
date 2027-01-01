# Ludwig Editor Specification

## 1. Overview

Ludwig is a screen-oriented text editor originally developed at the University of Adelaide
in Pascal (1979-1987). It supports two operating modes: interactive screen editing and
batch (non-interactive) mode. Ludwig features a powerful
command language with pattern matching, macro capabilities, and multi-frame editing.

## 2. Operating Modes

### 2.1 Screen Mode

Full-screen interactive editing. The terminal displays a window onto the text being edited.
Typed characters are inserted or overtyped at the cursor position (Dot). Commands are
entered by typing the command introducer character (default `\`) followed by the command
sequence. The display is updated in real time.

Text pasted into a terminal that marks pastes (bracketed paste, which Ludwig turns on)
is inserted at Dot as it was copied, in every keyboard mode, overtype and command
included. Its line breaks split the line whatever the N option, and auto-indent and
auto-wrap do not apply. Tabs stay tabs, each reaching to the next tab stop of the file
(11.5). Nothing in a paste runs as a command, and the interrupt and suspend characters in it
are text. Dot is left after the paste and the Equals mark at its start, and the paste is
reported: `Pasted 3 lines (40 characters).`, counting the lines and characters as
copied, a tab as one character. If a line would become too long, nothing is inserted. A
paste once a command has begun, before the command ends, is typed into the command as if typed. At a prompt, a paste gives only
its first line; the rest is dropped. A reply too long for the rest of its row scrolls
sideways, and ends only at RETURN. TAB completes a reply (2.4). A paste that pauses for
two seconds is taken to have ended, so that a lost end, or a start typed rather than pasted, cannot leave
every later key gathered into it; it is reported as
`Paste stalled after 3 lines (40 characters).`, since what followed was read as keys. Text
goes the other way, from a frame to the terminal's clipboard, with `UT` (8.11).

The terminal reports the mouse unless `-P` or `EP'P=OFF'` turns it off (5.6). Only
the buttons, the wheel and motion while a button is down are asked for. Dragging with the
terminal's modifier key held, Shift in most terminals and Option in iTerm2, still selects
text for the terminal to copy. Such a selection copies what is drawn, so it includes the
line-number gutter when option `L` is on, and tabs come as the spaces they are drawn as.
Each click, step of a drag or step of the wheel is the key `MOUSE`, bound by default to the mouse command
and rebindable with `UK`; the command takes no leading parameter and acts only in screen
mode:

- A click of the primary button, let go in the cell it was pressed in, moves Dot to the character clicked,
  in any keyboard mode, or to that column past the end of a line. It allows for the
  line-number gutter, where a click gives column 1, a window scrolled right, and wide and
  combining characters. The Equals mark is set to where Dot was, as by a jump, so `=D` or
  `=SD'name'` acts on the text between. A click on or below the null line beeps and
  leaves Dot alone; one outside the window, such as on a message row or right of a window
  narrower than the screen, does nothing. A click while typing ends the typed text first.
- A drag with the primary button selects text. The Equals mark is set to where the button
  was pressed and Dot follows the mouse, so commands that take the Equals mark act on the
  selection: `=D` deletes it, `=UT` copies it, `=*U` puts it in upper case and
  `=SD'name'` makes a span of it. It is marked as option `B` marks a bracket (5.2), with a
  blank marked after each line whose end is in it. A drag keeps to the text: past the end
  of a line it gives the end of that line, and below the last line the end of that. One
  that starts outside the window does nothing.
  While a selection is shown Dot can be in the window's top and bottom margins (5.3), so
  that the text does not move under the mouse. A drag held on the screen's first or last
  row, or in a window of its own (2.2) beyond it, scrolls the text a line at a time after a
  short pause, and selects it, until the mouse is moved away or let go.
  Any other command, a click or the first character typed stops the selection being
  shown, as does the wheel if it moves Dot; it does not change the text, so what is typed
  goes in at Dot.
- A click of the secondary button, usually the right, copies the selection to the
  clipboard, however long it is, and stops it being shown. If nothing is selected it
  pastes instead, at the character clicked, or on a new line at the end of the frame if
  that is below the text. The paste is inserted as any other is; Dot is left after it, and
  the Equals mark is set to where Dot was, as by a click. So the mouse alone can copy and
  paste. Most terminals do not let their clipboard be read, so in a terminal what is
  pasted is the text last copied by this Ludwig, with the mouse or `UT`; the terminal's
  own paste brings in any other. In a window of its own (2.2) it is what is on the
  system's clipboard. It fails if there is nothing to paste, or the frame is read-only.
- While a selection is shown, a key bound to `D` or `ZZ` (`KX` in the new commands), as
  Backspace and Delete are by default, deletes it as `=D` does, so that its text is kept in
  frame OOPS. A character typed as a command does not. A paste replaces the selection, and
  one undo takes back both; if it would make a line too long, the selection is left as it
  was.
- A step of the wheel scrolls the window one line. Dot stays where it is unless it
  would leave the window or come within its top or bottom margin (5.3), when it moves to
  the nearest line that does not, in the same column.
- At a prompt, a yes-or-no question, in the help pager, or in a command being typed, the
  mouse does nothing.

A command that fails in screen mode rings the terminal's bell (BEL). The terminal's
settings decide whether that is a sound, a flash or nothing. The Pascal editor flashed
the screen instead, which is not seen on a screen drawn in explicit colours, as one with
syntax highlighting is.

Ludwig runs in screen mode when both standard input and standard output are terminals.
The terminal type (`TERM`) must be one that can position the cursor; if it is unset,
unknown, or cannot position the cursor (`dumb`, for example), Ludwig says why, discards
the output file, and exits with a failure status.

### 2.2 In a Window

`ludwig-gui` is the editor in screen mode in a window of its own, which shows the same
grid of characters that a terminal would. It runs on macOS and Linux. It differs from
the editor in a terminal only as follows.

- It does not use standard input or output, and has no batch mode. If it cannot open a
  window, it says why, discards the output file, and exits with a failure status.
- The font and its size, the size of the window and the theme are settings (14.2), which
  the options `-F`, `-G` and `-C` override. Themes are always drawn in their exact
  colours. What the font lacks is drawn from the built-in Go Mono or a font of the
  system's.
- Its title is the name of the file in the frame on the screen, after a `•` if the frame
  has unsaved edits. On a Mac the close button then has a dot in it.
- A narrow blank margin at the left, right and bottom keeps the text clear of a Mac
  window's rounded corners. A click there is taken to be in the nearest cell.
- The window can be resized, as a terminal can, to no less than 20 columns by 5 lines.
- Every key is told apart (12.1). On a Mac, Option with a character key types a character
  rather than acting as Alt. Keys pressed with Command, or the Windows key elsewhere, are
  not given to the editor.
- Cmd-V on a Mac, and Ctrl-Shift-V elsewhere, pastes from the system's clipboard, as a
  paste in a terminal that marks pastes does. `UT` puts text on that clipboard.
- With C in place of V, those keys copy the selection (2.1) to the clipboard, however long
  it is, and leave it selected. With X they cut it: it is copied, then deleted as by `=D`.
  They fail if nothing is selected, and do nothing at a prompt. So CONTROL-SHIFT-C, -V and
  -X can be bound only on a Mac, and only CONTROL-C interrupts elsewhere.
- As a macOS application it works in the directory of the shell that starts it, or in
  the home directory if the Dock or Finder does.
- Files dropped on the window are edited in it, as are those that the Finder opens with
  the macOS application or that are dropped on its icon in the Dock. A file goes in the current frame if that is empty and
  has no file, and otherwise in a new frame named after it, in capitals, and numbered if
  the name is taken. One already being edited is shown instead, and a directory is listed, as by FD. A prompt or a command
  being typed is abandoned first, as is the question about unsaved edits below, and a
  command that is running is left to finish. If the application is started to open files,
  it does not edit the last file edited.
- There is no shell to go back to, so UP fails, and none can be run, so US says so and
  fails. There is no bell.

Asking for the window to be closed, or for the program to quit, as the Dock and logging
out do on a Mac, acts as Q does, but first asks about unsaved edits:

- Edits in frames with an output file can be saved, as FS saves them, discarded, or kept
  by cancelling: `Save changes to f.txt? S(ave),D(iscard),C(ancel)`. One question covers
  every such file. If one cannot be saved, the window stays open.
- A modified frame with no output file is shown, and asked about by itself, before that.
  Its edits can only be discarded or kept. This includes a frame with no file at all,
  unless it is empty, though Q does not ask about one.
- Escape and the interrupt character cancel. A prompt or a command being typed is
  abandoned to ask. A command that is running is left to finish, unless the window is
  closed again, which interrupts it.

### 2.3 Batch Mode

Non-interactive mode, used when standard input or standard output is not a terminal.
Commands are read from standard input, and from spans or files, and
executed without user interaction. Interactive commands (H, UP, US, UC, ?) are not
available.

### 2.4 Help with Replies

In screen mode, TAB completes the reply to a prompt for a span, a frame, a file, a
directory, a key's name, a help topic or the settings of EP (5) and FF (8.7):

- It completes as far as all the names that match agree, and beeps if more than one still
  matches. TAB again then goes to each match in turn, and BACK-TAB goes back through
  them. Typing anything else keeps the match shown. It beeps too if nothing matches.
- A prompt for a span offers frames as well, since a frame can be used as a span. A
  prompt inside `$...$` asks for a span whatever its command, so `G/$&Name: &$/`
  completes span names. One inside `&...&` or `?...?` is not completed.
- A file name is completed one directory at a time, with `/` added to a directory's name.
  What was typed before, options, `~` and relative directories included, is kept as it is.
- Names that start with `.` are offered only once a `.` is typed, and backups (`~`) and
  unfinished output (`-lw`) only if nothing else matches. Names that could not be typed as
  they are at that place, such as one that starts with `-` where an option could be, are
  not offered.
- FD offers only directories, and takes a leading `-` as part of a name, as it has no
  options.
- The value of `-L`, for FI and FE, is completed as the name of a language.
- SD offers only spans, and ED and EK only frames, EK leaving out the editor's own.
- EP and FF are offered settings and then their values, one at a time, so TAB after
  `O=(T,-` goes through the options that could be turned off. After `$` the values shown
  are those of new frames. A setting whose value is a number or a pair is completed only as
  far as the `=`. For C the names of keys are offered.

At any other prompt TAB beeps.

The names that match are shown as the reply is typed, in the row below the prompt, or
above it if the prompt is at the bottom of the screen. What the row held is put back when
the reply ends.

- Spans and frames are shown with the start of their text, if there is room for that.
  Where both are offered, spans come first, headed `Spans:`, then frames, headed
  `Frames:`, and TAB goes through them in that order. If the names do not all fit, `+N`
  says how many more there are.
- While TAB goes through the matches they stay shown, with the current one in bold.
- Settings are shown with their names and current values, as in
  `T Tab Key Inserts Space: On`. If they do not all fit, the rest are counted by `+N`
  until one is chosen, and then only what would be typed is shown.
- Below the EP and FF displays the row is first left for a message about the last reply.
- What the command would do with the reply as it stands comes first, where that matters:
  `[New span]`, `[Redefines this span]` or `[Replaces its text]` for SD and SA,
  `[New frame]` or `[Existing frame]` for ED, `[New file]` or `[Replaces this file]`
  for FO and FGO. Where a name must exist, `[No match]` says that none starts so. For EP
  and FF it is what the last setting typed means and what it is now, as in
  `[Tab Key Inserts Space: Off, now On]`, with `new frames too` after `$`, or what is
  wrong with a number. Nothing is changed until RETURN.
- Files in the current directory are shown at once. Those in another are shown only once
  TAB has read it, since that can be slow, and then as more is typed, without reading it
  again.

RETURN on a reply that the command could not use beeps and says why beside the reply,
with the name most like it if there is one, as in
`Span   :haeder  No such span (HEADER?); RETURN again to use it`. The reply can then be
changed, or RETURN takes it as it is, and the command fails as it would in a command
procedure. What is asked about:

- A span or frame that does not exist, for SC, ST, SJ, SR, EX, EN, `-SD`, EK and
  `$...$`. Also a frame's name for SD and `-SD`, a span's for ED, and one of the
  editor's own frames for EK.
- A file that does not exist, is a directory or cannot be read, for FI, FE, FX and FGI;
  or that cannot be written, or whose directory does not exist, for FO and FGO.
- A directory that does not exist or cannot be read, or is a file, for FD.
- A key name that UK does not know, before it asks for the command.
- A topic that is not in the help file, for H.

An empty reply is not asked about, nor is one in delimiters of its own, such as `$name$`.

UP-ARROW brings back earlier replies, the latest first, to be changed or used again, and
DOWN-ARROW goes forward through them to what had been typed. Prompts for spans share
their replies whatever the command, as do those for frames and those for files; any other
prompt has its own, so `Get    :` recalls only what G was given. The latest 100 of each
are kept until the editor ends.

If EP's `New Values:` are refused, the reply is left to be corrected. DOWN-ARROW clears
it, and RETURN then leaves EP.

## 3. Core Data Model

### 3.1 Data Structure Hierarchy

The underlying editor data structure is a doubly-linked list of lines, also held
in order by a tree that counts them.

```text
Frame
  ├─ Index (tree of nodes counting the lines under them)
  │    └─ Bottom node* (up to 64 lines each, in order)
  └─ Line* (doubly-linked list)
       ├─ Str (text content)
       └─ Mark* (list of attached marks)
```

### 3.2 Frames

A frame is an independent editing buffer. Each frame contains:

- Its lines, held in a line index (3.3)
- A cursor position called **Dot** (a mark)
- Named marks (1-9 user marks, plus Equals and Modified)
- Tab stops, margins, indentation and option flags
- Optional input and output file associations
- Default search/replace patterns and trailing parameters
- A space, which decides how much of its input file is read in (default 100,000,000
  characters, max 1,000,000,000)

**Special frames:**

| Frame | Purpose |
| ----- | ------- |
| LUDWIG | Default editing frame |
| COMMAND | Holds command procedures during execution (FX, ^, EX) |
| OOPS | Accumulates all deleted text |
| HEAP | Scratch storage used by SA (Span Assign) and UK (Key Mapping) |
| FILEDIR | Lists a directory; created by the first FD, and read-only |

Special frames, other than LUDWIG, cannot be killed with EK.

**Read-only frames.** A frame can be read-only, though FILEDIR is the only one that is, as
no command makes a frame so. The editor can change such a frame, but the user cannot:

- Text typed or pasted into it is refused, as is any command that would change its text or
  give it a file, with the message `Frame FILEDIR is read-only.` The command fails, before
  it prompts for anything, and leaves the frame, its marks and OOPS as they were.
- Commands run in another frame cannot change it either. `SC` can copy a span out of it,
  but `ST` cannot move one out, nor `SA` replace its text. A syntax error in a span
  executed there is shown as a message, not inserted beside the error.
- RETURN moves down a line, but is refused where it would add or split one. In FILEDIR it
  has a meaning of its own (see FD).
- Dot can be moved, and marks and spans set.

### 3.3 Line Index

A frame's index is a tree whose bottom nodes hold up to 64 of its lines each, in order,
and whose other nodes hold up to 64 children. Every node counts the lines under it. A
line's number is its place in its bottom node plus the counts before it at each level
above, and the line with a number is found by going down the tree by counts, both in time
that grows with the depth of the tree, four levels for 2,500,000 lines. An insert or delete
changes only the nodes on its path, and the bottom nodes either side of a deleted run merge
if their lines fit in one.

### 3.4 Lines

A line is a single text line, doubly-linked within its group. Each line contains:

- A `Str` holding the text content (space-padded)
- A `Used` field indicating the last non-space column
- A list of marks attached to this line
- A screen row number (for display tracking)

The last line in a frame is always a **null line** (the end-of-page marker), displayed as
`<End of File>` of `<End of Page>` depending on how much of the file has been loaded.
It has no `Str` (nil).

### 3.5 Str (Text Storage)

A variable-size array of characters with **1-based indexing**; a column is one
character, whatever its encoding. A line that an edit lengthens gets more room than it
needs, which it gives back when a command ends with Dot on another line. Unused positions
are space-padded. Maximum line length is **32000 characters**.

### 3.6 Marks

A mark is a (line, column) pair. Both values are 1-based. Marks are attached to lines and
auto-adjust when text is inserted or deleted:

- Text inserted before a mark shifts it right
- Text deleted around a mark moves it to the deletion boundary
- Marks on deleted lines attach to the first character after the deletion

**Mark types:**

| Mark | Reference | Purpose |
| ---- | --------- | ------- |
| 1-9 | `@1`..`@9` | User-defined marks, set with M command |
| Equals (0) | `=` | Set automatically to pre-command Dot position or search result boundary |
| Modified (10) | `%` | Set to the point of the last text modification |
| Opening bracket | `@(` | With Dot just after a closing bracket, on the opening bracket that matches it |
| Closing bracket | `@)` | With Dot on an opening bracket, just after the closing bracket that matches it |

The bracket marks are not held in the frame: each is worked out from Dot as a command
that uses it starts, and removed when the command ends. They cannot be set with `M`. Each is one end of the bracketed group,
so the text from Dot to either is the whole group, both brackets included, and `@)J`
from an opening bracket and then `@(J` return Dot to it. Brackets are matched as option
`B` matches them (5.2), but the whole frame is searched, not only the lines on the screen,
whether or not option `B` is on, and an interrupt stops the search. A command using a
bracket mark fails with "Mark not defined." when Dot is by no such bracket or the bracket
has no match. Line commands such as `@)K` and `@)A` work on lines, as with any mark.

### 3.7 Spans

A span is a named text region bounded by two marks. Spans are:

- Independent of their boundary characters (contracting if text is deleted)
- Ordered alphabetically in a global linked list
- Optionally associated with compiled command code
- Named with strings up to 31 characters (case-insensitive, stored uppercase)
- Not allowed to share names with frames

Span contents can be executed as command procedures (EX, EN commands).

## 4. Text Model

### 4.1 Coordinate System

All positions are **1-based**:

- Columns: 1 to 32000 (MaxStrLen)
- Lines: numbered sequentially from the first group

### 4.2 End-of-Line

Lines have a `Used` length. Positions beyond `Used` are implicitly spaces. The
"end of line" position is at column `Used + 1`.

Blanks at the end of a line, spaces and tabs, are text like any other, and count towards
`Used`. Only an edit that deletes them removes them, or UB (8.11), or a word-processing
command that lays out the line (8.10). The Pascal editor removed them from every line as it was read or
changed.

### 4.3 End-of-Page / End-of-File

The last line in every frame is a null line (no text content). This serves as both the
end-of-page and end-of-file marker. Commands cannot operate on or past this null line.

### 4.4 Text Modification

When text is modified in a frame:

- The `TextModified` flag is set
- The Modified mark is updated to the modification point
- The frame's `SpaceLeft` is adjusted
- The change is recorded in the frame's history, so that `UU` can undo it

### 4.5 History

Each frame other than OOPS, COMMAND, HEAP and FILEDIR keeps a history of the changes
made to its text, a step at a time. A step is one top-level command: a command
line, a key's command or span, or a paste. A run of typed text is one step too,
across word wraps, ended by any command, such as RETURN or a cursor key.

Undoing a step puts back the frame's text as it was before the step, with Dot,
the Modified mark and the `TextModified` flag. Other marks moved by the step
stay where it left them. Steps undone can be redone until the frame's text is
changed again. FS keeps the history, and undoing or redoing away from the text that
was saved leaves the frame modified, until undo or redo comes back to it. If the frame
had no Modified mark then, the mark is put at Dot.

The history is cleared when lines are written out to the frame's file, by
paging or closing the output, since the line numbers it holds no longer apply.
Reading more of the input file in at the end keeps it. A history holds at most
as much as the frame's space (`EP $S`), counting the text its changes replaced
and 100 for each change, and drops its oldest steps to stay within it. A step
that alone holds more cannot be undone, and leaves nothing before it to undo; in screen
mode Ludwig then says "Change too large to undo."

## 5. Editor Parameters

Controlled via the EP command. Parameters can be set for the current frame or as defaults
for new frames (using `$` prefix).

In screen mode the EP display ends with the command that would have every frame start with
the options, indentation and tab stops of this one, for `~/.ludwigrc`, as in
`EP'$O=(-N,W),$I=T,$T=W4'`. It holds only what differs from how Ludwig starts without that
file, so it replaces any command already there for these, and nothing is shown if none do.
It leaves out indentation and tab stops that came from an `.editorconfig` file (11.8), or
from `-t` or `-T` (11.5), and tab stops that are not regular.

### 5.1 Keyboard Mode (K)

| Value | Mode | Behavior |
| ----- | ---- | -------- |
| I | Insert | Typed characters are inserted before Dot |
| O | Overtype | Typed characters replace existing characters |
| C | Command | All keystrokes interpreted as commands (no introducer needed) |

### 5.2 Options (O)

| Flag | Option | Default | Description |
| ---- | ------ | ------- | ----------- |
| I | Auto-indent | On | New lines start where the text of the line before does. What they are indented with is as the I parameter says (5.5) |
| W | Auto-wrap | Off | Text wraps at right margin during insert |
| T | Tab key inserts space | On | In insert mode the TAB key inserts white space up to the next tab stop (5.4), rather than moving Dot. What it inserts is as the I parameter says (5.5) |
| V | View trailing blanks | On | The blanks at the end of each line are drawn on a background mixed from the theme's background and its colour for errors. Without a theme, or with one in the terminal's palette colours, a space is drawn as `·` and a tab as `→`. Blanks are not marked as they are typed, nor as TAB inserts them, until Dot moves or a command other than BACKSPACE is given |
| A | Arrows for tabs | Off | Each tab is shown by a `→` in its first column, in the colour of the line numbers, or that of a match, a selection or the blanks at the end of a line that it is among. It does not mark spaces, so that the two can be told apart |
| N | Newline | On | Return/ZC in insert mode splits line (like SL) |
| L | Line numbers | Off | Each line's number is shown in a gutter at the left of the window |
| B | Matching brackets | On | The opening bracket that matches a closing bracket just before Dot is marked, as is the closing bracket that matches an opening bracket at Dot, so typing a closing bracket marks its partner, and Dot between `)` and `(` marks two. A marked bracket keeps its colour on a background mixed four parts of it to six of the usual background; without a theme, or with one in the terminal's palette colours, it is drawn in reverse video. Parentheses, square brackets and braces each match only their own kind, skipping nested pairs, whether or not they are in strings or comments. Only the lines on the screen are searched, so a match off the screen is not shown |
| G | Search matches | On | After `G`, every match of its target on the screen is marked, as option `B` marks a bracket. The marks appear as `G` starts to search, so the "This one?" prompt shows them too. They stay while `G` is repeated. They also stay while the `W` commands or the mouse move the window or Dot, so the other matches can be looked over. Any other command, the first character typed or a failed `G` removes them. Only the lines drawn are searched, one scan each. `R`'s matches are marked in the same way while it asks "Replace this one?". Nothing is marked in batch mode |
| F | Find as typed | On | `G` finds its target as it is typed at its prompt (8.3) |
| H | Syntax highlighting | On, unless Ludwig is started with `-H` or the terminal has fewer than 8 colours | The frame's text is highlighted (11.2, 14) |

These are the defaults in screen mode. In batch mode every option starts off, as all of
them did in the Pascal editor, so existing procedures run as they did there. In screen mode
a procedure that uses ZC or SL may first need to turn `N` and `I` off.

`EP'O=I'` turns auto-indent on and `EP'O=(-I)'` turns it off. `EP'O=S'` shows the current
frame's options, and `EP'$O=S'` those that new frames start with.

Turning `H` on chooses the frame's language as reading its file does, and turning it off
leaves the text plain. After `-H`, the first `O=H` loads the theme, whose background then
fills the screen and stays if `H` is turned off again; an unknown theme is reported then.
`O=H` is refused, and `H` left off, if the terminal has fewer than 8 colours or the frame is
too large to highlight (11.2). A directory listing keeps its colours either way. In batch
mode `H` is off by default and has no effect.

### 5.3 Margins

- **Left margin** (M): Default 1. Affects where Return/ZC places Dot.
- **Right margin** (M): Default terminal width. Affects wrap behavior.
- **Top margin** (V): Default 0. Defines top scroll boundary.
- **Bottom margin** (V): Default 0. Defines bottom scroll boundary.

Syntax: `EP'M=(left,right)'`, `EP'V=(top,bottom)'`

### 5.4 Tab Stops

Default tab stops at columns 1, 9, 17, 25, ... (every 8 columns).

Tab options via EP:

- `T=D`: Reset to default tabs
- `T=S`: Set tab at current column
- `T=C`: Clear tab at current column
- `T=Wn`: Set uniform tabs every n columns
- `T=(c1,c2,...)`: Set explicit tab columns
- `T=T`: Template from current line (tab at the start of each word)
- `T=I`: Insert a ruler line showing current tab stops
- `T=R`: Set tabs from a ruler line (L marks left margin, R marks right margin)

These stops are where `ZT` and `ZB` move Dot, along with the margins, and where the TAB key
inserts white space to under option `T` (5.2), without the margins. The tabs in the text
reach to the tab stops of the file instead, which `-w` or an `.editorconfig` file sets (11.5).

### 5.5 Indentation (I)

What new indentation is made of:

- `I=T`: Tabs, as many as fit (11.5), and then spaces
- `I=S`: Spaces
- `I=A`: Automatic, the default: as the text already is

An `.editorconfig` file can set it for a frame where EP has not (11.8).

Automatic is decided each time from the nearest indented line, looking from the line in
question up, and then down, at most 1000 lines each way. It means tabs if there is a tab
among the blanks that line starts with. A line of nothing but blanks is not counted, nor is
one indented with a single space, as the lines of a block comment often are. If there is no
such line it depends on the language of the frame's file (11.2), which need not be
highlighted: tabs for `makefile`, `go`, `gomod` and `gdscript`, and spaces for the rest.

It is what these are made of:

- The indentation of a line that `SL`, RETURN or auto-wrap starts, with auto-indent on
  (5.2).
- The blanks before the first text typed or pasted on a blank line, with Dot beyond its end
  and auto-indent on. RETURN at the end of a line leaves Dot there, on an empty line.
- What the TAB key inserts under option `T`, below.

Any other blanks that a command puts in are spaces: those that pad a line when a command
such as `I` puts text beyond its end, whether typed or in a command procedure, those before
the left margin when auto-indent is off, and those of the word-processing commands (8.10).

The TAB key obeys this under option `T` (5.2), after text as well as before it. With Dot
beyond the end of the line, that includes the gap between the end and Dot. When there
are only blanks before Dot, its tabs take in the spaces since the last tab stop of files. So
with stops 4 columns apart, and tabs that take 8, TAB pressed twice makes one tab.
BACKSPACE then deletes all of that tab, as it does any other (8.1), while `UU` takes back
only the second TAB. `UI` (8.11) always inserts a tab.

The options `-t` and `-T` set this parameter for the frame whose file they are given for
(11.5).

The EP display shows what automatic comes to at Dot, as in `Automatic (tabs)`.

### 5.6 Other Parameters

- **H** (Height): Screen display height (1 to terminal height)
- **W** (Width): Screen display width (10 to terminal width)
- **C** (Command introducer): Character that enters command mode (default `\`)
- **S** (Space): How much of its input file the frame reads in, in characters (default
  100,000,000, set at start-up by `-s`; EP sets at most 1,000,000,000)
- **P** (Pointer): `ON` or `OFF`, whether the terminal reports the mouse (2.1). It is
  one setting for the whole editor, not a frame, as the terminal has one; it is on by
  default, `-P` starts with it off, and only screen mode tells the terminal

## 6. Leading Parameters

Leading parameters modify how commands operate. They appear before the command letter.

| Syntax | Type | Meaning |
| ------ | ---- | ------- |
| *(none)* | None | Default behavior, typically count=1 |
| `+` | Plus | Forward, count=1 |
| `N` or `+N` | Positive integer | Forward/repeat N times |
| `-` | Minus | Backward, count=1 |
| `-N` | Negative integer | Backward/repeat N times |
| `>` or `.` | Positive indefinite | To end of range (end-of-line, end-of-page, etc.) |
| `<` or `,` | Negative indefinite | To start of range |
| `@N` | Marker | Relative to user mark N (1-9) |
| `@(`, `@)` | Marker | Relative to a bracket mark (3.6) |
| `=` | Equals marker | Relative to Equals mark |
| `%` | Modified marker | Relative to Modified mark |

Not all commands accept all leading parameters. Each command defines which are valid.

## 7. Trailing Parameters

Trailing parameters are string arguments to commands, delimited by matching non-alphanumeric
characters.

### 7.1 Delimiter Types

| Delimiter | Meaning |
| --------- | ------- |
| `'` | Literal string (no case conversion, no dereferencing) |
| `"` | Exact case matching (search uses exact case) |
| `` ` `` | Pattern template (interpreted by pattern matcher) |
| `$` | Span dereferencing (contents of named span substituted) |
| `&` | Prompt (interactive: prompt user for input) |
| `/` or other | Default delimiter (inexact case matching for searches) |

Inexact case matching, in searches (G, R, EQS) and in patterns (10.4), treats two
characters as the same when Unicode's simple case folding makes them the same: `ж`
matches `Ж`, `ß` matches `ẞ`, and `k` matches the Kelvin sign. For ASCII this is the
same as comparing in upper case. The Pascal editor folded only `a` to `z`.

### 7.2 Interactive vs Command Procedure

In interactive mode (after command introducer), the outermost delimiters are implicit:

- `\Gcat<return>` searches for "cat"
- `\G/cat/` searches for "/cat/" (the slashes are literal)
- `\G'cat'` searches for "cat" (single quotes are special delimiter)

In command procedures, explicit delimiters are required:

- `G/cat/` searches for "cat"
- `G'cat'` searches for "cat" with literal matching

### 7.3 Span Dereferencing

`$name$` is replaced with the contents of the span named NAME:

- `G/$name$/` searches for the text stored in span NAME
- `G/$&Prompt: &$/` prompts for a span name, then uses that span's contents
- Dereferenced spans must be single-line unless the command allows multi-line parameters

### 7.4 Two-Parameter Commands

Commands taking two parameters (R, SA, UK) use the format:

- `R/search/replace/` — outermost delimiter separates both
- `R&&&` — prompt for both using defaults

### 7.5 Multi-line Parameters

Only certain commands accept multi-line trailing parameters: I, O (in command procedures),
R (second parameter), SA (second parameter), UK (second parameter), ^. Multi-line
parameters use continuation linkage.

## 8. Commands

### 8.1 Cursor Movement

#### A — Advance

Move Dot forward or backward by lines, to column 1.

- `A`, `+A`: Forward 1 line
- `NA`: Forward N lines
- `-A`, `-NA`: Backward N lines
- `>A`: To last line before end-of-page
- `<A`: To first line of frame
- `@NA`: To mark N's line
- `=A`: To Equals mark's line

Fails if the requested range extends past the frame boundary.

#### J — Jump

Move Dot left or right within the current line.

- `J`, `+J`: Right 1 column
- `NJ`: Right N columns
- `-J`, `-NJ`: Left N columns
- `>J`: To end-of-line (Used + 1)
- `<J`: To column 1
- `@NJ`: To mark N, its line and column

Fails if target column would exceed MaxStrLen (32000) or go below 1.

#### ZU — Cursor Up

Move Dot up one or more screen rows. Scrolls window if necessary.

#### ZD — Cursor Down

Move Dot down one or more screen rows. Scrolls window if necessary.

#### ZL — Cursor Left

Move Dot left one or more columns. `>ZL` moves to left margin.

#### ZR — Cursor Right

Move Dot right one or more columns. `>ZR` moves to right margin.

#### ZH — Cursor Home

Move Dot to column 1 of the top line of the screen (within top margin).

#### ZC — Carriage Return

Advance Dot to the next line. Target column depends on options:

- Auto-indent off: Move to left margin (or column 1 if already at or left of margin)
- Auto-indent on: Move to first non-blank column of the current/next line
- Newline option on (insert mode): Split line at Dot (like SL)

#### ZT — Tab

Move Dot right to the next tab stop. The TAB key does the same, except in insert mode with
option `T` on (5.2), when it inserts white space.

#### ZB — Backtab

Move Dot left to the previous tab stop.

#### ZZ — Delete (Backspace)

Delete the character to the left of Dot. In overtype mode, equivalent to
`-J O/ / -J`, but at the end of the line it deletes the character.
In insert mode, equivalent to `-J D`.

A tab that ends just before Dot counts as one character. Insert mode deletes all of it. In
overtype mode it becomes spaces, or is deleted at the end of the line, and Dot moves to
where it started. With Dot inside a tab, only the column before Dot is taken.

### 8.2 Text Editing

#### C — Insert Character

Insert N spaces before Dot. Positive: Dot stays at original column. Negative: Dot stays
on original character (moves right). Fails if line would exceed 32000 characters.

#### D — Delete Character

Delete N characters at/right of Dot (positive) or left of Dot (negative).

- `>D`: Delete to end of line
- `<D`: Delete to column 1
- `@ND`: Delete from Dot to mark N; deleted text goes to OOPS

#### I — Insert Text

Set keyboard mode to insert. In command procedures, and in a key bound with UK, takes
trailing parameter text.

- `I/text/`: Insert "text" at Dot
- `NI/text/`: Insert "text" N times
- `I&&`: Prompt user for text

Fails if line would exceed 32000 characters or reach right margin (when wrap is off).

#### O — Overtype Text

Set keyboard mode to overtype. In command procedures, and in a key bound with UK, takes
trailing parameter text.

- `O/text/`: Overtype "text" at Dot
- `NO/text/`: Overtype "text" N times

#### SL — Split Line

Split line at Dot. Characters at and right of Dot move to a new line below. Dot is
positioned on the new line according to return/indent rules. Dot remains attached to the
first character of the moved text.

Cannot split the null line.

#### L — Insert Line

Insert N empty lines above current line. Dot moves to topmost inserted line, same column.

- `-L`: Insert above without moving Dot.

#### K — Kill Line

Delete N lines starting at Dot's line. Deleted text goes to OOPS.

- `>K`: Kill to end-of-page
- `<K`: Kill from start of frame
- `@NK`: Kill from Dot to mark N

#### SW — Swap Line

Transfer current line to a new position.

- `SW`: Swap with line below
- `-SW`: Swap with line above
- `NSW`: Move N lines down
- `@NSW`: Move to before/after mark N

#### " — Ditto (Copy from Above)

Copy characters from the line above into the current line. Continues copying while `"` or
`'` keys are pressed. In insert mode, inserts; in overtype mode, overtypes. A negative count,
which only overtype mode allows, moves left. Only characters that are in the other line are
copied: Dot moves over the columns past its end and leaves them as they are.

#### ' — Ditto from Below

Same as Ditto but copies from the line below.

#### * — Case Change

Change case of characters at Dot.

- `*U`: Uppercase
- `*L`: Lowercase
- `*E`: Edit case (toggle)
- `N*U`: Change N characters
- `@N*U`, `=*U`: Change the text from Dot to a mark, across lines

Continues while U/L/E keys are pressed, unless given a mark. Negative moves left. With a
mark, Dot moves to the mark and the Equals mark is set to where Dot was, so `=*U` and then
`=*L` change the same text.

#### ? — Invisible Insert

Enter N characters without prompting or echoing. Text is inserted after all characters
have been read. `>?` accepts text until Return.

### 8.3 Search and Replace

#### G — Get (Search)

Search for the Nth occurrence of a pattern or string.

- `G/text/`: Search forward for "text" (inexact case)
- `G"text"`: Search forward for "text" (exact case)
- `` G`pattern` ``: Search forward using pattern
- `NG/text/`: Find Nth occurrence
- `-G/text/`: Search backward
- `G&&`: Prompt for search string
- `G` (no parameter): Reuse last search pattern for this frame

On success, Dot moves to the character after the match; Equals mark is set to the start
of the match. In interactive mode, the user is prompted to verify (Y/N/A/Q).
With option `G` (5.2), the other matches of the target on the screen are marked as well.

**Finding as typed.** With option `F` (5.2), a `G` whose target is typed at its prompt goes
to the match as the target is typed. The prompt is on the bottom row. The match stands out in
bold and reverse video, and the others on the screen are marked as option `G` marks them.

| Key | What it does |
| --- | ------------ |
| A character | Finds the target as it now is: the Nth match from Dot, as `G` would, until TAB is pressed. After that the search goes on from the match shown, which is kept if it still matches |
| TAB | Goes to the next match, backwards for `-G`. A key bound to `G` does the same |
| BACK-TAB | Goes to the match before, forwards for `-G` |
| BACKSPACE | Takes back the last key, whether a character or TAB: both the target and the match shown are as they were before it |
| UP-ARROW, DOWN-ARROW | Bring back earlier replies (2.4), found from where Dot was |
| RETURN | Accepts the match shown, setting Dot and Equals as `G` does, without asking about it |
| The interrupt character | Puts Dot and the window back where they were |

- With nothing typed, TAB brings back the frame's last target and goes to its first match
  from Dot, and RETURN does what it does without the option.
- TAB beeps if there are no more matches. The search does not go round to the other end of
  the frame.
- If nothing matches, the prompt says `[No match]` and the window goes back to where it was.
  RETURN then fails, leaving Dot there.
- A target in quotes, or a pattern, is found once its closing quote is typed. One that
  contains a span or another prompt, such as `$name$`, is not found as it is typed. RETURN
  on it does what it does without the option.
- A search that takes a while stops when another key is typed, except that RETURN and TAB
  wait for it.
- It has no effect in batch mode, in command procedures, or in a window of fewer than three
  lines.

#### N — Next Character

Search for the Nth occurrence of a character from a set.

- `N'a'`: Find next 'a' (exact case)
- `N'abc'`: Find next 'a', 'b', or 'c'
- `N'a..z'`: Find next lowercase letter
- `-N'a'`: Search backward

#### BR — Bridge

Skip over occurrences of characters in a set (advance past them).

- `BR'a..z'`: Skip past all lowercase letters
- `-BR' '`: Skip backward past spaces

#### EQS — Equal String

Test whether text at Dot matches a string or pattern. Dot returns to original position
after the test.

- `EQS/text/`: Match succeeds if text matches at Dot (inexact case)
- `-EQS/text/`: Match succeeds if text does NOT match
- `>EQS/text/`: Match succeeds if match ends at or before end-of-line
- `<EQS/text/`: Match succeeds if match ends at or after end-of-line

#### EQC — Equal Column

Test Dot's column position.

- `EQC'N'`: Succeeds if Dot is at column N
- `-EQC'N'`: Succeeds if Dot is NOT at column N
- `>EQC'N'`: Succeeds if Dot is at or right of column N
- `<EQC'N'`: Succeeds if Dot is at or left of column N

#### EQM — Equal Mark

Test Dot's position relative to a mark.

- `EQM'N'`: Succeeds if Dot is at mark N
- `-EQM'N'`: Succeeds if Dot is NOT at mark N
- `>EQM'N'`: Succeeds if Dot is at or after mark N
- `<EQM'N'`: Succeeds if Dot is at or before mark N

Special: `EQM'='` tests against Equals mark, `EQM'%'` tests against Modified mark.

#### EOL — End of Line

Test whether Dot is at the end-of-line position.

#### EOP — End of Page

Test whether Dot is on the null line (end-of-page marker).

#### EOF — End of File

Test whether Dot is on the null line (end-of-file, same as EOP for single-page frames).

#### R — Replace

Replace occurrences of one string with another.

- `R/search/replace/`: Replace first occurrence
- `NR/search/replace/`: Replace N occurrences
- `>R/search/replace/`: Replace all to end of frame
- `-R/search/replace/`: Search backward

In interactive mode, each match is verified (Y/N/A/Q/M). In command procedures, no
verification (use explicit V command). With option `G` (5.2), the other matches on the
screen are marked while it asks.

### 8.4 Mark Commands

#### M — Mark

Define a mark at Dot.

- `M`: Set mark 1
- `nM`: Set mark n (1-9)
- `-nM`: Undefine mark n

### 8.5 Span Commands

#### SD — Span Define

Define a named span between Dot and a mark.

- `SD'name'`: Define span between Dot and mark 1
- `NSD'name'`: Define span between Dot and mark N
- `=SD'name'`: Define span between Dot and Equals mark

If mark is before Dot, the span starts at the mark. If after, vice versa. The span is
independent of the boundary characters and contracts if they are deleted.

#### SC — Span Copy

Copy the contents of a named span to Dot.

- `SC/name/`: Copy once
- `NSC/name/`: Copy N times

#### ST — Span Transfer

Move the contents of a named span to Dot (destructive move).

#### SJ — Span Jump

Move Dot to the end of a named span. `-SJ` moves to the start.

#### SA — Span Assign

Replace the contents of a named span with trailing parameter text. Creates the span
(in the HEAP frame) if it doesn't exist.

- `SA/name/text/`: Assign "text" to span NAME
- `SA/name/$other$/`: Assign contents of span OTHER to span NAME

#### SI — Span Index

Display all span names with a preview of their contents, and all frames with their
attached files.

#### SR — Span Recompile

Recompile a span's command code.

### 8.6 Frame Commands

#### ED — Edit Frame

Switch to a named frame, creating it if necessary.

- `ED/name/`: Switch to frame NAME

Leaves a back-reference for ER to return.

#### EK — Edit Kill

Destroy a named frame and its contents. Fails if the frame has files attached, is
currently being edited, is being recorded into (UL), or is a special frame.

#### ER — Edit Return

Return to the frame that invoked the current frame via ED.

- `ER`: Return one level
- `NER`: Return N levels

#### EP — Edit Parameters

View or change editor parameters. See Section 5 for details.

#### ES — Edit Status

Show the status of the current frame in one message, which the next key clears like any
other:

    src/main.c: line 120, column 14, modified, insert

- **File:** the frame's output file, or else its input file. The name is relative to the
  current directory if the file is in or below it, and is otherwise the full name. If the
  message is too wide for the screen, the start of the name is replaced by `...`, but at
  least 10 columns are left for it, so on a very narrow screen the message takes more than
  one row. A frame with no file is named instead, as in
  `Frame NOTES, no file: line 3, column 1, unmodified, insert`.
- **Line and column** of Dot in the frame. Once lines have been written out by FP, the line
  is not that of the file.
- **State:** `modified` if the frame has unsaved edits, or `unmodified`. A frame with no file
  counts as modified once edited, unless it is empty, but special frames never do. A
  read-only frame (3.2) shows `read-only` instead.
- **Keyboard mode:** `insert`, `overtype` or `command` (5.1).
- **Recording:** `recording` comes last while UL is recording what is typed.

ES takes no parameters, always succeeds, and leaves Dot, the marks and the text alone. Like
most commands it removes the marks of option `G`. In a command procedure each ES shows a
message of its own, and if the procedure then changes frame or moves Dot off the screen,
Ludwig waits for RETURN before clearing it. In batch mode the message is written to standard
output with no name cut. No key is bound to ES by default; `UK/function-2/ES/` binds
one. The Pascal editor had no such command.

### 8.7 File Commands

The parameter of FI, FO, FE, FX, FGI and FGO is a file name, which may be preceded by
the options of Section 14 that apply to a single file: `-m file`, `-M`, `-t`, `-T`,
`-b N` and `-B N`, with FO, FE and FGO, `-U`, `-e`, `-z`, `-Z`, `-n` and `-N` (11.7), and
with FI and FE, `-L name`. Leading words that start with `-` are options; the rest of the
parameter, spaces included, is the file name, so `FO/-U my file.txt/` writes
`my file.txt` as UTF-8. `--` ends the options, for a name that starts with `-`. A file
name, and the value of `-m`, may start with `~` or `~user` for a home directory. Options
that only make sense at start-up are refused with a usage message. Only one file name
can be given; Pascal Ludwig split the parameter at spaces, so `FE` there also accepted
an input and an output name.

#### FI — File Input

Open an input file for the current frame. File contents are loaded into the frame.

- `-FI` closes the input file.

#### FO — File Output

Open an output file for the current frame. If no parameter, defaults to the input
filename. `-FO` writes frame contents and remaining input to output, then closes.
If the frame has no input file, its text is highlighted by the output file's name.

#### FE — File Edit

Open both input and output files. `-FE` writes and closes both.

It fails if the frame has a file, unless it is editing the one named already. FE then
succeeds and does nothing, so a procedure can be run again. An FE with options, or that
prompts for the name, always fails if the frame has a file. In the Pascal editor every FE did.

#### FF — File Settings

Set how the output file of the current frame is written, once it is open. The parameter is
any of the options of 11.7, separated by spaces, with no file name, as in `FF'-z -e lf'`.
Anything else is an error, which leaves the settings as they were, as is a frame with no
output file.

- They apply to the whole file, including what FP has written out already and what has not
  been read yet. What an earlier setting took out of the text FP wrote is not put back.
- `-t` and `-T` set the I parameter (5.5), and an option that is not given leaves its setting
  alone.
- The frame is marked as modified only if saving it would then make the file differ from the
  one it was read from. If some of that has not been read, it is assumed to. The Modified
  mark goes at the end of the first line that would change, or at Dot if that line is not
  in the frame, or some of the file has not been read.
- `UU` does not undo FF, and a frame that FF modified stays so when its edits are undone.
  Until the file is saved, FK and then FO with the file's name drops the settings and keeps
  the edits. The options given at start-up and `.editorconfig` files apply again, and what
  FP has written out is lost. The I parameter stays as it is if the frame has an input
  file, and otherwise goes back to what it was before `-t` or `-T` set it.

Without a parameter, FF shows each setting, and how far apart the tab stops of the file are (11.5), with where it came from: the file as read, an
option at start-up, one of FE, FO or FF, an `.editorconfig` file (11.8), or the default. It then asks for new settings until
an empty reply, as EP does.

#### FK — File Kill

Close and delete the output file for the current frame.

#### FB — File Back

Rewind the input file (re-read from the beginning).

#### FP — File Page

Write all text above Dot to the output file, then read more text from the input file.
The current line is not written.

#### FS — File Save

Save the current frame: write to output file, copy remaining input, rename from temporary
name, create backup versions. Then open a new output file.

The frame then shows what was saved: whatever its file settings (11.7) changed in the file
changes in the frame too. Dot keeps its column, though it may be past the end of its line
now, and moves to the end of the frame if its line was left out. Undoing this (`UU`) leaves
the frame modified.

#### FD — File Directory

List a directory in the frame FILEDIR and move to that frame, leaving a back-reference for
ER to return. A second FD replaces the listing.

- `FD/name/`: List directory `name`, which may start with `~` or `~user`
- `FD//`: List the directory of the current frame's file, with Dot on the file, or the
  working directory if the frame has no file. In FILEDIR, read the directory shown again,
  keeping Dot on the same entry, or on the nearest if that has gone

The first line is the directory's full name. Each other line is an entry: its size
if it is a file, when it last changed, with the time for the last six months and otherwise
the year, and its name, with `/` after a directory's. `../` comes first, except in the root
directory, then the other directories and then the files, each in name order ignoring case.
A link is among whichever it leads to, or among the files if it leads to nothing. Hidden files are left out: those whose names
start with `.`, and the `-lw` files that hold the unfinished output of files being
edited. A link has the size and date of what it leads to, which is named after it, as in
`name -> target`. Any character that cannot be printed is shown as `?`.

With a theme (`-C`), the listing is coloured. Directories are bold, in the theme's colour
for functions. Sizes, dates, what links lead to, and the names of hidden files, backups and
unfinished output are in its colour for comments, and a link to nothing is in its colour
for errors, or red if it has none. A colour too faint to read easily on the theme's
background is moved towards that of plain text.

If the directory cannot be read, FD fails and says why, and any earlier listing stays. It
fails too if there is already a span or frame named FILEDIR that FD did not create.

In screen mode these keys have meanings of their own in FILEDIR, whatever they are bound
to and in command mode too. In a command, and in every other frame, they are as usual.

| Key | What it does |
| --- | ------------ |
| RETURN | Edits the file at Dot, or lists the directory at Dot |
| BACKSPACE, DELETE | Lists the parent, with Dot on the directory just left; beeps in the root directory |
| `n` | Prompts for a name and starts a new file of that name in the directory shown |
| `g` | Reads the directory again |
| `.` | Shows hidden files, or hides them again |

Only the lower case letters do this, so in command mode `G` is still Get.

- A file is edited in the frame that has it already, or else in a new frame named after
  it. ER then goes back to the listing. RETURN on the first line beeps, and on something
  that is neither a file nor a directory, such as a pipe, it is refused.
- A new file is edited in a new frame, and as with FO it is not on the disk until its text
  is saved, so it is not listed before then. The name can include a directory. If there is
  a file or directory of that name, it is opened or listed instead. An empty reply does
  nothing.
- The directory is read again when a command leaves another frame for FILEDIR, as ER does.
  If it cannot be read, the old listing stays and the reason is shown.
- Where Dot belongs on something hidden, as when FD is used on a hidden file, hidden files
  are shown.
- When a directory is listed again, Dot goes back to the entry it was on, or to the one
  after it in order if that has gone. Marks set in FILEDIR are lost if the listing has
  changed.

#### FT — File Table

Display a table of all open files with their status.

#### FX — File Execute

Read a file into the COMMAND frame and execute it as a command procedure.

#### FGI / FGO — Global File Input/Output

Open a global input or output file accessible to any frame.

#### FGR / FGW — Global File Read/Write

Read N lines from global input into current frame / write N lines from current frame to
global output.

#### FGB — Global File Back

Rewind the global input file.

#### FGK — Global File Kill

Close and delete the global output file.

### 8.8 Window Commands

#### WF / WB — Window Forward/Back

Scroll the window forward or backward by N window heights.

#### WT / WE — Window Top/End

Move the window to the top or end of the frame.

#### WN — New Window

Redraw the entire window (useful after display corruption).

#### WM — Window Middle

Scroll so Dot is vertically centered.

#### WL / WR — Window Left/Right

Scroll the window horizontally. Default is 40 columns.

#### WS — Window Scroll

Scroll N lines with Dot fixed. With no parameter, scrolls continuously until another
key is pressed.

#### WH — Window Height

Set the window height to N lines.

#### WU — Window Update

Force a window update during command procedure execution.

### 8.9 Command Execution

#### \ — Command Mode

Toggle between text entry and command mode.

- `\`: In text mode, enter command mode (default behavior — the command introducer)
- `-\`: Enter command-only mode (all keys are commands, no introducer needed)
- `\`: In command-only mode, return to previous text entry mode

#### ^ — Execute String

Enter a single-line command procedure interactively. The text is placed in the COMMAND
frame, compiled, and executed.

#### ( — Direct Entry

Like ^ but with no prompt or echo. The procedure is delimited by a matching `)`.

#### EX — Execute Span

Compile and execute the contents of a named span as a command procedure.

- `EX/name/`: Execute span NAME
- `NEX/name/`: Execute N times
- `>EX/name/`: Execute until it fails

If the procedure fails, a message says where it stopped (9.5).

#### EN — Execute Norecompile

Execute a previously compiled span without recompiling. If no compiled code exists,
compiles first. Useful when the span text has been modified but you want to run the
old code.

### 8.10 Word Processing

These commands take no notice of blanks at the end of a line, so a line of only blanks
separates paragraphs as an empty line does. So does one of only blanks, form feeds and
vertical tabs. YS, YF, YJ, YC, YL and YR remove the blanks at the end of each line they
lay out. Neither YF nor auto-wrap (5.2) leaves a blank where it breaks a line.

#### YA — Word Advance

Move to the beginning of the Nth word.

- `0YA`: Beginning of current word
- `>YA`: Beginning of next paragraph
- `<YA`: Beginning of current paragraph

A word is a contiguous block of non-space characters.

#### YD — Word Delete

Delete N words.

- `>YD`: Delete to beginning of next paragraph
- `<YD`: Delete to beginning of current paragraph

#### YS — Word Squeeze

Remove extra spaces from a line: multiple spaces become single spaces. Leading spaces
are preserved if all text is right of the left margin.

#### YF — Word Fill

Reflow text so each line has as many words as fit between margins. Moves words to/from
the next line as needed. `>YF` fills an entire paragraph.

#### YJ — Line Justify

Expand a line by inserting spaces between words so text fills from left to right margin.
`>YJ` justifies a paragraph (excluding the last line).

#### YC — Centre Line

Center a line between the left and right margins. `>YC` centers all lines in a paragraph.

#### YL — Align Left

Move the first word to the left margin. `>YL` aligns a paragraph.

#### YR — Align Right

Move the last word to the right margin. `>YR` aligns a paragraph.

### 8.11 Miscellaneous

#### V — Verify

Prompt the user for confirmation.

- Y/y/space: Succeed
- A/a: Succeed and suppress future prompts
- Q/q: Abort (XA)
- Other: Fail

#### H — Help

Display help on a topic or command. Screen mode only.

#### Q — Quit

Exit the editor. Writes all frames with output files. For modified frames without output
files, prompts for confirmation.

#### XA — Exit Abort

Abort all command procedure execution and return to interactive mode.

#### XS — Exit Success

Exit N nesting levels of command procedures, signaling success.

#### XF — Exit Failure

Exit N nesting levels of command procedures, signaling failure.

#### UB — Remove Trailing Blanks

Delete the blanks at the ends of N lines starting at Dot's line. Dot does not move.

- `>UB`: From Dot's line to the end of the frame
- `<UB`: From the start of the frame to the line before Dot's
- `-NUB`: The N lines before Dot's
- `@NUB`: From Dot's line to the line before mark N's

`(<UB>UB)` does the whole frame. It fails if there are fewer than N lines. The Pascal
editor had no such command.

#### UC — Command Introducer

Insert the command introducer character as text.

#### UI — Insert Tab

Insert a tab at Dot, reaching to the next tab stop of the file (11.5), and leave Dot after
it. It inserts in overtype mode too, and whatever the I parameter says (5.5).

- `UI`: Insert a tab
- `NUI`: Insert N tabs

It fails if the line would become too long. The Pascal editor had no such command.

#### UK — Key Mapping

Map a command procedure onto a keyboard key.

- `UK/key-name/procedure/`

A key bound to a single command with no leading parameter runs it as if it were
typed, so that a replace asks before each change, as a typed one does. Any other
procedure, including one in brackets, runs as a command procedure, and so does I or
O alone, so that the key puts in its text rather than switching modes.

#### UL — Learn

Record what is typed, and done with the mouse, as a command procedure.

- `UL/name/`: Make the frame `name` and start recording into it
- `UL`: Stop recording, and write the procedure in the frame
- `-UL`: Abandon the recording, writing nothing

UL is typed as `UL`, and asks for a name only when nothing is being recorded. `ED/name/`
then opens the procedure, to be read and changed, and `EX/name/` runs it.

**Starting** makes the frame, and says `Recording into NAME.` It fails if there is a span or
a frame of that name, or if something is being recorded already.

**Stopping** says how many commands were written, such as `3 commands written into NAME.`
Comments do not count. If there are no commands, it says so and writes nothing. If text has
been put in the frame, the procedure goes after that text. Dot is left at the start of the
procedure. EK refuses to kill the frame during the recording, so it is always there to
write to.

**Abandoning** says `Recording into NAME abandoned.` and removes the frame, unless it has text in
it or is being edited.

UL and -UL fail with "Nothing is being recorded." if nothing is.

**What is written** does the same to the text as what was typed, in the command set in use, with
one command to a line:

- A key is written as its command, or, if UK bound it to a procedure, as that procedure
  in brackets. Doing the same again raises the count.
- Text is written as I or O (TI or TO in the new command set), with what was rubbed
  out left out. Text that wrapped has SL between its lines.
- Lines that a rubout joined are joined with the highest user mark that is not set, which is then
  taken away, as in `9M`, `-A`, `>J`, `@9D`, `-9M`. If they are all set, mark 1 is used.
- A reply to a prompt is written as the command's parameter.
- A search is written if a match was accepted, with a count of the matches it took to get
  there. If option F went back to a match that no search from there finds, such as one around
  Dot, it is a UM such as `UM/+0,4/ ! the match`, after a `0G` that sets the target. A search
  that failed, was given up or was undone is a `0G` too, if a later one uses its target.
  A replace that asked is written as the replacements that were agreed to.
- A command line in brackets is written as it was typed, but for a key that does not print, or
  that was bound during the recording. Its command or procedure is written in its place, as the
  key may mean nothing when the script is compiled.
- What was undone is left out, unless it was redone. So is a command that failed, but if it did
  something first it is written with an empty exit handler.
- Undoing does not take back a mark, span, option, key, keyboard mode or frame that a command
  set or made, so that is still written, by itself. A mark or a span is set where undoing left
  it, as in `UM/+2,1/ ! to set it again`, `2M`, `UM/-2,1/ ! put back`. The same goes for a
  command that changed no text but came after what was undone. What cannot be set by itself,
  such as tab stops from a line that is gone, or an EP that takes its parameter from a span, is
  a comment. What a command set in several frames is written in the order that it was set, with
  the EDs and ERs that the command went by, so a later ER goes where it did when it was typed.
- What was redone is written before what was set after it was first done, as redoing it does not
  set again what it set.
- A quit that is declined is not written, as the script could then quit. Going to the edits
  that would have been lost is, as an ER or an ED if they are in another frame, and a UM such as
  `UM/-3,7/ ! did not quit`. A procedure that asked to quit is a comment, with what it did
  before that left out, but these still go to where it ended.
- The keyboard mode is set first if what follows depends on it.
- What has no command is written as a comment, as is a procedure that was interrupted. The EDs
  and ERs that it went by, and for a procedure a UM in each frame, then go to where it ended.
- A file opened from a list of files, or from outside the editor, is written as a comment, an ED
  to its frame, and an FE with its full name. If the file went in the frame that the editor was
  in, there is no ED. The script can be run again in the same session, but it stops at the FE
  if the frame has another file. For a new file the FE is followed by an FO in case there is
  still no such file, as in `FE|/a/new|[:FO|/a/new|]`. A directory is written as FD.
- A line that would be too long for a frame is split, or is a comment if it cannot be.
- The UL that starts the recording and the one that stops it are left out.

**The mouse** (2.1) is written as the commands that do the same, from where Dot was to where it
went, not from the place on the screen:

- A click is `UM/+2,5/ ! click`, for two lines down at column 5. Several in a row are written
  as one. A click that moves nothing is left out.
- A drag is a UM to its start, unless Dot is there, then one to its end, such as
  `UM/+3,9/ ! drag`. The Equals mark is then at its start, for `=D` and the like.
- Deleting the selection is `=D`, and copying it is `=UT`. A paste that replaces it is `=D`, then I.
- A secondary click that pastes is a UM, then the paste as I.
- The wheel is left out, unless it moved Dot, when it is written as a click.
- If the Equals mark is used where these commands, or others, would leave it elsewhere, two
  UM commands first put it and Dot where they were. If a procedure stopped and the mark that it
  may have used was not set, a `0D` first takes the mark away, for it to stop there again.

UL is allowed only in screen mode, and not in a command procedure, nor in brackets on a
command line. An interrupt abandons a command, but not the recording. Quitting loses the
recording. No key is bound to UL by default; `UK/function-4/UL&&/` binds one that starts and
stops. -UL has to be typed, as a key bound to it would be a procedure. ES shows whether Ludwig is recording. The Pascal editor had no such command.

#### UM — Move Dot

Move Dot to a line and a column at once, setting the Equals mark to where Dot was, as a
click does (2.1).

- `UM/line,column/`

A line of `+N` or `-N` counts from Dot's line, `+0` being Dot's line itself, and `N` is
line N of the frame. A column of `+N` or `-N` counts from Dot's column, and `N` is column N.
It may be past the end of the line's text. The null line at the end of the frame (4.3)
counts as a line, though a click there leaves Dot alone. Spaces around either number are
ignored.

- `UM/+2,5/`: To column 5, two lines down
- `UM/-1,+0/`: Up a line, in the same column
- `UM/+3,1/ =D`: Delete from Dot to the start of the third line down

It fails, moving neither Dot nor the Equals mark, if there is no such line, or if the
column would be below 1 or above 32001, just past the end of the longest line. A
parameter that is not a line and a column fails with "The position must be a line and a
column, such as +2,5."
The Pascal editor had no such command.

#### UP — Parent Process

Suspend the editor and return to the parent process/shell. It fails if there is none to
return to, as in a window (2.2).

#### US — Subprocess

Launch a subprocess shell. It cannot in a window (2.2).

#### UT — Terminal Copy

Copy text to the terminal's paste buffer. UT copies the text that D would delete with
the same leading parameter, but deletes nothing.

- `UT`, `NUT`: Copy N characters at Dot. A negative N copies characters before Dot.
- `>UT`: Copy to the end of the line
- `<UT`: Copy from column 1
- `@NUT`, `=UT`: Copy from Dot to a mark, across lines

Lines are joined with newlines. A tab is copied as a tab if all of its columns are copied,
and otherwise as a space for each column that is. Nothing past the end of a line's text is copied. The
text, Dot, the marks and the frame's history do not change.

The text is sent in an OSC 52 sequence. A terminal that supports it puts the text on its
clipboard. This works over ssh too. The terminal does not reply, so UT cannot tell
whether the copy worked. It reports what it sent, such as
`Sent 2 lines (40 characters) to the terminal.` The count leaves out line breaks.

UT fails with "Nothing to copy." if there is no text. It fails with "Too much to copy:
the terminal takes at most 64 KiB." if the text is longer than 64 KiB in UTF-8. It works
in screen mode only. To bring text back in, use the terminal's paste. The Pascal editor
had no such command.

#### UU — Undo

Undo or redo steps of the current frame's history (section 4.5).

- `UU`, `+UU`: Undo the last step
- `NUU`: Undo the last N steps
- `>UU`: Undo every step
- `-UU`, `-NUU`: Redo the last 1 or N steps undone
- `<UU`: Redo every step undone

Fails, changing nothing, if there are fewer steps than asked for. The keys `control-_`
and `control-y` undo and redo a step (12.2).

#### { — Left Margin

Set the left margin to the current column. `-{` resets to frame default.

#### } — Right Margin

Set the right margin to the current column. `-}` resets to frame default.

## 9. Command Language

### 9.1 Command Procedures

A command procedure is a string of Ludwig commands that can be compiled and executed.
Procedures are stored in spans, the COMMAND frame, or entered interactively via ^ or (.

### 9.2 Syntax

```text
procedure ::= { command }
command   ::= [leading-param] command-name [trailing-params] [exit-handler]
```

Comments begin with `!` and extend to the end of line.

### 9.3 Grouping with Parentheses

Parentheses group commands into compound commands that can be repeated:

- `(commands)`: Execute once
- `N(commands)`: Execute N times
- `>(commands)`: Execute indefinitely (until failure)

### 9.4 Exit Handlers

Exit handlers attach to any command or group:

```text
command [success-handler]
command [success-handler : failure-handler]
```

- `G/cat/[I/found/]`: If Get succeeds, insert "found"
- `G/cat/[I/found/ : I/not found/]`: Insert based on result
- `(J[:D])`: Jump right; if can't, delete

### 9.5 Success and Failure

Every command either succeeds or fails. In a grouped command `(commands)`:

- If any command fails, the group fails
- Execution continues with the exit handler

When a procedure run by a typed command fails, a message says which of its commands
failed, after any message of that command's own:

```text
Stopped at line 3 of FIX: G/foo/
```

- **Which commands:** EX, EN, FX, ^ and CTRL/G, also with a count or `>`, and SX, SE and TX
  in the new command set. The name is that of the span or frame. For FX, ^ and CTRL/G it is
  COMMAND, which holds what they ran.
- **The line** is counted from the start of the span. EN counts lines as they were when the
  span was compiled.
- **The command** is shown as it was written, without its exit handler. Only its first line is
  shown, and at most 40 columns, with `...` for the rest.
- **A failure with an exit handler** gives no message, whether the handler is in the procedure
  or follows the EX on the command line. If the handler itself fails, or is XF, that command
  is where the procedure stopped. XA always gives the message, as no handler can stop it.
- **A procedure run by another** is not named. The message gives the line of the
  procedure that was typed, such as `Stopped at line 2 of FIX: EX/INNER/`.
- **A key** bound to just an EX, with or without a leading parameter, acts as if it were
  typed. One bound to several commands is a procedure itself, with no name, and only beeps.
- **There is no message** after an interrupt, if the procedure does not compile, or for the
  initialization file (14).
- **In batch mode** the message is written before `COMMAND FAILED`. The commands on standard
  input count as typed.

The Pascal editor gave no such message.

### 9.6 Exit Commands

- `XA`: Abort all execution (return to keyboard)
- `XS`: Exit N levels with success
- `NXS`: Exit N levels with success
- `>XS`: Exit all levels with success
- `XF`: Exit N levels with failure
- `NXF`: Exit N levels with failure
- `>XF`: Exit all levels with failure

### 9.7 Verify in Procedures

The V command prompts for user input:

- `V&Continue?&`: Prompt "Continue?"
- Y/A: Succeed (A suppresses further prompts)
- N: Fail
- Q: Abort (XA)

### 9.8 Recursion

Command procedures can invoke other procedures via EX, EN, FX, or mapped keys. Maximum
recursion depth is 100.

### 9.9 Examples

Number lines 1-999:

```text
M >(EOP[:XS] <J 4C =J O/   / =J EQC'4'[:3(EQC'1'[:(-D O/1/)] -J)] @1A)
```

## 10. Pattern Matching

### 10.1 Pattern Structure

```text
pattern-definition ::= [left-context ','] middle-context [',' right-context]
```

When a pattern matches, Dot and the Equals mark bracket the **middle context**. Left and
right contexts are checked but not included in the match result.

### 10.2 Character Sets

| Symbol | Set | ASCII characters | Beyond ASCII |
| ------ | --- | ---------------- | ------------ |
| A | Alphabetic | a-z, A-Z | Unicode letters (L) |
| U | Uppercase | A-Z | Unicode uppercase letters (Lu) |
| L | Lowercase | a-z | Unicode lowercase letters (Ll) |
| N | Numeric | 0-9 | Unicode decimal digits (Nd) |
| S | Space | space character | Unicode space separators (Zs) |
| P | Punctuation | ``!"#%&'()*,-./:;?@[\]_{}`` | Unicode punctuation (P) |
| C | Any printable | All printable ASCII | Unicode letters, marks, numbers, punctuation and symbols |

Each set is the Unicode category shown. The Pascal editor's sets were ASCII only. Within
ASCII every set but P has the same members as in the Pascal editor, so patterns using
them match ASCII text as they always did. The Pascal editor's P was the fixed set
``!"'(),.:;?` ``; as Unicode punctuation it also matches `#%&*-/@[\]_{}`, and no
longer matches the backquote, which Unicode counts as a symbol.

Negation: `-A` matches any non-alphabetic character.

Custom sets: `D/chars/` defines a custom character set.

- `D/a..z/` = the ASCII lowercase letters (L is every lowercase letter)
- `D/a..zA..Z0..9_$/` = identifier characters

### 10.3 Quantifiers

| Syntax | Meaning |
| ------ | ------- |
| *(none)* | Exactly 1 |
| `N` | Exactly N |
| `*` | 0 or more (Kleene star) |
| `+` | 1 or more (Kleene plus) |
| `[m,n]` | Between m and n inclusive |
| `[,n]` | 0 to n |
| `[m,]` | m or more |

### 10.4 Strings in Patterns

- `'text'`: Inexact case (case-insensitive)
- `"text"`: Exact case (case-sensitive)

Inexact case matches each character in any case that Unicode's simple case folding
gives it, as searches do (7.1), so `'ж'` matches `Ж` and `'k'` also matches the Kelvin
sign. The Pascal editor folded only `a` to `z`.

Inexact case matches each character in any case that Unicode's simple case folding
gives it, so `'ж'` matches `Ж` and `'k'` also matches the Kelvin sign. The Pascal editor
folded only `a` to `z`.

### 10.5 Positional Anchors

| Symbol | Position |
| ------ | -------- |
| `<` | Beginning of line |
| `>` | End of line |
| `{` | Left margin |
| `}` | Right margin |
| `^` | Column where Dot was when match started |

Positionals and marks are in the gap to the left of a column's character. More than one
can be in the same gap, and a pattern can test for any number of them there, in any
order. `<>` matches an empty line.

### 10.6 Alternation

`pattern1 | pattern2` matches either pattern.

### 10.7 Grouping

`(pattern)` groups a sub-pattern for applying quantifiers:

- `*(A|N)` matches zero or more alphabetic-or-numeric characters

### 10.8 Mark Matching

`@N` matches the position of mark N. `=` matches the Equals mark position. `%` matches
the Modified mark position.

### 10.9 Implementation

Patterns are compiled from the source syntax to an NFA (Non-deterministic Finite Automaton),
then converted to a DFA (Deterministic Finite Automaton) for efficient matching. A pattern
with a left or right context is matched with the NFA, as the DFA cannot tell where one
context ends and the next begins.

A search finds the match that starts first on a line, counting any left context. Of the
matches that start there, it takes the one with the shortest left context, and of those the
one with the longest middle context. The right context only has to match. So in `a/b/c`,
`` `*C'/',*C` `` matches `b/c`. A pattern without contexts is all middle context, and takes
the longest match.

The original could miss a match that started inside an attempt that failed: `'ab'` was not
found in `aab`. It also had no one rule for contexts that could divide a match in more than
one way. It also lost the numbers in repeat counts, ranges and marks, such as `3'ab'`,
`[2,3]'a'` and `@1`, and used whatever value was in memory instead.

Limits:

- Maximum NFA states: 100,000
- Maximum DFA states: 10,000
- Maximum pattern recursion depth: 20. The pattern itself and each pair of parentheses count
  two levels, so parentheses nest at most 9 deep, and spans a pattern dereferences count
  too. Alternatives separated by `|` do not count.

A pattern beyond these limits fails with "Pattern too complex". The original allowed 200 NFA
states, 255 DFA states and 50 states on its closure stack, and counted each alternative
as a level of recursion, so a literal of 200 characters, or 20 alternatives, was too
complex.

## 11. File Operations Model

### 11.1 File Associations

Each frame can have:

- One input file (opened with FI or FE)
- One output file (opened with FO or FE)

Additionally, there is one global input file (FGI) and one global output file (FGO)
accessible to all frames.

### 11.2 File Loading

When an input file is opened (FI, FE), its contents are loaded into the frame
automatically, until the frame's space (S) is nine-tenths full; FP reads more (11.6).
The space counts each line as its length rounded up to a multiple of ten.

A frame of more than 2,000,000 characters is not highlighted unless `-L` gave its
language, and Ludwig says so, because lines are highlighted in order from the top, and a
jump to the end of a larger file would leave the screen frozen while they are. An
interrupt while lines are being highlighted stops it and turns the frame's option `H`
(5.2) off, so `EP'O=H'` starts it again.

A file is read as UTF-8 or Latin-1, decided by the first byte above ASCII: UTF-8 if
that byte begins a valid UTF-8 sequence, Latin-1 otherwise. In a UTF-8 file, a byte that
is not part of valid UTF-8 is kept as it is and written back unchanged.

Tabs are kept as tabs (11.5), and line breaks end lines. Every other character, including
control characters, is kept. A line ends with LF, CRLF, or a CR on its own; unlike in the
Pascal editor, a vertical tab or form feed does not end one. A character that cannot be
drawn as it is takes one column in reverse video: a control character shows as its Unicode
control picture (`␁` for CONTROL-A), and an invisible character or an invalid byte as `�`.

A column holds one character, but on screen a wide character, such as a CJK character
or most emoji, takes two cells, and a combining mark takes none, being drawn over the
character before it. Horizontal scrolling keeps the whole of the character at Dot on
screen, and a wide character that would only half fit at the right edge is not drawn.

This differs from the Pascal editor, which dropped control characters, and took the LF of
a CRLF to end an empty line of its own.

### 11.3 File Writing

Output files use temporary names during writing (filename + "-lw" suffix). On successful
completion (FS, -FO, -FE, Q), the temporary file is renamed to the target name.

If the name is a symbolic link, the file it leads to is the one replaced, and the link
stays. The temporary file and the backups (11.4) are beside that file, not the link.

If the editor ends without a normal quit, the temporary files are not renamed. This
happens when its terminal hangs up (SIGHUP), when it is told to terminate (SIGTERM)
while it has the screen, and after an internal error. Each frame with an output file
is written out in full to its temporary file, which is left beside the untouched
original. A temporary file with nothing written to it is removed. Text being typed
when the signal arrives is kept. The command that was running is interrupted, so the
saved text may show it half done. Unless its terminal has gone, Ludwig lists the
temporary files the edits are kept in, one to a line and relative to the working
directory where they are inside it. It exits with status 1. In a window (2.2) SIGINT
does the same, and so does a failure of the window, but closing it does not.

An output file is written in the encoding of the input file it replaces, so an edited
file keeps its encoding; a file with no input, or an ASCII one, is written as UTF-8. The
`-U` option, given at start-up or with FO, FE or FGO, writes UTF-8 instead, and `charset` in
an `.editorconfig` file (11.8) either.

It is also written with the first line break, LF or CRLF, in the input file it replaces,
so an edited file keeps that too. A CR on its own counts only if neither has been read, as
in a file where every line ends with one. A file with no input is written with LF.

A line that is not edited is written exactly as it was read, unless a file setting (11.7)
changes it. That covers what is not part of its text:

- A line break other than the file's: the other of LF and CRLF, or a CR on its own. The
  line keeps it even when edited; a new line gets the file's.
- A last line with no line break. It gets one if a line is put after it, or if it is moved.

A line that is moved whole, or whose edits are undone, also counts as not edited. A line
too long to be read whole (11.2) is the exception: it is written as the lines it was split
into.

A Latin-1 output that is given a character Latin-1 cannot hold switches to UTF-8: what
has been written so far is converted, which loses nothing, and Ludwig reports the switch
with the character that caused it. The encoding of an output is settled by the first
line it writes that is not ASCII, so a file never mixes encodings, even when its input
file is only decided later. In batch mode Ludwig exits with status 1 if an output file
could not be written.

### 11.4 Backup Versions

When an output file replaces a file, by FS or by being closed, the file replaced is
kept as a backup, named after it with `~` and a number one more than the highest in use:
`file~1`, `file~2` and so on.

- `-b N`, the default with N = 1, first deletes the oldest backup if there are already N
  or more. It deletes only one, so extra backups stay. With N = 0, a backup is made only
  if there is one already.
- `-B N` deletes as many of the oldest as it takes to leave N, counting the new one. With
  N = 0, it deletes them all and makes none.

### 11.5 Tabs

A tab in a file is a tab in the text. It fills the columns up to the next tab stop, and is
drawn as spaces, unless option `A` (5.2) shows where it starts. At the end of a line option
`V` marks it. The tab stops are `-w`
columns apart, or if that is not given, as far as an `.editorconfig` file says (11.8), or
else 8. A frame's own tab stops (5.4) do not affect them. A tab copied to a frame whose file
has other stops reaches to those.

Dot can be on any column of a tab, and commands see each column as a space: `EQS`, `G`,
`EQC` and the rest work as they would on spaces. When the text changes:

- A tab after the change gets narrower or wider, so that it still reaches a tab stop. The
  text after it stays where it is until the tab is used up, and then moves to the next
  stop. Tabs adjust after each character typed, and otherwise at the end of the command
  line or key, so columns stay put while a command procedure runs.
- Text inserted or overtyped inside a tab turns the columns before it into spaces. What is
  left after it is still a tab.
- Deleting some of a tab's columns turns the rest into spaces. Deleting them all deletes
  the tab.

A tab is typed with `UI` (8.11), or with the TAB key under option `T` (5.2) if the I
parameter allows (5.5).

Saving changes neither: a line is written with the tabs and spaces it has in the frame,
edited or not. So a command procedure that puts spaces in a file indented with tabs leaves
it with both, unless it uses `UI`.

Two options convert the whole file instead. Either may be given at start-up, or with FO or
FE, and sets the frame's I parameter (5.5) to match:

- `-t` writes the indentation of every line as tabs, edited or not: a tab for each full tab
  width, and then the spaces left over. Spaces after the first character that is not a
  blank are written as they are. It sets `I=T`.
- `-T` writes no tabs: every tab, edited line or not, is written as spaces. It sets `I=S`.

With FI, `-T` turns tabs into spaces as they are read, and `-t` converts nothing. Both set
the I parameter as above.

This differs from the Pascal editor, which turned every tab into spaces as it was read, and
wrote back only indentation as tabs, with `-t`.

### 11.6 Paging (FP)

FP writes all text above Dot to the output file, reads more text from the input file.
This allows processing files larger than the frame's space by working on them in
sections.

### 11.7 File Settings

These options change what is written to a file. They apply to every line of it, edited or
not, including those that were never read into the frame:

| Option | What is written |
| ------ | --------------- |
| `-e lf`, `-e crlf`, `-e cr` | Every line break, a CR on its own included, is the one named |
| `-z` | No line has spaces or tabs at its end |
| `-Z` | Blanks at the ends of lines are kept, which is the default |
| `-n` | The last line ends with a line break. An empty file stays empty, and one empty line is written as an empty file |
| `-N` | The file does not end with a line break. Empty lines at its end are left out, as each is a line break |
| `-t`, `-T` | Tabs are changed as in 11.5 |
| `-U` | The file is UTF-8 (11.3) |

Without them a file is written as 11.3 and 11.5 say. Blanks are taken off before the end of
the file is settled, so with `-z` a last line of nothing but blanks counts as empty. An
empty line that follows a CR on its own ends with a CR too, rather than an LF, as CR and LF
together are one line break.

At start-up each but `-U` is for every file written in the session, FGO's included. With
FE, FO or FGO they are for that file, in place of those given at start-up. Giving one does
not count as an edit, so a file that is not edited is not written. FF (8.7) changes them for
a file that is open, and shows them. A setting that no option makes can come from an
`.editorconfig` file (11.8).

### 11.8 .editorconfig

In screen mode, files follow the `.editorconfig` files in their directory and those above it,
as version 0.17.2 of the EditorConfig specification (https://spec.editorconfig.org) says:
the search ends at a file with `root = true`, and the closest file counts most. The
directories are those of the name the file was opened by, even if that is a symbolic link.
They are read when the file is opened. A line that cannot be understood, a value not listed
here and an `.editorconfig` file that cannot be read are passed over without a message.

These are file settings (11.7), for an output file, FGO's included, by its own name:

| Property | Same as |
| -------- | ------- |
| `end_of_line` = `lf`, `crlf`, `cr` | `-e` |
| `trim_trailing_whitespace` = `true`, `false` | `-z`, `-Z` |
| `insert_final_newline` = `true`, `false` | `-n`, `-N` |
| `charset` = `utf-8` | `-U` |
| `charset` = `latin1` | Latin-1, or UTF-8 if the text has a character that Latin-1 cannot hold (11.3) |

These are for a frame, by the name of its input file, or its output file if it has no input:

| Property | Sets |
| -------- | ---- |
| `indent_style` = `tab`, `space` | The I parameter (5.5), as `I=T` and `I=S` do |
| `indent_size` | Tab stops (5.4) that many columns apart, as `T=Wn` does. If it is `tab` they are as far apart as those of the file |
| `tab_width`, 2 to 8 | How far apart the tab stops of the file are (11.5), for its output file too |

As the specification says, `tab_width` is the same as `indent_size` if only that is given.
A parameter that EP has set in the frame, or with `$` before the frame was made, stays as it
is. So does I if `-t` or `-T` is given, and `-w` is used in preference to both `tab_width`
and `indent_size`. When a frame is given another file, what the last one's `.editorconfig`
files set goes back to the default first, and what its `-t` or `-T` set goes back to what it
was before that.

An option, or FF, is used in preference to a property. A property that is absent or `unset`
leaves the file as Ludwig would write it without one. As with options, opening a file is not
an edit, and a file that is not edited is not written.

`-E` at start-up ignores `.editorconfig` files for the session, and with FE, FO or FGO for
that file. Batch mode always ignores them, so that a procedure does the same wherever its
files are, as does FX.

## 12. Keyboard Interface

### 12.1 Key Names

Keys are referenced by name for the UK command and EP command introducer. Names
are not case sensitive, and a single character names itself.

- Control keys: `control-@` through `control-_`, except for the four below
- Reported keys: `control-shift-a` through `control-shift-z`, `shift-return`,
  `control-return` and `control-tab` (see below)
- Standard keys: `backspace` (CTRL/H), `tab`, `line-feed`, `return`, `delete`, `back-tab`
- Cursor keys: `up-arrow`, `down-arrow`, `left-arrow`, `right-arrow`, `home`, `end`
- Function keys: `function-1` through `function-12`, and with modifiers
  `shift-function-1` to `shift-function-12`, `control-function-1` to
  `control-function-12` and `control-shift-function-1` to `control-shift-function-12`.
  xterm sends these as F13 to F48, and the Ctrl ones keep their former names,
  `function-25` to `function-48`, as well. Higher keys are `function-49` to `function-63`
- Editing keys: `insert-char`, `delete-char`, `page-up`, `page-down`, and the shifted
  forms `shift-left`, `shift-right`, `shift-home`, `shift-end`, `shift-insert-char`,
  `shift-delete-char`, `shift-page-up` and `shift-page-down`, with `scroll-reverse` and
  `scroll-forward` for a shifted up and down arrow
- With CTRL: `control-up`, `control-down`, `control-left`, `control-right`,
  `control-home`, `control-end`, `control-insert-char`, `control-delete-char`,
  `control-page-up` and `control-page-down`. With Shift as well, each is the shifted key
- Other keys: `print`, `pause`, `menu`, and `keypad-center`, the 5 on the keypad with Num
  Lock off, which keeps its former names, `key-b2` and `clear`, as well
- Events: `mouse` (2.1) and `window-resize-event`

Most terminals send the same byte for CTRL and Shift with a letter as for CTRL with
it, and the same for RETURN and TAB with or without a modifier. While the editor has
the screen it asks the terminal for reports that tell these keys apart, in both forms
that terminals offer: the Kitty keyboard protocol, which a terminal with both
favours, and xterm's modifyOtherKeys, which tmux and xterm use. It also reads the CSI
u reports that some terminals can be set to send. A reported key that has no binding
of its own acts as the key the terminal would send without reports, so `shift-return`
is `return` until UK binds it. A terminal that sends no reports ignores the requests,
and its keys are as before. With the Kitty protocol, Alt and Shift with a digit or
symbol arrives as Alt with the unshifted key, as the terminal does not say which
symbol Shift gives.

Setting the environment variable `TCELL_KEYBOARD_PROTOCOL` replaces both requests
with the one it names: `kitty` or `xterm` asks for that protocol alone, and `legacy`
asks for none, for a terminal that handles the reports badly. `auto` leaves the
choice to tcell, which does not query the terminal, so for most terminals it asks
for none either.

In a window (2.2) every key is told apart without reports. CTRL with a key that has no
control character, such as `1`, does nothing.

The `ludwigkeys` program shows the name of each key as it is typed, reading the
keyboard as the editor does; the interrupt character ends it. It names a reported key
by its own name, bound or not.

### 12.2 Default Key Bindings

See Section 2 of the help file for the complete control code mapping. Key bindings can
be remapped using the UK command.

Besides the original's mapping, in both command sets `control-_` undoes a step, as
`UU` does, and `control-y` redoes one, as `-UU` does. Most terminals also send
`control-_` for CTRL and `/`, and for CTRL and `-`. Typed in a command line,
`control-y` keeps its own leading parameter, so a leading parameter typed before it is
an error.

While a command runs, the terminal's interrupt character, usually `control-c`,
interrupts it, and its suspend character, usually `control-z`, suspends the editor,
unless UK has bound it to a command other than the parent process command (UP, or OP
in the new command set). Bound to another command, it waits to be read as a key once
the command is done. Typed at other times each is a key like the rest, and
`control-z` is bound to the parent process command.

## 13. Limits

| Limit | Value |
| ----- | ----- |
| Maximum line length | 32000 characters |
| Maximum lines per frame | Unlimited (bounded by space limit) |
| Maximum frame space (S) | 1,000,000,000 characters |
| Most characters highlighted without `-L` | 2,000,000 per frame |
| Maximum open files | 100 |
| Maximum marks per frame | 9 user marks + Equals + Modified |
| Maximum span name length | 31 characters |
| Maximum compiled code | 4,000 instructions |
| Maximum command recursion | 100 levels |
| Maximum NFA states | 100,000 |
| Maximum DFA states | 10,000 |
| Maximum V commands per span | 256 |

## 14. Command-Line Options

`ludwig [options] [--] [file [file]]` edits the first file, and writes it to the second if
there is one. If the only name given is that of a directory, the editor starts in FILEDIR
with that directory listed, as FD lists it, once any initialization file has been run. No
file is opened, and ER goes to the empty frame LUDWIG.

The initialization file is executed as FX does (8.7), except that it may be missing, or
have no commands in it, only blank lines and comments. Ludwig then starts as it does without
one.

| Flag | Description |
| ---- | ----------- |
| `-c` | Create new file (mutually exclusive with `-r`) |
| `-r` | Read-only mode (mutually exclusive with `-c`) |
| `-i file` | Initialization file (default: `~/.ludwigrc`) |
| `-I` | No initialization file |
| `-s N` | Frame space, in characters (default 100,000,000; see S in 5.6) |
| `-m file` | Memory file, which holds the name of the last file edited, to edit if no file is given (default: `~/.lud_memory`) |
| `-M` | No memory file |
| `-t` | Write the indentation of every line as tabs, and indent with them (see 11.5) |
| `-T` | Write every tab as spaces, and indent with spaces; by default tabs and spaces are written as they are in the frame |
| `-U` | Write the output file as UTF-8 (see 11.3) |
| `-e lf`, `-e crlf`, `-e cr` | End every line written with that line break (see 11.7) |
| `-z`, `-Z` | Take the blanks off the ends of lines written, or keep them (default; see 11.7) |
| `-E` | Ignore `.editorconfig` files (see 11.8) |
| `-n`, `-N` | Write files that end with a line break, or that do not; by default they end as edited (see 11.7) |
| `-b N` | Back up output files, deleting the oldest backup if there are N already (default 1; see 11.4) |
| `-B N` | Back up output files, deleting all but N backups (see 11.4) |
| `-o` | Use the old command language (default) |
| `-O` | Use the new command language |
| `-u`, `-?` | Display a usage message with a brief description of each option |
| `-h` | Enable syntax highlighting (default), by turning option `H` (5.2) on for new frames. The language is chosen when the file is read: by its name, or if no name fits, by its first line. A name that fits several languages, such as `x.h`, is settled by the first 100 lines. A new file is highlighted by its name. Each language is highlighted with a TextMate grammar, or one converted from micro's syntax file for it. In a file of no known language, URLs and email addresses are highlighted. A frame of more than 2,000,000 characters is not highlighted unless `-L` gives its language (11.2) |
| `-H` | Disable syntax highlighting until `EP'O=H'` turns it on (5.2) |
| `-p` | Report the mouse (default; see 2.1) |
| `-P` | Do not report the mouse, so that dragging selects text for the terminal without a modifier key |
| `-C name` | Theme for syntax highlighting, a TextMate theme in VS Code's JSON form (default from `LUD_COLORSCHEME`, else `catppuccin-mocha` with 256 colours and `basic` with fewer). A theme `name` in the `themes` directory of the configuration directory (14.1), `themes/name.json`, replaces a shipped theme of that name. The names of micro's colour schemes that a theme replaced, such as `solarized-tc`, choose that theme, a user's replacement included. A theme's `editorCursor.foreground`, if it gives one as a red-green-blue colour, colours the terminal's cursor, set with OSC 12 where the terminal accepts it; the terminal's own cursor colour is put back with OSC 112 when Ludwig stops or suspends. An unknown name is reported and the shipped default used. So is a user theme that cannot be read, unless the name chooses a shipped theme, which is used instead. `-C list` prints the theme names, shipped and the user's, sorted and each once, and exits |
| `-L name` | Highlight the file as the language `name`, ignoring case, whatever its name and first lines; an unknown name is reported and no file opened. `-L list` prints the language names and exits |
| `-w N` | How far apart tab stops are, 2 to 8 (default 8, or as `.editorconfig` files say; see 11.5) |
| `-F font` | `ludwig-gui` only. The font's family, its size in points, or both, as in `-F "JetBrains Mono 14"` or `-F 14`. A last word that is a number from 4 to 200 is the size. `-F list` prints the families of the monospaced fonts, built in and installed, and exits |
| `-G size` | `ludwig-gui` only. The size of the window as it opens, in characters and lines, as in `-G 120x40`. It opens no larger than the screen |
| `--` | End of options, for a file name that starts with `-` |

### 14.1 Configuration Directory

Ludwig's configuration directory is `$XDG_CONFIG_HOME/ludwig`, or `~/.config/ludwig` where `XDG_CONFIG_HOME` is unset, empty or not an absolute path, on every platform. Where the home directory is unknown or not an absolute path either, there is none. A missing directory is not an error. `~/.ludwigrc` and `~/.lud_memory` are not in it.

`themes/*.json` holds the user's themes, in VS Code's JSON form, named by their file names without `.json`. A file named `list.json` or `.json` is ignored, as is anything at `themes/name.json` that is not a file, such as a directory, which leaves the name to a shipped theme. A user theme is read only when it is chosen, and must have `tokenColors`, which may be empty. Its `include` may name a theme file in the same directory, such as `./base.json`, or a shipped theme by its name and `.json`: the included theme's rules come before the including theme's own, and the including theme's `colors`, `name` and `type` override the included theme's. A user theme that includes its own name builds on the shipped theme of that name. A missing include, an include loop, or JSON that does not parse makes the theme one that cannot be read.

### 14.2 Window Settings

`ludwig-gui.toml` in the configuration directory (14.1) holds settings that only `ludwig-gui` reads, in TOML. The file and every setting in it are optional.

| Setting | Meaning | Default |
| ------- | ------- | ------- |
| `theme` | The theme, as for `-C`. It is used in preference to `LUD_COLORSCHEME` | None |
| `font.family` | The family of an installed font, or of one built in: Monaspace Neon Var or Go Mono | Monaspace Neon Var |
| `font.size` | The font's size in points, 4 to 200 | 14 |
| `window.width` | The window's width in characters, 20 to 1000 | 80 |
| `window.height` | The window's height in lines, 5 to 1000 | 24 |

What is wrong with the settings is reported in the window once it opens. A setting that does not exist is reported with its line and ignored; one out of range is reported and its default used. If the file is not valid TOML, or a value has the wrong type, that is reported with its line and none of the file is used. A font that cannot be found is reported and Monaspace Neon Var used. One that is not monospaced is reported and used, with every character as wide as its widest letter.
