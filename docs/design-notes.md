# Design notes

Why some of Ludwig's newer features and internals are as they are, and what was
considered and turned down. What they do is in [`SPECIFICATION.md`](../SPECIFICATION.md)
and the help, and how the code fits together is in [`architecture.md`](architecture.md).

## Text storage

**Lines are objects.** An edit moves text only within its line. A single gap buffer
would shift up to the whole file between distant edits, need a line index besides, and
adjust every mark on every edit.

**A piece table was turned down.** It would come close to 1 times the text in memory, but
marks, the screen, highlighting and about 370 direct uses of a line's text would be
rewritten, to save roughly 250 MB on a 100 MB file.

**A line is 64 bytes,** and a test holds it to that. A new field needs another to shrink,
or the line moves to the 80-byte size class. What few lines have goes in `lineExtras`.

**Lines do not link to their neighbours.** `Next` and `Prev` come from the index, at about
2.5 and 3.2 ns. To walk many lines use `Lines`, `LinesFrom` or `LinesBetween`, at 0.9 ns.

**Lines read from a file share 64 KiB blocks.** Each takes a piece of exactly its length,
so an edit in place cannot touch a neighbour, and gets its own buffer when it grows.
Lines of 8 KiB or more, or with wide characters, have their own from the start.

Reading 1,000,000 lines:

| Line length | Bytes a line | Load time |
|---|---|---|
| 10 characters | 84 | 0.10 s |
| 40 characters | 114 | 0.27 s |
| 80 characters | 154 | 0.50 s |

**Slack is trimmed when a command ends,** not when Dot moves. Commands move Dot many times
as they run, and a replace changes lines that Dot never visits. Slack counts against the
frame's space, so it cannot just be left.

**A gap buffer for each line would save little.** Shifting the rest of a 1 MB line takes
about 8 µs, and the screen and highlighter read the whole line on each keystroke anyway.
It is worth another look only for lines of tens of megabytes.

**Tab stops are a width and a list of exceptions.** A list of every stop would grow with
the line length limit.

**Undo saves only the text an edit replaces.** Each change also counts 100 bytes towards
the history's limit, so that many tiny ones cannot take memory without counting.

## The screen

**There is no status line.** It would cost a row on every screen, and Ludwig's style is the
full screen for text, with messages that come and go. `ES` shows the status once.

**Large frames are not highlighted.** Highlighting runs at about a megabyte a second, so a
frame of more than 2,000,000 characters needs `-L` to give its language.

## Bracket marks, `@(` and `@)`

- **They mark the whole group,** brackets included. Marks at the inner ends would make
  deleting the contents one command, but `@)J` and `@(J` would no longer go back and forth.
- **They are defined only at a bracket.** Falling back to the enclosing group would let Dot
  one column off make `@)D` quietly delete a larger group.
- **They are worked out when used,** so they cost nothing until then and are never out of
  date.
- **Brackets in strings and comments count.** Skipping them by the highlighter's scopes
  would make the same `@)D` delete different text by how Ludwig was started. Guessing from
  quotes fails across languages and in prose. vi's `%` has the same rule.

## The clipboard

`UT` only copies. Most terminals refuse or prompt for reading the clipboard, and their own
paste brings text in. A reserved span name was turned down, as a span is live and two-way
and the clipboard is neither.

## Prompts

- **`internal/terminal` knows nothing of spans or files.** A parameter's `names` in
  `commands.go` says what it names, and `tparAnalyse` turns that into a
  `terminal.ReplyHelp`, which finds the matches and checks the reply.
- **A doubtful name is queried, not refused.** A second RETURN submits it, so a procedure
  that expects the command to fail still can.
- **Replies that start with a delimiter are not checked,** as `$name$`, `?item?` and
  `&prompt&` are not themselves the name.
- **Directories other than the current one are read only on TAB,** as they may be large or
  remote.
- **Batch mode is untouched.** It reads replies separately.

## The directory browser, `FILEDIR`

- **One frame, reused.** A frame for each directory would leave many behind, with names
  that clash, and `ER` would step back through them all.
- **Read-only is a property any frame can have,** not a check for this one. Users cannot set
  it yet. An option for it would have to settle what happens to an output file the frame
  already has.
- **The entry behind each line is remembered,** not read back from its text, so an edit that
  slipped through could not open the wrong file.
- **It only browses.** Renaming, copying and deleting would raise harder questions: files
  open in a frame, confirmation, and whether deleting uses the trash. `r`, `c`, `d`, `m` and
  `x` are left free for them.

## The help

- **Entries the same in both command sets go in `sharedhlp.md`.** Only a whole entry can be
  shared. Filling in command names would share more, but make the files harder to read.
- **No release notes.** `NEW-FEATURES.md` lists what is new, and a second copy would go out
  of date.
- **Entry 0 just fits a screen of 24 rows,** so a tenth section needs a row saved there.
