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
out to the file clears it, and it takes at most about as much memory as
the frame's space. Marks other than Dot and Modified are not put back.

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

### 5. Keystroke macros (on hold)

On hold: a draft, PR #269 on the branch `record-procedures`, records what is
typed as a command procedure, with `UL`. It works, but was brittle to write, as it
has to follow what every command does, and keeping it up would probably cost more
than it is worth. It may never be merged, and is not to be picked up as it stands.
The parts of use without it, `UM` and saying where a procedure that fails stopped,
were merged separately. Simpler macros, which record the keys themselves, may be
looked at later, but not now.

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

**Raising the limit is deferred** until there is a way to do it that keeps what
the editor does now. The tab ruler is the main obstacle. `EP T=I` inserts a
ruler line that runs to the last stop, so regular stops make it as long as the
limit: at 1,000,000 characters it would be a line nobody could use. A shorter
one would lose the stops beyond its end when `EP T=R` reads it back. The work
below was worth doing at the present limit, and leaves less to do later.

**How a line's buffer grows and is trimmed (done).** This mattered more
than the limit. An edit that needed more room used to replace a line's
buffer with one rounded up to the next 10 characters, as the original's
`line_change_length` did, so typing at the end of a line copied all of it
every 10 characters. Nothing ever shrank the buffer, and its slack counts
against the frame's space. Now:

- `Insert` and `Overtype` leave a quarter of the line's length as slack, at
  least 10 characters. Taking a line of 20,000 characters to 30,000 by
  typing at its end takes 0.16 ms rather than 2.3 ms, and allocates 0.1 MB
  rather than 26 MB. `ChangeLength` still rounds up to 10, where the final
  size is known.
- Each frame lists the lines with slack (`internal/text/slack.go`): those
  an edit grows, and those that a deletion, an undo or being put in the
  frame leaves with notable slack, which is more than 10 characters and
  more than an eighth of their text.
- When a command or key ends, where undo closes its step, the listed lines
  are trimmed to their text. Dot's line keeps its slack until a command
  ends with Dot elsewhere, and a line that has left the frame is skipped.
  It is done then, not when Dot moves, because commands move Dot many
  times as they run, and a replace changes lines that Dot never visits.

`Insert` and `Remove` also shifted the rest of the line along a character
at a time. They now move it as one block, so inserting ten characters at a
time in the middle of the same line, until it is 30,000 long, takes 0.14 ms
rather than 27 ms.

Go rounds allocations up to its size classes, so a trimmed buffer can
still waste up to about an eighth of itself, or a few bytes on a short
line. A line read from a file keeps its exact piece of a shared block
until an edit needs more room; once it has a buffer of its own, trimming
makes a new exact buffer, not a piece of a block.

A gap buffer would also avoid the copying, as its gap is slack, and suits
edits clustered at Dot. It would save little else: shifting the rest of
a 1 MB line along as one block takes about 8 µs, and the screen and the
highlighter read the whole line on each keystroke anyway, so they would have to read past the gap or close it. Search, the
pattern matcher and writing a file take a line's characters as one slice
too. It is worth looking at again only for lines of tens of megabytes.

**Tab stops (done).** They were an array of one flag a column, held by every
frame and twice in the defaults, and tabbing, setting them and the tab ruler
worked column by column up to the limit. They are now a width for regular
stops and a sorted list of the columns that differ from it
(`internal/ludwig/tabstops.go`), so they cost the same at any limit. A list
of every stop would not do: the default is one every 8 columns up to the
limit, which at 1,000,000 is 125,000 of them.

**Undo's storage (done).** Each step used to save the whole text of every line
it changed, so a history held few steps of a long line. It now saves only the
text an edit replaces, with its column and how many characters took its place
(`lineEdit` in `lineedit.go`), and keeps edits near each other in one step as
one. Changing a character of a 20,000-character line allocates 0.4 KB rather
than 21 KB. Each change also counts 100 bytes towards the history's limit, so
that many tiny ones cannot take memory without counting.

**Replacing with shorter text (done).** `R` copied the whole line for each
match when the new text was the shorter, in case of an interrupt while
deleting. `charcmdDelete` now copies it only when it waits for more keys.
1,000 such matches on a line of 30,000 characters take 0.5 ms rather than
3.1 ms, much as for longer text. Rubout and the case and ditto commands had the
same copy, and now make it only then too.

**Buffers for passing text (done).** Prompts, typed text, the parameters of
compiled commands, search patterns, moves and file reading each used a buffer
as long as a line can be, and two lines of spaces were kept for padding. They
are now as long as their text. A compiled command held 32 KB for each line of
each parameter; 100 `G/some/` commands now take 9 KB to compile rather than
3.3 MB, and raising the limit no longer makes any of this cost more.

### 21. `YF` on a line of one character (done)

Done: a line of one character that starts before the left margin, and is not the
first of its paragraph, is now indented to the margin by `YF`, as a longer line
is. The original left it where it was, if `YF` started on it or the line before
was too full to take the character.

## Everyday features

6. **Status on request.** (Done: `ES`, in both command sets, with no key
   bound to it.) Nothing quick showed the file name, line and column, whether
   the file has changed, or insert/overtype mode. `EP` shows the line and the
   mode, but not the rest, and it takes over the screen until a key is
   pressed. A permanent status line was rejected: it would cost a row on
   every screen, and Ludwig's style is the full screen for text with messages
   that come and go. `ES` shows all of these in the message line once, cleared
   by the next key like any other message.
7. **Mouse.** Clicking to move Dot and wheel scrolling, which tcell makes
   easy. (Done: on by default; `EP P` and `-P` turn it off. A drag selects
   text, between the Equals mark and Dot, which can be copied, cut or replaced.
   A right click copies it, or pastes if nothing is selected.)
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

14. **Highlighting as a frame option, `O=H`.** (Done.) Highlighting could
    only be chosen at start-up, with `-h` and `-H`. `EP'O=H'` and
    `EP'O=(-H)'` now switch it for the current frame, and `$O=H` for new
    frames too, with `-h` and `-H` setting that default. After `-H`, the
    first `O=H` loads the theme. An interrupt while highlighting turns the
    option off. The size cap still applies to `O=H`, and only `-L` gets
    round it.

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

22. **Lazy repeats in patterns.** (Considered and rejected.) A repeat takes as
    much as it can, so text up to an end marker has to be written by excluding
    the marker, as in `` `'"',*-D/"/,'"'` ``. That is awkward if the marker is
    longer than one character. `*?` and `+?` could have taken as little as they
    can, and `?` alone could have meant `[,1]`.
    - **The gain is small.** Markers of one character are easy already, a
      pattern matches only within a line, and a longer marker can be excluded,
      if not neatly: `` `'/*'*(-D"*"|+'*'-D"*/")+'*''/'` `` matches a comment
      up to its first `*/`.
    - **The simple rule is wrong.** The NFA matcher could prefer the match with
      the fewest lazy repetitions, but a lazy repeat in a repeated group would
      then stop the group early: `` `+('"'*?C'"'*S)` `` would match only the
      first string of `"a" "b"`.
    - **The right rule costs too much.** Each lazy repeat should stop as soon as
      the rest of the pattern can match, with every other choice still taking
      the longest. That depends on text further along the line, so it needs a
      second pass of the NFA, backwards from the longest match, with its own
      handling of contexts, marks and many matches on a line.

24. **Line editing at prompts.** (Done.) A reply could only be changed at its
    end, so a mistake near the start of a long path or pattern, or of an
    earlier reply brought back by UP-ARROW, meant deleting everything after it.
    LEFT-ARROW, RIGHT-ARROW, HOME and END now move a cursor along the reply,
    and DELETE-CHAR, BACKSPACE, typing and pastes work at it.

    - **Typing always inserts,** whatever the keyboard mode.
    - **TAB and UP-ARROW** work on the whole reply, wherever the cursor is, and
      leave it at the end.
    - **Finding as typed.** With option `F`, BACKSPACE takes back the last key
      only at the end of the target. Elsewhere it deletes the character
      before the cursor. A change before the end counts as taking back the
      characters after it and typing them again, so matches that TAB went to
      before that point are kept.
    - **The prompt in the help** uses the same `replyLine`, and keeps its own
      rules: a space or a fourth character ends the reply, keys that scroll
      do so only while it is empty, and a resize keeps what is typed.
    - **Left out:** the control keys that shells use, such as CONTROL-A, -E,
      -K, -U and -W, and moving by words.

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

### 23. One way of recording moved marks

Undo and redo put back the marks that a step moved, and `internal/text/markmoves.go`
records those moves in two ways that do nearly the same job:

- **A command's moves.** `noteMove` keeps where each mark was before the step
  first moved it, as a `pendingMove`, and `takeMoves` makes them into
  `markMove`s when the step ends.
- **Undo's own moves.** Undoing a step that put lines in takes them out, which
  pushes off any mark set on them since. `pushedMarks` looks for those marks
  before each change is undone, so that redo can put them back.

Both keep the first place of each mark and work it back through the changes made
so far with `startOf`. A change to one may have to be made to the other, and
nothing says so if it is forgotten.

`takeOutLines` already moves marks with `MarksSqueeze`, which calls `noteMove`,
but that records nothing during an undo. If it did, counting the changes undone so
far in place of those made, `takeMoves` could serve both and most of
`pushedMarks` could go. It must still leave out the marks that the step moved
itself, which undo puts back anyway, and the moves that `undoMoves` and `restore`
make.

Behaviour should not change. The tests in `undomarks_test.go` and the random edits
in `TestUndoRedoAgainstSnapshots` cover both ways. If the result is no simpler,
leave the code as it is and say so here.

### 25. One copy of the help that both command sets share (done)

Done: the 60 entries that were the same in `internal/help/ludwighlp.md` and
`ludwignewhlp.md` are now only in `sharedhlp.md`, which `Open` reads with the file
for the command set. What the help shows is unchanged. A help file named by
`LUD_HELPFILE` or `LUD_NEWHELPFILE` is still used alone, as it may leave out entries
on purpose. Tests check that no entry is in both the shared file and another, and
that none is the same in the other two.

Another 19 entries are in both files but differ, many only in the names of commands,
so a correction to one of these still has to be made twice. Filling in the names
would save that, but make the files harder to read and to change.

### 26. Backspace in `PutChar`

`PutChar` moves the cursor back a cell if it is given a backspace. Only the old
prompt in the help used that, to rub out a character, and it now draws its reply
as other prompts do. The handling can go from `tcellTerminal`, `gridTerminal` and
the tests' `fakeTerminal`, along with the test of it in `grid_test.go`.

`DisplayCh`, which passed the backspace on, has one caller left, in `screen.go`,
which draws a space. `DisplayStr` could do that, and `DisplayCh` could go too.

Behaviour should not change. Size: small.

### 27. One copy of the help on prompts (done)

Done: the help on changing a reply, and on completing, checking and recalling one, was
about 60 lines that were the same in `ludwighlp.md` and `ludwignewhlp.md`, as part of
entry 4, Trailing Parameters, which differs between the command sets. Only a whole
entry can be shared (item 25), so it is now section 9, Replies to Prompts, in
`sharedhlp.md`, and entry 4 points to it. The list of sections in `H`, which was out of
date, now has them all with their titles, and a test checks it.

Entry 0 now just fits a screen of 24 rows, so a tenth section would need another row
saved there.

### 28. Replace the release notes in the help (done)

Done: section 7 is now Old and New Command Names, one entry in `sharedhlp.md` with the
table of the names that differ, which a test checks against the command tables. The
V4.0 and V4.1 notes are gone. Each was checked against the code first, and what was
still true and not said elsewhere is in the command's own entry, such as where SC, ST,
FGR and R leave Dot, and the Modified mark in M. Entry 0 became the same for both
command sets, so it is in `sharedhlp.md` too.

There should be no new release notes in the help: `NEW-FEATURES.md` lists what is new,
and a second copy would go out of date.

### 29. Gaps and mistakes in the help (done)

Done: the help was compared with `NEW-FEATURES.md`, and now has what it lacked. How to
get back edits kept in `-lw` files is in `FE` and in `ludwig.1`. The mouse, selected
text and pasting have an entry of their own, `MP`, which `EP`, `UT`, `H` and section 6
point to; it has no number, as entry 0 has no row to spare (item 27). Encodings are in
`FO`, `-L` in `FI` and `FE`, joining lines with BACKSPACE in `EP`, and copying and
cutting in `ludwig-gui` in section 8, which both command sets now share.

The mistakes found are corrected: the arrow keys and BACKSPACE in section 3, the
parentheses in `UK`, and the wrong command names in `KX`, `KM`, `FGK` and the new
command set's section 3. Tests check that the leading parameters in each entry are for
its own command, and that references to other entries lead somewhere.

### 30. Commands that change nothing mark the frame as modified (done)

Done: a command that changes nothing now leaves the modified flag and the Modified mark
alone, in both command sets. Besides those first listed, `0D`, `@D` with Dot at the mark,
`0C`, `0YD`, `0ZZ`, `0SW`, `0*U`, `0DW` and `0DP`, this is so of:

- `D` and `ZZ` past the end of a line, or with nothing before or after Dot to delete
- `SW` with a mark on the same line or the next, and `<SW` and `>SW` on the first and last
- the other case changes and the dittos, when there are no characters to change or copy
- `YC`, `YF`, `YJ`, `YL`, `YR` and `YS` on lines already laid out
- `SC`, `ST` and `SA` of nothing, `R` of nothing by nothing, and `0I` of several lines

What else these commands do is unchanged, and so is whether they succeed. One that
replaces text with the same text, such as `*U` on upper case or `ST` of a span to where
it is, still marks the frame. Each frame counts the edits made to its text, and a
command marks the frame if the count has gone up since it started.

Two commands that changed text without marking the frame now do: `EP'T=R'`, which deletes
the ruler line, and the `Y` commands when they trim blanks from a line and then fail.

### 31. The paragraph commands when Dot is in an indentation

In the new command set, with Dot in the indentation of a paragraph's first line, the
current paragraph is taken to be the one before. So `DP` there deletes the paragraph
above rather than the one Dot is on, and `0AP` goes to its start, or fails if there is
none. In the old command set, `<YA` goes to the start of the paragraph Dot is on.

`currentParagraph` in `newword.go` steps back a line if there are only blanks up to
Dot. This may be deliberate: `nextParagraph` does the same, so that `AP` there goes to the
first word of the paragraph Dot is on. `DP` is the one that can surprise, as it deletes
text that Dot is not in, though undo brings it back.

To decide: whether to change `currentParagraph` alone, which would leave `AP` as it is,
or to keep the rule. If it changes, so must the help on `AP` and `DP`, which describes
it as it is now.

Size: small.

### 32. Joining the help files in memory (done)

Done: `parse` takes any number of sources, and adds the entries of each to one map, so
`help.Open` passes it the file for the command set and `sharedHelp` without joining
them. `Open` chooses them only once it knows that it must read the help, so a later call,
such as from `H` or from completing its topics, allocates nothing, where it took up to
238 KB. Each source starts with a new parser, so a fence or comment left open at the end
of one cannot swallow the start of the next. What the help shows is unchanged, and a
help file named by the environment is still used alone.

### 33. Duplicated code in the commands that delete (done)

Done: `internal/ludwig/deletetext.go` has the steps that `@D`, `SA`, `YD`, `DW` and `DP`
each had a copy of. `moveToOops` moves text to the end of OOPS, `deleteBetween` deletes
what is between two marks in either order, and `deleteWords` is all of `YD` and `DW` but
how they find the words.

`YD`, `DW` and `DP` now mark frame OOPS as modified when they delete text in it, as `@D`
did. Nothing else that the commands do has changed: 20,000 random deletions gave the same
text, marks, messages and undo before and after, but for that.

### 34. Marks and results that are hard to follow

Two habits from the original make the commands harder to read than they need be:

- **Assigning marks back.** `MarkCreate` moves a mark if it is given one and makes one if
  not, so about 145 calls have the form `x = MarkCreate(line, col, x)`. Functions such as
  `Move` and `SplitLine` take marks only to return them, and losing one that is returned
  is a bug that nothing reports. A method that moves a mark that exists, with
  `MarkCreate` only for new ones, would say which is meant. Dot always exists, so its
  moves are the place to start.
- **Results changed in `defer`.** `charcmdInsert`, `charcmdDelete` and `charcmdRubout`
  set the marks and their result in a deferred function, from a `cmdStatus` set in the
  loop, so what each `return` gives is not to be seen where it is. Running the loop in
  a function of its own, and setting the marks after it, would show it.

Behaviour should not change. The first touches most of the commands, so it is best done a
file at a time. Size: medium.

### 35. Deleting words over several lines

`YD` and `DW` over more than one line join what is left of the first and last lines, then
split it again in `deleteWords` in `deletetext.go`. The split is made whatever the
deletion did, which goes wrong in two ways:

- **The joined line would be too long.** If it would be longer than `text.MaxStrLen`, the
  move to OOPS fails and nothing is deleted, but the line is still split at Dot and the
  command succeeds. It should fail, with the move's message, and leave the text alone.
- **`>YD` in the last paragraph.** With no paragraph after it, the text is deleted to the
  end of the frame. The split then fails, as Dot is on the null line, so the command fails
  with "Can't split the null line." though it has done its work. That stops a procedure.
  It should succeed, with nothing to split.

The split cannot just be left out whenever the move gives an error, as a move that is
interrupted gives one after it has joined the lines. Better still would be not to join
them, as the two lines that are left would fit.

Size: small.

## Suggested order

Items 1 to 4, 6 to 10, 13 to 16, 20, 21, 24, 25, 27 to 30, 32 and 33 are done, as are the
five steps of item 19. The groundwork for **line length (item 18)** is done, but raising
the limit is deferred until the tab ruler has an answer. Until then a longer line is
still split when its file is read, and saving writes the added line breaks, the only
item left where Ludwig changes a file without being asked.

Items 17, 23, 26, 31, 34 and 35 are independent of each other, and could each be a
branch at any time. All but 17 and 34 are small, and 23 is best done before anything
else changes how undo keeps marks. Item 35 is a bug, though a rare one. Item 31 looks
like a bug, and needs a decision first. Items 11 and 12 change how the screen is drawn
and need plans of their own. The clearer errors in item 19 are postponed, as they could
change many system tests. Item 5 is on hold, and item 22 was rejected.
