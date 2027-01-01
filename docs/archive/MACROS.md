# Recording a procedure

> **Archived.** This plan is complete and kept as a historical record, not a
> list of work. It says why a script is written as it is, and what will not
> match. `SPECIFICATION.md` has the exact rules.

This is a design, built a step at a time. `UL` (Learn) writes down what is done at
the keyboard as a command procedure, to be read, edited and then run. The result is a
first draft, not an exact replay. All of it is built.

- `UL/name/` starts recording into a new frame, `name`. `UL` alone stops, and `-UL` abandons it.
- `ED/name/` opens it, to be edited, and `EX/name/` runs it. `>EX/name/` repeats it
  until it fails, so it needs no brackets of its own.
- `UR` (Recall), which the code also has a name for, is not needed.

`UL` is the same in both command sets.

## What it writes

One command to a line, in the command set in use. Finding `foo`, deleting three
characters, typing `bar`, then RETURN and the down arrow twice gives:

```text
G/foo/
3D
I/bar/
ZC
2ZD
```

- **A key** is written as the command it is bound to. The same key again raises the
  count. A key that `UK` bound to a procedure is written as that procedure, in brackets, as
  below.
- **Typed text** is written as `I` or `O`, with a delimiter that is not in it.
- **A reply to a prompt** is written as the command's parameter.
- **A command line** of one command is written as that command, in upper case. One in brackets is
  written as it was typed, except that a key with no character is written as its command.
- **A search** is written only if a match was accepted. Matches passed over with `N`
  are counted, so accepting the second gives `2G/foo/`. Giving up leaves nothing.
- **A replace that asked** is written as what was agreed to. Passing over the first `foo` and
  replacing the second gives `G/foo/`, then `R/foo/bar/`.
- **A cursor key that could not move** is left out. Typed, it only beeps, but in a
  procedure it fails, and would end the procedure there.
- **A paste** is written as `I`, with its lines.
- **The mouse** is written as the commands that do the same, below.
- **What has no command**, such as a key in a directory listing, is written as a
  comment.
- **The command that stops the recording** is left out.

## The mouse

The mouse works as it does when nothing is recorded. What is written comes from where Dot was
before and after, not from the place on the screen:

| Mouse | Written as |
|---|---|
| Click two lines down, at column 5 | `UM/+2,5/ ! click` |
| Drag from there to three lines further down, at column 9 | `UM/+2,5/`, then `UM/+3,9/ ! drag` |
| Backspace on a selection | `=D` |
| Secondary click on a selection | `=UT` |
| Secondary click with none | `UM/+2,5/ ! click`, then the paste as `I` |
| Wheel | nothing, unless it moved Dot, when it is a click |

A click says where, but not why: at the end of the line, say, or on a word. The
comment shows which lines to replace with a search or a word command.

- **Several clicks in a row** are one `UM`, to the last of them, unless the Equals mark is used
  next, as it is then where the click before was. A click after a drag replaces the drag too.
- **A drag** is two `UM` commands however many steps it took, and though it scrolled. The first is left
  out if Dot was already there. One that selects nothing is a single `UM`.
- **What moves nothing** is left out: a click where Dot is, one below the text, which only beeps, or
  one outside the window. It does not stop a count going up. A click in the gutter is column 1.
- **Typing on a selection** does not replace it, so it is `I` or `O` at Dot. A paste does, and is `=D`
  and then `I`.
- **Copy and Cut** in a window of its own are `=UT`, and `=UT` then `=D`.
- **The comment** is part of its command, not a line of its own, so it does not come between
  two commands that belong together.
- **If `UK` binds `MOUSE`** to something else, that is what is written.

### The Equals mark

A click leaves the Equals mark where Dot was, as `UM` does, but the wheel leaves it alone, and so does
a TAB that puts in white space. `I` with several lines, or on the null line, does not leave it at the
start of the text in a procedure, as typing and pasting do. So wherever the commands would leave it
elsewhere, the places of Dot and the Equals mark are noted. If it is used before something else
sets it, two `UM` commands put both right: one to where the Equals mark was, and one back to Dot.
This is also done after undoing, which does not put the mark back, and after a held cursor key that
ended by not moving.

### UM, a new command

`UM/line,column/` moves Dot by line and column at once, and sets the Equals mark to
where Dot was, as a click does. `2A 4J` is two jumps, so it leaves the Equals mark in
the wrong place for a `=D` after it.

- **Line:** `+2` and `-2` count from Dot's line, `+0` is Dot's line, and `12` is
  line 12 of the frame.
- **Column:** `+5` and `-5` count from Dot's column, and `5` is column 5. It may be
  past the end of the line's text.
- **The null line** at the end of the frame counts as a line, as a secondary click below
  the text puts a paste there.
- It fails, moving nothing, if there is no such line or column. It takes no leading
  parameter.

The mouse and `UM` share the code that moves Dot. `UM` is of use by itself:
`UM/+3,1/ =D` deletes from Dot to the start of the third line down. The name is free
in both command sets.

## Helping the script to work

- **What a key did is written, not only its name.** Text that wrapped is written as
  an insert for each line with `SL` between them, and TAB as `ZT` or as the
  white space it put in.
- **Undo takes commands back out.** `UU` in a procedure is not the same as `UU`
  typed: it undoes the whole procedure so far. So undoing while recording removes the
  commands of the steps undone, and redoing puts them back. Undoing past the start of
  the recording is written as a comment.
- **Rubbing out is tidied.** `helo`, rubout, `lo` gives `I/hello/`, not three
  commands.
- **A failed script says where it stopped.** Now it only beeps. A procedure run by a
  typed `EX` would say `Stopped at line 3 of FIX: G/foo/`. This helps with every
  procedure, not only recorded ones. Compiled code has to keep the line each
  command came from. A failure dealt with by a handler says nothing. A `>EX` that
  ends by failing does say so, which also shows whether it ended where it should.
  The details are below.

One `UU` already undoes all that a script did, so it is safe to try.

### Where a script stopped

- `EN`, `FX`, `^` and CTRL/G say so as `EX` does, and `SX`, `SE` and `TX` in the new command
  set. `FX`, `^` and CTRL/G name the frame COMMAND, which holds what they ran.
- A key bound to just an `EX`, such as `>EX/fix/`, says so. One bound to several commands is a
  procedure with no name, and only beeps.
- A failure inside a nested `EX` is given as the line of the outer procedure that ran it.
- `XF` and `XA` are given as the place, unless a handler deals with the `XF`. A handler after
  the `EX` on the command line counts too.
- A command's own message comes first.
- An interrupt says nothing. Nor does a procedure that does not compile, which shows its
  error in its frame.
- Batch mode says so before `COMMAND FAILED`. The commands on standard input count as typed.
- The initialization file still fails without a message.
- In the script above the `G` is the likely command to fail, as `D` succeeds past the end of
  a line.

## Why the commands are not nested

Each command could go in the success handler of the one before,
`G/foo/[3D[I/bar/]]`, so that it runs only if that one worked. A plain sequence
does this already: a command that fails with no handler ends the procedure. A
handler, even an empty one, also makes the failure count as handled:

| Procedure, on three lines that each have a `foo` | Result |
|---|---|
| `>(G/foo/ 3D I/bar/)` | Changes all three, and stops |
| `>(G/foo/[3D[I/bar/]])` | Never stops |
| `>(G/foo/[3D[I/bar/:XF]:XF])` | Changes all three, and stops |
| `G/zip/ I/after/`, with no `zip` | Fails, inserting nothing |
| `G/zip/[I/!/] I/after/`, with no `zip` | Inserts `after`, and succeeds |

So nesting would lose the failure that ends a loop, unless every level also had
`:XF`. A plain list is also easier to edit: a line can be added, removed or moved
without matching brackets. A handler is best added by hand, where a failure should
do something: `G/foo/[3D I/bar/:I/none/]`.

## What will not match

**Keys whose effect depends on the window**, such as the paging keys, are written as
the key's command, and may land elsewhere on other text.

**A key's procedure that leaves more than itself.** In brackets, `XA`, `>XS` and `2XS` end the
whole script, where typed they end only what the key does.

**A key's procedure that uses a key bound since.** `UK` compiles a procedure with the bindings of
the time, but a script uses those there are when it is run.

**A procedure that failed as the Equals mark was not set**, such as a typed `(=D A)`, may work in
the script, as a `UM` written for the wheel sets the mark. It could then delete text.

**Tabs in a paste, and white space that option `I` put in**, become spaces.

**Columns on a line with tabs in it.** Typed, a tab is fitted again after each command that moves it,
but in a script only once the whole script ends. So after `I/x/` before a tab, `>J` goes a column
further than it did when typed, and what follows is out by as much.

**The Equals mark after text that had to be split**, as its line was too long for a frame, is at the
start of the second part.

**`UU` inside a procedure** is not followed, so the steps it undoes stay.

**User mark 9** is lost where rubbing out joins two lines.

**A mark or setting made between a change and its undoing** is kept, but a mark may be elsewhere.

**Text that wraps on a line of only blanks**, with option `I`, may lose the indent.

## How it would work

`GetKey` and `TakeBackKey` record nothing, as a key alone does not say what it did. What was done
is noted where it is done: by typing and wrapping, by the loop of a held cursor key for each press
that worked, by the compiler for a command line, and where a prompt or a question is answered. The
notes are kept in steps that match those of the history, so that undoing can take them out. The list
is turned into text when recording stops.

### What each thing becomes

- **Names** are those of the command set in use, by the keys as they are bound when it is written.
  Text has the first of `/ | ~ #` and so on that is not in it. If all are, it is split in two.
  Text that would mean something as a parameter, such as `"x"`, is written as `I/'"x"'/`.
- **The count goes up** for the same command, in the same direction, with the same parameters. It
  does not for `G`, nor `YD`, where a count is not the same as doing it over again, nor where the
  Equals mark is used before something else sets it, as a count would leave it elsewhere.
- **A procedure is written as a whole**, and what is done inside it is not noted. This goes for a key's
  procedure, brackets on a command line, and `EX`.
- **A procedure that fails part way** is written with an empty handler, as in `(A 3D G/zip/)[]`, as
  whoever typed it went on. So `>EX/fix/` gives `>EX/fix/[]`. Any other command that fails is left
  out, unless it changed something or moved Dot, when it has the handler too.
- **A line break or a tab typed in a parameter** on a command line is a space, as it is in the text.
  RETURN is kept there as the character that it puts in.
- **A line too long for a frame** is split: text in two halves, and a command line before one of its
  commands. If a single command is too long, it becomes a comment.
- **An interrupt** leaves out the command, or makes it a comment if it had already done something.
  Typing before it is kept.
- **An empty reply** that means the last target is written as that target.
- **Down onto the null line** is written as `UM/+1,+0/`, as `ZD` fails there in a procedure.
- **Text that wrapped** is an insert for each line. If the word that moved was there before, it is
  jumped over instead.
- **RETURN** is `SL` where it split the line, and `ZC` where it moved.
- **Rubbing out** is `-D`, or `ZZ` in overtype mode. Where it joined two lines, it is `9M`, `-A`, `>J`
  and `@9D`.
- **`?`** is written without its text, which is not shown when it is typed either.
- **`EP` and `FF`** at their prompts are a command for each reply.
- **Help, `XS`** and changes to the size of the window are left out.
- **The keyboard mode** that recording began in is set by a first line, `EP/K=I/` or `EP/K=O/`, but only if
  something in the script depends on it: a ditto, `ZZ`, `ZC` with option `N` on, `UC` in a procedure, or
  a parameter that looks it up, such as `?ludwig-insert_mode?` in the new command set. These count
  inside a procedure too. It is not needed once the script has set the mode itself, even to what it already was. If recording began
  in command mode, `-\` follows it. The script leaves the mode as set. Undoing does not put the mode
  back, so it may have to be set again further on where changes were undone or redone.
- **`I` and `O` alone**, in the old command set, are `EP/K=I/` and `EP/K=O/`, as in a procedure they put
  in text.
- **Undoing** takes out moves made since the change as well, as it puts Dot back. Clicks, drags and
  a copy with the mouse are among them. A click that pasted is taken out with its paste.

### The text of a key's procedure

`UK` keeps the text of a procedure with the key, already in brackets, so that a key bound
to `A 3D` can be written as `(A 3D)`, and pressed twice as `2(A 3D)`.

- **Lines and comments** are kept. After a comment at the very end, the closing bracket goes on a
  line of its own, or it would be part of the comment.
- **Text after `<>`**, which ends the commands of a span, is left out.
- **One command with a leading parameter**, such as `2D`, is a procedure, and so is `I` or
  `O` alone.
- **Any other single command** has no text, as `UK` stores the command and its parameter, with its
  delimiter, and loses nothing but comments. It is written as a key with a default
  binding is, which has no text either: from the command.
- **Binding the key again** replaces the text or removes it. If `UK` fails, the key keeps its
  old procedure and text.
- **`KM`**, and `UK` in the initialization file, are the same command, so they keep it too. The text
  is in the command set in use, which cannot change in a session.

The text kept to say where a script stopped is of no use here. It is for each command, without
comments or brackets, and is cut to 40 columns of one line.

### UL

- **`UL/name/`** makes the frame, and says `Recording into NAME.` If a span or frame `name` exists,
  it fails rather than replace it.
- **`UL` typed while recording** stops at once, as there is no name to ask for. A key bound to
  `UL&&` so starts and stops.
- **It says how many commands were written**, not counting comments. If there are none, the frame
  is left empty.
- **The frame is always there to write to**, as `EK` refuses to kill it during the recording. If it
  has text, the script goes after that, and is not mixed with it.
- **`-UL`** abandons the recording. The frame goes too, unless it has text or is being edited, so that
  the name can be used again.
- **It is refused** in a procedure, in brackets on a command line, and out of screen mode.
- **An interrupt** abandons a command, not the recording. Quitting abandons it.
- **`ES`** shows `recording` meanwhile.

## Trial

This was before any of it was built. The ten sequences are now unit tests, and all give the same text,
as do those for the rules that the trial left out.

A throwaway recorder, about 60 lines, was driven with ten short key sequences, and
each script run on a fresh copy of the text.

- **Seven gave the same text as typing:** the example above with more typing, a
  match passed over, a search given up, a mistake rubbed out, counts typed on
  command lines, words, and a replace.
- **Two differed** because of cursor keys that could not move, before the rule
  above that leaves them out. That rule has not been tried.
- **One differed** because typed text wrapped, before the rule above for that.

Further runs showed that `>EX` repeats a script and ends, that RETURN and TAB come out
right with options `N` and `T` set in the script, that a script with `UU` in it goes
wrong, and that a failure gives no message. `UM`, the rules under "Helping the script
to work", recording the mouse, pastes, `UK` procedures, overtype mode and the new
command set have not been tried.

## Steps

One branch, a commit for each:

1. **`UM`**, shared with the mouse. (Done.)
2. **A failed `EX` says where it stopped.** (Done.)
3. **`UK` keeps the text of a procedure.** (Done.)
4. **Recording**, from what is done to a list of commands, with unit tests. (Done.)
5. **`UL`**, writing the frame, and `ES`. (Done.)
6. **The mouse.** (Done.)

Each brings its own part of the specification, both help files, `ludwig.1` and
`NEW-FEATURES.md`. The last marked item 5 of `IMPROVEMENTS.md` as done.

Tests type a sequence, run its script on the same text, and compare the two.
