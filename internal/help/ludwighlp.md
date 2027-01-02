<!--
Copyright (C) 1983   C.J.Barter
Copyright (C) 1987
Department of Computer Science, University of Adelaide, Australia

The help on the old command set, in a small part of Markdown. Each
top-level heading starts an entry: the key that H takes, then the title. The
rest can be second- and third-level headings, paragraphs, lists, tables,
definitions, fenced blocks, `code`, **labels** and *placeholders*. A definition
is a line with a term, and then one that starts with a colon. A | in a table
has a \ before it. Text in a fenced block is shown as it is, and should be at
most 77 columns wide. It is shown as code, unless "text" follows the opening
fence. Ludwig fits pages to the screen.

Entries that are the same for both command sets are in sharedhlp.md.
-->

# 0 Help for Ludwig users

- You may ask for the display of any of the sections listed below by typing
  the section number, then pressing `<RETURN>`.
- For help on an individual command, type the command name (e.g. SC), then
  press `<RETURN>`.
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
  7. Release Notes for Ludwig V4.0
  8. Ludwig in a Window

# 1 Ludwig Basic Command Summary

| Symbol | Name        | Action                                          |
|--------|-------------|-------------------------------------------------|
| `A`    | Advance     | Moves forward or backward *n* lines             |
| `C`    | Insert Char | Inserts *n* spaces before Dot                   |
| `D`    | Delete      | Deletes *n* characters                          |
| `G`    | Get         | Gets *n*th occurrence of a string               |
| `H`    | Help        | Help on a command or topic                      |
| `I`    | Insert      | Insert option--typed text is inserted           |
| `J`    | Jump        | Moves Dot left or right                         |
| `K`    | Kill        | Deletes *n* lines                               |
| `L`    | Insert Line | Inserts *n* blank lines above Dot               |
| `M`    | Mark        | Defines a mark.  `nM` defines mark 1..9         |
| `N`    | Next Char   | Gets next occurrence of a character             |
| `O`    | Overtype    | Overtype option--typed text overwrites existing |
| `Q`    | Quit        | Exits from editor                               |
| `R`    | Replace     | Replaces one string with another                |
| `SD`   | Define Span | Defines and names a span                        |
| `SC`   | Span Copy   | Copies a previously defined span                |
| `SW`   | Swap Lines  | Swaps current line with one below (or above)    |
| `"`    | Ditto       | Copies characters from the line above           |

# 2 Control Code Commands

Control codes are mapped to Ludwig commands as follows:

| Key                       | Action                      |                                |
|---------------------------|-----------------------------|--------------------------------|
| `CTRL/@`                  | Not used                    |                                |
| `CTRL/A`                  | Not used                    |                                |
| `CTRL/B`                  | Window Backward             | { Same as WB }                 |
| `CTRL/C`                  | Not used                    |                                |
| `CTRL/D`                  | Delete Char                 | { Same as D }                  |
| `CTRL/E`                  | Window End                  | { Same as WE }                 |
| `CTRL/F`                  | Window Forward              | { Same as WF }                 |
| `CTRL/G`                  | Execute frame COMMAND       | { Same as EX/COMMAND/ }        |
| `CTRL/H` or `<BACKSPACE>` | Delete                      | { Same as ZZ }                 |
| `CTRL/I` or `<TAB>`       | Tab, or insert space        | { See EP'O=T' }                |
| `CTRL/J` or `<LINEFEED>`  | Cursor Down                 | { Same as ZD }                 |
| `CTRL/K`                  | Kill Line                   | { Same as K }                  |
| `CTRL/L`                  | Insert Line                 | { Same as L }                  |
| `CTRL/M` or `<RETURN>`    | Carriage Return             | { Same as ZC }                 |
| `CTRL/N`                  | New Window                  | { Same as WN }                 |
| `CTRL/O`                  | Not used                    |                                |
| `CTRL/P`                  | Type the command introducer | { Same as UC }                 |
| `CTRL/Q`                  | Not used                    |                                |
| `CTRL/R`                  | Cursor Right                | { Same as ZR }                 |
| `CTRL/S`                  | Not used                    |                                |
| `CTRL/T`                  | Window Top                  | { Same as WT }                 |
| `CTRL/U`                  | Cursor Up                   | { Same as ZU }                 |
| `CTRL/V`                  | Not used                    |                                |
| `CTRL/W`                  | Word Advance                | { Same as YA }                 |
| `CTRL/X`                  | Not used                    |                                |
| `CTRL/Y`                  | Redo                        | { Same as -UU }                |
| `CTRL/Z`                  | Parent Process              | { Same as UP }                 |
| `CTRL/[`                  | Not used                    | { Escape sequence introducer } |
| `CTRL/\`                  | Not used                    |                                |
| `CTRL/]`                  | Not used                    |                                |
| `CTRL/^`                  | Insert Character            | { Same as C }                  |
| `CTRL/_`                  | Undo                        | { Same as UU }                 |

While a command runs, the terminal's interrupt character, usually CTRL/C,
interrupts it, and its suspend character, usually CTRL/Z, suspends Ludwig
unless it is mapped to another command.  Typed at other times they are keys
like the rest.  While Ludwig has the screen the terminal gives other control
codes no meaning of its own, so CTRL/S and CTRL/Q do not stop and start
output, though a terminal program or multiplexer may still take some keys.

# 3 Complete Command Summary

| Symbol | Name                | Action                                             |
|--------|---------------------|----------------------------------------------------|
| `A`    | Advance             | Moves forward or backward *n* lines                |
| `BR`   | Bridge              | Bridges any of a set of characters                 |
| `C`    | Character insert    | Inserts *n* spaces before Dot                      |
| `D`    | Delete              | Deletes *n* characters                             |
| `ED`   | Edit frame          | Changes frames, possibly creating a new one        |
| `EK`   | Kill Edit frame     | Destroys a frame and its attributes                |
| `EN`   | Execute Norecompile | Executes commands in a span; no recompilation      |
| `EOL`  | End Of Line         | Tests for end of line                              |
| `EOP`  | End Of Page         | Tests for end of page                              |
| `EOF`  | End Of File         | Tests for end of file                              |
| `EP`   | Edit Parameters     | Shows editor parameters, e.g. margins, options     |
| `EQC`  | Equal Column        | Tests for column position of Dot                   |
| `EQM`  | Equal Mark          | Tests for position of mark *n*                     |
| `EQS`  | Equal String        | String match at Dot                                |
| `ER`   | Edit Return         | Returns to frame which called current frame        |
| `ES`   | Edit Status         | Shows the file, line, column and mode, once        |
| `EX`   | Execute             | Compiles and executes commands in a span           |
| `FB`   | File Back           | Rewinds the input file of the current frame        |
| `FD`   | File Directory      | Lists a directory in frame FILEDIR                 |
| `FE`   | File Edit           | Opens input and output files for current frame     |
| `FF`   | File Settings       | Shows or sets how the file is written              |
| `FGB`  | Global File Back    | Rewinds the global input file                      |
| `FGI`  | Global Input File   | Opens the global input file (- to close)           |
| `FGK`  | Global File Kill    | Closes and deletes the global output file          |
| `FGO`  | Global Output File  | Opens the global output file (- to close)          |
| `FGR`  | Global File Read    | Reads *n* lines from the global input file         |
| `FGW`  | Global File Write   | Writes *n* lines to the global output file         |
| `FI`   | File Input          | Opens input file for current frame (- to close)    |
| `FK`   | File Kill           | Closes and deletes an output file                  |
| `FO`   | File Output         | Opens output file for current frame (- to close)   |
| `FP`   | File Page           | Writes to the output file, reads from input file   |
| `FS`   | File Save           | Saves contents of current frame                    |
| `FT`   | File Table          | Displays a table of currently open files           |
| `FX`   | File Execute        | Read file into frame COMMAND, compile & execute    |
| `G`    | Get                 | Gets the *n*th occurrence of a string              |
| `H`    | Help                | Displays help on a command or topic                |
| `I`    | Insert              | Insert option--typed text is inserted              |
| `J`    | Jump                | Moves Dot left or right *n* characters             |
| `K`    | Kill                | Deletes *n* lines                                  |
| `L`    | Insert Line         | Inserts *n* blank lines above Dot                  |
| `M`    | Mark                | Defines a mark; `nM` defines mark 1..9             |
| `N`    | Next Character      | Get *n*th occurrence of any of a set of characters |
| `O`    | Overtype            | Overtype mode--typed text overwrites existing      |
| `Q`    | Quit                | Exits from editor                                  |
| `R`    | Replace             | Replaces one string with another                   |
| `SA`   | Span Assign         | Assigns text to a span                             |
| `SC`   | Span Copy           | Copies a previously defined span                   |
| `SD`   | Span Define         | Defines and names a span                           |
| `SI`   | Span Index          | Lists all spans and frames                         |
| `SJ`   | Span Jump           | Jumps to the beginning or end of a span            |
| `SL`   | Split Line          | Splits a line in two                               |
| `SR`   | Span Recompile      | Recompiles a span                                  |
| `ST`   | Span Transfer       | Moves a previously defined span (not a copy)       |
| `SW`   | Swap Line           | Swaps a pair of lines                              |
| `UB`   | Remove Blanks       | Removes the blanks at the ends of lines            |
| `UC`   | Command Introducer  | Types the command introducer into the text         |
| `UI`   | Insert Tab          | Inserts a tab into the text                        |
| `UK`   | Key Mapping         | Maps a command string onto a keyboard key          |
| `UM`   | Move Dot            | Moves Dot to a line and column                     |
| `UP`   | Parent Process      | Attaches the terminal to the parent process        |
| `US`   | Subprocess          | Attaches the terminal to a subprocess              |
| `UT`   | Terminal Copy       | Copies text to the terminal's paste buffer         |
| `UU`   | Undo                | Undoes or redoes changes to the frame              |
| `V`    | Verify              | Command Procedure interactive verify               |
| `WB`   | Window Back         | Moves the window back over the frame               |
| `WE`   | Window End          | Moves the window to the end of the frame           |
| `WF`   | Window Forward      | Moves the  window forward over the frame           |
| `WH`   | Window Height       | Sets the height of the window                      |
| `WL`   | Window Left         | Shifts the window left                             |
| `WM`   | Window Middle       | Centres the window on Dot                          |
| `WN`   | New Window          | Redisplays the current window                      |
| `WR`   | Window Right        | Shifts the window right                            |
| `WS`   | Window Scroll       | Enables scrolling with arrow keys                  |
| `WT`   | Window Top          | Moves the window to the top of the frame           |
| `WU`   | Window Update       | Updates the window without a full re-draw          |
| `YA`   | Word Advance        | Advances *n* words                                 |
| `YC`   | Centre Line         | Centres line between margins                       |
| `YD`   | Word Delete         | Deletes *n* words                                  |
| `YF`   | Word Fill           | Places as many words as possible on a line         |
| `YJ`   | Line Justify        | Expands line to fit exactly between margins        |
| `YL`   | Align Left          | Places start of line at left margin                |
| `YR`   | Align Right         | Places end of line at right margin                 |
| `YS`   | Word Squeeze        | Removes extra spaces from line                     |
| `XA`   | Exit Abort          | Aborts Command Procedure                           |
| `XS`   | Exit success        | Command Procedure exit with success                |
| `XF`   | Exit Failure        | Command Procedure exit with failure                |
| `ZB`   | Backtab             | Same as `<BACKTAB>` key                            |
| `ZC`   | Carriage Return     | Same as `<RETURN>` key                             |
| `ZD`   | Cursor Down         | Same as down arrow key                             |
| `ZH`   | Cursor Home         | Same as `<HOME>` key                               |
| `ZL`   | Cursor Left         | Same as left arrow key                             |
| `ZR`   | Cursor Right        | Same as right arrow key                            |
| `ZT`   | Tab                 | Moves to the next tab stop                         |
| `ZU`   | Cursor Up           | Same as up arrow key                               |
| `ZZ`   | Delete              | Same as `<DELETE>` key                             |
| `\`    | Command             | Switch between command and text entry modes        |
| `^`    | Execute String      | Prompts for and executes a Command Procedure       |
| `(`    | Direct Entry        | An unprompted version of Execute String            |
| `"`    | Ditto               | Copies characters from line above                  |
| `'`    | Ditto from below    | Copies characters from line below                  |
| `*`    | Case Change         | Changes case to upper, lower or editcase           |
| `{`    | Left Margin         | Resets the left margin                             |
| `}`    | Right Margin        | Resets the right margin                            |
| `?`    | Invisible Insert    | Insert characters invisibly                        |

## Special Keys

By default these keys do the following.  See UK and Topic 6 to redefine the
action of keys.

| Key           | Name            | Action                                       |
|---------------|-----------------|----------------------------------------------|
| `<RETURN>`    | Carriage Return | Places Dot on next line on margin or indent  |
| `<LINEFEED>`  | Cursor Down     | Moves Dot to next line                       |
| `<TAB>`       | Tab             | Goes to the next tab stop, or inserts space  |
| `<BACKSPACE>` | Backspace       | Moves Dot to left                            |
| `<DELETE>`    | Delete          | Delete the previous character, move Dot left |
| `<BACKTAB>`   | Backtab         | Moves Dot to the previous tab stop           |
| Left  Arrow   | Cursor Left     | Moves Dot to left (same as Backspace)        |
| Right Arrow   | Cursor Right    | Moves Dot to right                           |
| Up    Arrow   | Cursor Up       | Moves Dot to next line                       |
| Down  Arrow   | Cursor Down     | Moves Dot to previous line                   |
| Home          | Cursor Home     | Moves Dot to the home position               |

# 4 Trailing Parameters

For commands which require a string parameter in Command Procedures the
parameter is delimited by any balanced pair of non-alphanumeric non-space
characters, e.g. `G/cat/` searches for the string "cat", using inexact case
matching for alphabetic characters.

In a Command Procedure trailing parameters may include end-of-line's.
Multiple line trailing parameters are restricted to the following commands:
I, R (second parameter), SA (second parameter), UK (second parameter),
and ^.

Multiple line trailing parameters cannot be entered in response to a prompt
in screen mode.

Some characters used as delimiters have a special meaning:

- `"` Indicates exact case matching to the Get, Replace and Equal String
  commands.  No further dereferencing is done.

- `'` Indicates inexact case matching to the Get, Replace and Equal String
  commands.  No further dereferencing is done.

- `` ` `` Indicates a pattern matching template to the Get, Replace and Equal
  String commands (see section 5).  The pattern matcher does its own span
  dereferencing inside pattern specifications.  The rules are consistent with
  Ludwig commands but more extensive.

- `&` The string is to be used as a prompt for interactive parameter entry.

  So `G&What Do You Want ? &` will prompt "What Do You Want ? " instead of
  `"Get    :"`.

  `V&Do it ?&[ i"Done it" ]` will insert "Done it" if Y is answered in
  response to the prompt "Do it ?".

  If the string is empty ("&&") the default prompt for the command is used.

  `R&&With   :&` will use the default prompt for the first parameter
  ("Replace:") and use `"With   :"` as the prompt for the second parameter.

- `$` The string is taken to be a span name, and is replaced by the span
  itself, i.e. the span is dereferenced.

  eg. `g/$name$/` searches for the string which is the contents of the span called NAME,
  `g/$$name$$/` dereferences the span name twice.  i.e. The contents of span called NAME is
  used as the name of the span in which the target string is located.

  Dereferenced spans must contain one line only, unless the command allows
  multiple line trailing parameters.

## Rules for the processing of trailing parameters

Ludwig processes delimiters as follows.  The innermost set of delimiters are
found, the search terminating when `"`, `'` or `` ` `` are encountered.
(Ludwig considers that `"` or `'` or `` ` `` are always the innermost.)
Ludwig then works its way outward, processing the delimited string according
to the function of the delimiter.  If the processing yields a delimited
string, Ludwig processes it according to the same rules, and then resumes
applying the delimiters from the original string.

eg.

- `G/$name$/` uses the contents of the span called NAME.
- `G'$name$'` looks for the string `$name$` with inexact case match. as does
  `G/'$name$'/`.
- `G$name$` is functionally the same as `G/$name$/` and `G$'name'$`.
- `G$&Span name ? &$` prompts "Span name ? " treating the reply as a span
  name, and uses the contents of the named span as the Get target.

The commands R (Replace), SA (Span Assign), and UK (Key Mapping) take
2 trailing parameters.  These are specified so that the outermost delimiter
is also used to separate the 2 parameters.

i.e. `R/1st param/2nd param/`

Inside the outermost delimiters the rules are the same as those for single
parameters.  If the outermost delimiters have a special function then it will
apply to BOTH parameters.  For default prompting use `R&&&`.

Notes on use of Delimiters:

- `R$name$something$` is not the same as `R/$name$/something/`, it IS the same
  as `R/$name$/$something$/`.
- Since `"` and `'` stop further dereferencing, `G/$'$span$'$/` will use the
  contents of the span called `$SPAN$`.

In interactive use the outermost delimiters are implicitly supplied.
`\Gcat<return>` gets the string "cat".  `\G/cat/<return>` looks for the string
"/cat/".  (Here `<return>` is the `<RETURN>` key, and `\` the command
introducer).  However `\G'cat'` looks for the string "cat" rather than the
string "'cat'", because `'` is a special delimiter.

## Help with replies to prompts

In screen mode Ludwig helps with the reply to a prompt for a span, a
frame, a file, a key name, a help topic, or the settings of EP and FF.

As the reply is typed, the names that match it are shown on a line by the
prompt, spans and frames with the start of their text.  Where a command
takes a new name as well as an old one, the line says which it is, such as
"New frame" for ED or "Redefines this span" for SD.

`<TAB>` completes the reply as far as only one name matches.  After that
each `<TAB>` shows the next name that matches, and `<BACK-TAB>` the one before.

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

A reply in special delimiters of its own, such as $name$, is not checked.

# 6 Keyboard Interface

The Key Mapping command UK defines keys by name.  Names are not case
sensitive, and a single character names itself.

control keys
: control-@ .. control-_, but control-h, control-i, control-j and control-m are
  called backspace, tab, line-feed and return

standard keys
: backspace, tab, line-feed, return, delete, back-tab

cursor keys
: up-arrow, down-arrow, left-arrow, right-arrow, home, end

function keys
: function-1 .. function-12, shift-function-1 .., control-function-1 ..,
  control-shift-function-1 ..

editing keys
: insert-char, delete-char, page-up, page-down

with CTRL
: control-left, control-page-up ..

with Shift
: shift-left, shift-page-up .., and for the up and down arrows,
  scroll-reverse, scroll-forward

other keys
: print, pause, menu, keypad-center

reported keys
: control-shift-a .. control-shift-z, shift-return, control-return, control-tab

events
: mouse, window-resize-event

Only a terminal that reports keys tells the reported keys apart, and
until UK binds one it acts as the key the terminal would send otherwise.
The ludwigkeys program shows the name of each key as it is typed.

# 7 Release Notes for Ludwig V4.0

## Changes in Command Names and Control Character Mappings

### Removed Commands

`FA` `FC` `FF`
: The slot number parameters have been removed. These command are no longer
  required.

`UD`
: Replaced by the new UK command.

The following control characters are no longer initially mapped to Ludwig
commands or special functions.

`CTRL/A`
: string invoke

`CTRL/C`
: ZH

`CTRL/Z`
: ZB

`CTRL/]`
: create sub-process

`CTRL/\`
: string define

### Renamed Commands

| Old  | New | Descriptive Name  |
|------|-----|-------------------|
| `FR` | FGR | Global File Read  |
| `FW` | FGW | Global File Write |
| `P`  | FP  | File Page         |
| `\|` | {   | Left Margin       |

### Added Commands

`UC`
: Command Introducer

`UK`
: Key Mapping

`UP`
: Parent Process

`US`
: Subprocess

`}`
: Right Margin

See the appropriate help entry for more information.

## Modified Behaviour of Existing Commands and Features

- **A:** +nA fails without moving Dot when the n'th line is the end-of-file
  line. This command no longer moves Dot when it fails.

- **BR:** +nBR and -nBR are no longer allowed. `-BR` has been redefined to move Dot
  backwards over occurrences of any of the set of characters given in the
  trailing parameter. The characters spanned between Dot and Equals are
  now only from the parameter set. Coupled with the redefinition of `-N`
  this makes command strings such as "-N/0..9/-BR/0..9/" work correctly.
  In interactive mode, BR now prompts for a character set instead of just
  taking the next character from the keyboard.

- **EP:** The following initial settings have been changed: "K=I,
  M=(1,terminal_width), O=(-I,-N,-W)". The sense of O=N has been
  reversed: it means treat carriage return as new line in insert mode.
  The default setting has been changed to O=-N so that the default action
  is unchanged.

- **EQM:** The test for Equals is `EQM/=/` instead of `EQM/0/`.

- **F*:** The slot number parameters have been removed.

- **FGR:** Dot is now positioned at the end of the inserted text, not at the
  beginning.

- **FP:** See "File loading" below.

- **FX:** The frame used by the FX command has been renamed from C to COMMAND.

- **N:** `-N` now leaves Dot to the right of the located character and does not
  fail when all the characters between Dot and beginning of file are in
  the command's character set. See BR. In interactive mode, N now prompts
  for a character set instead of just taking the next character from the
  keyboard.

- **Q:** Attempting to quit when a frame has been modified, has had a file, and
  has no output file now prompts with
  "This frame has no output file--are you sure you want to QUIT?"
  The sense of the question is different and the the positive and
  negative answers are therefore reversed in meaning.

- **SC:** Dot is now positioned at the end of the inserted text, not at the
  beginning.

- **SD:** `0SD` is now illegal; `=SD` should be used.

- **ST:** Dot is now positioned at the end of the inserted text, not at the
  beginning.

- **UK:** All existing uses of the UD command can be rewritten using the revised
  SA command and the new UK command.

  | old usage                        | new usage                                         |
  |----------------------------------|---------------------------------------------------|
  | `/span-name//text`               | SA/span-name/text/                                |
  | `//key-number/commands`          | UK/key-name/commands/                             |
  | `/span-name/key-number/commands` | SA/span-name/commands/ UK/key-name/EN'span-name'/ |

- **YA:** `<YA` moves to the beginning of the current paragraph in all cases. -nYA
  moves to the start of the n'th previous word. Use `0YA` to move to start
  of current word.

- **" and ':** The ditto commands now insert when the keyboard is in insert mode.
  Negative leading parameters are illegal in insert mode.

- **^:** The frame used by the ^ command has been renamed from C to COMMAND.

- **command line:** The command line "ludwig file" will now create a new file if
  the named file does not exist. If the file name was mistyped the user
  can quit immediately and no new file will be created. See file options.

- **control-]:** This key no longer creates a sub-process. The key can be mapped
  onto the new US command to emulate the previous functionality - this
  mapping is not present by default.

- **default frame:** The name of the default frame is now "LUDWIG". ED// is
  equivalent to `ED/LUDWIG/`, but the empty name is not accepted by span
  commands such as SC and ST.

- **Dot, position after text insertion:** Dot is now positioned at the end of the
  inserted text, not at the beginning. This affects the FGR, SC and ST
  commands.

- **Equals:** The Equals Mark is no longer accessible as mark number 0.

- **file loading:** The FI and FE commands now load the input file into the frame
  without an explicit P command. The `-FO` and `-FE` commands write the
  contents of the frame (and the remainder of the input file, if any) to
  the output file without an explicit P command. The "Paging" message has
  been changed to "Loading file".

- **file options:** The options on the command line and those on the `F*`
  commands are now consistent. The options on the `F*` commands are no longer
  just a single character. Thus option "t" is now ambiguous. The old internal
  form of the number option ("#") is no longer accepted. For more
  information on file options use `man ludwig`.

- **frame C:** The frame used by the ^ and FX commands has been renamed from C to
  COMMAND.

- **memory:** The memory is set when the output file is closed rather than when it
  is opened.

- **output files:** Output files are opened with a temporary name and with
  mode 0644. The temporary name is the final name with "-lw" appended to the
  file name. If necessary, a number is also appended to ensure that the name
  does not conflict with any existing file. The file is renamed after the file
  has been written and closed. If this replaces an earlier file, the mode of
  the earlier file is retained.

- **pattern matcher:**
  1. The tests for left and right margin are { and }; to be consistent
     with the new margin setting commands.
  2. Ranges are specified with [ and ] instead of { and }.

- **trailing parameters:** The trailing parameter "?" has been replaced by "&&",
  or "&&&" for commands with two trailing parameters. An empty prompt
  string in any context is replaced by the default prompt string for the
  command. Span names and prompt strings can no longer end with an
  end-of-line.

## New Features

- **EP:** The C option takes a single ASCII character not in the set
  [' ','A'..'Z','a'..'z'] or any key name supported by the keyboard
  interface.

- **FX:** nFX is now implemented.

- **I:** The I command can now have multiple line trailing parameters. This
  makes it easier to insert multiple lines of text in hardcopy and
  non-interactive modes.

  | old usage     | new usage |
  |---------------|-----------|
  | `a`           | `>ji/`    |
  | `li/line 1/a` | `line 1`  |
  | `li/line 2/a` | `line 2`  |
  | `li/line 3/a` | `line 3/` |

- **SI:** The Span Index display no longer displays text beyond the end of a
  span. Spans longer than 31 characters, and spans containing more than
  one line, have "..." printed to show that the display is not the whole
  span.

- **SW:** `>SW` and `<SW` are now implemented, moving the line to the bottom and top
  of the frame respectively.

- **WB:** nWB is now implemented.

- **WF:** nWF is now implemented.

- **WH:** WH with no leading parameter now sets the window to the height of the
  terminal.

- **^:** Repeat counts are now allowed on the ^ command.

- **command introducer:** The command introducer can now be any ASCII character
  not in the set [' ','A'..'Z','a'..'z'], or any key name supported by
  the keyboard interface. This is set by the C option of the EP command.

- **control-P:** This key is now mapped to the new UC command. The key can now be
  remapped without losing the "type command introducer" function.

- **keyboard interface:** The keyboard interface has been redesigned. See help
  section 6.

- **leading parameters:** The leading parameter "+" is allowed wherever the
  leading parameters "+n" or "-" are allowed.

- **Modified mark:** A new mark has been implemented to mark the point of last
  modification of a frame. The mark is undefined until the modified flag
  is set. It is referenced by the leading parameter "%". To test for the
  Modified mark use `EQM/%/`.

- **multiple line trailing parameters:** The syntax of trailing parameters has
  been generalized to allow parameters to contain end-of-line's. Multiple
  line trailing parameters are restricted to the following commands: I,
  R:second parameter, SA:second parameter, UK:second parameter, and ^.

  Multiple line trailing parameters cannot be entered in response to a
  prompt in screen mode.

- **nested execution:** The main executor routine has a recursion limit of 100.

- **output file close:** No new file is created if the frame has not been
  modified.

- **prompted reads:** Replies to prompts can be completed, and earlier replies
  brought back. See section 4.

- **window position:** The window is redrawn in the same position after returning
  from commands such as ER and H.

## Bugs Fixed

- **D:** `0D`, and `@D` with Dot=mark no longer set the modified flag.

- **EK:** The modified flag is no longer set in the current frame.

- **FT:** The bug in displaying long file specifications has been fixed.

- **H:** The delete key is now processed in the internal prompt.

- **K:** `0K`, and `@K` with Dot on the same line as the mark no longer set the
  modified flag.

- **R:** Dot and Equals are moved, and the modified flag set, only after a
  completed replacement.

- **ST:** ST from one frame to another now sets the modified flag in the source
  frame.

- **V:** In non-interactive mode V aborts as if receiving an answer of 'Q'.

- **YA:** The modified flag is no longer set by the YA command.

- **WL:** `>WL` is now a syntax error.

- **WR:** `>WR` is now a syntax error.

- **YJ:** YJ no longer hangs when there is no text between the margins and text
  to the left of the left margin.

- **ZC:** ZC executed on the end-of-file line sets the modified flag.

- **Dot, initial position:** The initial position of Dot in a new frame is
  (left-margin,1) instead of (1,1).

- **initialization:** Failure during execution of the initialization commands no
  longer aborts Ludwig.

- **right margin:** The default setting of the right margin is the terminal width,
  not always 80. Text entry at the right margin without the wrap option
  set now jams properly.

## Changes to the Ludwig command line

- **file options:** The "tab" option is global in meaning, and is applied to all
  output files unless overridden on the FO or FE command.

- **initialize option:** The initialization option is now of the form `-i file`,
  and the default file is `~/.ludwigrc`. The file is executed with the Ludwig
  FX command.

For more information on the command line use `man ludwig`.

# 8 Ludwig in a Window

The program ludwig-gui is Ludwig in a window of its own rather than in a
terminal.  The commands are the same, with these differences:

Closing the window quits.  If there are unsaved edits, Ludwig asks
whether to save them, discard them, or cancel.

Files dropped on the window, or opened from the Finder, each get a
frame, named after the file.  A directory dropped on it is listed.

Cmd-V on a Mac, or Ctrl-Shift-V elsewhere, pastes from the clipboard.

All the keys named in section 6 can be told apart.

UP and US fail, as there is no shell behind the window.

The option `-F` "Font Name 14" sets the font and its size, and `-G` 120x40
the width and height of the window.  `-F` list lists the fonts.  The file
~/.config/ludwig/ludwig-gui.toml keeps such settings; "man ludwig"
describes it.

# A ADVANCE

Moves Dot forwards or backwards through the text by lines, each time
re-setting Dot to column one.  The command will fail if there are
insufficient lines below or above the line containing Dot; however `>A` and `<A`
will never fail.  If the command fails, Dot does not move.

**EXAMPLES:**

` 9A`
: move forward 9 lines

`-9A`
: move backward 9 lines

` 0A`
: move to the beginning of the current line

` >A`
: move to the end of file marker `<End of File>`

` @A`
: move to the line containing mark 1

` =A`
: move to where Dot was previously

**LEADING PARAMETER:** `[none, + , - , +n , -n , > , < , @ ] A`

# BR BRIDGE CHARACTER

Skips over occurrences of any of a set of specified characters.  If the
character at Dot is not in the set specified, Dot does not move, and the
command does not fail.  Exact case matching is used.

**EXAMPLES:**

` BR'a'`
: skip occurrences of the character "a" to the right

`-BR'a'`
: skip occurrences of the character "a" to the left

` BR'abc'`
: skip occurrences of any of "a", "b" or "c"

` BR'aBc'`
: skip occurrences of any of "a", "B" or "c"

` BR'a..z'`
: skip occurrences of any lower case alphabetic character

` BR'0..9'`
: skip occurrences of any numeric string

**LEADING PARAMETER:** `[none, + , - ,    ,    ,   ,   ,   ] BR`

# C INSERT CHARACTER

Inserts *n* spaces to the left of Dot.  With a positive leading parameter,
Dot does not move relative to the beginning of the line, while with a
negative leading parameter, Dot stays on the character it was originally on.
The command will fail to insert any spaces if the requested insertion would
cause the line length to exceed the implementation line length limit (32000
characters).

**LEADING PARAMETER:** `[none, + , - , +n , -n ,   ,   ,   ] C`

# D DELETE CHARACTER

Deletes characters at and to the right of Dot for positive parameters, and
to the left for negative parameters.  The @ parameter specifies the deletion
of all characters between the current position and the specified mark. Note
that the mark can be to the left or the right of Dot.  `@D` also places all
the deleted text into frame OOPS.

**EXAMPLES:**

` 9D`
: delete 9 characters at and to the right of Dot

` >D`
: delete all characters from the current position to the end of line

` -D`
: delete a character to the left of Dot

`@5D`
: delete all characters from Dot to mark 5

` =D`
: delete all characters from Dot to the previous Dot position

**LEADING PARAMETER:** `[none, + , - , +n , -n , > , < , @ ] D`

# E PREFIX E COMMANDS

Commands beginning with "E" fall into 4 categories.

1. Most `E*` commands pertain to Frames.  A Frame is a local editing
   environment, containing its own: marks, input and output files, default
   strings for EQuals-String, Get and Replace, and text.  All Frames are
   named, the default frame has the name LUDWIG.

   Other frames always created by Ludwig are :

   `COMMAND`
   : the command frame.  FX and ^ place commands here and compile and execute
     them.

   `OOPS`
   : all text deleted from any other frame is placed here.

   `HEAP`
   : a special scratch frame.  Used especially by SA and UK.

   The command FD creates FILEDIR, which lists a directory.

   | Symbol | Name            | Action                                      |
   |--------|-----------------|---------------------------------------------|
   | `ED`   | Edit frame      | Changes frames, possibly creating a new one |
   | `EK`   | Kill Edit frame | Destroys a frame and its attributes         |
   | `EP`   | Edit Parameters | Show and/or change editor parameters.       |
   | `ER`   | Edit Return     | Returns to frame which called current frame |
   | `ES`   | Edit Status     | Shows the file, line, column and mode, once |

2. EX and EN execute the contents of spans as Ludwig command code.

   | Symbol | Name                | Action                                        |
   |--------|---------------------|-----------------------------------------------|
   | `EX`   | Execute             | Compiles and executes commands in a span      |
   | `EN`   | Execute Norecompile | Executes commands in a span; no recompilation |

3. `EQ*` The EQUALS commands (see EQ)

4. `EO*` The END OF commands (see EO)

# ED EDIT FRAME

Change editing frames to the frame with the specified name.  If a frame
with that name does not exist, a new (empty) one is created with that name.
Note that the default frame has the name LUDWIG, and that the frame which
holds the current Command Procedure has the name COMMAND.  Frame OOPS
contains all text deleted by the K, `@D`, SA, FX, and ^ commands.  Frame HEAP
is used by the SA command to hold any spans it creates, and by the UK
command.

**LEADING PARAMETER:** `[none,   ,   ,    ,    ,   ,   ,   ] ED`

# EN EXECUTE NORECOMPILE

Executes the compiled code for a span; if there is no compiled code for
the span, the span is compiled first.  Thus a span may be modified, or even
deleted, yet its old code retained and executed.  Compilation can be forced
by the Span Recompile command SR.  The Execute command EX is equivalent to
SR followed by EN.

**LEADING PARAMETER:** `[none, + ,   , +n ,    , > ,   ,   ] EN`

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

# ES EDIT STATUS

Shows the current frame's status in a message, which the next key clears:

```text
src/main.c: line 120, column 14, modified, insert
```

This is the frame's file, where Dot is in the frame, whether there are
changes that have not been saved, and the keyboard mode.  The start of a long
file name is left out.  A file that is not in or below the current directory
has its full name.  A frame with no file is named instead, and a frame that
cannot be edited, such as FILEDIR, is shown as read-only.

ES is not mapped to a key.  To map it to one, use for example:

```
UK/function-2/ES/
```

ES changes nothing and never fails.  In a Command Procedure put it last, as
Ludwig waits for `<RETURN>` if the text on the screen moves after a message.
In batch mode a long file name is not cut.

**LEADING PARAMETER:** `[none,   ,   ,    ,    ,   ,   ,   ] ES`

# EX EXECUTE

Executes the contents of a span as a Command Procedure.  If the procedure
has syntax errors, it will not be executed, and the procedure will be
displayed in its frame, with error messages.  Error messages take the form
of comments, the comment marker (!) pointing to the error.  The erroneous
procedure may be edited; the error messages need not be deleted.  After
returning to the appropriate editing frame (usually by the Edit Return
command ER), the procedure can be re-compiled and executed.

If the procedure fails, a message says where it stopped, for example:

```text
Stopped at line 3 of FIX: G/foo/
```

There is none if an exit handler deals with the failure.  If the procedure
ran another that failed, the command shown is the one that ran it.

**LEADING PARAMETER:** `[none, + ,   , +n ,    , > ,   ,   ] EX`

# G GET

## Interactive Use

Performs a pattern directed string search.  The pattern may be a simple
string, or an expression in a general pattern matching language.  For
patterns which are simple character strings, inexact case matching is the
default.  Exact case matching is performed if the search string is given in
double quotes, e.g. "Cat".  If a null pattern is specified, the Get command
will use the pattern last used in the current frame, if any.  The result of a
search is displayed, and the user is asked to verify the result.  After a
successful search, Dot is at the character after the matched string, and the
Equals mark (=) is the first character of the string.  The position of
Dot and Equals are reversed after a backward search.

## Command Procedure Use

The Get command does not seek verification in Command Procedures, so an
explicit Verify command can be useful, e.g. `G/.../ V&&`  Note that this
Verify command is not part of the Get command.

**EXAMPLES:**

` G'cat'`
: search for the string cat, Cat, CAT etc.

`3G'cat'`
: search for the third occurrence of cat, Cat, CAT etc.

`-G'cat'`
: search backwards through the text for the pattern

` G"Cat"`
: search uses exact case match

` G'cat'=J`
: move to the start of the found string (i.e. the previous position of Dot)

` G'cat'=D`
: delete the found string

With `EP'O=F'`, G goes to its target as it is typed at the prompt, and:

`<TAB>`
: goes to the next match

`<BACK-TAB>`
: goes to the match before

`<BACKSPACE>`
: takes back the last key, `<TAB>` included

`<RETURN>`
: accepts the match shown, which is not then verified

`CTRL/C`
: goes back to where Dot was

`<TAB>` before anything is typed goes to the next match of the last pattern.

**LEADING PARAMETER:** `[none, + , - , +n , -n ,   ,   ,   ] G`

# I INSERT

## Interactive Use

Sets the mode of keyboard entry so that typed characters are inserted into
the text rather than overtyping existing text.  Note that insertion may
cause a line to become longer than the screen width.  Insertion will fail
when the line has reached its maximum length (32000 characters), and at the
right margin when the EP wrap option is turned off.  If the EP newline
option has been turned on, `<RETURN>` will split the line.  (See help on EP.)
The O Overtype command places the editor into the overtyping mode of
keyboard entry.

## Command Procedure Use

The command takes a trailing parameter in Command Procedures; see the
examples below.
*n* is the number of copies to be inserted (Command Procedures only)

**EXAMPLES:**

` I/cat and dog/`
: insert the string "cat and dog" at Dot

`9I/cat and dog/`
: insert the string "cat and dog" at Dot 9 times

` I&&`
: prompts for the text to be inserted

` I&Enter name:&`
: user defined prompt for the text to be inserted

**LEADING PARAMETER:** `[none, + ,   , +n ,    ,   ,   ,   ] I`

# J JUMP

Moves the Dot *n* characters to the right or left in a line.  If the
command cannot move the Dot as far as the leading parameter specifies
(within the implementation line limit of 32000 characters), the
command fails, and the Dot is not moved.

**EXAMPLES:**

` 9J`
: advance the Dot 9 characters to the right, moving the window to the right
  if necessary.

`-9J`
: advance the Dot 9 characters to the left, moving the window to the left if
  necessary

` >J`
: advance to the position after the last non-space character in a line, i.e.
  jump to the end-of-line.  If Dot is past the end-of-line, the command >J
  fails

` <J`
: move the Dot to column 1

` =J`
: jump to the previous Dot position (not necessarily in the same line)

`@9J`
: jump to mark 9 (not necessarily in the same line)

**LEADING PARAMETER:** `[none, + , - , +n , -n , > , < , @ ] J`

# K KILL LINE

Deletes *n* lines and then positions Dot on the next line in the same
column. The command `-K` deletes the line above , but does not move the Dot.
All deleted text is placed in frame OOPS.

**EXAMPLES:**

` 9K`
: delete 9 lines at and below the current line

`-9K`
: delete 9 lines above the current line

` >K`
: delete from the current line to the end-of-page

` <K`
: delete above the current line to the beginning of the page

` @K`
: delete lines from the current line to the line containing mark 1

` =K`
: delete lines from the current line to the previous Dot position

**LEADING PARAMETER:** `[none, + , - , +n , -n , > , < , @ ] K`

# L INSERT LINE

Inserts *n* empty lines above the current line, and positions Dot on the
topmost inserted line, in the same column.  The command `-L` inserts above the
current line, but does not move the Dot.

**LEADING PARAMETER:** `[none, + , - , +n , -n ,   ,   ,   ] L`

# M MARK

Defines a mark in the text at the Dot.  If text containing a mark is
deleted, the mark becomes attached to the first character to the right of
the deleted text.  The commands which use marks are { A D FGW J K SD SW };
for example, @9J moves the Dot to the position of mark number 9.

The marks @( and @) are worked out from the Dot by each command using
them.  With the Dot just after a closing bracket, @( is on the opening
bracket it matches; with the Dot on an opening bracket, @) is just after
the closing bracket it matches.  The text between is the whole group.

**EXAMPLES:**

`  M`
: define mark number 1

` 9M`
: define mark number 9.  Mark numbers range 1..9

`-9M`
: undefine mark number 9

`@)J`
: move the Dot from a ( to just after its matching )

`@(D`
: delete back from just after a ) to its matching (, inclusive

**LEADING PARAMETER:** `[none, + , - , +n , -n ,   ,   ,   ] M`

# N NEXT CHARACTER

Searches for the *n*th occurrence of any of a set of specified characters.
The command fails if there are less than *n* occurrences remaining in the
frame.  Exact case matching is used.

**EXAMPLES:**

` N'a'`
: search for the first occurrence of the character "a" forwards

`-N'a'`
: search for the first occurrence of the character "a" backwards

`9N'a'`
: search for the ninth occurrence of the character "a" forwards

` N'abc'`
: search for the first occurrence of any of "a", "b" or "c"

` N'a..z'`
: search for the first occurrence of any lower case alphabetic

**LEADING PARAMETER:** `[none, + , - , +n , -n ,   ,   ,   ] N`

# O OVERTYPE

## Interactive Use

Sets the mode of keyboard entry so that typed characters are typed over
existing text rather than inserted into the text.  Overtyping will fail at
the right margin when the EP wrap option is turned off.  (See help on EP.)

## Command Procedure Use

The command takes a trailing parameter in Command Procedures; see the
examples below.
*n* is the number of copies to be overtyped (Command Procedures only)

**EXAMPLES:**

` O/cat and dog/`
: overtype the string "cat and dog" at Dot

`9O/cat and dog/`
: overtype the string "cat and dog" at Dot 9 times

` O&&`
: prompts for the text to be overtyped

` O&Enter name:&`
: user defined prompt for the text to be overtyped

**LEADING PARAMETER:** `[none, + ,   , +n ,    ,   ,   ,   ] O`

# S PREFIX S COMMANDS

Except for SW and SL commands beginning with S pertain to Spans.
Spans are named pieces of text delimited by two marks.  Spans are the basic
method of text transport inside Ludwig.  Spans may contain Ludwig command
code, which is executed with EX or EN.  Spans may also be associated with
compiled Ludwig commands (created by SR or EX, and used by EN and EX).

| Symbol | Name           | Action                                                     |
|--------|----------------|------------------------------------------------------------|
| `SA`   | Span Assign    | Assigns text to a span                                     |
| `SC`   | Span Copy      | Copies a previously defined span                           |
| `SD`   | Span Define    | Defines and names a span                                   |
| `SI`   | Span Index     | Lists all spans and frames                                 |
| `SJ`   | Span Jump      | Jumps to the beginning or end of a span                    |
| `SR`   | Span Recompile | Recompiles a span                                          |
| `ST`   | Span Transfer  | Moves a previously defined span (not a copy)               |

The SW and SL commands are useful for fast manipulation of text lines.

| Symbol | Name       | Action                |
|--------|------------|-----------------------|
| `SL`   | Split Line | Splits a line in two  |
| `SW`   | Swap Line  | Swaps a pair of lines |

# SI SPAN INDEX

Displays all span names and the first 31 characters of each span.  All
frames and their attached files are also displayed.

**LEADING PARAMETER:** `[none,   ,   ,    ,    ,   ,   ,   ] SI`

# SL SPLIT LINE

Splits a line in two at the current position.  The characters in the
current line to the left of the current position remain in place, and the
rest of the line is moved to a new line, with the current character
positioned where a `<RETURN>` or ZC command would have placed the cursor.
This will be the left margin, unless the EP indentation tracker option is
turned on.  (See help on EP.)  Dot stays attached to the first character of
the right-hand segment of the line.

**LEADING PARAMETER:** `[none,   ,   ,    ,    ,   ,   ,   ] SL`

# SR SPAN RECOMPILE

Recompiles a span for execution.  The Span Execute command EX
automatically recompiles its span before executing it; the Execute
Norecompile command EN does not do so if compiled code for the span exists.

**LEADING PARAMETER:** `[none,   ,   ,    ,    ,   ,   ,   ] SR`

# ST SPAN TRANSFER

The Span Define command SD, defines and names spans of text; the Span
Transfer command ST inserts a named span into the text, immediately to the
left of Dot.  Note that the span is moved, not copied.

**LEADING PARAMETER:** `[none,   ,   ,    ,    ,   ,   ,   ] ST`

# SW SWAP LINE

Transfers the current line to a position after the *n*th line below it.  With
a negative leading parameter, the line is moved to a position before the *n*th
line above it.  The Dot stays with the line as it moves.

**EXAMPLES:**

`  SW`
: swap the current line with the line below it

` 3SW`
: move the current line 3 lines down

` -SW`
: swap the current line with the line above it

`-3SW`
: move the current line 3 lines up

` @SW`
: move the current line to a position before line with the mark

**LEADING PARAMETER:** `[none, + , - , +n , -n , > , < , @ ] SW`

# U PREFIX U COMMANDS

Commands beginning with U are a miscellaneous group with various
functions.

| Symbol | Name               | Action                                      |
|--------|--------------------|---------------------------------------------|
| `UB`   | Remove Blanks      | Removes the blanks at the ends of lines     |
| `UC`   | Command Introducer | Types the command introducer into the text  |
| `UI`   | Insert Tab         | Inserts a tab into the text                 |
| `UK`   | Key Mapping        | Maps a command string onto a keyboard key   |
| `UM`   | Move Dot           | Moves Dot to a line and column              |
| `UP`   | Parent Process     | Attaches the terminal to the parent process |
| `US`   | Subprocess         | Attaches the terminal to a subprocess       |
| `UT`   | Terminal Copy      | Copies text to the terminal's paste buffer  |
| `UU`   | Undo               | Undoes or redoes changes to the frame       |

# UK KEY MAPPING

This command maps a Command Procedure onto a keyboard key.  It takes two
parameters:

```
UK/key name/command procedure/
```

The key names are defined by the keyboard interface (see Section 6).  The
command procedure may contain multiple lines of text.

The command will fail if the key name is not supported by the user's
terminal.  If the compilation of the command procedure fails, the command
aborts and errors are reported in the same way as by the Execute EX command.
This command is allowed only in screen mode.

If the command procedure consists of a single I or O command, it is
necessary to put the command in ( ).  For example

```
uk/keypad-2/(i"2")/
```

**LEADING PARAMETER:** `[none,   ,   ,    ,    ,   ,   ,   ] UK`

The following definitions are pre-loaded by Ludwig:

| Control keys                | Other keys           |
|-----------------------------|----------------------|
| `uk/control-b/wb/`          | `uk/up-arrow/zu/`    |
| `uk/control-d/d/`           | `uk/down-arrow/zd/`  |
| `uk/control-e/we/`          | `uk/left-arrow/zl/`  |
| `uk/control-f/wf/`          | `uk/right-arrow/zr/` |
| `uk/control-g/ex'command'/` | `uk/home/zh/`        |
| `uk/control-k/k/`           | `uk/backspace/zz/`   |
| `uk/control-l/l/`           | `uk/tab/zt/`         |
| `uk/control-n/wn/`          | `uk/line-feed/zd/`   |
| `uk/control-p/uc/`          | `uk/return/zc/`      |
| `uk/control-r/zr/`          | `uk/back-tab/zb/`    |
| `uk/control-t/wt/`          | `uk/delete/zz/`      |
| `uk/control-u/zu/`          | `uk/insert-char/c/`  |
| `uk/control-w/ya/`          | `uk/delete-char/d/`  |
| `uk/control-y/-uu/`         | `uk/help/h&&/`       |
| `uk/control-z/up/`          | `uk/page-down/wf/`   |
| `uk/control-^/c/`           | `uk/page-up/wb/`     |
| `uk/control-_/uu/`          |                      |

# UM MOVE DOT

This command moves Dot to a line and a column at once.  It takes both in
one parameter:

```
UM/line,column/
```

A number with a sign counts from Dot, and one without counts from the start
of the frame or the line.  The column may be past the end of the text.

The Equals mark is left where Dot was, as by a click of the mouse, so that
`=D` then deletes the text between.  The command fails, moving nothing, if
there is no such line or column.

**EXAMPLES:**

`UM/+2,5/`
: move to column 5, two lines down

`UM/-1,+0/`
: move up a line, in the same column

`UM/12,1/`
: move to the start of line 12

`UM/+3,1/ =D`
: delete to the start of the third line down

**LEADING PARAMETER:** `[none,   ,   ,    ,    ,   ,   ,   ] UM`

# UP PARENT PROCESS

This command suspends the process running Ludwig and transfers control
to the parent shell process.  The shell "fg" command can be used to
resume the suspended process.  This command is not allowed in
non-interactive mode.

**LEADING PARAMETER:** `[none,   ,   ,    ,    ,   ,   ,   ] UP`

# US SUBPROCESS

This command creates a subprocess running the shell specified by the
environment variable SHELL, or "/bin/sh" if the environment variable is
not defined.  The Ludwig process will be resumed when the shell process
terminates.  This command is not allowed in non-interactive mode.

**LEADING PARAMETER:** `[none,   ,   ,    ,    ,   ,   ,   ] US`

# W PREFIX W COMMANDS

Commands beginning with W pertain to the management of the visible window
(the screen).  Normally the window tracks the Dot.  The Dot is restricted to
be within the EP Vertical Margins, and never off the sides of the screen. In
a Command Procedure the screen image is kept up to date, until the Dot moves
off the screen, in which case no further updating is attempted unless a WU
command forces a new screen image to be made, or the Command Procedure
terminates.

| Symbol | Name           | Action                                    |
|--------|----------------|-------------------------------------------|
| `WB`   | Window Back    | Moves the window back over the frame      |
| `WE`   | Window End     | Moves the window to the end of the frame  |
| `WF`   | Window Forward | Moves the  window forward over the frame  |
| `WH`   | Window Height  | Sets the height of the window             |
| `WL`   | Window Left    | Shifts the window left                    |
| `WM`   | Window Middle  | Centres the window on Dot                 |
| `WN`   | New Window     | Redisplays the current window             |
| `WR`   | Window Right   | Shifts the window right                   |
| `WS`   | Window Scroll  | Enables scrolling with arrow keys         |
| `WT`   | Window Top     | Moves the window to the top of the frame  |
| `WU`   | Window Update  | Updates the window without a full re-draw |

# WM WINDOW MIDDLE

Scrolls the window so that Dot is centred between the top and bottom
margins.

**LEADING PARAMETER:** `[none,   ,   ,    ,    ,   ,   ,   ] WM`

# WS WINDOW SCROLL

Scrolls the screen *n* lines with Dot fixed to the text.  When no leading
parameter is given, the arrow keys scroll until some other key is pressed.

**LEADING PARAMETER:** `[none, + , - , +n , -n , > , < ,   ] WS`

# XF EXIT FAIL

## Command Procedure Use

Transfers control out of a Command Procedure by the specified number of
nesting levels; "nesting level" is textual, based on a count of parentheses
only, not dynamic.  Usually used in exit handlers (see Command Procedures).
It signals failure on return.

**EXAMPLE:**

```
>( 5( J[:2XF] ) A[:XS] )  O/*****/
```

Failure of the command J causes execution of its fail handler, which
in this case is the command `2XF`.  Control transfers out by two levels,
i.e. out of both loops.  Because XF signals a failure on exit from the
loop, the entire procedure fails at that point so `O/*****/` is not
executed.

**LEADING PARAMETER:** `[none, + ,   , +n ,    , > ,   ,   ] XF`

# XS EXIT SUCCESS

## Command Procedure Use

Transfers control out of a Command Procedure by the specified number of
nesting levels; "nesting level" is textual, based on a count of parentheses
only, not dynamic.  Usually used in exit handlers (see Command Procedures).
It signals success on return.

**EXAMPLE:**

```
>( 5( J[:2XF] ) A[:XS] )  O/*****/
```

Failure of the command A causes execution of its fail handler, which
in this case is the command XS.  Control transfers out by one level,
i.e.  out of the outermost loop.  Because XS sets the execution status
to "success", `O/*****/` is executed.

**LEADING PARAMETER:** `[none, + ,   , +n ,    , > ,   ,   ] XS`

# Y PREFIX Y COMMANDS

Commands beginning with Y are the word processor commands.  These commands
are used to construct Command Procedures, or may be used in sequence, to
format text according to normal text layout conventions.

| Symbol | Name         | Action                                      |
|--------|--------------|---------------------------------------------|
| `YA`   | Word Advance | Advances *n* words                          |
| `YC`   | Centre Line  | Centres line between margins                |
| `YD`   | Word Delete  | Deletes *n* words                           |
| `YF`   | Word Fill    | Places as many words as possible on a line  |
| `YJ`   | Line Justify | Expands line to fit exactly between margins |
| `YL`   | Align Left   | Places start of line at left margin         |
| `YR`   | Align Right  | Places end of line at right margin          |
| `YS`   | Word Squeeze | Removes extra spaces from line              |

# YA WORD ADVANCE

Word Advance moves to the beginning of the *n*th word, where a word is a
contiguous block of non-blank characters.  `0YA` moves to the beginning of the
current word.  `>YA` moves to the beginning of the next paragraph, and `<YA` to
the beginning of the current paragraph, where a paragraph is a contiguous
block of non-blank lines.

**EXAMPLES:**

```text
before:           Dot
                  v
         hello there freddy
         ^     ^     ^
after:   -YA   0YA   1YA
```

**LEADING PARAMETER:** `[none, + , - , +n , -n , > , < ,   ] YA`

# YC CENTRE LINE

```text
          |                                                      |
            Centre Line places the current line between the left
            and right margins, with an equal number of blanks at
             each end.  YC fails if the line is too long to fit
           between the margins.  Dot is placed at the left margin
          of the next line.  >YC centres a paragraph beginning at
            the current line, where a paragraph is a contiguous
                         block of non-blank lines.
          |                                                      |
```

Suggested use is

```
>YF=J>YC
```

**LEADING PARAMETER:** `[none, + ,   , +n ,    , > ,   ,   ] YC`

# YD WORD DELETE

Word Delete deletes *n* words, where a word is a contiguous block of
non-blank characters.  `>YD` deletes to the beginning of the next paragraph,
and `<YD` to the beginning of the current paragraph, where a paragraph is a
contiguous block of non-blank lines.

**LEADING PARAMETER:** `[none, + , - , +n , -n , > , < ,   ] YD`

# YF LINE FILL

Line Fill places as many words on the current line (between the margins)
as possible, placing words onto the next line, or removing them from the
next line, if necessary.  A word is a contiguous block of non-blank
characters.  If text protrudes to the left of the left margin it is not
moved.  `>YF` will format an entire paragraph, where a paragraph is a
contiguous block of non-blank lines.

Suggested use to format a paragraph is as follows :

Place Dot on the first character of the first word (indented to its
intended position).

Ragged Right Format
: `>YS=J>YF`

Ragged Left Format
: `>YS=J>YF=J>YR`

Left and Right Justified
: `>YS=J>YF=J>YJ`

**LEADING PARAMETER:** `[none, + ,   , +n ,    , > ,   ,   ] YF`

# YJ LINE JUSTIFY

```text
  Line Justify expands the current line by inserting spaces between words so
that the line  fits between the margins.   If text protrudes to  the left of
the  left margin  the protruding  text is  not  modified.  The  line is  not
modified if the  next line is blank.   If the line protrudes  past the right
margin  the command  fails.   >YJ  justifies an  entire  paragraph from  Dot
onward, but will  not expand the last line of  the paragraph.  3YJ justifies
the next  3 lines, but will not expand the last  line of the paragraph if it
is one of them. Dot is placed on the left margin of the next line.
```

Suggested use to justify a paragraph is as follows :

Place Dot on the first letter of the first word of the
paragraph (indented to its intended position).

Then

```
>YS=J>YF=J>YJ
```

**LEADING PARAMETER:** `[none, + ,   , +n ,    , > ,   ,   ] YJ`

# YL ALIGN LEFT

Align Left places the first character of the first word of the current line
on the left margin.  If the line protrudes to the left of the left margin
the command fails.  The Dot is placed on the left margin of the next line.
`>YL` aligns an entire paragraph from Dot onward, where a paragraph is a
contiguous block of non-blank lines.

**LEADING PARAMETER:** `[none, + ,   , +n ,    , > ,   ,   ] YL`

# YR ALIGN RIGHT

```text
     Align Right places the last character of the last word of the current
line on the right margin.  If the line protrudes to the right of the right
 margin the text is not modified.  The Dot is placed on the left margin of
   the next line.  >YR aligns an entire paragraph from Dot onward, where a
                       paragraph is a contiguous block of non-blank lines.
```

**LEADING PARAMETER:** `[none, + ,   , +n ,    , > ,   ,   ] YR`

# YS WORD SQUEEZE

Word Squeeze removes all extra spaces from the current line.  Any series
of multiple spaces is replaced by a single space.  If all the text is to the
right of the left margin then the leading spaces are retained.  Dot is
placed on the left margin of the next line.

Suggested use to format a paragraph is as follows :

Place Dot on the first character of the first word (indented to its
intended position).

Ragged Right Format
: `>YS=J>YF`

Ragged Left Format
: `>YS=J>YF=J>YR`

Left and Right Justified
: `>YS=J>YF=J>YJ`

**LEADING PARAMETER:** `[none, + ,   , +n ,    , > ,   ,   ] YS`

# Z PREFIX Z COMMANDS

Commands beginning with Z are the commands that implement the basic
movement functions in Ludwig.  They are useful within Command Procedures,
since the appropriate key cannot be pressed, and they provide some functions
not available elsewhere in Ludwig.

The keyboard keys only invoke the associated command by default.  It is
possible to map a command string onto any of these keys.

| Symbol | Name            | Action                     |
|--------|-----------------|----------------------------|
| `ZB`   | Backtab         | Same as `<BACKTAB>` key    |
| `ZC`   | Carriage Return | Same as `<RETURN>` key     |
| `ZD`   | Cursor Down     | Same as down arrow key     |
| `ZH`   | Cursor Home     | Same as `<HOME>` key       |
| `ZL`   | Cursor Left     | Same as left arrow key     |
| `ZR`   | Cursor Right    | Same as right arrow key    |
| `ZT`   | Tab             | Moves to the next tab stop |
| `ZU`   | Cursor Up       | Same as up arrow key       |
| `ZZ`   | Delete          | Same as `<DELETE>` key     |

# ZB BACKTAB

Moves to the previous tab position on the line, if any.  Tabs are set by
default on columns 1, 9, 17,... etc.  See command EP for information on
setting tabs.

**LEADING PARAMETER:** `[none, + ,   , +n ,    ,   ,   ,   ] ZB`

# ZC CARRIAGE RETURN

Advances Dot *n* lines; useful in Command Procedures.  If the EP indentation
tracker option is turned off, Dot moves either to the left margin or to
column one if it was to the left of the left margin already.  If the EP
indentation tracker option is turned on, Dot moves to the position of the
first non-blank character of the line which it was on when the ZC command
was executed.  (The behaviour of the indentation tracker is actually more
complex than this, but is best understood by experimentation.)  When working
in insert mode, if the EP newline option is turned on, ZC or `<RETURN>`
behaves as Split Line SL.

**LEADING PARAMETER:** `[none, + ,   , +n ,    ,   ,   ,   ] ZC`

# ZD CURSOR DOWN

Moves Dot vertically down; useful in Command Procedures.

**LEADING PARAMETER:** `[none, + ,   , +n ,    , > ,   ,   ] ZD`

# ZH CURSOR HOME

Moves Dot home; useful in Command Procedures.  Home is the position in
column 1 of the top line of the current screen.  However, in order for Dot
to stay within the upper vertical margin, the screen may scroll downwards
while Dot remains on the character in the home position.  The number of
lines which the screen must scroll depends on the upper margin setting.
(See help on EP.)

**LEADING PARAMETER:** `[none,   ,   ,    ,    ,   ,   ,   ] ZH`

# ZL CURSOR LEFT

Moves Dot left; useful in Command Procedures.  The command `>ZL` moves Dot to
the current left margin, unless it is to the left of the left margin, in
which case it fails.

**LEADING PARAMETER:** `[none, + ,   , +n ,    , > ,   ,   ] ZL`

# ZR CURSOR RIGHT

Moves Dot right; useful in Command Procedures.  The command `>ZR` moves Dot
to the current right margin, unless it is to the right of the right margin,
in which case it fails.

**LEADING PARAMETER:** `[none, + ,   , +n ,    , > ,   ,   ] ZR`

# ZT TAB

Moves to the next tab position on the line, if any.  Tabs are set by
default on columns 1, 9, 17,... etc.  See command EP for information on
setting tabs.

In insert mode the `<TAB>` key inserts space up to there instead, unless
`EP'O=(-T)'` has been set.  UI inserts a tab.

**LEADING PARAMETER:** `[none, + ,   , +n ,    ,   ,   ,   ] ZT`

# ZU CURSOR UP

Moves Dot up; useful in Command Procedures.

**LEADING PARAMETER:** `[none, + ,   , +n ,    , > ,   ,   ] ZU`

# ZZ DELETE

Equivalent to the keyboard DEL key; useful in Command Procedures.
Equivalent to the command sequence `-J` O/ / `-J` when in overtype mode
and `-J` D when in insert mode.

A tab just before Dot is taken as one character.

**LEADING PARAMETER:** `[none, + ,   , +n ,    , > ,   ,   ] ZZ`

# \ COMMAND

Normally, typing at the keyboard causes characters to be entered into the
text being edited, either by overtyping or insertion.  The character "\" is
the default command introducer, and when it is typed, it is not entered into
the text, but enables the keyboard to be used to enter the name of a single
editing command.  The command will be executed if it is valid.

Normally, the command introducer is needed for every command entry.  The
command -\ enables a sequence of editing commands to be entered
interactively without the need for a command introducer.  This facility is
especially useful for hand simulating Command Procedures, but should be used
with care.  The command \ re-establishes normal text entry from the keyboard
(as do the commands O and I).  \ returns Ludwig to the editing mode stored
by the most recent -\ command.  I or O put it into Insert or Overtype modes
respectively.

**LEADING PARAMETER:** `[none, + , - ,    ,    ,   ,   ,   ] \`

# ^ EXECUTE STRING

Provides a line for the interactive specification of a Command Procedure.
Command Procedures entered this way may not be longer than one line on the
screen.  On pressing `<RETURN>`, the command string is placed in frame
COMMAND, the previous contents of which (if any) are placed in frame OOPS.
Frame COMMAND is then compiled, and if there are no syntax errors, executed.
If any syntax errors are detected, frame COMMAND is displayed with the
Command Procedure and error messages.  Error messages take the form of
comments, the comment marker (!) pointing to the error.  The erroneous
procedure may be edited in frame COMMAND; the error messages need not be
deleted.  After returning to the appropriate editing frame (usually by the
Edit Return command ER), the procedure in COMMAND can be re-compiled and
executed by the Execute command EX.  Unless remapped (see the UK command),
CTRL/G is a convenient synonym for `EX/COMMAND/`.

**LEADING PARAMETER:** `[none, + ,   , +n ,    , > ,   ,   ] ^`

# * CASE CHANGE

Changes the case of alphabetic characters.  The command takes a trailing
parameter, either U, L or E (u, l or e) to specify upper, lower or edit case.
The command moves the Dot to the right, or to the left with a negative
leading parameter.  The command remains in effect until a character other
than U, L or E is typed, or the end-of-line is reached.  No trailing
parameter delimiters are required when the Case Change command is used in
Command Procedures.

With a mark the command changes the text between the Dot and the mark,
which may be on another line, and moves the Dot to the mark.  It then ends
without waiting for another U, L or E.

**EXAMPLES:**

` 9*U`
: change nine characters to upper case, from the Dot to the right

`-9*U`
: change nine characters to upper case, from the Dot to the left

` >*L`
: change all characters to lower case, from the Dot to the end of line

` <*L`
: change all characters to lower case, from the Dot to column one

` =*U`
: change all characters from the Dot to the Equals mark to upper case

` >*E`
: Changes The Rest Of The Line To Edit Case (This Is Edit Case)

**LEADING PARAMETER:** `[none, + , - , +n , -n , > , < , @ ] *`

# ? INVISIBLE INSERT

The command allows *n* characters to be entered interactively, and inserted
at the Dot in the current frame.  However, no prompt is issued, character
entry is not echoed, and the insertion does not occur until entry is
complete. The leading parameter > allows text to be accepted invisibly until
`<RETURN>` is entered.  Invisible insert is useful in Command Procedures which
have to prompt for input from the terminal.

**LEADING PARAMETER:** `[none, + ,   , +n ,    , > ,   ,   ] ?`
