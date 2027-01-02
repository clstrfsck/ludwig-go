<!--
Copyright (C) 1983   C.J.Barter
Copyright (C) 1987
Department of Computer Science, University of Adelaide, Australia

The help that is the same for the old and new command sets, in the form that
ludwighlp.md describes. It is read after the file for the command set, so an
entry should be in only one of the two. One that comes to differ between the
command sets belongs in both of their files instead.

Entries are in order of their keys: the numbered sections, then letters, then
symbols in ASCII order. A prefix comes before its commands, as in FG, FGB, FGI.
-->

# 0 Help for Ludwig users

- You may ask for the display of any of the sections listed below by typing
  the section number, then pressing `<RETURN>`.
- For help on a command, type its name (e.g. SC), then press `<RETURN>`.
- If you get lost, type 0 `<RETURN>` to get back here, also pressing `<SPACE>`
  will eventually get you back here.
- `<RETURN>` by itself, returns you back to Ludwig.
- On long help items, `<SPACE>` will get more help on that item, and
  `<BACKSPACE>` goes back. The arrow keys, `<PAGE-UP>`, `<PAGE-DOWN>`, `<HOME>`
  and `<END>` also move through it.

  0. Main Help Menu
  1. Ludwig Basic Command Summary
  2. Control Code Commands
  3. Complete Command Summary
  4. Trailing Parameters
  5. Use of the Pattern Matcher
  6. Keyboard Interface
  7. Old and New Command Names
  8. Ludwig in a Window
  9. Replies to Prompts

# 5 Use of the Pattern Matcher

A pattern definition consists of

```
[<left context> ,] <middle context> [,<right context>]
```

each context being a context free pattern (COMPOUND in syntax).

- defaulting to left and middle if a third pattern is not specified.

When a pattern has been successfully matched, the marks Dot and Equals are
left wrapped around the middle context.

A context free pattern is defined with a regular expression.  `|` is used to
denote OR (alternative). Concatenation is implicit.  Parentheses are used to
structure the expression.  Most elements will take a repeat count parameter.

## Parameters

- Numeric : (positive integers only)
- Kleene star : `*`.  0 or more repetitions.
- Kleene plus : `+`.  1 or more repetitions.
- Range : `[ nn , mm ]` Specifies a range of repetitions *nn* to *mm* inclusive.
  The low bound defaults to 0, the high bound to indefinitely many.  The
  comma is therefore mandatory.
- Negation : `-`.  Applies only to sets.

## Elements of Patterns

### The sets

`A`
: Alphabetic characters.

`U`
: Uppercase alphabetic.

`L`
: Lowercase alphabetic.

`P`
: Punctuation characters, as Unicode defines them.

`N`
: Numeric characters.

`S`
: Space characters.  (non-space is therefore `-S`)

`C`
: All printable characters.

`D`
: Define.  To define a set.

```
D<delimiter> { {char} | {char .. char} } <delimiter>
```

(the syntax is identical to NEXT and BRIDGE) EG.

`D/a..z/`
: is the same as L

`D/a..zA..Z$_0..9/`
: are all the valid characters in a VAX Pascal identifier.

If the delimiters are `$` or `&`, then the standard Ludwig span dereferencing
and prompting mechanisms are used.  The returned span is used as the contents
of a set definition specification.

### Strings

Character strings are delimited with either single or double quotes.  Double
quotes are used to indicate exact case matching, whilst single quotes
indicate inexact case matching.  Dereferencing is allowed within strings if
the string contains only a dereference.  ie.

- `'$fred$'` will use the contents of span fred as a quoted string.
- `'&String : &'` will prompt "String : ", and the input treated as a quoted
  string with inexact case match

(both work with `"` as well, in which case exact case matching is used).

To get the string `$fred$` use `'$''fred$'`, so `$` is not both the first and
last char of the string.

### Marks

`@n`, where *n* is a mark number, is used in a pattern to test for a mark at
the present position.  Note that the presence of a mark where not needed will
not affect the normal execution of the pattern matcher.

### Positionals

`< >`
: are respectively the beginning and end of lines.

`{ }`
: the left and right margins.

` ^`
: the column that the Dot was in when the match started.

Note : The marks and positionals are conceptually in the gaps to the left of
the character in a column.  Also note that it is possible for more than one
positional or mark to appear in exactly the same place.  A pattern can test
for any number of them there, in any order, so `<>` matches an empty line.

### Dereferenced Patterns

A pattern definition may be obtained using standard Ludwig dereferencing
mechanisms.

Note :

1. Dereferenced spans are pattern definitions NOT strings, therefore if a
   string is desired use string dereferencing as described above.
2. Dereferenced spans are Context free patterns and therefore may not contain
   context changes (commas).

## Syntax

Numbers are positive integers, letters are case independent except in literal
strings, delimiters are matching non-alphanumeric characters.

```
PATTERN DEFINITION ::=
  [COMPOUND ','] COMPOUND [',' COMPOUND]
COMPOUND ::=
  PATTERN [ '|' COMPOUND ]
PATTERN ::=
  { ( [ PARAMETER ]( SET | '(' COMPOUND ')' | STRING ))  |
    DEREFERENCE | ( '@' number )  } { ' ' }
PARAMETER ::=
  '*' | '+' | number | ( '[' [ number ] ',' [ number ] ']' )
SET ::=
  [ '-' ] ( 'A'|'P'|'N'|'U'|'L'|'S'|
  ('D' ( DEREFERENCE |
   (delimiter {{character} | {character ".." character}} delimiter)))
STRING ::=
  (''' {character} ''') | ('"' {character} '"') |
  (''' DEREFERENCE ''') | ('"' DEREFERENCE  '"')
DEREFERENCE ::=
  ( '$' span name '$' ) | ( '&' prompt '&' )
```

# 7 Old and New Command Names

These commands have different names in the old and the new command sets.  The
option `-O` starts Ludwig with the new set.

| Old  | New           | Old  | New   | Old  | New   |
|------|---------------|------|-------|------|-------|
| `A`  | `AL`          | `SW` | `TS`  | `ZC` | `KC`  |
| `BR` | `AO`          | `UK` | `KM`  | `ZD` | `KD`  |
| `C`  | `CC`          | `UP` | `OP`  | `ZH` | `KH`  |
| `D`  | `DC`          | `US` | `OS`  | `ZL` | `KL`  |
| `EN` | `SE`          | `WM` | `WC`  | `ZR` | `KR`  |
| `EX` | `SX`          | `WS` | `WM`  | `ZT` | `KT`  |
| `I`  | `KI` and `TI` | `YA` | `AW`  | `ZU` | `KU`  |
| `J`  | `AC`          | `YC` | `TFC` | `ZZ` | `KX`  |
| `K`  | `DL`          | `YD` | `DW`  | `*E` | `TCE` |
| `L`  | `CL`          | `YF` | `TFF` | `*L` | `TCL` |
| `N`  | `AT`          | `YJ` | `TFJ` | `*U` | `TCU` |
| `O`  | `KO` and `TO` | `YL` | `TFL` | `^`  | `TX`  |
| `SI` | `ST`          | `YR` | `TFR` | `?`  | `TN`  |
| `SL` | `TB`          | `YS` | `TFS` |      |       |
| `ST` | `SM`          | `ZB` | `KB`  |      |       |

# 8 Ludwig in a Window

The program ludwig-gui is Ludwig in a window of its own rather than in a
terminal.  The commands are the same, with these differences:

Closing the window quits.  If there are unsaved edits, Ludwig asks
whether to save them, discard them, or cancel.

Files dropped on the window, or opened from the Finder, each get a
frame, named after the file.  A directory dropped on it is listed.

Cmd-C copies the text selected with the mouse, Cmd-X cuts it, and Cmd-V
pastes from the clipboard.  Except on a Mac, use Ctrl-Shift with the same
letters.

All the keys named in section 6 can be told apart.

UP and US, or OP and OS in the new command set, fail, as there is no shell
behind the window.

The option `-F "Font Name 14"` sets the font and its size, and `-G 120x40`
the width and height of the window.  `-F list` lists the fonts.  The file
~/.config/ludwig/ludwig-gui.toml keeps such settings; "man ludwig"
describes it.

# 9 Replies to Prompts

## Changing the reply to a prompt

In screen mode the reply to a prompt can be changed anywhere along it.
Typing always inserts, whatever the keyboard mode.

`<LEFT-ARROW>`, `<RIGHT-ARROW>`
: move a character along the reply

`<HOME>`, `<END>`
: move to its start or its end

`<BACKSPACE>`
: deletes the character before the cursor

`<DELETE-CHAR>`
: deletes the character at the cursor

`<RETURN>`
: takes the whole reply, wherever the cursor is

A reply too long for the screen scrolls sideways.

## Help with replies to prompts

In screen mode Ludwig helps with the reply to a prompt for a span, a
frame, a file, a key name, a help topic, or the settings of EP and FF.

As the reply is typed, the names that match it are shown on a line by the
prompt, spans and frames with the start of their text.  Where a command
takes a new name as well as an old one, the line says which it is, such as
"New frame" for ED or "Redefines this span" for SD.

`<TAB>` completes the reply as far as only one name matches.  After that
each `<TAB>` shows the next name that matches, and `<BACK-TAB>` the one before.
The cursor is left at the end of the reply.

A file's name is completed one directory at a time.  A file whose name
starts with "." is offered only once the "." is typed, and a backup only if
nothing else matches.  Files in another directory are shown after `<TAB>`.

After `-L`, the FI and FE commands are offered the names of the languages
for highlighting.

At the prompts of EP and FF, the line shows the settings that match with
their values now, and what the last one typed would do, such as "Tab Key
Inserts Space: Off, now On".  `<TAB>` completes it.

If the command could not use the name in a reply, such as that of a span
that does not exist, `<RETURN>` beeps and says what is wrong beside the reply,
with a similar name if there is one.  The reply can then be corrected, or
`<RETURN>` pressed again to use it as it is.

`<UP-ARROW>` brings back earlier replies, the latest first, to be changed or
used again.  `<DOWN-ARROW>` goes forward through them to what had been typed.
All prompts for spans share their replies, as do those for frames and those
for files.  Any other prompt has replies of its own, so that G brings back
only what G was given.

If the EP command does not accept its "New Values:", they are left to be
corrected.  `<DOWN-ARROW>` clears them, and `<RETURN>` then leaves EP.

A reply in special delimiters of its own, such as $name$, is not checked
(see section 4).

# EK EDIT KILL

Deletes a frame and its text.  The command will fail if there are files
attached to the frame, the frame is currently being edited, or the
frame is a special frame (COMMAND, OOPS, HEAP, FILEDIR).  The default
frame can be deleted.

**LEADING PARAMETER:** `[none,   ,   ,    ,    ,   ,   ,   ] EK`

# EO PREFIX EO COMMANDS

Commands beginning with EO are used in Command Procedures to test whether
Dot is at the END OF a construct.

| Symbol | Name        | Action                |
|--------|-------------|-----------------------|
| `EOL`  | End Of Line | Tests for end of line |
| `EOP`  | End Of Page | Tests for end of page |
| `EOF`  | End Of File | Tests for end of file |

# EOF END OF FILE

Test if Dot is on the null line at the end of file, which is displayed as
`<End of File>`.

**LEADING PARAMETER:** `[none, + , - ,    ,    ,   ,   ,   ] EOF`

# EOL END OF LINE

Tests that Dot is at the end of line, which is defined to be the position
immediately to the right of the last non-space character in the line.  `>EOL`
tests that Dot is at or beyond the end of line.  `<EOL` tests that Dot is at
or to the left of the end of line.

**LEADING PARAMETER:** `[none, + , - ,    ,    , > , < ,   ] EOL`

# EOP END OF PAGE

Tests if Dot is on the null line at the end of page, which is displayed as
`<Page Boundary>`.  Note that EOP succeeds at end of file as well.

**LEADING PARAMETER:** `[none, + , - ,    ,    ,   ,   ,   ] EOP`

# EP EDITOR PARAMETERS

Each editing frame has a set of parameters, initialized to default values
at frame creation; the parameter values for the current frame may be changed
at any time by the Editor Parameters command.  A "$" prefixed to a parameter
assignment refers to the global default value, and the new value will be
used in new frames.  An empty trailing parameter (`<RETURN>` after the prompt)
produces a display of the current parameters in the following order:

`K`
: keyboard :

  `=I`
  : insert from keyboard (default)

  `=O`
  : overtype from keyboard

  `=C`
  : commands executed from keyboard without command introducer

`C`
: interactive command introducer (default is "\").  The introducer can be a
  single punctuation mark or symbol, or any key name supported by the keyboard
  interface.  This parameter can only be defined in screen mode.

`S`
: how much of its input file a frame reads in (default 100000000 characters,
  at most 1000000000)

`H`
: screen height

`W`
: screen width

`O`
: editor options: (all but A, L and W on by default)

  `=S`
  : Show current options; `$O=S` shows those for new frames

  `=A`
  : Arrows: each tab is shown by an arrow where it starts

  `=B`
  : Matching brackets: the opening bracket that matches a closing bracket
    before Dot, and the closing bracket that matches an opening bracket at
    Dot, are marked

  `=F`
  : Find as typed: G goes to its target as it is typed

  `=G`
  : Search matches: after G, and while R asks, the other matches of the
    target on the screen are marked

  `=H`
  : Highlighting of the text by its language; it is off by default if Ludwig
    was started with `-H`

  `=I`
  : Indentation tracker, `<RETURN>` to current indentation, not margin

  `=L`
  : Line numbers in a gutter at the left of the screen

  `=N`
  : Newline when `<RETURN>` is pressed in insert mode, and `<BACKSPACE>` at the
    start of a line joins it to the line before

  `=T`
  : Tab: `<TAB>` inserts space to the next tab stop in insert mode

  `=V`
  : View the blanks at the ends of lines

  `=W`
  : Wrap at right margin

`M`
: left and right margin settings (default is M=(1,terminal_width)).  The
  character "." represents the column containing Dot.

`V`
: top and bottom margin settings (default depends on terminal height)

`P`
: mouse: `=ON` reports clicks, drags and the wheel (default); `=OFF` leaves the mouse
  to the terminal.  It is for the whole editor.  See MP for what the mouse
  does.

`T`
: set and clear tabs:

  `=(c1,c2,...cn)`
  : for tabs at columns c1,c2,...cn

  `=D`
  : return to default tab setting

  `=S`
  : set a tab at Dot

  `=C`
  : clear a tab at Dot

  `=T`
  : set tabs using the current line as a template

  `=I`
  : insert a line in the text showing tab stops and margins

  `=R`
  : set tabs and margins using the current line as a ruler-- as inserted by
    `T=I`

`I`
: indentation, what new indentation is made of:

  `=T`
  : tabs, as many as fit, and then spaces

  `=S`
  : spaces

  `=A`
  : automatic (default): whichever the nearest indented line has, or if
    there is none, tabs if that is usual for the language of the file, such
    as Go or a makefile

T and I can also come from an .editorconfig file, if they are not set here.

The display ends with the command that would keep O, I and T for every
session, to put in the file ~/.ludwigrc, if they are not as they started.

**EXAMPLES:**

`EP'H=15'`
: set the screen height to 15 lines

`EP'O=I'`
: turn on the indentation tracker

`EP'O=-I'`
: turn off the indentation tracker

`EP'M=(12,70)'`
: set left margin to column 12, right margin to column 70

`EP'M=(20)'`
: set left margin to column 20

`EP'M=(,50)'`
: set right margin to column 50

`EP'M=(,.)'`
: set right margin to current Dot position

`EP'I=T'`
: indent with tabs

`EP'$S=300000'`
: set space for any new frame to 300000 characters

`EP'$O=(w,i,n)'`
: set W,I,N options as global defaults

**LEADING PARAMETER:** `[none,   ,   ,    ,    ,   ,   ,   ] EP`

# EQ PREFIX EQ COMMANDS

Commands beginning with EQ are used in Command Procedures to test whether
Dot is at a particular place, or at a particular piece of text.

| Symbol | Name         | Action                           |
|--------|--------------|----------------------------------|
| `EQC`  | Equal Column | Tests for column position of Dot |
| `EQM`  | Equal Mark   | Tests for position of mark *n*   |
| `EQS`  | Equal String | String match at Dot              |

# EQC EQUAL COLUMN

Tests the relationship between Dot and the specified column.
Column numbers range from 1 to 32000 (an implementation limit).

**EXAMPLES:**

` EQC'9'`
: succeeds if Dot is in column 9

`-EQC'9'`
: fails if Dot is in column 9

`>EQC'9'`
: succeeds if Dot is at, or to the right of column 9

`<EQC'9'`
: succeeds if Dot is at, or to the left of column 9

**LEADING PARAMETER:** `[none, + , - ,    ,    , > , < ,   ] EQC`

# EQM EQUAL MARK

Tests the relationship between Dot and the specified mark.
The Equals and Modified marks are tested for using trailing parameters of
"=" and "%".

**EXAMPLES:**

` EQM'9'`
: succeeds if Dot is at mark 9

`-EQM'9'`
: fails if Dot is at mark 9

`>EQM'9'`
: succeeds if Dot is at, or to the right of mark 9

`<EQM'9'`
: succeeds if Dot is at, or to the left of mark 9

**LEADING PARAMETER:** `[none, + , - ,    ,    , > , < ,   ] EQM`

# EQS EQUAL STRING

Matches a string with the text at and to the right of Dot using inexact
case matching for alphabetic characters.  Exact case matching, pattern
matching etc. are available and use the same pattern matching conventions
as the commands G and R.  Dot moves during the matching process, but
returns to its original position after the match.

**EXAMPLES:**

` EQS'cat'`
: succeeds if Dot is at the start of string cat

`-EQS'cat'`
: fails if Dot is at the start of string cat

`>EQS'cat'`
: succeeds if the text string is equal to or lexically greater than cat

`<EQS'cat'`
: succeeds if the text string is equal to or lexically less than cat

**LEADING PARAMETER:** `[none, + , - ,    ,    , > , < ,   ] EQS`

# ER EDIT RETURN

The Edit Frame command ED changes the editing frame, and in doing so
leaves a back reference to itself in the new frame.  The Edit Return command
ER uses the back reference to return to that frame.  For example, if `ED/B/`
were executed in frame A, then the editor would change frames from A to B.
If ER were then executed in frame B, the editor would return to frame A, as
if `ED/A/` were executed.  A chain of returns is possible (as are cycles!).
Note that ER itself does not leave a back reference.

The window is then as it was when the frame was left, with Dot on the same row
of the screen.

**LEADING PARAMETER:** `[none, + ,   , +n ,    ,   ,   ,   ] ER`

# F PREFIX F COMMANDS

Commands beginning with F pertain to files.  A frame may have one input
file, and one output file.

Commands beginning with FG pertain to Global Files.
Global files are not attached to frames.  (See help entry FG)

| Symbol | Name           | Action                                           |
|--------|----------------|--------------------------------------------------|
| `FB`   | File Back      | Rewinds the input file of the current frame      |
| `FD`   | File Directory | Lists a directory in frame FILEDIR               |
| `FE`   | File Edit      | Opens input and output files for current frame   |
| `FF`   | File Settings  | Shows or sets how the file is written            |
| `FI`   | File Input     | Opens input file for current frame (- to close)  |
| `FK`   | File Kill      | Closes and deletes an output file                |
| `FO`   | File Output    | Opens output file for current frame (- to close) |
| `FP`   | File Page      | Writes to the output file, reads from input file |
| `FS`   | File Save      | Saves contents of current frame                  |
| `FT`   | File Table     | Displays a table of currently open files         |
| `FX`   | File Execute   | Read file into frame COMMAND, compile & execute  |

# FB FILE BACK

Rewinds the input file attached to the current frame, and loads the file
into the frame.

**LEADING PARAMETER:** `[none,   ,   ,    ,    ,   ,   ,   ] FB`

# FD FILE DIRECTORY

Lists a directory in the frame FILEDIR, and changes to that frame.  The
command ER returns to the frame before.  If no directory is given, the one
holding the current frame's file is listed, with Dot on the file, or the
working directory if the frame has no file.  In FILEDIR, the directory shown
is read again.

Each line after the first gives a file's size, when it last changed, and
its name.  Directories come before files.  Hidden files, whose names start
with ".", are left out unless Dot belongs on one, as when FD is used on a
hidden file.

Frame FILEDIR is read-only.  Text cannot be typed into it, and commands
that would change it fail.  Spans can be defined in it, and copied from it
with SC.

Starting Ludwig with the name of a directory, as in "ludwig src/", lists
that directory.

## Keys in the frame FILEDIR

In screen mode these keys have meanings of their own in FILEDIR:

`<RETURN>`
: Edits the file at Dot, or lists the directory at Dot

`<BACKSPACE>`
: Lists the parent directory

`<DELETE>`
: Lists the parent directory

`n`
: Prompts for a name, and starts a new file in the directory, or opens the
  file if there is one already

`g`
: Reads the directory again

`.`
: Shows hidden files, or hides them again

ER goes back to the listing from a file, and the directory is then read
again.  Dot returns to where it was in each directory.

**LEADING PARAMETER:** `[none,   ,   ,    ,    ,   ,   ,   ] FD`

# FE FILE EDIT

Opens both an input and output file for the current frame.  The file
specification argument is used for the input file.  The output file uses the
same file specification with the version number field removed.  If not
given, the default device and directory are used.  This is the normal
command for opening a file in a new frame for editing.

The command `-FE` writes the contents of the frame to the output file,
copies any lines left in the input file to the output file, and closes
both the input and output files.  No output file is created if the
frame has not been modified.

The file name may follow the options described for FO, and `-L` with the
name of a language to highlight the file as, such as `FE'-L python build'`.

## If Ludwig is stopped before the file is saved

In screen mode, if the terminal goes away, as when an ssh connection drops,
or Ludwig is told to terminate or has an internal error, it keeps unsaved
edits.  Those
of each frame with an output file are written beside the file, under its
name with "-lw" added, or "-lw1" and so on if there is such a file already.
The file itself is left unchanged.  Ludwig lists the files kept, unless the
terminal has gone.

To get the edits back, find the newest of these files that is not empty, and
make sure that no other Ludwig is using it.  Compare it with the original,
and then copy it over that, for example:

```
ls -lt notes.txt-lw*
diff notes.txt notes.txt-lw
cp notes.txt-lw notes.txt
rm notes.txt-lw
```

A command that was running may be half done in the file kept.  Nothing is
kept of a frame with no output file.  If Ludwig is killed outright, by
"kill -9" or a loss of power, edits not saved are lost, and the "-lw" file left
is empty or has only part of the text, so do not copy it.

**LEADING PARAMETER:** `[none, + , - ,    ,    ,   ,   ,   ] FE`

# FF FILE SETTINGS

Sets how the output file of the current frame is written, for a file that
is already open.  The parameter is any of the options described for FO:
`-e lf`, `-e crlf` or `-e cr`, `-z` or `-Z`, `-n` or `-N`, `-t` or `-T`, and `-U`.

They apply to the whole file, with what FP has written and what has not
been read yet.  `-t` and `-T` set the I parameter of EP to match.

The frame counts as modified only if saving it would change the file.  UU
does not undo FF.

To drop the settings before saving, use FK, and then FO with the name of
the file.  The edits are kept, but not what FP has written out.

An empty trailing parameter (`<RETURN>` after the prompt) produces a display
of the settings and where each came from.  EP is for how the frame behaves.

**EXAMPLES:**

`FF'-z -n'`
: take the blanks off the ends of lines, and end the file with a line break

`FF'-e lf'`
: end every line with LF

**LEADING PARAMETER:** `[none,   ,   ,    ,    ,   ,   ,   ] FF`

# FG PREFIX FG COMMANDS

Commands beginning with FG pertain to Global Files.  Ludwig may have one
Global Input file, and one Global Output file.  Input may be read into any
frame, and output written from any frame.

| Symbol | Name               | Action                                     |
|--------|--------------------|--------------------------------------------|
| `FGB`  | Global File Back   | Rewinds the global input file              |
| `FGI`  | Global Input File  | Opens the global input file  (- to close)  |
| `FGK`  | Global File Kill   | Closes and deletes the global output file  |
| `FGO`  | Global Output File | Opens the global output file (- to close)  |
| `FGR`  | File Read          | Reads *n* lines from the global input file |
| `FGW`  | File Write         | Writes *n* lines to the global output file |

# FGB FILE BACK (global)

Rewinds the global input file.

**LEADING PARAMETER:** `[none,   ,   ,    ,    ,   ,   ,   ] FGB`

# FGI FILE INPUT (global)

Opens an input file which is not attached to any particular frame, but
which is globally accessible via the Global File Read command FGR, which
reads from the global input file into the current frame.  The command `-FGI`
closes the global input file.  There may only be one global input file.

**LEADING PARAMETER:** `[none, + , - ,    ,    ,   ,   ,   ] FGI`

# FGK FILE KILL (global)

Closes and deletes the global output file.

**LEADING PARAMETER:** `[none,   ,   ,    ,    ,   ,   ,   ] FGK`

# FGO FILE OUTPUT (global)

Opens an output file which is not attached to any particular frame, but
which is globally accessible via the Global File Write command FGW, which
writes to the global output file from the current frame.  The command `-FGO`
closes the global output file.  There may only be one global output file.

**LEADING PARAMETER:** `[none, + , - ,    ,    ,   ,   ,   ] FGO`

# FGR FILE READ (global)

Reads *n* lines from the global input file into the current frame, above the
current line.  Dot is left at the start of the line after those read, and the
Equals mark at the start of the first.

**LEADING PARAMETER:** `[none, + ,   , +n ,    , > ,   ,   ] FGR`

# FGW FILE WRITE (global)

Writes lines from the current frame to the global output file, beginning
with the current line.

**LEADING PARAMETER:** `[none, + , - , +n , -n , > , < , @ ] FGW`

# FI FILE INPUT

Opens an input file for the current frame, and loads the file into
the frame.  The command `-FI` closes the input file attached to the
current frame.

The file name may follow `-L` and the name of a language to highlight the
file as, such as `FI'-L python build'`.

**LEADING PARAMETER:** `[none, + , - ,    ,    ,   ,   ,   ] FI`

# FK FILE KILL

Closes and deletes the output file attached to the current frame.

**LEADING PARAMETER:** `[none,   ,   ,    ,    ,   ,   ,   ] FK`

# FO FILE OUTPUT

Opens an output file for the current frame.  If no trailing parameter is
given, and an input file is attached to the current frame, the output file
specification defaults to that of the input file, with the version number
field removed.

If the frame has no input file, the output file's name decides how its
text is highlighted.

While the file is open, output goes to a file beside it, under its name with
"-lw" added, or "-lw1" and so on if there is such a file already.  This is given
the file's name when it is closed, and has the permissions of any file that it
replaces.

The command `-FO` writes the contents of the frame to the output file,
copies any lines left in the input file (if any) to the output file, and
closes the output file.  No output file is created if the frame has not been
modified.

The file name may follow options for how the file is written: `-e lf`,
`-e crlf` or `-e cr` for its line breaks, `-z` to take the blanks off the ends of
lines, `-Z` to keep them, `-n` to end it with a line break, `-N` to end it with
none, `-t` for tabs in indentation, `-T` for no tabs, and `-U` for UTF-8.

What no option says comes from .editorconfig files in the file's directory
and those above it, if there are any.  `-E` ignores them.

A file is read as UTF-8, or as Latin-1 if it is not UTF-8, and is written in
the encoding it was read in.  A new file is written as UTF-8.  If a Latin-1
file is given a character that Latin-1 does not have, it is written as UTF-8
instead, and Ludwig says so.  A charset in .editorconfig of utf-8 or latin1
chooses the encoding written, and `-U` always writes UTF-8.

**LEADING PARAMETER:** `[none, + , - ,    ,    ,   ,   ,   ] FO`

# FP FILE PAGE

Moves all text above the line containing Dot to the output file attached
to the current frame, if any, and reads more text from the input file, if
any.  The current line is not written out.  Once text is paged to an output
file, it may only be edited again by closing the output file re-opening it
as an input file.

**LEADING PARAMETER:** `[none,   ,   ,    ,    ,   ,   ,   ] FP`

# FS FILE SAVE

The current frame is saved: the contents of the current frame are written
to the output file; the remainder of the input file (if any) is copied to the
output file; the output file is renamed from its temporary name to its
final name; backup copies are created; and a new output file is opened.

The editing environment is not altered.

Edits not yet saved are kept in another file if Ludwig is stopped, as when
its terminal goes away (see FE).

If options given to FE or FO change what is written, such as `-z` to take the
blanks off the ends of lines, the frame then shows what was saved.

**LEADING PARAMETER:** `[none,   ,   ,    ,    ,   ,   ,   ] FS`

# FT FILE TABLE

Displays the current files in a table, giving their status (viz. FI, FO,
FGI, or FGO), read status (EOF if an input file has no further input), an
indication whether the frame to which they are attached has been modified,
the name of the frame to which they are attached, and the file
specification.

**LEADING PARAMETER:** `[none,   ,   ,    ,    ,   ,   ,   ] FT`

# FX FILE EXECUTE

Opens and reads a file into frame COMMAND, closes the file, and then
executes frame COMMAND as a Command Procedure.  The previous contents of
frame COMMAND (if any) are placed in frame OOPS.

**LEADING PARAMETER:** `[none, + ,   , +n ,    , > ,   ,   ] FX`

# H HELP

- To get help on a particular command, enter the command name, and press
  `<RETURN>`.
- You may ask for the display of any of the sections listed below by typing
  the section number, then pressing `<RETURN>`.
- `<RETURN>` by itself, returns you back to Ludwig.
- On long help items, `<SPACE>` will get more help on that item, and
  `<BACKSPACE>` goes back. The arrow keys, `<PAGE-UP>`, `<PAGE-DOWN>`, `<HOME>`
  and `<END>` also move through it.
- Once part of a command name is typed, `<BACKSPACE>`, `<LEFT-ARROW>`,
  `<RIGHT-ARROW>`, `<HOME>` and `<END>` change it as they do the reply to any
  prompt.
- Pressing space will eventually get you to Topic 0.

  0. Help for Ludwig users
  1. Ludwig Basic Command Summary
  2. Control Code Commands
  3. Complete Command Summary
  4. Trailing Parameters
  5. Use of the Pattern Matcher
  6. Keyboard Interface
  7. Old and New Command Names
  8. Ludwig in a Window
  9. Replies to Prompts

For help with the mouse and pasting, type MP.

This command is not allowed in non-interactive mode.

**LEADING PARAMETER:** `[none,   ,   ,    ,    ,   ,   ,   ] H`

# MP MOUSE AND PASTE

In screen mode Ludwig uses the mouse, unless `EP'P=OFF'` or the option `-P`
leaves it to the terminal.

Click
: moves Dot, and sets the Equals mark to where Dot was

Wheel
: scrolls the window

Drag
: selects text, from the Equals mark to Dot; hold the drag at the top or
  bottom of the screen to scroll

Right-click
: copies the text selected, or if there is none, pastes where clicked

## Text that is selected

`<BACKSPACE>` or `<DELETE>` deletes the text, and a paste replaces it.
Commands that take the Equals mark act on it too, so `=UT` copies it and
`=SD'name'` makes it a span.  Typing does not replace it: what is typed goes in
at Dot, and the text is no longer shown as selected.

In ludwig-gui, Cmd-C, Cmd-X and Cmd-V, or Ctrl-Shift with the same letters
except on a Mac, copy, cut and paste too (see section 8).  In a terminal,
copy with a right-click or `=UT`.  A right-click there pastes only what was
copied in Ludwig, as few terminals let their clipboard be read.  Some keep
the right button for a menu of their own.  To select text for the terminal
to copy, hold its modifier key while dragging, which is Shift in most
terminals.

## Pasting from the terminal

Text pasted with the terminal's own paste goes in at Dot as one block, as
it was copied, whatever the keyboard mode.  It is not indented or wrapped,
and nothing in it is run as a command.  One UU takes it all back.

Once a command has been started, by typing "\" for example, a paste is taken
as part of that command.  At a prompt, only its first line is used.

# Q QUIT

Quits the editor altogether.  All lines from frames with attached output
files are written to their corresponding output files.  For each frame with
both an input and an output file attached, any remaining lines in the input
file are copied to the output file.  All files are then closed.  No output file
is created for a frame that has not been modified.

If a frame has been modified but has no output file, Ludwig will display it
at the point of its last modification, and ask if the user wishes to quit.
It asks only if the frame has had a file, or is LUDWIG and is not empty.
Text in any other frame is lost without asking.  The following responses are
possible:

`A`
: will cause Ludwig to disregard all frames in this condition

`Y`
: will disregard this frame but continue checking for others

`N` or `Q`
: will return to editing in the displayed frame

**LEADING PARAMETER:** `[none,   ,   ,    ,    ,   ,   ,   ] Q`

# R REPLACE

## Interactive Use

Performs *n* replacements of one string by another.  Each occurrence is
verified before replacement.  Replying "N" will ignore an occurrence of the
target pattern and search for the next, "Q" will abort the entire command,
"Y" will replace this occurrence and search for the next if more than one
replacement is to be performed, while "A" will perform all remaining
replacements without further verification.  Replying "M" will display more
lines of context aroung this occurrence, in order for the user to verify
replacement.  The command prompts for both the target pattern and the
replacement string unless a `<RETURN>` is given for the first parameter, in
which case they will be the same as used by the previous Replace command in
that frame.  Pattern matching is the same as for the Get command G.

Dot is left after the last replacement and the Equals mark at its start, or the
other way round after replacing backwards.  If nothing is replaced, neither
moves.

## Command Procedure Use

Replacement is not verified (see the Get command).

**EXAMPLES:**

` R/cat/mouse/`
: replace the next occurrence of cat, Cat or CAT etc. by mouse

` R/"cat"/mouse/`
: replace the next occurrence of cat by mouse (exact case match)

` R"cat"mouse"`
: an abbreviation for `R/"cat"/mouse/`

`>R/cat/mouse/`
: replace all occurrences of cat by mouse, from Dot to the end-of-page

`9R/X/Y/`
: replace the next 9 occurrences of x or X by Y

` R&&&`
: prompt interactively from a Command Procedure

` R&this&that&`
: user defined prompt from a Command Procedure

**LEADING PARAMETER:** `[none, + , - , +n , -n , > , < ,   ] R`

# SA SPAN ASSIGN

The Span Assign command SA replaces the contents of a span with a new
piece of text.  If the span does not exist it is created at the bottom of the
frame HEAP.  The old contents of the span (if any) are placed in frame OOPS.

**EXAMPLES:**

`SA/name/Hello/`
: places the text "Hello" in the span called NAME.

`SA/name/$name2$/`
: places a copy of the text in the span called NAME2 in the span called NAME.

`V$Flag$[ SA/Flag/N/ : SA/Flag/Y/ ]`
: replaces the contents of Flag by N if it is currently Y, and Y if N.

**LEADING PARAMETER:** `[none,   ,   ,    ,    ,   ,   ,   ] SA`

# SC SPAN COPY

The Span Define command SD, defines and names spans of text; the Span
Copy command SC inserts a named span into the text, immediately to the
left of Dot.  The command does not delete the original span.

Dot is left at the end of the text inserted, and the Equals mark at its start.

**LEADING PARAMETER:** `[none, + ,   , +n ,    ,   ,   ,   ] SC`

# SD SPAN DEFINE

Defines and names a span between the character at Dot and the character at
a specified mark.  If the mark was before the Dot, then the mark is at the
first character of the span and the Dot is at the character after the end of
the span.  If the mark was after the Dot, the opposite holds.  Once a span
has been defined, it is not dependent on the the mark, nor on its boundary
characters; if either of these are deleted, the span simply contracts.  Span
definition replaces any previous use of that span name, but names of
existing frames cannot be used as span names.  Span names are global to all
frames.  Any non-blank string up to 31 characters in length is a valid name,
but leading and trailing spaces are removed, and alphabetic characters are
converted to upper case.

**EXAMPLES:**

` SD'cat'`
: defines a span named cat between the Dot and mark 1

`9SD'cat'`
: as above, but uses mark 9

`=SD'cat'`
: as above, but uses the previous position of Dot for the mark

**LEADING PARAMETER:** `[none, + , - , +n ,    ,   ,   , @ ] SD`

# SJ SPAN JUMP

Moves Dot to the end of a span (the character to the right of the last
character of the span).  The command `-SJ` moves Dot to the first
character of the span.

**LEADING PARAMETER:** `[none, + , - ,    ,    ,   ,   ,   ] SJ`

# UB REMOVE BLANKS

This command removes the spaces and tabs at the ends of *n* lines, starting
with the line Dot is on.  Dot does not move.  Nothing else removes them but
deleting them, or the commands that lay out text.

`EP'O=V'` shows where they are.

**EXAMPLES:**

`     UB`
: remove them from the current line

`    3UB`
: remove them from this line and the next two

`   >UB`
: remove them from this line to the end of the frame

`   <UB`
: remove them from every line above this one

`(<UB>UB)`
: remove them from the whole frame

**LEADING PARAMETER:** `[none, + , - , +n , -n , > , < , @ ] UB`

# UC COMMAND INTRODUCER

This command types the command introducer character into the text,
inserting or overtyping it according to the current keyboard mode.  The
command fails if the introducer is not an ASCII character.  This command is
allowed only in screen mode.

**LEADING PARAMETER:** `[none,   ,   ,    ,    ,   ,   ,   ] UC`

# UI INSERT TAB

This command inserts a tab at Dot, or *n* of them, and leaves Dot after it.
It inserts in overtype mode too.

A tab reaches to the next tab stop.  Its stops are every 8 columns, or as
set with `-w` on the command line, whatever `EP'T=...'` has set for the `<TAB>`
key.  When the text before a tab changes, the tab gets narrower or wider, so
that it still reaches a tab stop.

The `<TAB>` key inserts tabs or spaces, as `EP'I=...'` says.

**EXAMPLES:**

` UI`
: insert a tab

`3UI`
: insert 3 tabs

**LEADING PARAMETER:** `[none, + ,   , +n ,    ,   ,   ,   ] UI`

# UT TERMINAL COPY

This command copies text to the terminal's paste buffer.  The terminal
then puts the text on its clipboard, if it supports this.  This works over
ssh too.

UT copies the text that the Delete Character command would delete with the same
leading parameter.
It does not delete anything.  The text, Dot and the marks do not change.
Lines are joined with newlines, and tabs are kept.

The terminal does not reply, so UT cannot tell whether the copy worked.
It reports what it sent.  To bring text back in, use the terminal's paste
(see MP).

UT fails if there is nothing to copy, or more than 64 KiB.  It works only
in screen mode.

**EXAMPLES:**

` >UT`
: copy from Dot to the end of the line

`@5UT`
: copy everything from Dot to mark 5

` =UT`
: copy everything from Dot to the previous Dot position

**LEADING PARAMETER:** `[none, + , - , +n , -n , > , < , @ ] UT`

# UU UNDO

This command undoes the changes made to the current frame, a step at a
time.  A step is a command line, a key's command, or a run of typed text.
Undoing a step puts back the frame's text, Dot, modified flag, and the marks
and spans it moved, but not the Equals mark or any set since.  A negative
leading parameter redoes steps undone, if no other change was made since.

`  UU`
: undoes the last step

` nUU`
: undoes the last *n* steps

` >UU`
: undoes every step

` -UU`
: redoes the last step undone

`-nUU`
: redoes the last *n* steps undone

` <UU`
: redoes every step undone

The command fails, changing nothing, if there are fewer steps than asked
for.  Writing lines out to the frame's file forgets the steps before.  The
editor's own frames, such as OOPS, keep none.  A change too large for the
frame's space cannot be undone, nor can those before it; in screen mode, a
message says so.  There, CTRL/_ undoes the last step and CTRL/Y redoes one.

**LEADING PARAMETER:** `[none, + , - , +n , -n , > , < ,   ] UU`

# V VERIFY

Verify looks at the first character of its trailing parameter, and if it is
either a 'y', a 'Y' or a space then the V command succeeds.  If the first
character is an 'a' or 'A' then the V command will not prompt again, and will
always return success.  Entering 'q' or 'Q' causes an ABORT (see XA).  Any
other response is taken as 'n' or 'N' and V fails.

In batch mode V always causes an ABORT, whatever its parameter.

**EXAMPLE:**

`V&Shall I Go On?&`
: prompts "Shall I Go On?"

`V/Shall I Go On?/`
: uses "S" as the answer (watch out for this!)

`V&&`
: prompts "Verify?"

**LEADING PARAMETER:** `[none,   ,   ,    ,    ,   ,   ,   ] V`

# WB WINDOW BACK

Moves the window back over the frame by *n* window heights.

**LEADING PARAMETER:** `[none, + ,   , +n ,    ,   ,   ,   ] WB`

# WE WINDOW END

Moves the window to the end of the current frame.

**LEADING PARAMETER:** `[none,   ,   ,    ,    ,   ,   ,   ] WE`

# WF WINDOW FORWARD

Moves the window forward over the frame by *n* window heights.

**LEADING PARAMETER:** `[none, + ,   , +n ,    ,   ,   ,   ] WF`

# WH WINDOW HEIGHT

Sets the height of the window to *n* lines.  When operating over slow
communications lines it may be convenient to reduce the window height.
When the leading parameter is omitted, the height of the window is set to
the height of the terminal.

**LEADING PARAMETER:** `[none, + ,   , +n ,    ,   ,   ,   ] WH`

# WL WINDOW LEFT

Moves the window *n* characters to the left, if possible.  When no leading
parameter is given, the window is moved 40 characters left, if possible.

**LEADING PARAMETER:** `[none, + ,   , +n ,    ,   ,   ,   ] WL`

# WN NEW WINDOW

Redisplays the current window.  This command is useful when the current
display has become corrupted, e.g. by a transmission error, or by a system
message.

**LEADING PARAMETER:** `[none,   ,   ,    ,    ,   ,   ,   ] WN`

# WR WINDOW RIGHT

Moves the window *n* characters to the right.  When no leading parameter is
given, the window is moved 40 characters right.  Note that the maximum line
length is 32000 characters, and the right margin of the screen cannot move
past column 32000.

**LEADING PARAMETER:** `[none, + ,   , +n ,    ,   ,   ,   ] WR`

# WT WINDOW TOP

Moves the window to the top of the current frame.

**LEADING PARAMETER:** `[none,   ,   ,    ,    ,   ,   ,   ] WT`

# WU WINDOW UPDATE

Ludwig attempts to maintain the display while a Command Procedure is being
executed. If the Dot moves off the screen, no further updating is attempted
until the procedure terminates.  The Window Update command WU can be used
within a Command Procedure to force an update at any time.

**LEADING PARAMETER:** `[none,   ,   ,    ,    ,   ,   ,   ] WU`

# X PREFIX X COMMANDS

Commands beginning with X are the EXIT commands.  These commands are used
within Command Procedures for flow control and error handling.  Any command
in Ludwig can exit with one of three statuses, Success, Failure, or Abort.
Also in a Command Procedure a group of commands (commands within parentheses)
may exit with any of the three statuses.  If a command or a group of commands
is followed by an exit handler the success and failure statuses are used to
select action within the handler.  An Abort exit status causes the Command
Procedure to terminate.  The EXIT XA,XS,XF commands are used to explicitly
cause a group of commands to exit.  The leading parameter indicates the
number of levels of parentheses (textual) that should be exited.

Exit handlers have the form

```
<command> "[" code executed on success ":" code executed on failure "]"
```

If the colon is omitted the code (if any) is assumed to be a success handler.

| Symbol | Name         | Action                              |
|--------|--------------|-------------------------------------|
| `XA`   | Exit Abort   | Aborts Command Procedure            |
| `XS`   | Exit success | Command Procedure exit with success |
| `XF`   | Exit Failure | Command Procedure exit with failure |

# XA EXIT ABORT

## Command Procedure Use

Aborts all Command Procedure execution, no matter how deeply nested
(textually or dynamically), and returns control to interactive keyboard
entry; signals failure on return.

**LEADING PARAMETER:** `[none,   ,   ,    ,    ,   ,   ,   ] XA`

# " DITTO

Copies characters from the line immediately above the Dot, inserting or
overtyping them at the Dot, and moving the Dot to the right.  The command
remains in effect until a key other than " or ' is depressed; thus copying
can be controlled conveniently with repeated entry of the " character.  With
a negative leading parameter, copying moves from right to left.  The command
' copies from the line below.  -" and -' are not allowed in insert mode.

**EXAMPLES:**

`  "`
: copy a character from above the Dot

`  '`
: copy a character from below the Dot

` 9"`
: copy nine characters from above and to the right of the Dot

`-9"`
: copy nine characters from above and to the left of the Dot

` >"`
: copy all characters from above the Dot to the end of line

` <"`
: copy all characters from above the Dot to column one

` >'`
: copy all characters from below the Dot to the end of line

` <'`
: copy all characters from below the Dot to column one

**LEADING PARAMETER:** `[none, + , - , +n , -n , > , < ,   ] "`

# ' DITTO FROM BELOW

Copies characters from the line immediately below the Dot, inserting or
overtyping them at the Dot, and moving the Dot to the right.  The command
remains in effect until a key other than " or ' is depressed; thus copying
can be controlled conveniently with repeated entry of the " character.  With
a negative leading parameter, copying moves from right to left.  The command
' copies from the line below.  -' and -" are not allowed in insert mode.

**EXAMPLES:**

`  '`
: copy a character from below the Dot

`  "`
: copy a character from above the Dot

` 9'`
: copy nine characters from below and to the right of the Dot

`-9'`
: copy nine characters from below and to the left of the Dot

` >'`
: copy all characters from below the Dot to the end of line

` <'`
: copy all characters from below the Dot to column one

` >"`
: copy all characters from above the Dot to the end of line

` <"`
: copy all characters from above the Dot to column one

**LEADING PARAMETER:** `[none, + , - , +n , -n , > , < ,   ] '`

# ( DIRECT ENTRY EXECUTE STRING

The Direct Entry Execute String command "(" is used in exactly the same way as
the command that prompts for a Command Procedure, but it does not provide a
line to type on, nor does it echo the command string to the terminal.  The
command string is submitted for execution by a balancing ")", but the command
string is not copied into frame COMMAND.  Syntax errors are reported by
ringing the terminal bell at the time the error is typed.  Any valid Command
Procedure may be entered this way.  This method of command entry is most
useful for Command Procedures stored in terminal function keys.

**LEADING PARAMETER:** `[ none, + ,   , +n ,    , > ,   ,   ] (`

# { LEFT MARGIN

The command { sets the left margin at the current column and -{ sets it
to the default left margin for the frame.  The left margin is significant
for commands such as `<RETURN>` and Split Line.  The left and right margins
can also be set by the Editor Parameters command EP.

**LEADING PARAMETER:** `[none, + , - ,    ,    ,   ,   ,   ] {`

# } RIGHT MARGIN

The command } sets the right margin at the current column and -} sets it
to the default right margin for the frame.  The right margin is significant
for interactive text entry.  The left and right margins can also be set by
the Editor Parameters
command EP.

**LEADING PARAMETER:** `[none, + , - ,    ,    ,   ,   ,   ] }`
