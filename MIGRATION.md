# Migration Plan: Towards Idiomatic Go

This document describes a staged plan for migrating ludwig-go from its
mechanical Pascal port towards idiomatic Go. It complements
`ENCAPSULATION.md`, which covers the next round of global-variable work in
more detail (Phase 1 below).

---

## Current state

Before this plan, `goto`s and almost all panics had already gone, the
`CurrentFrame` global had been removed, and screen state was wrapped in
`ScreenState`. Phases 0 and 2 and most of Phase 1 have since been done. The
table shows where things stand; figures in brackets are from when the plan
was written, for comparison.

| Pattern | Now (when the plan was written) | Example |
|---|---|---|
| One huge package, mostly exported, `main` dot-imports it | ~18k lines, 284 exported funcs (246), 112 methods (74) | `. "ludwig-go/internal/ludwig"` |
| Module-name prefixes standing in for packages or receivers | `Vdu*`, `Sys*`, `Ch*`, `File*`, `Text*`… | `TextInsert(...)` |
| Pascal `var` parameters | 8 funcs, plus a few in `code.go` and the pattern matcher (24) | `scanLeadingParam(..., repSym *LeadParam, repCount *int)` |
| Errors as "print a message, return false" | 114 bool-returning funcs, 196 `Screen.Message` calls, 97 `Msg*` constants (unchanged) | |
| Pascal sets built on `math/big` | `dfa.go`, `patparse.go`, `recognize.go` (unchanged) | `spaceSet big.Int` |
| Fixed arrays indexed from 1, static limits | ~40 `[X + 1]` arrays; `MaxFiles`, `MaxCode`, DFA tables (unchanged) | `Files [MaxFiles + 1]*FileObject` |
| Hand-written linked lists | 580 `FLink`/`BLink` uses (564); spans now behind `SpanList` | groups and lines, code headers |
| Pascal banner and `Name:` headers | 41 files (39) | |
| Tests | 41.5% unit, 66.8% combined with system tests (25.6% unit) | |

The exported-function and method counts went up because Phase 0 and Phase 1
added types with methods (`Terminal`, `Compiler`, `CommandTable`,
`SpanList`, `FrameDefaults`). The original 522 counted every function,
exported or not.

---

## Ground rules

1. **No behaviour changes during the refactor.** Each step should be
   mechanical and small enough to review, like PRs #61–#90. The system tests
   decide whether behaviour still matches.
2. **User-visible things stay the same.** Ludwig's 1-based columns, the
   400-character line limit and the message texts are part of its spec. They
   can become checks and translations at the edges instead of shaping how
   data is stored, but they stay.
3. **Work bottom-up.** Fix the signatures of leaf code (`StrObject`, marks,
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

## Phase 2 — Signatures — **mostly complete**

Done: out-parameters are gone from marks (`MarkCreate`, `MarkDestroy`), text
(`TextMove`, `TextInsertTpar`, `TextSplitLine`), `ExecComputeLineRange`,
`doCmdReturn`, spans (`SpanFind`, `SpanDestroy`), files (`FileCreateOpen`,
`FileCloseDelete`, `FileRewind`, `FilePage`, `FilesysRead`) and the small
helpers in `ch.go`, `tpar.go`, `frame.go` and `vdu.go`. The convention used
throughout is to pass the existing value in and return the updated one:

```go
m = MarkCreate(line, col, m)
first, last, ok := ExecComputeLineRange(frame, rept, count)
Files[slot], ok = FileCloseDelete(Files[slot], false, true)
```

Remaining:

- `code.go` parsing (`getCount`, `scanLeadingParam`, `scanExitHandler`,
  `scanCompoundCommand`, `scanSimpleCommand`). These use `*int` for parser
  state that is read and updated, so fields on `parseState` may suit them
  better than return values.
- The pattern matcher (`dfa.go`, `patparse.go`, `recognize.go`), where
  several functions have four or five out-parameters and would be better
  returning a small result struct. This overlaps with replacing `big.Int` in
  Phase 6.
- `transitionKill`, `PatternDFATableKill`, `PatternDFATableInitialize` and
  `eqsgetrepPatternBuild`, which take `**T` to clear the caller's pointer.
  `Compiler.Discard` shows the pattern: return the pointer to assign back.

## Phase 3 — Error handling (the biggest change to meaning)

- Turn the `Msg*` constants into sentinel errors
  (`var ErrNoSuchSpan = errors.New("No such span.")`), or into one
  `type EditorError` carrying a code.
- Change `bool` + `Screen.Message` into returned `error`, working from leaf
  files upward. Display the message **once** at the command boundary
  (`Execute`/the main loop). That also takes the screen dependency out of
  most of the core.
- Be careful where Ludwig distinguishes "failed quietly" from "failed with a
  message" — exit-on-fail and `ExitAbort` depend on that. This may need a
  "fail with no message" error value, or keeping the `bool` in those few
  places.
- `fyle.go` already has `checkSlot*` functions returning `error`; use them as
  the pattern.

## Phase 4 — Methods and names

- Make free functions into receiver methods and drop the prefixes:
  `LineToNumber(l)` → `l.Number()`, `TextInsert(...)` → `frame.Insert(...)`,
  `SpanFind` → `files.Span(name)`.
- Drop the `Object`/`Type` suffixes: `FrameObject` → `Frame`,
  `LineHdrObject` → `Line`, `MarkObject` → `Mark`, `TParObject` → `TPar`,
  `FileDataType` → `FileDefaults`.
- Generate `String()` methods for `Commands`, `LeadParam` and `PromptType`
  with `stringer`; they help with debugging and dumps.
- Use `gopls rename` so each change is a single safe commit.

## Phase 5 — Split the package

Depends on Phase 1; otherwise globals create import cycles. A rough layering,
lowest first:

- `internal/text` — `StrObject`, `Line`, `Group`, `Mark`, `Frame` storage,
  text insert/remove/move
- `internal/pattern` — `patparse`, `dfa`, `recognize`
- `internal/terminal` — the `Terminal` interface, the ncurses implementation,
  the key mapping (`vdu.go`)
- `internal/files` — `filesys`, `fyle`
- `internal/command` — `tpar`, `code` (compiler and interpreter), `exec`, the
  dispatch table
- `internal/editor` — `Editor`, the main loop, screen drawing, syntax
  highlighting glue

Unexport everything that is not used across packages, and remove the dot
import in `main`. A dependency check (e.g. sentrux `dsm`/`check_rules`) can
make sure the layers stay acyclic.

## Phase 6 — Data structures

- Replace `big.Int` sets with a `type CharSet [4]uint64` that has
  `Has`/`Add`/`Union`. Faster, and states what it means.
- Make `StrObject` 0-based inside and stop padding it to `MaxStrLen`. Keep a
  1-based accessor at the API edge if that is easier. Then merge the
  overlapping `Used`/`Len` fields.
- Turn fixed tables into slices or maps: `Files` becomes a slice or map of
  slots, `CompilerCode` a growable slice, DFA and NFA tables slices sized per
  pattern.
- **Keep the group/line skip list.** It is a real data structure, not a
  Pascal leftover. Hide the links behind methods and Go 1.23 iterators
  (`for l := range frame.Lines()`) so `FLink`/`BLink` appear only in
  `internal/text`.
- The span and `CodeHeader` doubly-linked lists can probably become a map
  plus slices, with the GC taking over the manual `Ref` counting.

## Phase 7 — Command dispatch

- Replace the 72-case `switch` in `exec.go` with a table of handlers,
  `[CmdNoSuch]func(*Editor, *Frame, LeadParam, int, *TPar) error`. Put each
  entry next to its `CmdAttrib` data so one command is defined in one place.
- Build `loadCommandTable` from data declarations instead of ~450 lines of
  assignments.

## Phase 8 — Polish

- Remove the banner blocks; move the `Name:/Description:` text into `doc.go`
  package comments.
- Make comments godoc-style and tighten lint rules (`revive`, `errname`,
  `exhaustive` for the enum switches).

---

## Order and effort

| Phase | Depends on | Effort | Payoff |
|---|---|---|---|
| 0 Safety net | none | M | **Done** |
| 1 Globals → `Editor` | 0 | M–L | **Done**; command table and span list left package-level by choice |
| 2 Signatures | none, can run alongside 1 | S–M | **Mostly done**; parser and pattern code remain |
| 3 Errors | 0, ideally 1 | L | Biggest gain in readability |
| 4 Methods/names | 2 | M | Code starts to read like Go |
| 5 Package split | 1, 4 | M | Proper encapsulation |
| 6 Data structures | 5 for `text` | M | Speed and clarity |
| 7 Dispatch table | 1, 3 | S–M | |
| 8 Polish | any time | S | |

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

Phase 3 is unblocked: the `Terminal` interface makes `Screen.Message`
testable, and the file and frame error paths it changes have tests.
