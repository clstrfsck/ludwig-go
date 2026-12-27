# Possible Improvements

Features a modern editor is expected to have that Ludwig lacks, found by
comparing the command set, `SPECIFICATION.md` and the code against what
users of other editors take for granted. They are ordered by how much they
matter, most first.

## Gaps that can lose work or text

### 1. Save work when the terminal goes away (done)

Done: on SIGHUP or SIGTERM the edits are kept in the `-lw` output files,
the originals are left unchanged, and the files kept are listed.

Nothing handles SIGHUP (an ssh connection dropping, a terminal window
closed) or SIGTERM, except while a subshell runs (`ignoreJobSignals` in
`internal/files/sys.go`). The process dies and unsaved edits are lost.

The machinery for this was inherited but is not wired up: the `Hangup` flag
exists, and `progWindup(ed, true)` in `cmd/ludwig/main.go` would write and
close the files, but it is only ever called with `false`, from the panic
handler.

Size: small. The most valuable item here.

### 2. Bracketed paste (done)

Done: a paste is inserted as one block in every keyboard mode, never run
as commands, and reported; a paste that stalls is ended after two seconds.

Bracketed paste is not enabled, so pasted text arrives as typed keys. In
insert mode RETURN does not split the line unless option `N` is on, so a
pasted block of lines is mangled; auto-wrap and auto-indent can interfere
too. tcell supports bracketed paste, which would let pasted text be
inserted as one block.

Size: small to medium.

### 3. Undo (done)

Done: `UU` undoes a frame's steps, `-UU` redoes them, and `>UU` and `<UU`
go all the way, in both command sets. A step is a command line, a key, a
paste or a run of typed text. Each frame but OOPS, COMMAND and HEAP keeps
a history in `internal/text/history.go`, recorded where the `text`
package changes a line or puts lines in or takes them out. Writing lines
out to the file clears it, and it holds at most as much old text as the
frame's space. Marks other than Dot and Modified are not put back.

The command exists, but `userUndo` in `internal/ludwig/user.go` returns
"not implemented". Deleted text goes to the OOPS frame, which is a partial
safety net but not undo.

Every edit in the `text` package would need recording so it can be
reversed. The `text.Display` callbacks already route every change through
one interface, which gives a starting point.

Size: large. Worth a plan of its own, on its own branch.

## Limits from the editor's origins

### 4. File size (done)

Done: a frame reads up to 100,000,000 characters of its file by default,
and `S` may be set up to 1,000,000,000. A frame of more than 2,000,000
characters is not highlighted unless `-L` gives its language, since
highlighting runs at about a megabyte a second.

A frame holds 500,000 characters by default (`FileData.Space`) and at most
1,000,000 (`MaxSpace` in `internal/ludwig/frame.go`). Larger files have to
be paged through with `FP`. The caps suited memory on the original
machines; in Go they could be lifted or raised a long way.

### 5. Keystroke macros

`CmdUserLearn` and `CmdUserRecall` exist as commands with no
implementation. Spans cover some of the same ground, but recording
keystrokes as they are typed is more natural.

### 16. Pattern size (done)

Done: patterns were compiled into the original's fixed tables, 200 NFA
states, 255 DFA states and a closure stack of 50, and the parser counted
each alternative as a level of its 20. A literal of 200 characters, or 20
short alternatives, was too complex. The tables now grow, to 100,000 NFA
and 10,000 DFA states, and alternatives do not count as depth. The tables
built are unchanged, and compiling is faster.

### 17. Compiled code

Every compiled span and key binding shares one array of 4,000
instructions (`maxCode`), managed by hand as the original managed its
heap. Large span collections and many `UK` bindings count against the
same 4,000. The bookkeeping is in `compiler.discard` and `code.go`:

- **Reference counts.** A piece of code counts its holders: its span,
  each instruction that runs it, and any run in progress. It is freed
  when the count reaches 0.
- **Copying down.** Freeing code copies all later code down the array.
- **A linked list of code headers.** The headers are a circular list,
  linked by `FLink` and `BLink` around a sentinel, kept only so that
  `discard` can walk the code after the freed piece and lower each
  start position by its size.

Each compiled span could have its own slice instead. Nothing would move
when code is freed, so the list, its sentinel and the walk would go, and
so would the counts, since the holders would point to the code and the
garbage collector would free it when none does. That would also lift the
limit. `codeBase` and the 1-based slot numbers run through `code.go`, so
this is a medium change.

### 18. Line length

Lines are limited to 32,000 characters (`text.MaxStrLen`), a limit the
port chose; the original's was 400. A longer line is split when its file
is read, with a message, so writing the file back adds line breaks:
minified JavaScript or a one-line JSON file is changed by saving it. The
limit is documented as the column range throughout the specification;
columns, `Used` and a line's buffer length are all `int`, so the line's
storage puts no limit of its own on a line's length. The largest of these
three.

**How a line grows matters more than the limit.** When an edit needs more
room than a line's buffer has, `ChangeLength` replaces the buffer with
one rounded up to the next 10 characters and copies the whole line into
it, as the original's `line_change_length` did. Deleting never shrinks
the buffer, and nothing shrinks it when Dot leaves the line. On a long
line, then:

- Typing at the end copies the whole line every 10 characters, leaving
  the old buffer as garbage: about 55 µs a copy for a 1 MB line.
- A command that grows one line many times, such as a replace over a
  minified file, copies the whole line on every growth: 10,000
  replacements on a 1 MB line copy about 10 GB.

The fix is to grow by a share of the line's length, say a quarter, with
at least 10 characters, so repeated growth costs about what `append`
does. Short lines keep their slack as now. This is worth doing even at
the present limit, where a 32,000-character line copies 2.2 µs a growth.

**Slack must be given back too.** Today a line that grows and is then
left keeps its slack, and deleting most of a long line leaves its whole
buffer: delete 900 KB from a 1 MB line and 900 KB stays allocated. The
slack also counts against the frame's space, as `ChangeLength` charges
the buffer's length, not the text's, to `SpaceLeft`. Larger growth would
make this worse, so it comes with trimming:

- Each frame keeps a short list of lines whose buffers have notable
  slack. A line goes on it when it grows, or when a deletion leaves it
  with much more buffer than text.
- When a command or key ends, every line on the list except Dot's is
  trimmed to its text and taken off. Dot's line keeps its slack until a
  command ends with Dot elsewhere. A line that has left the frame is
  skipped.
- So only Dot's line has slack, at most one line a frame and at most a
  quarter of it plus 10 characters, and the frame's space matches its
  text.
- Typing on one line, or a replace that grows a line many times in one
  command, still gets the slack: the line is trimmed once, at the end.
  Each line a command changes is copied once more, after the command has
  touched it anyway.
- The trim happens at the end of a command, not when Dot moves, because
  commands move Dot many times as they run, and a replace changes lines
  that Dot never visits. Undo already closes a step at that boundary.
- The list belongs to the frame, so the line stays at 64 bytes.

Go rounds allocations up to its size classes, so a trimmed buffer can
still waste up to about an eighth of itself, or a few bytes on a short
line. A line read from a file keeps its exact piece of a shared block
until an edit needs more room; once it has a buffer of its own, trimming
makes a new exact buffer, not a piece of a block.

A gap buffer would also avoid the copying, as its gap is slack, and suits
edits clustered at Dot. It would save little else: shifting the rest of
a 1 MB line along for a character typed in its middle takes about 8 µs,
and the screen and the highlighter read the whole line on each keystroke
anyway, so they would have to read past the gap or close it. Search, the
pattern matcher and writing a file take a line's characters as one slice
too. It is worth looking at again only for lines of tens of megabytes.

**Tab stops are one flag a column.** `tabArray` (`ludwig/type.go`) is an
array of `MaxStrLen + 2` booleans, 32 KB now, held by every frame and
twice in the defaults, and copied whole when a frame is made or its
tabs are set. At a limit of 1,000,000 each would be about 1 MB. Code
that uses them works column by column up to the limit:

- The tab and backtab keys (`doCmdTabBacktab` in `arrow.go`) step one
  column at a time to the next stop, so past the last stop they scan to
  the limit before failing.
- Inserting the tab ruler, `EP T=I` (`frame.go`), makes a line as long
  as the limit, checks every column for a stop, and keeps the whole
  buffer, which the trimming above would give back.
- Setting regular stops, and setting them from a ruler line, fill or
  clear every column.

Held as a sorted slice of the columns that have stops, they would cost
only what the stops do, and the next stop would be a binary search. The
margins stay as they are, two columns each frame.

**Undo saves a line's whole text.** `recordLineChange` (`history.go`)
saves the line as it was before the first change in each undo step, as a
string. Typed text is one step, so a run of typing saves the line once,
but each command on a long line saves all of it again: a 1 MB line
costs 1 MB and about a millisecond each time. The history is capped at
the frame's space, so it cannot run away, but it would hold only about
100 undo steps of such a line. Saving only the columns an edit changes,
with their old text and the line's old length, would make the cost
follow the edit rather than the line. Insert, delete and overtype know
their columns already; a step that changes one line several times would
save several such pieces and undo them in reverse.

## Everyday features

6. **Status on request.** Nothing quick shows the file name, line and
   column, whether the file has changed, or insert/overtype mode. `EP`
   shows the line and the mode, but not the column, the file name or
   whether it has changed, and it takes over the screen until a key is
   pressed. A permanent status line was rejected: it would cost a row on
   every screen, and Ludwig's style is the full screen for text with
   messages that come and go. Instead, a command, which a key could be
   bound to, would show all of these in the message line once, cleared by
   the next key like any other message. Small, and a nicety rather than a
   gap.
7. **Mouse.** Clicking to move Dot and wheel scrolling, which tcell makes
   easy. (Done: on by default; `EP P` and `-P` turn it off.)
8. **Search feedback.** (Done.) `G` jumped to a match, but other matches were
   not highlighted and there was no incremental search. Option `G` marks the
   other matches on the screen from the moment `G` searches until the next
   command other than `G`, a window command or the mouse, or the first
   character typed, and `R`'s while it asks "Replace this one?". Option `F`
   finds the target of `G` as it is typed. TAB, rather than `G` again, goes to
   the next match, as `G` is typed `\G` and both characters can be searched
   for. A search does not go round from the end of the frame to its start,
   which could be added.
9. **Matching brackets** shown as Dot moves. (Done: option `B`.)
10. **System clipboard.** Copying a span through OSC 52, which also works
    over ssh. (Done: `UT` copies the text `D` would delete, with `D`'s
    leading parameters, marks included, and changes nothing. Copying only:
    reading the clipboard is refused or prompted for by most terminals,
    and the terminal's own paste brings text in. A reserved span name was
    rejected, as a span is live and two-way while the clipboard is
    neither.)
11. **Soft wrap.** Long lines only scroll sideways.
12. **More than one window.** The screen shows one frame at a time.
13. **Bracket marks.** (Done: `@(` and `@)`.) Two marks for the brackets option `B` shows, so that
    any command that takes a mark can use a matching bracket. `@(` is
    defined when Dot is just after a closing bracket, and is on its
    matching opening bracket. `@)` is defined when Dot is on an opening
    bracket, and is just after its matching closing bracket. They are
    separate because Dot can be by two brackets at once.
    - **The whole group.** Each mark is one end of the bracketed group, so
      a span from Dot to either covers the group, both brackets included.
      With Dot on `(`, `@)D` deletes it and `@)SD'name'` makes it a span.
      `SA` takes no mark, so a copy that later edits leave alone is made
      by `SD`, then `SA'copy'$name$'`.
    - **Jumps go back and forth.** `@NJ` moves Dot to a mark's line and
      column, so `@)J` from `(` lands just after `)`, on any line, and
      `@(J` goes back to `(`. With the mark on the `)` itself, Dot would
      land where neither mark is defined.
    - **The group, not its contents.** Marks at the inner ends would make
      deleting what is between the brackets one command, but jumps would
      no longer go back and forth. Two marks cannot do both. A whole group
      is the safer thing to delete or move, so the marks are at the outer
      ends, and the contents take a user mark and a few moves.
    - **Only at a bracket.** The marks are not defined when Dot is inside a
      group but at no bracket. Falling back to the enclosing group would
      let Dot one column off make `@)D` quietly delete a larger group
      instead of failing. The brackets around Dot, like vim's `di(`, would
      need names of their own.
    - **Worked out when used,** not stored, so a mark costs nothing until a
      command uses it and is never out of date. Marks are looked up in one
      place before a command runs, which is where these would be worked
      out, as a temporary mark removed afterwards. A mark searches the
      whole frame, not only the screen, and works whether or not option
      `B` is on, in batch mode as well. A highlighted bracket therefore
      means its mark is defined, but a mark can be defined for a match off
      the screen, which is not highlighted. All three bracket kinds count,
      and each matches only its own kind, as option `B` does.
    - **The search can be interrupted.** An unmatched `(` in a large frame
      is searched for to the end of the frame, as `G` searches for a
      string it does not find, and the search stops for an interrupt as
      `G`'s does.
    - **Brackets are only characters.** Brackets in strings and comments
      are matched like any other. Skipping them by the highlighter's
      scopes would make a mark depend on whether the frame is highlighted,
      which it is not with `-H`, in batch mode, for a language with no
      grammar, for a frame over the size cap, or on a terminal with too
      few colours. The same `@)D` would then delete different text by how
      Ludwig was started, and the screen could show a different match from
      the one the mark gives. Guessing strings and comments without a
      grammar, from quotes, fails across languages and in prose. So the
      rule is the same everywhere, as with vi's `%`. A bracket in a string
      can make `@)D` delete the wrong text, but option `B` shows the match
      first when it is on the screen, the text goes to OOPS, and undo
      would make the mistake easy to take back.
    - **No match is a failure.** A command using an undefined mark fails,
      which is the test a command procedure needs. `EQM` is no use with
      them, as Dot can never be at either mark. Nor is `M`, which takes a
      count rather than a mark, so it refuses them already.
    - **Syntax.** `@` takes only the numbers 1 to 9 now, so `@(` and `@)`
      break nothing. The brackets alone are taken: parentheses group
      commands, square brackets hold exit handlers, and braces set the
      margins.
    - **Not in Pascal Ludwig,** so their tests belong in Go unit tests or
      are skipped there.

14. **Highlighting as a frame option, `O=H`.** Highlighting can now only be
    chosen at start-up, with `-h` and `-H`. A frame option would switch it
    while editing: `EP'O=H'` and `EP'O=(-H)'` for the current frame, and
    `$O=H` for new frames, with `-h` and `-H` setting that default. `O=S`
    and the `EP` display would show it with the other options.
    - **A frame option, not an `EP` parameter.** `EP H` is the screen
      height, and highlighting belongs to a frame, not the editor: each
      frame has its own language, from its own file's name and first lines,
      and a frame over the size cap goes unhighlighted on its own. The
      mouse, `EP P`, is editor-wide only because the terminal has one mouse
      setting.
    - **Turning it on** works out the frame's language as loading does,
      unless `-L` gave one, highlights the lines and redraws, keeping the
      size cap and stopping for an interrupt, as highlighting on loading
      does, since it runs at about a megabyte a second.
    - **Turning it off** clears the frame's highlighting and redraws, as an
      interrupted highlight already does.
    - **Starting with `-H`** loads no theme, so turning highlighting on
      later must load the theme and colours then, and report there what is
      now reported at start-up: a terminal with too few colours, or an
      unknown theme named by `-C`.
    - **Size:** a little more than the mouse branch.

19. **Help at prompts.** A prompt such as `Span   :` or `File   :` accepts
    anything and gives no help: a typo in a name costs the whole reply and
    gives only an error. Ludwig often knows the valid replies, but
    `terminal.GetInput` is passed only the prompt's text. A command typed
    after the introducer gets its parameters from prompts, so better
    prompts cover nearly all interactive input. Five steps, each useful
    without the later ones:

    1. **Long replies.** (Done: a long reply scrolls sideways, and only
       RETURN ends it.) `GetInput` ended a reply that reached the
       right-hand edge of the screen as if RETURN were pressed, so a long
       path was cut off and used.
    2. **Completion on TAB,** for spans, frames and files. (Done.) TAB
       completes as far as is unambiguous, then goes through the matches,
       and BACK-TAB goes back. Files were done with spans because they test
       the design harder:
       - A path completes one component at a time, with `/` added to a
         directory, and `~` and relative paths are kept as typed.
       - Leading options are skipped by the rules of `FileParamArgs`.
       - Dotfiles are offered only after a typed `.`, and `~` backups and
         `-lw` files only if nothing else matches, so that a file with a
         backup still completes at once.
       - A directory other than the current one is read only on TAB, as it
         may be large or remote.
    3. **Querying a doubtful name.** (Done.) RETURN on a name that must
       exist but does not beeps, says so, with a near match if there is one,
       and keeps the reply for editing. A second RETURN submits it anyway,
       so a procedure that expects the command to fail still can. What is
       checked depends on the command:

       | Reply | Commands | On RETURN |
       |---|---|---|
       | Must exist | `SC`, `ST`, `SJ`, `SR`, `EX`, `EN`, `-SD`, `EK`, `FI`, `FE`, `FX`, `FGI` | Query an unknown name |
       | May be new | `SD`, `SA`, `ED`, `FO`, `FGO` | Accept, unless it cannot work, such as a frame's name for `SD` |
       | Free text | `G`, `R`, `I` and others | Accept |

       `UK` checks its key name before it asks for the command. What is
       wrong is shown on the prompt's own row, after the reply.
    4. **Matches shown as the reply is typed,** on a line by the prompt,
       spans with the start of their text as `SI` shows them. (Done, in
       `matchesrow.go`. Files outside the current directory are shown only
       once TAB has read theirs.) It also says whether a name that may be
       new is: a typo in `ED` makes an empty frame, `SD` redefines a span
       and `FO` replaces a file, all silently. A message after the command
       would not do, as one shown when `ED` changes frame makes the editor
       pause for RETURN.
    5. **Recall and the other prompts.** (Done.) UP-ARROW brings back
       earlier replies, kept separately for each kind of prompt, which is
       the main help free text can have. Completion extends to key names,
       help topics and `-L` languages. After a mistake, `EP`'s
       `New Values:` prompt keeps the reply for editing.

    - **Where it goes.** A parameter's `names` in `commands.go` says what it
      names. `tparAnalyse` turns that into a `terminal.ReplyHelp`, which
      gives the matches for a reply and says what is wrong with one, and
      passes it through `getLineP` to `GetHelpedInput`, so
      `internal/terminal` knows nothing of spans or files.
    - **Indirect replies.** `$name$`, `?item?` and `&prompt&` are replies
      too, so one that starts with a delimiter is not checked. In
      `G/$&Name: &$/` the prompt wants a span name though `G` takes free
      text, so the enclosing `$` overrides the command's own setting.
    - **Screen mode only.** Batch mode reads replies separately, so none of
      the five steps changes it. What a prompt says about a reply is shown
      at the prompt, and the commands' own errors keep their wording.
    - **Postponed: clearer errors.** These change what commands report or
      do in batch mode too, so they could change the results of many system
      tests. They are separate work, and no step above needs them:
      - `FX` on a missing file, and `FO` on a directory or a file that
        cannot be written, fail with no reason: `files.Parse` drops it.
      - `Error opening (name) as input` does not say whether the file is
        missing, a directory or not readable.
      - `No such span` does not give the name, or a near match.
      - A mistake in a typed command gives only `Syntax error`:
        `errorMsg` in `code.go` shows the reason only for a span.
      - `EQC` drops the error for a column that is not a number.
      - Pattern errors do not say where in the pattern the mistake is.
      - `EP` applies the settings before a mistake; it should check them
        all first.
    - **Left alone:** marks and `V`, whose replies are a character or two.
    - **To decide:** whether `FE` on a missing file could offer to create
      it. It refuses now, so a new file cannot be started with `FE`.
    - **Possible extras:** after a pause on a prefix such as `S`, list the
      letters that can follow; and echo what is typed inside a `(` group,
      where parameters are typed with their delimiters and not prompted
      for. `^` already prompts for a whole procedure.

20. **Directory browser.** (Done.) Completion (item 19) suits a name that is roughly
    known. It is less use for exploring an unfamiliar tree, for a directory
    with more files than fit in a row, or for choosing by date or size. A
    frame would list a directory, to move around and open files from:

        /home/me/project/src
                               ../
                 12 Dec 09:14  inner/
           4.2K  27 Dec 11:02  main.c
           1.1K  20 Dec 16:40  main.h

    - **One frame,** `FILEDIR`, one of the editor's own as `OOPS` is, so it
      cannot be killed, keeps no history and is never saved. Entering a
      directory replaces the listing. A frame for each directory would leave
      many behind, with names that clash, and `ER` would step back through
      them all. The directory and its entries belong to the frame rather
      than to a global, so that more than one stays possible.
    - **A new command, `FD`,** opens it, as `FD` is free in both command
      sets. It prompts for a directory, with completion and recall. An empty
      reply means the current file's directory, with Dot on that file, or in
      `FILEDIR` the directory shown. `FE` will not do, as it fails before it
      prompts in a frame that has a file. `ludwig src/` opens it too.
    - **Colours** come from the theme, and are given to the parts of a line
      directly, as the editor knows what each is; a grammar would have to
      guess from the text. Directories stand out and sizes and dates are
      quiet. Icons are left out, as they need a font that has them.
    - **Keys in the frame.** These are looked for before the normal
      bindings, for this frame only. All others keep their meaning, as do
      commands after the introducer, so `G` searches the listing.

      | Key | What it does |
      |---|---|
      | RETURN | Opens the file at Dot, or lists the directory at Dot |
      | BACKSPACE | Lists the parent, with Dot on the directory just left; beeps at the top |
      | `n` | Prompts for a name and starts a new file of that name in the directory |
      | `g` | Reloads the listing, as in Emacs's Dired |
      | `.` | Shows hidden files, or hides them again |

      `r`, `c`, `d`, `m` and `x` are left free, for renaming, copying,
      deleting and marking if those are ever added.

    - **Opening a file** goes to the frame that has it, if there is one, or
      else makes a new one, as `openFile` does already. `ER` goes back to
      the listing.
    - **A new file** is not on the disk until some text is saved, as with
      `FO`, so it is not listed until then. If the name exists, that file is
      opened.
    - **Reloading.** `g` reads the directory again, as does `FD` with an
      empty reply in `FILEDIR`, which a procedure can use. It is also read
      again on each return to the frame. Dot stays on the same entry, or
      goes to the next in order if that has gone. If the directory itself has gone
      or cannot be read, the old listing stays and the reason is shown.
    - **Keeping the place.** The entry Dot was on is remembered for each
      directory visited, and Dot goes back to it.
    - **No edits.** `FILEDIR` is read-only, which is a property that any
      frame can have rather than a check for this one. No frame can refuse
      edits now, so this is the main risk and comes first.
      - Typing, pastes and commands that would change a read-only frame are
        refused with a message, and leave its text, its marks and `OOPS` as
        they were. That includes commands run from another frame: `SC` can
        copy text out of it, but `ST` cannot move it out.
      - The editor itself can still change the frame, to fill in and reload
        the listing.
      - Users have no way to set it yet. An option such as `EP'O=R'`, for
        viewing a file, could follow, but would have to settle what happens
        to an output file the frame already has.
      - The entry behind each line is remembered, not read back from its
        text, so an edit that slips through cannot open the wrong file.
    - **Browsing only.** Nothing here renames, copies or deletes. Those
      could follow if they are missed, and would raise harder questions:
      files open in a frame, confirmation, and whether deleting uses the
      trash.
    - **Steps,** a commit each: read-only frames, with `FILEDIR`, its
      listing and `FD`; RETURN, BACKSPACE and the remembered places; then `n`,
      reloading and hidden files.
    - **Instead of a file picker,** a list opened from a file prompt to fill
      in the reply. That would also serve `FO` and `FX`, but TAB does most
      of that.

## Internals

### 15. Text storage

Each line is an object with its own text buffer; lines were held in groups
of 64, and the groups in a linked list. Marks, the screen and highlighting
hold line objects directly. This is already better than a gap buffer for
an editor that works in lines and columns: an edit moves text only within
its line, at most 32,000 characters, where a single gap buffer would shift
up to the whole file between distant edits, need a line index besides, and
adjust every mark on every edit. Its weak points, measured on 2,500,000
lines (about a 100 MB file) before step 1 below:

- **Memory.** A 40-character line costs 224 bytes, 5.5 times its text: 128
  for the line object, 48 for its buffer header and the rest for the text.
- **Finding a line by number** takes about 53 µs, walking back through the
  groups.
- **Inserting a line near the top** takes about 64 µs, renumbering every
  later group.

The times do not matter for a keystroke but do for commands that repeat
them: a replace splitting 10,000 lines would spend about 0.6 s
renumbering, and undo, which replays changes by line number, about 5 s
finding lines to undo a step of 100,000 changes.

The scheme keeps the line object as the unit and the handle, and changes
what is under it, in three independent steps:

1. **A counted tree over the groups.** (Done, and the groups then went:
   the tree's bottom nodes hold the lines. On 2,500,000 lines, finding a
   line by number takes 8 to 77 ns, a line's number 56 ns, and inserting
   and removing a line near the top 125 ns; the index keeps 9 bytes a
   line.) The lines are held in a B-tree whose bottom nodes hold up to 64
   lines each and whose nodes store how many lines are under them. Finding
   a line by number descends the tree, a line's number is its slot plus the
   counts before it on its path, and an insert or delete changes only the
   nodes on one path. 2,500,000 lines need four levels. The line links
   stayed at first, until step 2 dropped them, and the tree is private
   to `text`.
   Done ahead of undo, whose replay it speeds up most.
2. **A smaller line object.** (Done, from 128 bytes and a separate
   48-byte text header to 64 bytes in all.) The line holds its `Str` by
   value; the marks, highlighting state and runs, and gutter number sit
   in extras behind one pointer, which a line has only while one is set;
   the line's index slot and screen row are 32-bit; and the line no
   longer links to its neighbours. `Next` and `Prev` come from the index,
   and lines outside a frame (new, extracted, read ahead, and undo's
   replays) are held in slices. What is left is the index node, the
   `Str` (a byte slice and a pointer to a rune slice, 32 bytes), `Used`,
   the extras, and the slot and row, which fill the 64 bytes exactly; a
   test holds the line to them, so any new field needs one of these to
   shrink or the line moves to the 80-byte class. A highlighted line costs its extras, 72 bytes,
   beyond that.

   For a while the `Str` was a pointer, a 32-bit count and a flag, built
   into a slice with `unsafe.Slice`, to fit 64 bytes with the links
   still there. Dropping the links made room for the safe `Str`, so the
   project uses no `unsafe` outside its size test.

   Walking a frame with `Next` costs about 2.5 ns a line rather than
   1.2, and with `Prev` 3.2 rather than 1.5: each step reads the line,
   then its node, then the node's list, one after another, which
   inlining `Next` would not shorten. The `Lines`, `LinesFrom` and
   `LinesBetween` iterators take lines straight from the node lists
   instead, at 0.9 ns a line, faster than the links were. Bottom nodes do
   not link to their neighbours, since that would speed only the step
   between nodes, once every 64 lines.

   `Copy` between the two forms of `Str`, `ApplyN` and `FillCopyString`
   store a character at a time through `put`; none shows in a profile,
   but they are the place to look if an edit command turns slow on long
   lines.
3. **Loaded lines share blocks.** (Done.) A line read from a file takes
   an exact-length piece of a 64 KiB block through `Line.LoadText`, and
   gets its own buffer only when it grows. Each piece is exactly its
   line's length, so an edit in place never touches a neighbour; the
   undo random-edit test works on lines loaded this way to show it.
   Loading makes one allocation a block rather than one a line. Lines of
   8 KiB or more, and lines with wide characters, get their own buffer. A
   block stays in memory while any of its lines is unedited, never more
   than the file's size, which is paid already. Reading 1,000,000 lines:

   | Line length | Bytes a line | Load time |
   |---|---|---|
   | 10 characters | 84 | 0.10 s |
   | 40 characters | 114 | 0.27 s |
   | 80 characters | 154 | 0.50 s |

All three steps together take a 40-character line from 250 bytes to 114,
under 3 times its text, and load a file about 20% faster. Of the 114, 64
are the line object, 40 its text and the rest the index. Reading 1,000,000
lines of 10 characters costs 84 bytes a line and 0.11 s, and of 80
characters 154 bytes and 0.49 s. Lines that have
been edited, or made rather than read, still have a buffer of their own,
rounded up as before.

**Not done:** a piece table, as VS Code uses, or leaves packing many lines'
text into one buffer, would come close to 1 times the text, but lines would
stop being objects: marks, the screen's line pointers, highlighting and
about 370 direct uses of a line's text and length in 21 files would all be
rewritten, to save roughly another 250 MB on a 100 MB file. The undo plan
likewise keeps the line storage.

## Suggested order

Items 1 to 4, 7 to 10, 13, 15, 16 and 20 are done, as are the five steps of
item 19. Of what is left:

1. **Line length (item 18),** starting with how a line's buffer grows and is
   trimmed, which is worth doing even at the present limit. This is the only
   item left where Ludwig changes a file without being asked: a longer line
   is split, and saving writes the added line breaks.
2. **Status on request (item 6),** which is small and useful every day.

Items 5, 14 and 17 are independent of these and of each other, and could
each be a branch at any time. Items 11 and 12 change how the screen is drawn
and need plans of their own. The clearer errors in item 19 are postponed, as
they could change many system tests.
