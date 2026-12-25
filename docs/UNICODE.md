# Unicode support

Ludwig mixes up bytes and characters. The file reader decodes UTF-8 but
stores the encoded bytes, so every column, length and edit counts bytes. In
a few places this loses or corrupts text. This document records where this
started, how characters are stored, and the work needed for proper Unicode
support, in the order it should be done.

## Status

| Stage | State |
|---|---|
| 1. Reading and writing files | Done |
| 2. `Str` holds characters | Done |
| 3. Character sets and patterns | Done |
| 4. Keyboard input | Done |
| 5. Display width | Done |
| 6. The highlighter | Done |

## Where this started

Before stage 2, the reader, `files.Read`, decoded each rune, kept only those
that `unicode.IsPrint` accepts, and wrote their UTF-8 bytes into the line's
`Str`, which was a `[]byte`. Run in batch mode, the editor did this:

| Test | Result |
|---|---|
| `>*L` (lower-case to end of line) on `ÉCOLE` | `É` (`C3 89`) becomes `E3 89`, which is not valid UTF-8 |
| `>*U` (upper-case to end of line) on `café €5` | `€` (`E2 82 AC`) becomes `C2 82 AC`, which is corrupt, and `é` is not upper-cased |
| `D` on `ñab` | Deletes half of `ñ`, leaving a stray `B1` byte |
| A Latin-1 file containing `caf\xE9` | If the file is rewritten, `é` becomes U+FFFD (`EF BF BD`) and the original byte is lost |
| A control character, or a zero-width space | Dropped when the file is read, and gone once the file is written |

The case-change bug was in `text.ToUpper` and `text.ToLower`, which mapped
each byte as if it were a Latin-1 character. Stage 2 fixed the first three
rows. The last two came from the reader, which kept only printable runes and
let `ReadRune` turn invalid bytes into U+FFFD; stage 1 fixed them.

## What a column is

There are three candidate units:

1. **Bytes**, as now. Simple, but any edit can split a character.
2. **Code points.** A column is one code point.
3. **Screen cells.** CJK characters take two cells, combining marks none,
   and emoji vary.

A column is a code point. Columns are mapped to screen cells only when
drawing and placing the cursor. Nearly all of Ludwig's column arithmetic
stays correct under this rule, because a code point is still one element of
a line.

Grapheme clusters, a base character with its combining marks, are left for
later. Until then the cursor may stop between an `e` and its accent. That is
a rough edge, not data loss.

`MaxStrLen` (32000) counts code points.

## How characters are stored

### Cost of storing runes

On a 64-bit machine `Line` is 112 bytes and the `Str` header 24.
`ChangeLength` rounds each line's buffer up to the next multiple of 10
characters, so a 40-character line has a 50-character buffer. A typical line
of that length costs about 200 bytes now, and would cost about 350 with
`[]rune`: roughly 1.75 times as much, not 4.

The editor's space accounting (`SpaceLeft`, and `MaxSpace` of 1,000,000,000
per frame) counts characters, not bytes, so the limits do not change with the
representation. ASCII text should still not pay for Unicode it does not use.

### Options

| Option | Memory | Indexing | Fit with the existing code |
|---|---|---|---|
| `[]rune` everywhere | About 1.75× per typical line; 4× for the text itself | O(1) | Simplest |
| **Adaptive: `[]byte` when every character is ≤ U+00FF, `[]rune` otherwise** | As now for ASCII and Latin-1 lines | O(1) | Changes confined to `str.go` |
| UTF-8 bytes, columns counted in code points | Smallest | O(n) per `Get`, since finding column *n* means scanning | Poor: `Set` can change the byte length, breaking the in-place loops in overtype, `Erase`, `ReverseStr` and case change |

### Decision: adaptive `Str`

`Str` uses the adaptive form, the same idea Python uses for its strings. It
is practical because `Str` is fully encapsulated: its array is touched only
inside `internal/text/str.go`.

- A `Str` starts narrow, as bytes.
- Storing a character above U+00FF widens it to runes.
- `ChangeLength` already builds a new `Str` whenever a line grows or
  shrinks. That is where a wide `Str` is narrowed again if it no longer
  needs to be wide.

The cost is a width check on each `Get` and `Set`, and copies between narrow
and wide strings. A two-byte tier for Greek, Cyrillic and CJK can be added
later if measurements show it is worth it.

Whatever the representation, the API changes the same way: `Get`, `Set`,
`Fill`, `ApplyN`, `TrimmedLen` and related methods take and return `rune`
instead of `byte`.

## The work

### 1. Reading and writing files (small)

Done, and recorded in `SPECIFICATION.md` (sections 11.2, 11.3 and 14). It
uses both of the approaches first considered, each for a different job:

- **Choosing the encoding.** A file starts undecided, and the first byte
  above ASCII decides it: UTF-8 if it begins a valid UTF-8 sequence, Latin-1
  otherwise. Deciding while reading, rather than scanning the whole file
  first, keeps opening a large file as cheap as reading its first page, and
  every line read before the decision was ASCII. Latin-1 files stay in the
  narrow form.
- **Bytes that are not UTF-8 in a UTF-8 file** become U+DC80 to U+DCFF,
  Python's surrogate escapes, and are written back as the same bytes. So a
  file that mixes encodings, or a Latin-1 file whose first accented bytes
  happen to look like UTF-8, still comes back byte for byte.
- **Writing.** An output file follows the encoding of the input file it
  replaces, held as `files.File.Source`. `-U`, at start-up or on FO or FE,
  writes UTF-8 instead. `files.Save` reads the saved file back in the
  encoding it was written in, which matters once `-U`, or a switch to
  UTF-8, has converted it.
- **Text Latin-1 cannot hold** switches the output to UTF-8, reported with
  the character that caused it. What the output has written so far is
  converted into a file beside it, synced and renamed over it, so a failed
  conversion leaves the output as it was. `fileWrite` checks a whole batch
  of lines with `files.PrepareFor` and switches before writing any, so a
  failed switch leaves the batch unwritten for a retry. Closing the output
  clears the messages shown while writing, so the report is shown again
  afterwards. An output's encoding is settled by the first line it writes
  that is not ASCII, so it cannot change part way when its input file is only
  decided later. Batch mode exits with status 1 when an output file could not
  be written, and, as for any failed write, leaves the `-lw` file beside the
  original.
- **Control characters and invisible characters** are kept. A character
  that cannot be drawn takes one column in reverse video: its Unicode
  control picture (`␁`) for a control character, `�` for an invisible
  character or an escaped byte. `^A` would take two columns, which waits on
  stage 5.

### 2. `Str` holds characters (medium, mostly mechanical)

- Implement the adaptive representation inside `str.go`, with its own tests.
- Change `byte` to `rune` in the method signatures. The compiler finds every
  caller: about 110 `Get` and `Set` calls, 32 `Slice` calls, 22 case
  conversions and 10 `byte(key)` conversions.
- Convert case with `unicode.ToUpper` and `unicode.ToLower` on runes. These
  simple mappings keep the length the same, which the column arithmetic
  relies on; `ß` stays `ß`.
- Have the reader store runes, not re-encoded bytes.

This stage alone fixes the corruption from case changes and from `D` on
multi-byte characters.

Done. Other changes it needed:

- The file writer checked the byte count it wrote against the character
  count, which fails for any line beyond ASCII.
- The pattern matcher's `Line.Text` is now `[]rune`, so its columns agree
  with the editor's. Before, both counted bytes, which is why pattern
  searches for text beyond Latin-1 used to work by matching byte by byte.
- `TPar.Dlm` is a `rune`, and a character above U+00FF in a span's command
  text is rejected as a command; key codes above that range are the
  terminal's special keys.
- `text.KeyToUpper` leaves a key alone when its capital is beyond U+00FF,
  as for `ÿ` and `µ`, so it cannot select another key's binding.

### 3. Character sets and patterns (medium)

- `pattern.charSet` is a 256-bit bitmap. It needs a form that covers
  Unicode, such as the bitmap for U+0000–U+00FF plus a sorted list of ranges
  above it.
- The DFA needs an alphabet it can index. The usual approach groups
  characters into equivalence classes based on the sets a pattern uses. How
  `dfa.go` builds its transitions has not been reviewed, so this part is not
  yet sized.
- Character classes such as letter and digit use Unicode categories.
- The `[MaxSetRange+1]bool` tables in `patparse.go` classify only pattern
  syntax characters, so they stay ASCII.

Done so far: `charSet` keeps its bitmap for U+0000 to U+00FF and holds
characters above it as sorted ranges. The DFA's catch-all set and negated
classes such as `-A` now cover all of Unicode, so `ж` counts as a
non-letter. The DFA partitions its accept sets by set operations, so no
alphabet table was needed.

Then the classes, recorded in `SPECIFICATION.md` (10.2 and 10.4):

- `text.IsLetter` and its siblings follow Unicode for every character, not
  just up to U+00FF. `*E` now treats letters in any script as letters; it
  used to capitalise every Cyrillic letter.
- The word commands do not use `IsLetter`: a word is a run of characters
  that are not space (`text.IsWordElement`). What changed for them is
  `IsSpace`, so Unicode spaces such as U+3000 now separate words. The
  second word set used to be printable characters that are not space, which
  left a control character or a zero-width space in neither set; with Dot on
  one, the word commands looped for ever. Since stage 1 keeps such
  characters in files, that could happen, so the second set is now
  everything that is not space, and such a character is part of its word.
- The pattern classes are Unicode categories: `A` letters, `L` and `U`
  lower and upper case, `N` decimal digits (so `½` is not one), `S` space
  separators, `P` punctuation, `C` anything printable. For every class but
  `P`, the category's ASCII members are exactly the Pascal class's, so
  patterns using them match ASCII text as before; a test checks this. `P`
  was Pascal's fixed set `` !"'(),.:;?` ``, which is harder to explain than
  the category; as Unicode punctuation it also matches `-`, `/`, `@`, `#`,
  brackets and a few others, and no longer matches the backquote. The sets
  are built once, at start-up, in about 0.1 ms.
- The pattern classes and the editor's own character tests are not the
  same sets, and serve different jobs. Pattern `S` is the space separators
  (Zs), so U+2028 LINE SEPARATOR is not `S`, though `unicode.IsSpace`,
  which is Unicode's `White_Space` and decides word breaks, counts it.
  Pattern `P` is the punctuation category, while `text.IsDelimiter` is
  punctuation or symbols (P or S), so `€` is a delimiter but not `P`; it
  decides which characters can delimit a trailing parameter or be the
  command introducer. For ASCII that is exactly Pascal's printable
  characters other than letters, digits and space.
- Case-insensitive quoted text (`'…'`) matches every case variant under
  Unicode's simple case folding; before, only `a` to `z` were folded.
- Case-blind searches (G, R and EQS without double quotes) fold the same
  way, through `text.FoldCase`. They used to compare in upper case, which
  agrees with folding except where a character has no simple uppercase:
  `/ß/` did not find `ẞ`, and `/k/` did not find the Kelvin sign. `FoldCase`
  gives the smallest character of a fold cycle, which for ASCII is the
  uppercase letter, so EQS still orders ASCII text as it did.

### 4. Keyboard input (medium)

- Link `ncursesw` instead of `ncurses`, and read keys with `wget_wch`;
  `wgetch` returns one byte at a time.
- Special keys use codes 257 up to ncurses' `KEY_MAX`, which collide with
  real code points. Move them above U+10FFFF.
- `CmdTable.Keys` is an array sized by `OrdMaxChar` plus the special keys.
  It stays an array for control and special keys, and every other printable
  character is treated as text.
- `EndsText` tests `key > OrdMaxChar`, which must follow these changes.

Done:

- Keys are read with `wget_wch`, so a typed character arrives whole. The
  cgo preamble defines `NCURSES_WIDECHAR` to declare it, and links
  `ncursesw` on Linux; macOS's system `ncurses` already has it.
- A key code is a character's code point, or a special key at
  `terminal.SpecialKeyBase` (U+10FFFF plus one) and above. `ł` (U+0142) no
  longer shares its code with an ncurses function key.
- Characters above U+00FF are text only: they cannot be bound to commands,
  and one typed where a command is expected is rejected. `CmdTable.Keys`
  stays an array of Latin-1 characters followed by special keys, read
  through `CommandTable.binding`, which gives any other character a binding
  that does nothing.
- The test for a printable character, now `unicode.IsPrint`, accepts
  printable characters from all of Unicode. It had stopped at U+00FF, which
  since stage 2 had also left letters beyond Latin-1 out of words for the
  word commands. Stage 3 then did the same for
  the other character classes, such as `IsLetter`.
- This replaced an interim `terminal.ReadChar`, which put typed UTF-8 back
  together from single bytes wherever a key became text.
- tcell has since replaced ncurses, and decodes keys itself; special keys
  keep their codes. See `docs/archive/NO-CGO.md`.

### 5. Display width (large)

- Wide characters take two cells and combining marks none. The screen code
  assumes `column − ScrOffset` is the screen position, in `screen.go`,
  `charcmd.go` and the terminal's `InsertChars` and `DeleteChars` paths.
- Tabs are expanded into spaces when a file is read, so there is no existing
  column-to-cell mapping to build on. One is needed per line, for drawing,
  cursor placement and horizontal scrolling.
- `golang.org/x/text/width` provides East Asian widths. The module already
  depends on `golang.org/x/sys` and `golang.org/x/term`.
- First cut: support single-width characters fully, and show wide and
  zero-width characters as a placeholder such as `?`. That covers Latin,
  Greek, Cyrillic and most symbols. Full width support follows.

Done, with full widths rather than the placeholder first cut:

- `terminal.CharWidth` gives a character's cells: 2 for East Asian Wide and
  Fullwidth, from `golang.org/x/text/width` (v0.44.0), which covers CJK and
  most emoji; 0 for a combining mark (Mn, Me), drawn over the character
  before it; 1 otherwise, including stand-ins. `DisplayStr` truncates by
  cells, and leaves out a wide character that would only half fit.
- `screencells.go` converts between a line's columns and the window's
  cells: `cellOf`, `onScreen`, `lastOnScreen`, `offsetToShow` and
  `fittingChars`. `drawLine` and the highlighted drawer show what fits,
  cursor placement goes through `dotCell`, and `Fixup`, `position`, `load`
  and the window commands decide what is visible by cells.
- The partial redraws (`CharsInserted`, `LineChanged`, `CharsDeleted`,
  `LineTruncated`, the sideways slide, and deleting characters) moved the
  cells already on screen with the terminal's insert and delete, which
  assumes a cell per character; `CharsDeleted` could not even know how wide
  the deleted text was. They now redraw the line. ncurses keeps a copy of
  the screen and sends only the cells that changed, so this costs no more.
- Typed text is echoed a cell at a time, which is only right on a line of
  one-cell characters: overtyping a wide character left a hole, and text
  typed before a combining mark was drawn without the mark moving onto it.
  So typing on a line holding any other character goes through the live
  path, `typeTextLive`, which edits the line and redraws it at each key,
  as highlighted typing already did. On a line of one-cell characters
  `GetText` ends a run at a character that is not one cell wide, without
  echoing it, and the line is redrawn after the run.
- Prompts (`terminal.GetInput`, for searches and file names) budget the
  reply by cells and rub out a character's full width; rubbing out a
  combining mark redraws its base character.
- A combining mark in the window's first column, with its base character
  off the left, is drawn over a space and takes a cell, so it is visible
  and Dot on it has a cell of its own (`cellsAt`).
- Window-right stops at the offset that shows the last column a line can
  have on Dot's line; wide characters put that further right than the
  screen width alone would, and the old limit could slide the window left.
- The fake terminal in the unit tests draws as a terminal does: a wide
  character in two cells, a combining mark added to the cell before.

Not done:

- Grapheme clusters. A combining mark is a column of its own, so Dot can
  stop on it; the cursor is then drawn where the next character starts. An
  emoji joined with ZERO WIDTH JOINER shows the joiner as a stand-in
  between its parts.
- East Asian Ambiguous characters, such as some Greek and box-drawing
  characters, are taken as one cell, which is what most terminals do
  outside CJK locales.

### 6. The highlighter (small)

Done. The highlighter runs Go `regexp` over the line's UTF-8 bytes, but
already converted match offsets to characters, counting a base character and
its combining marks as one. It now counts code points, so a combining mark
is a column of its own, as it is in `Str`. It also sized one buffer by
bytes, which left a stray position past the end of lines beyond ASCII.

### Tests

The system tests must keep passing against the Pascal port, so Unicode tests
go in Go unit tests and in `interactive-test`. pyte, which the interactive
tests use, understands wide characters, so it can check how cells are drawn.

## Order

Every stage is done. What is left is listed under each stage as not done,
chiefly grapheme clusters (stage 5).
