# Migration Plan: Towards Idiomatic Go

> **Archived.** This plan is complete and kept as a historical record, not
> a list of work. It explains why the code is shaped as it is, and why
> several things were measured and deliberately not done. Paths and counts
> reflect the code at the time each section was written.

This document describes the staged plan that migrated ludwig-go from its
mechanical Pascal port towards idiomatic Go. Every phase is done or
recorded as not planned; see "Where to start" at the end for what was
declined and why. It complements `ENCAPSULATION.md`, which measured the
global-variable work in more detail (Phase 1 below).

---

## Current state

Before this plan, `goto`s and almost all panics had already gone, the
`CurrentFrame` global had been removed, and screen state was wrapped in
`ScreenState`. Phases 0, 1, 2, 3, 4, 6, 7 and 8 are done; Phase 5 is done up
to step 4, its remaining step recorded as not planned. The table shows where
things stand;
figures in brackets are from when the plan was written, for comparison.

| Pattern | Now (when the plan was written) | Example |
|---|---|---|
| One huge package, mostly exported, `main` dot-imports it | Six packages; `internal/ludwig` is 12.3k lines (~18k) with 80 exported functions and 68 methods (295 and 144). `main` still dot-imports it, which the rest of the split would remove | `. "ludwig-go/internal/ludwig"` |
| Module-name prefixes standing in for packages or receivers | **Mostly resolved.** `Vdu*`, `Sys*` and `Ch*` are gone, replaced by the `terminal`, `files` and `text` packages. 27 `File*`, `Word*`, `Newword*`, `Tpar*` and `Code*` functions remain, awaiting the layers they belong to | `text.Insert(...)` |
| Pascal `var` parameters | **Resolved.** One remains, `Recognize`'s `markFlag`, which GET carries between calls (24) | |
| Errors as "print a message, return false" | **Resolved.** The bool-returning functions that remain fail silently by design. One `Screen.Message` call is left, in the screen handler itself; the rest go through the `ShowMessage` hook (69) | |
| Pascal sets built on `math/big` | **Resolved.** `CharSet` in `charset.go`; no `math/big` outside tests | `spaceSet = SingletonCharSet(' ')` |
| Fixed arrays indexed from 1, static limits | 39 `[X + 1]` arrays remain, each deliberate; the DFA tables and the code array are now slices sized to what they hold | `Files [MaxFiles + 1]*File` |
| Hand-written linked lists | **Resolved** for lines and groups: the links are unexported inside `internal/text`, behind `Next`/`Prev` and iterators (564 uses outside it). Spans are behind `SpanList`; the code-header list is unchanged | `for l := range frame.Lines()` |
| Pascal banner and `Name:` headers | **Resolved.** None left (41 files, 39 when written); each package has a `doc.go` | |
| Naming | `Object`/`Type` suffixes gone; types are `Frame`, `Line`, `Mark`, `Str` | `Line.Number()`, `Spans.Find(name)` |
| Tests | 49.7% unit, 68.0% combined with system tests (25.6% unit, 68.2% combined) | |

Two of these counts need explaining. The exported counts fell because the
code moved to six packages and each unexported what only it used; the
functions did not go away, and `internal/text`, `pattern`, `terminal`,
`files` and `highlight` hold 8.2k lines between them that this row no longer
counts. The linked-list row claims no uses outside `internal/text` in the
sense that matters: the fields are unexported there, so no other package can
walk the links by hand even though it still holds lines and marks.

---

## Ground rules

1. **No behaviour changes during the refactor.** Each step should be
   mechanical and small enough to review, like PRs #61–#90. The system tests
   decide whether behaviour still matches.
2. **User-visible things stay the same.** Ludwig's 1-based columns, the
   400-character line limit and the message texts are part of its spec. They
   can become checks and translations at the edges instead of shaping how
   data is stored, but they stay.
3. **Work bottom-up.** Fix the signatures of leaf code (`Str`, marks,
   lines, text) before the code that calls it (exec, code, the main loop).

---

## Phase 0 — Safety net — **complete**

- **Lint.** `task lint` checks gofmt and runs `go vet` and a pinned
  `staticcheck` (`tools/go.mod`, configured by `staticcheck.conf`).
  `task check` — so CI — runs it. `golangci-lint` was not added;
  staticcheck covers most of its default set here with one pinned tool.
- **Coverage measurement.** `task coverage-all` reports unit and system test
  coverage combined. This matters: the unit tests alone report 41%, but the
  407 system tests take the real figure to 67%, and the two sets cover
  different files.
- **`Terminal` interface.** The ncurses calls live in `ncursesTerminal`
  (`vduncurses.go`) behind a `Terminal` interface of about 25 primitives. The
  `Vdu*` functions keep their names, so their ~520 call sites did not change.
  Tests install `fakeTerminal`, an in-memory screen with a queue of keys, so
  screen handling is testable without a terminal.
- **Coverage of what Phase 3 touches.** New tests cover the window commands,
  `ValidateCommand`, `FileCommand` and its slot checks, the EP parameter
  parser, and `user.go`. The file and frame error paths that Phase 3 rewrites
  are now exercised.
- **Test isolation.** `task test` runs with `-shuffle=on`. This found two
  ditto tests that depended on `PreviousMode` left behind by whichever test
  ran before them.

Coverage when Phase 0 finished: unit 41.4%, system 52.9%, combined 66.8%.
What is still thin, and why it was left:

| File | Combined | Why |
|---|---|---|
| `help.go`, `helpfile.go` | 0% | Interactive help; needs the built help index |
| `syntax.go`, `colors.go` | 3–9% | Highlighting; worth a fake-terminal pass later |
| `sys.go` | 51% | Process control (suspend, shell, exit) |
| `screen.go` | 50% | Scrolling and expansion paths still untested |

## Phase 1 — Finish removing globals — **complete**

`ENCAPSULATION.md` steps A–D are done. Each group of related globals is now
one typed value:

| Step | Was | Now |
|---|---|---|
| A | `CompilerCode`, `CodeList`, `CodeTop` | `Compiler`, owned by `Editor` (`ed.Compiler()`) |
| B | `Lookup`, `LookupExp`, `LookupExpPtr`, `CmdAttrib`, `DfltPrompts` | `CmdTable CommandTable` |
| C | ten `Initial*` globals, `DefaultTabStops` | `Screen.Defaults FrameDefaults` |
| D | `Files`, `FilesFrames`, `FgiFile`, `FgoFile` | `FileState`, owned by `Editor` (`ed.Files()`) |
| D | `FirstSpan` | `Spans SpanList` |

`SpecialFrames` was renamed `Editor`, because it was already passed down
`ExecuteImmed` → `Execute` → `CodeCompile`/`CodeInterpret`.

A and the file table from D are on `Editor`. The command table, the span list
and the frame defaults are read from command handlers all over the package
(`ArrowCommand`, `CharcmdInsert`, `WindowCommand`, `TparAnalyse` and others)
that have no `Editor`, so those stay package-level. The frame defaults live on `Screen`
because `Screen.Resize` updates them, and `Resize` is reached through
`Screen.Fixup` from those same handlers.

Step D departs from `ENCAPSULATION.md` in one respect: `FirstSpan` is not
part of `FileState`. It heads the list of every span and frame, which has
nothing to do with open files, so it became `SpanList`, with `Insert`,
`Remove` and the iterators `All` and `Frames`.

**Not planned for now:** moving `CmdTable` and `Spans` onto `Editor`. Measured
by following calls, not just the direct readers, it would mean passing an
`Editor` to about 47 functions for `Spans` and 32 for `CmdTable`, with about
300 test call sites between them. They are reached through trailing-parameter
parsing (`TparGet1`, used by most commands), span lookup, `Screen.Fixup` and
the compiler's parser. Both are already single typed values, so the cost is
mostly plumbing for a modest gain.

Moving the file table needed `ed` in only 14 functions, once frames got a
direct pointer to their own files (`InputFileObj`, `OutputFileObj`). Before
that, the INPUTFILE and OUTPUTFILE enquiry items in `TparGet1` made almost
every command depend on the whole table. A similar step could shrink the
other two, so look for one before threading them.

`Screen` (and so the frame defaults) is a separate decision. It is used by
about 200 `Screen.Message` calls, which is why `ENCAPSULATION.md` keeps it
global. Phase 3 removes most of those calls, so revisit it then.

After both, only the signal flags (`TtControlC`, `TtWinChanged`) need to stay
global, as `atomic.Bool`.

## Phase 2 — Signatures — **complete**

Done: out-parameters are gone from marks (`MarkCreate`, `MarkDestroy`), text
(`TextMove`, `TextInsertTpar`, `TextSplitLine`), `ExecComputeLineRange`,
`doCmdReturn`, spans, files (`FileCreateOpen`, `FileCloseDelete`, `FileRewind`,
`FilesysRead`), the small helpers in `ch.go`, `tpar.go`, `frame.go` and
`vdu.go`, the command compiler in `code.go`, and the DFA table functions
(`PatternDFATableKill`, `PatternDFATableInitialize`, `eqsgetrepPatternBuild`).
The convention used throughout is to pass the existing value in and return
the updated one:

```go
m = MarkCreate(line, col, m)
first, last, ok := ExecComputeLineRange(frame, rept, count)
frame.EqsPatternPtr = PatternDFATableKill(frame.EqsPatternPtr)
```

The `code.go` compiler did not need the `parseState` fields the plan
suggested. Most of its pointers were not shared state at all: `pc2`, `pc3`,
`pc4`, `tparam` and `lookupCode` were used only inside the function they were
passed to, so they became plain locals.

The pattern matcher was done last, with Phase 6, so that `recognize.go`,
`patparse.go` and `dfa.go` were reworked once rather than twice. See Phase 6
for what replaced its out-parameters. The one that remains is
`PatternRecognize`'s `markFlag`, which is genuinely in/out: GET carries it
between calls on the same line.

## Phase 3 — Error handling — **complete**

The `Msg*` and `Dbg*` constants are values of an `Error` type, which
satisfies `error`, so they can be returned instead of printed. Messages
built at run time use `fmt.Errorf`. `Screen.Message` takes an `error` and
ignores `nil`; `Screen.MessageText` shows a string that is not an error.
`ErrQuiet` is a command that failed with nothing to say.

Converted, leaf-first, one file or chain per commit: spans, `ValidateCommand`,
the trailing-parameter chain (`TparGet1`/`TparAnalyse` and below), the `EP`
parameter parser, the file open/read/close functions, `filesys`, the text
insert/split/move functions, the word and paragraph commands, the user
commands, and the pattern parser with the DFA builder. Those files no longer
print anything; `Execute` collects the error in `cmdErr` and shows it once.

### Scope, narrowed after measuring

The plan said to convert `bool` + `Screen.Message` everywhere. Of 142
bool-returning functions only 38 ever printed a message; the rest fail
silently on purpose. `EQS`, `NEXT` and the arrow and word commands return
false as an ordinary outcome that drives `[...:...]` command alternation, so
turning that into an error would misrepresent it. Only the functions with a
message to move were converted.

### The 69 remaining calls are deliberate

| Kind | Calls | Why they stay |
|---|---|---|
| Inside `Execute` | 27 | This *is* the command boundary: mark validation, mode and recursion checks. Returning them would mean returning to itself. |
| `Screen.Message(err)` at a caller | 12 | The intended end state: a converted function's error, shown once. |
| Status notices | 15 | "Loading File.", "Writing File.", "File %s closed (N lines read).", "Quitting." Progress output, some on success paths. |
| Isolated single messages | 8 | `caseditto`, `FrameEdit`, `CodeInterpret`, `findEnquiry` and similar. Converting each adds plumbing without removing duplication. |
| Start-up usage errors | 7 | Printed by `FilesysParse` before the screen exists. |

So the goal is met: no function prints an error and returns false. It is not
"zero `Screen.Message` calls", and the remainder should not be read as
unfinished work.

### What this cost and caught

Two real mistakes, both found by tests rather than review:

- Replacing `FilesysParse`'s generic "Error opening (%s) as input" with the
  returned error looked like removing a duplicate. It was not:
  `FilesysCreateOpen` fails silently for a missing file, so that message was
  the only report, and a typo'd filename went quiet. `openInputErr` now
  prefers the specific error and falls back to the generic one.
- `setupInitialValues` replacing the whole `ScreenState` wiped the default
  tab stops (found in Phase 1, same class of error).

The lesson for later phases: a message that looks redundant beside a new
error may be the only one that ever appears. Check the silent paths.

Mutation testing (delete a check, see whether a test fails) found four
genuinely untested error paths, in `EP T=S`/`T=C`, `EP C=` in batch mode,
`TextMove`'s line-length error, and the null-pattern message. All are now
covered.

`CodeCompile` could not be unit-tested for a successful key binding: it needs
the key table, command attributes and `Prefixes` set that only start-up
builds, and calling `ValueInitializations` from a test resets globals the
other tests share. That is an argument for finishing the `Editor` work.

## Phase 4 — Methods and names — **complete** (package-bound methods deferred to Phase 5)

Done:

- The `Object`/`Type`/`Rec` suffixes are gone. `FrameObject` → `Frame`,
  `MarkObject` → `Mark`, `TParObject` → `TPar`, `LineHdrObject` → `Line`,
  `StrObject` → `Str`, and the rest. A few could not just drop the suffix:
  `CodeObject` → `Instruction` and `CommandObject` → `KeyBinding` (the bare
  names clashed), and `TerminalInfoType` → `TermInfo` (the variable owns
  `TerminalInfo`). The int enums were renamed for sense: `ModeType` →
  `KeyboardMode`, `LudwigModeType` → `RunMode`, `ParseType` → `ParseKind`.
  Each was a `gopls rename` with a build, vet and test check.
- Functions whose first argument was a natural, lasting receiver became
  methods: `LineToNumber` → `Line.Number`, `LineChangeLength` →
  `Line.ChangeLength`, `LineFromNumber` → `Frame.LineFromNumber`,
  `TextReturnCol`/`TextRealizeNull` → `Line.ReturnCol`/`RealizeNull`, the
  `Span*` operations → `SpanList` methods, and `FrameSetHeight`/`FrameParameter`
  → `Frame.SetHeight`/`Parameter`. This is on top of Phase 1 and Phase 3,
  which already did `FileCommand` → `FileState.Command` and `CodeDiscard` →
  `Compiler.Discard`.

Deliberately **not** converted to methods, left for Phase 5:

- `Word*`, `Newword*` — the word and paragraph commands. `frame` is the
  receiver, but `frame.Fill`, `frame.Centre`, `frame.Squeeze` lose the
  grouping the `Word` prefix gives. Better as a `word` package, where the
  prefix becomes the package name.
- `File*`, `Filesys*` — two senses of "file" (editor command versus OS I/O)
  that Phase 5 splits into a `files` package.
- `Tpar*`, `Code*`, `Pattern*` — these take `frame` or a parser-state value
  that is not really their subject, and belong to the `command` and `pattern`
  packages.
- `Vdu*`, `Sys*`, `Ch*`, `Screen*` — already effectively packages in waiting
  (`terminal`, `sys`, and so on).

The rule used: convert to a method only when the receiver is lasting and the
prefix is not carrying a grouping that a package will carry better. Dropping a
prefix onto a receiver now, only to move the function into a package named for
that same prefix later, is churn.

Done since:

- `String()` methods for `Commands`, `LeadParam` and `Prompt`, generated by
  `stringer` into `commands_string.go`, `leadparam_string.go` and
  `prompt_string.go`, for debugging and dumps.

## Phase 5 — Split the package — **steps 1–3 done; step 4 not planned**

Depends on Phase 1; otherwise globals create import cycles. Phase 3 helps
here too: `patparse`, `dfa`, `text`, `span`, `tpar` and the `EP` parser no
longer call `Screen`, so they no longer depend on the terminal. A rough layering,
lowest first:

- `internal/text` — **done.** `Str`, `TPar`, `Error`, the character
  helpers, `Line`, `Group`, `Mark`, the frame's text part, and
  insert/remove/move behind a `Display`
- `internal/pattern` — **done.** `patparse`, `dfa`, `recognize`
- `internal/terminal` — **done.** The `Terminal` interface, the ncurses
  implementation, the key mapping and the low-level screen operations
- `internal/files` — **done.** Opening, reading, writing and closing files,
  backups, command-line parsing, the help index, the process functions
- `internal/command` — `tpar`, `code` (compiler and interpreter), `exec`, the
  dispatch table
- `internal/editor` — `Editor`, the main loop, screen drawing, syntax
  highlighting glue

Unexport everything that is not used across packages, and remove the dot
import in `main`. A dependency check (e.g. sentrux `dsm`/`check_rules`) can
make sure the layers stay acyclic.

### Dependency survey

A type-checked survey of references between the 53 non-test files
(`go/packages`, so method calls and fields resolve correctly) gives this
picture:

- **29 files form one strongly connected component.** The 24 outside it are
  `str.go`, `error.go`, `const.go`, `charset.go`, `ch.go`, `mark.go`,
  `type.go`, `recognize.go`, `spanlist.go`, `compiler.go` and the small
  table and generated files. Everything else reaches everything else.
- **`type.go`, `const.go` and `var.go` are a shared floor** that every layer
  reads: 2,000 references from `command` alone. They mostly belong to one
  layer each. `type.go`'s 151 `Cmd*` constants are the command layer's,
  roughly half of `const.go` is pattern syntax and `Msg*` texts used by one
  layer, and `var.go`'s `LudwigMode`, `TerminalInfo` and `PromptRegion` are
  the terminal's. Splitting them by owner comes before any package moves.
- **The text layer is not `frame.go` and `span.go`.** With them in `text`,
  `text -> terminal` is 165 references; 111 of `frame.go`'s 161 screen calls
  are in the option and margin display (`showOptions`, `printOptions`) and
  `span.go`'s are `SpanList.Index`. These are commands (`EK`, `EO`,
  `SI`), and with them moved up, `text -> terminal` drops to 18. Those 18
  are the incremental redraws inside `TextInsert`, `TextRemove` and friends
  (`VduMoveCurs`, `VduInsertChars`), plus `Screen.LinesInject` and
  `LinesExtract` in `line.go`. They want a small redraw interface that
  `text` calls and the screen implements.
- **`Frame` sits below its users and above its contents.** It holds the
  three `*DFATable`s, the `File` pointers and the highlighter, so a `text`
  package containing `Frame` would import `pattern`, `files` and
  `highlight`, while all three need `Frame` or `Line`. The pattern matcher
  shows how narrow the real dependency is: it reads `Dot.Col`,
  `MarginLeft`, `MarginRight` and `Marks` from the frame, and calls
  `TparGet1` only to dereference `$span$` and `&prompt&`. A small interface
  or a callback at `PatternParser` removes both.
- **`exec.go` is the dispatcher, not part of the interpreter.** `Execute`
  calls every command, and the commands call back into the interpreter
  (`CodeInterpret`, `TparGet1`), which calls `Execute`. So `command` and
  the command implementations are mutually recursive by design. The
  workable split is interpreter and compiler below, command implementations
  above, and `Execute` at the top taking a dispatch table, which is
  Phase 7. The interpreter reaches `Execute` in two places (`code.go`
  and `execimmed.go`), and a function value on `Editor` handles both.
- **Remaining upward references are small and point to the wrong file.**
  For example `iabs` lives in `exec.go`, `SysIsTTY` is the only file
  reference from the terminal, `fyle.go` calls `ExecComputeLineRange` and
  `SetupSyntaxHighlighting`, `text.go` calls `SyntaxMarkLineDirty`, and
  `span.go` reaches into `Compiler` to discard compiled code. Each is a
  move or a one-function hook.

`task deps` reruns the survey against `tools/depsurvey/layers.txt`; see the
tool's doc comment for its other reports. It also finds 240 exported
symbols used only within their proposed layer (81 in the terminal layer
alone), which become unexported as each package is cut.

The order this suggests:

1. **Done.** Split `type.go`, `const.go` and `var.go` by owner, within the
   one package. `pattern_types.go`, `file_types.go`, `terminal_types.go`
   and `command_types.go` hold each layer's declarations, and constants
   used by one file now sit at the top of it. The three shared files went
   from 971 lines to 625, and what is left in them is used by more than
   one layer. `SpanList.Index`, the `SI` display, moved to `spanindex.go`.
   `frame.go` turned out to need no split: almost nothing below the
   commands calls it, so the whole file belongs with the commands.
   Remaining cycles with the shared files are `Frame` and the globals in
   `var.go`, which are the next steps' work. `text -> terminal` is down
   from 165 references to 18, all incremental redraws.
2. **Done.** `internal/text` and `internal/pattern` are real packages.
   - `internal/text` holds `Str`, `TPar`, `Error`, the string limits, the
     `Tpd*` delimiters and the mark numbers: the types every layer passes
     around, which depend on nothing else. It is where `Line`, `Group`,
     `Mark` and `Frame` storage go in step 3.
   - `internal/pattern` depends only on `internal/text`. Getting there
     meant cutting its ties to the rest of the editor first, each checked
     against the previous behaviour: `Recognize` takes a `pattern.Line`
     (the line's text and the columns of its positionals) instead of a
     frame and line; `Parse` takes a `Dereference` callback instead of a
     frame it only handed to `TparGet1`, and a `DerefKind` instead of a
     `Commands` value; `ExitAbort` is set by the caller,
     `eqsgetrepPatternBuild`, rather than the matcher; and `Convert` takes
     an `interrupted` callback instead of polling `TtControlC`.
   - Its API is five functions, `Parse`, `Convert`, `Recognize`,
     `NewTable` and `Release`, and the eight types they use. Everything
     else is unexported.
   - The moves were done with two throwaway tools, `declmove` (which moved
     declarations between files with their comments and fixed imports) and
     `qualify` (which added a package qualifier to references to symbols
     that had moved, resolving each with the type checker so that only real
     references changed). Both were removed once the split was finished.
3. **Done.** `internal/text`, `internal/terminal` and `internal/files`
   are packages, and the package graph is acyclic: `text` is the base,
   `pattern`, `terminal` and `files` sit above it, and `internal/ludwig`
   above those. `internal/text`
   now holds `Str`, `TPar`, `Error`, the character helpers, `Line`,
   `Group`, `Mark`, the frame's text part and the text operations, and
   `internal/ludwig` imports it. Three things had to be decided rather
   than moved:
   - **The redraw calls.** The text operations drew their own incremental
     updates and read `Frame.ScrOffset`, `Frame.ScrWidth` and
     `Screen.TopLine` to work out what was visible. They now report what
     changed through a `text.Display` - characters inserted or deleted,
     columns overwritten, a line truncated or redrawn, lines linked in or
     about to be unlinked - and `ScreenState` implements it. The column
     arithmetic moved to the screen unchanged. Recording every terminal
     call over 400 random edit sequences gives byte-identical output.
   - **`Frame`.** It held the editor's files, pattern tables, highlighter
     and saved trailing parameters, which `internal/text` cannot import,
     while lines and groups point back at it. `ludwig.Frame` now embeds
     `*text.Frame`, which holds what the text operations use;
     `text.Frame.Owner` is an `any` leading back, and `frameOf` asserts
     it. Embedding keeps `frame.Dot` and the rest working unchanged.
   - **The editor's globals.** `SetDisplay` installs the screen and
     `Interrupted` reports `TtControlC`; both default to doing nothing,
     which is what the tests want.

   Names lose the prefix the package supplies: `TextInsert` is
   `text.Insert`, `ChIsSpace` is `text.IsSpace`, `TextFrame` is
   `text.Frame`. `MarkCreate` and `LinesInject` keep their names, which
   read well qualified.

   `internal/terminal` took `vdu.go`, `vduncurses.go` and the terminal
   types. It needed three things from the editor, each of which went:
   `Init` takes whether highlighting is wanted instead of reading
   `FileData`, the ncurses code checks for a tty itself, and
   `PromptRegion`, used only by the screen handler, moved to `screen.go`.
   `terminal.Use` replaces the assignment to its terminal variable that
   `useFakeTerminal` made. `screen.go` stayed behind: it draws frames,
   so it belongs with the editor.

   `internal/files` took `filesys.go`, `sys.go`, `opsys.go`,
   `helpfile.go` and the file types, with the embedded help index, which
   the build now writes to `internal/files/data`. Its three hooks follow
   the same pattern as `text`'s: `ShowMessage` shows its messages,
   `TabWidth` reports the width the user chose, and `Stdin` is the
   standard-input reader that the screen's batch-mode prompting now
   shares rather than keeping a second one. `fyle.go` and
   `filestate.go` stayed: they attach files to frames and implement the
   file commands.

   Unexporting each package's internals found three pieces of dead code
   that were invisible while exported: `HelpfileClose`, which the editor
   never called, `SysIsTTY`, and `NcursesSubtract`, which was assigned
   but never read.

   What is left in `internal/ludwig` is about 19,000 lines: the screen
   handler, the command compiler and interpreter, the commands
   themselves, and `exec.go`. The cycles among those are the subject of
   step 4.

   Note for later: `text.Interrupted` is wired to `TtControlC`, which
   nothing has set true since the initial port - the Pascal signal
   handler was not carried over - so the interrupt checks in the long
   text operations, and the 45 elsewhere, are dormant. That is
   pre-existing, not something this phase changed.
4. **The dispatcher is decoupled; the rest is not planned.**
   Phase 7 supplied the dispatch table, and the nine references the
   commands made back into `exec.go` are gone: `iabs` became `text.Abs`,
   `ExecComputeLineRange` became `frame.go`'s `ComputeLineRange`, the
   two handler messages joined `execstate.go`, the handler table's init
   moved beside the table, and the recursion goes through an `execute`
   function value on `Editor`, so a command runs another with
   `ed.Execute`. `exec.go` is the dispatcher alone, and nothing in the
   command layer names it.

   Splitting what is left into packages is **not** blocked by code
   shape any more; it is blocked by five package-level variables that
   every layer reads. Today's counts, every identifier in the non-test
   files of `internal/ludwig` and `cmd/ludwig`, are `Screen` 89,
   `CmdTable` 84, `Defaults` 74, `Spans` 32 and `FileData` 27. Any
   package boundary drawn through `internal/ludwig` cuts through all
   five, so they would have to become state threaded to their readers
   first. ENCAPSULATION.md measured that for `CmdTable` and `Spans`:
   about 32 and 47 functions, with roughly 300 test call sites between
   them, because they are reached through `TparGet1`, span lookup,
   `Screen.Fixup` and the compiler's parser. It recorded the work as not
   planned, and that judgement still holds.

   `Screen` turned out to be smaller than its count. Of its 214
   references, 127 were not about the screen:

   | Was | Refs | Now |
   |---|---|---|
   | `Screen.Defaults` | 66 | `Defaults`, a package-level `FrameDefaults` |
   | `Screen.Message`, `MessageText` | 61 | `ShowMessage`, `ShowMessageText`, a hook start-up points at the screen |
   | Screen state and drawing | 87 | unchanged |
   | **Total** | **214** | **88** in 19 files: the 87, plus the one line in `hooks.go` that installs the hook |

   Counts are every `Screen` identifier in the non-test files of
   `internal/ludwig` and `cmd/ludwig`, measured the same way at each
   step. The figure of 188 given here before does not match this
   method, so it has been replaced.

   `Defaults` is still a global, so it only moves the frame-default
   readers away from the screen. The message hook does more: like
   `files.ShowMessage` and `text.SetDisplay`, it lets a lower package
   report without naming the screen, and `files.ShowMessage` now forwards
   through it. The 87 that are left are real screen work: `Fixup`,
   `Load`, `Unload`, `Frame`, `TopLine`, `Verify` and the redraws, mostly
   in `window.go`, `fyle.go`, `frame.go`, `execimmed.go` and `main.go`.

   That makes `Screen` the same shape as the other four, so it was
   measured the same way and **declined for the same reason**. The 87
   are read by 30 functions in 17 files, but 23 of those have no
   `Editor` to carry the screen: they are the command entry points,
   `ArrowCommand`, `CharcmdInsert`, `WindowCommand`, `TparAnalyse` and
   the like, which ENCAPSULATION.md priced and declined for `CmdTable`
   and `Spans`. Each would need a new parameter, and so would its
   callers. Moving `Defaults` and the messages took the cheap part of
   that work; what is left is the expensive part.

   So the remaining cycles are all *within* `internal/ludwig`, and each
   is small and understood:

   The globals were declared together in `var.go`, which made the base
   files look as though they depended on the layers above. Each is now
   declared beside the code that owns it - `Spans` in `spanlist.go`,
   `Screen` in `screen.go`, `CmdTable` in `commandtable.go` - and the
   start-up wiring that gives `internal/text` and `internal/files` their
   hooks moved from `var.go` to `hooks.go`. That removed two of the three
   cycles the base files were in, without threading anything.

   What is left, all small and understood:

   | Cycle | Upward references | What they are |
   |---|---|---|
   | `base` ↔ `command` | 1 | `type.go` names `CodeHeader` |
   | `spans` ↔ `command` | 4 | `span.go` discards compiled code |
   | `terminal` ↔ `dispatch` | 3 | `screen.go` calls the syntax glue |
   | `files` ↔ `command`/`cmds`/`dispatch` | 4 | `fyle.go` calls `TparGet1`, `ComputeLineRange`, `SetupSyntaxHighlighting` |
   | `command` ↔ `cmds` | 3 | `code.go`/`execimmed.go`/`value.go` call `FrameEdit`, `QuitCloseFiles`, `loadCommandSpecs` |
   | `command` ↔ `dispatch` | 1 | `NewEditor` installs `Execute` |

   None of these is the obstacle, though: the five globals are. Each
   would have to be threaded to its readers before any of these layers
   could become a package, which is the work ENCAPSULATION.md priced and
   declined.

   **Step 4 is therefore not planned.** `internal/ludwig` stays one
   package, holding the screen handler, the compiler and interpreter, the
   commands and the dispatcher, with the layering inside it kept honest
   by `task deps` rather than by package boundaries. Revisit it only if
   one of the five can be made to stop being read from the command entry
   points, the way frames getting their own file pointers once shrank
   the file table's readers from almost every command to 14.

## Phase 6 — Data structures — **complete**

Done, in `charset.go`, `recognize.go`, `patparse.go` and `dfa.go`:

- `CharSet` is a fixed `[(MaxSetRange + 64) / 64]uint64` with
  `Add`/`AddRange`/`Has`/`Union`/`Intersection`/`Difference`/`Intersects`. It
  allocates nothing and is comparable with `==`, so the nine wrapper helpers
  the `big.Int` sets needed are gone. `Prefixes`, the last `big.Int`, became
  `Commands.IsPrefix`.
- `PatternParser` returns a `PatternNFA` locating the parsed pattern, which
  `PatternDFAConvert` takes by value; `PatternRecognize` returns a
  `PatternMatch`. Inside, `patternInput` and `patternCursor` replace the
  pointers threaded through the recognizer, `patternScanner` those threaded
  through the parser, and `patternRepeat` the five that carried a repeat
  count.
- Both conversions were checked against the previous implementation by
  differential testing: 180,000 recognizer cases and 50,000 parses, all
  identical. `recognize_test.go` now drives parse, convert and recognize
  together, so the unit tests catch changes to the set operations that
  previously only the system tests noticed.

- **Not planned: `Str`.** The plan asked for three things here, and
  measuring them found one already done and the others not what they
  looked like.
  - `Str` is already 0-based inside: it wraps a `[]byte`, and `adjustIndex`
    translates the 1-based API at the edge.
  - `Line.Used` and `Str.Len()` do not overlap, so there is nothing to
    merge. `Len()` is the allocated buffer, rounded up to a multiple of ten
    by `ChangeLength`, and `Used` is the trimmed text inside it. They are
    different numbers meaning different things, and `Frame.SpaceLeft` is
    accounted from the allocated size.
  - Dropping the padding is a behaviour change, not a refactor. Two parts
    have to be told apart. Shrinking the scratch buffers that are padded to
    `MaxStrLen` - the temporaries in `FileRead`, `tpar` and so on, which
    never become a line's storage - is invisible, but saves nothing worth
    the churn. Removing `ChangeLength`'s quantize-to-ten slack is
    observable: every line's padded size is subtracted from
    `Frame.SpaceLeft`, which decides when `Page` reads more of the input
    file, and which `EK` prints as "Unused memory available in frame". The
    same file and space limit would page at a different line count, and the
    displayed figure would change.

  So this would be a deliberate change against `SPECIFICATION.md`, across
  about 263 call sites that rely on reading the padding, for no
  user-visible gain. It is recorded as not planned. The one piece that was
  worth taking was `Str.Size`, a duplicate of `Len` with no callers, which
  is gone.
- **Fixed tables — done where it pays.** `pattern.Table.States` is a slice:
  `NewTable` allocates the full state range, because `Convert` holds scratch
  pointers into it while adding states, and `Convert` copies the states used
  into a right-sized slice at the end, so a compiled pattern keeps what it
  needs instead of about 112KB (a one-character pattern keeps 3 states of
  256). `Compiler.code` is a slice that `At` grows on demand, instead of
  192KB held all session; `MaxCode` stays as the limit, so the overflow
  message is unchanged. Two were left as they are, on purpose: the NFA table
  is a stack local freed once its pattern is converted, and `FileState`'s
  slot tables are 1.6KB of pointers with user-visible slot numbers.
- **Keep the group/line skip list — done.** It is a real data structure, not
  a Pascal leftover. `Line` and `Group` expose `Next`/`Prev`, `Frame` exposes
  `FirstLine`, `LastLine` and the `Lines`, `LinesFrom`, `LinesBetween` and
  `Groups` iterators (`for l := range frame.Lines()`), and the `FLink`/`BLink`
  fields are unexported, so the links appear only in `internal/text`. The one
  line chain that was not a frame's — the file read-ahead buffer carried on
  `files.File` as `FirstLine`/`LastLine`/`LineCount` — is now
  `text.LineChain` with `Append` and `TakeFirst`. The call-site rewrite used
  a throwaway tool, `fieldmethod`, which resolved each selection with the
  type checker and matched the field object the named type declared, so
  promoted fields through the embedded `text.Frame` were rewritten while
  `Span` and `CodeHeader`, whose links share the names, were left alone. It
  was removed once the rewrite was done. Only the full walks became
  `range` loops; most of the ~250 call sites step a counted or
  condition-driven distance (word wrap, scrolling, arrow keys) and read
  better as `Next()`/`Prev()`, and `ValidateCommand` keeps explicit walks
  because checking the links is its job.
- **Not planned:** the span and `CodeHeader` doubly-linked lists. The plan
  said they could probably become a map plus slices, with the GC taking
  over the manual `Ref` counting. Looked at closely, neither pays:
  - The span list is already behind `SpanList`, with `Insert`, `Remove`,
    `Locate` and the `All` and `Frames` iterators, so no caller walks it by
    hand. What is left is a sorted list of a few dozen names, for which a
    map would add nothing but a sort on each `SI` listing.
  - `Ref` is not memory management the GC could take over. It counts how
    many spans and key bindings share one run of compiled code, and
    `Compiler.Discard` uses it to decide when to remove that run from the
    code array and shift every later run down, adjusting each header's
    offset through the list. Dropping the count would mean compacting
    some other way, which is a redesign of the compiler's storage rather
    than a data-structure tidy-up.

## Phase 7 — Command dispatch — **complete**

- `Execute`'s 66-case switch, nearly 1,000 lines, is now one function per
  case and a `commandHandlers` table covering the 109 commands it
  dispatched. A handler takes an `execState` holding the command, its
  parameters, the frame and the result, rather than the six-argument
  signature the plan suggested: the cases shared those variables, so a
  struct keeps the bodies unchanged.
- A case that returned from `Execute` early skipped the Equals mark update
  after the switch, and eight of those returns can follow a successful
  `cmdSuccess = true`. Each sets `execState.returned`, so the update is
  still skipped.
- `commands.go` defines each command in one place: the leading parameters
  it accepts, its Equals action, its trailing parameters and its handler.
  It replaces the 119 ten-argument `initCmd` calls. The leading-parameter
  sets most commands share are named (`noLead`, `forwardCount`,
  `signedOrAll`).
- The handlers moved out of `exec.go` into five files by area, so
  `exec.go` is the dispatcher alone.
- The conversion was done with a tool. Parsing old and new, every handler
  body is the same code as its case, every command maps to the same body,
  and dumping each command's attributes from the old and new tables gives
  identical results.

## Phase 8 — Polish — **complete**

The file headers are a Pascal port artifact: a nine-line `LUDWIG` ASCII
banner (its `{`/`}` are Pascal comment delimiters, left in when the wrapper
became `/* */`) above a `Name:`/`Description:` module header, on most files.

- **Done.** The banner blocks are gone from the 55 files that had them, about
  650 lines. They carried no copyright or author text — the MIT notice lives
  in `LICENSE.md` and `CONTRIBUTORS.md` — so nothing was lost.
- **Done.** The `Name:` line is dropped, since it only restated the file name,
  and the `Description:` prose is **kept** as a plain comment above the `package` clause. The
  original plan said to fold these into `doc.go` package comments; that does
  not fit, because Go has one doc comment per package and there are ~51
  per-file descriptions (about 35 in `internal/ludwig` alone), so most of the
  text would have to be dropped. A plain comment above `package` keeps it
  where it belongs.
- **Done.** Each package has a `doc.go` (6, not 51) describing its role, its
  main entry points and where its boundary runs; `internal/ncurses` already
  had a `// Package` comment. `internal/highlight`'s records that it is
  adopted from the micro editor and should stay close to upstream.
- **Done.** `revive` runs in `task lint`, configured by `revive.toml`. A
  config file replaces revive's defaults rather than extending them, so the
  file lists the whole default rule set and turns off three: `exported`
  (most of what `internal/ludwig` exports is used only inside it and will be
  unexported as the package is split), and `dot-imports` and `error-strings`,
  both already waived in `staticcheck.conf` for the same reasons.
  `internal/highlight` is excluded, being upstream micro-editor code.
  Clearing its 201 findings fixed `x += 1`, `else` after `return`,
  parameters shadowing `copy`/`len`/`clear`, inconsistent `Line` receivers,
  unused parameters, `Eof`/`PreviousFileId` naming and the Pascal-shouted
  message constants. Two empty blocks that are deliberate carry a
  `disable-line` directive and a reason.
- `errname` and `exhaustive` were measured and **declined**, for reasons
  worth not rediscovering:
  - `errname` fails with an internal error ("package without types was
    imported") on every package here, so it cannot run as invoked. Its rule
    would also fight the `Msg*`/`Dbg*` naming of the error constants.
  - `exhaustive` reports 34 switches, 29 if a `default` counts as
    exhaustive, and found no bug. 24 are over `Commands` (151 values) and
    `LeadParam`, where handling a subset is the point, because the dispatch
    table routes the rest. The small enums were checked by hand; the
    likeliest, `quit.go`'s missing `VerifyReplyYes`, is correct, since "yes"
    means quit this frame and go on to the next.
- **Done.** The exported names carry godoc-style doc comments, and revive's
  `exported` rule is on in `revive.toml`, so the surface stays documented.
  The `Cmd*`, `Msg*`/`Dbg*`, `LeadParam` and `Prompt` families take one
  block comment each rather than a line per constant, since they are a set
  rather than individual API. Turning the rule on also surfaced
  `terminal.TerminalAttr`, which stuttered and is now `terminal.Attr`.

---

## Order and effort

| Phase | Depends on | Effort | Payoff |
|---|---|---|---|
| 0 Safety net | none | M | **Done** |
| 1 Globals → `Editor` | 0 | M–L | **Done**; command table and span list left package-level by choice |
| 2 Signatures | none, can run alongside 1 | S–M | **Done** |
| 3 Errors | 0, ideally 1 | L | **Done** |
| 4 Methods/names | 2 | M | **Done**; package-bound methods deferred to 5, which is not planned |
| 5 Package split | 1, 4 | M | **Steps 1–3 done**: six packages, acyclic. Step 4 not planned; see Phase 5 |
| 6 Data structures | 5 for `text` | M | **Done**; `Str`, the span list and the code list are not planned |
| 7 Dispatch table | 1, 3 | S–M | **Done** |
| 8 Polish | any time | S | **Done** |

---

## Not recommended

- **Rewriting all at once**, or replacing lines with `[]string`. The skip
  list and how marks are kept up to date are tightly tied to how commands
  behave.
- **Adding goroutines or channels.** The editor is single-threaded on
  purpose, and the only real concurrency is the signal handlers.
- **Changing what users see** while refactoring: 1-based columns, the
  line-length limit, message text. If any of those are wanted, do them as
  deliberate separate changes against `SPECIFICATION.md`.

---

## Where to start

The staged refactor is complete. Phases 0, 1, 2, 3, 4, 6, 7 and 8 are done,
and Phase 5 is done up to step 4. What is left is not a queue of work:
every remaining item has been measured and recorded as not planned, so the
list below exists to stop them being re-derived, not to be worked through.

Not planned, each measured and declined. Do not re-derive these:

- **Phase 5 step 4**, splitting `internal/ludwig` further. Blocked by five
  globals that the command entry points read directly; see Phase 5 step 4
  for the counts and the reason.
- **Phase 1's remainder**, `CmdTable` and `Spans` onto `Editor`. See
  ENCAPSULATION.md. `Screen` has now been measured the same way and
  declined for the same reason, after `Defaults` and the messages were
  moved off it.
- **The span and `CodeHeader` lists**, a Phase 6 item. See Phase 6 for why
  a map does not pay and why `Ref` is not something the GC can take over.
- **`Str` padding and `Line.Used`**, the last Phase 6 item. Dropping the
  per-line padding would change where `Page` stops reading and the memory
  figure `EK` shows, so it is a deliberate change against
  `SPECIFICATION.md`, not a refactor; see Phase 6.

The ground rules still apply to anything done here, and `task check` -
lint, unit tests and the 407 system tests - is what decides whether
behaviour still matches.

---

## Beyond the refactor

Two things found while finishing the phases are worth recording, because
they are functional gaps rather than style:

- **The interrupt key.** Fixed. The editor polls an interrupt flag in 38
  places, but nothing set it, so a command that did not terminate could only
  be escaped by killing the process. This was not a porting slip: the
  published Pascal source has the same gap, because its ncurses VDU calls
  `raw()` and never installs a handler. The older termcap VDU in
  `ludwig-orig` showed the behaviour that was lost, and it is now restored -
  `terminal.CatchInterrupts` for a command that is running, and clearing the
  driver's signal characters around each key read for one typed at the
  prompt. The second part matters because Go installs its signal handlers
  with `SA_RESTART`, so a signal does not end a blocking read.
- **`files.Shell`**, the `US` command, is a stub returning false with a
  `TODO`. `unix_shell` in `ludwig-orig` shows what it did: fork, clear the
  screen and hand the terminal back, exec `$SHELL` (or `/bin/sh`) in the
  child, ignore SIGINT, SIGQUIT and SIGTERM while waiting for it, then
  restore those handlers, re-initialise the terminal and redraw. So the
  same source is available for this as it was for the interrupt key.
