# Migration Plan: Towards Idiomatic Go

This document describes a staged plan for migrating ludwig-go from its
mechanical Pascal port towards idiomatic Go. It complements
`ENCAPSULATION.md`, which covers the next round of global-variable work in
more detail (Phase 1 below).

---

## Current state

Significant work is already done: `goto`s are gone, panics are almost
entirely gone, the `CurrentFrame` global has been removed, and screen state
is wrapped in `ScreenState`. The following Pascal-isms remain:

| Pattern | Scale | Example |
|---|---|---|
| One huge package, everything exported, `main` dot-imports it | ~20k lines, 522 exported funcs, 74 methods | `. "ludwig-go/internal/ludwig"` |
| Module-name prefixes standing in for packages or receivers | `Vdu*` 27, `Sys*` 21, `Ch*` 14, `File*`, `Text*`… | `TextInsert(...)`, `MarkCreate(line, col, &m)` |
| Pascal `var` parameters | 14 funcs take `**T`, 10 take `*int`/`*bool` | `ExecComputeLineRange(..., firstLine, lastLine **LineHdrObject) bool` |
| Errors as "print a message, return false" | 122 bool-returning funcs, ~197 `Screen.Message` calls, 97 `Msg*` constants | |
| Pascal sets built on `math/big` | `dfa.go`, `patparse.go`, `recognize.go` | `spaceSet big.Int` |
| Fixed arrays indexed from 1, static limits | ~40 `[X + 1]` arrays; `MaxFiles`, `MaxCode`, DFA tables | `var Files [MaxFiles + 1]*FileObject` |
| Hand-written linked lists | 564 `FLink`/`BLink` uses | groups and lines, spans, code headers |
| Pascal banner and `Name:` headers | 39 files | |
| Tests | 25.6% unit coverage; 59 Python system tests | |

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

## Phase 1 — Finish removing globals

- Do `ENCAPSULATION.md` phases A (`Compiler`) and B (`CommandTable`)
  together, since both have to pass through `Execute`. Then C
  (`FrameDefaults`), then D (`FileState`).
- **Then add an `Editor` struct** holding the compiler, command table, frame
  defaults, file state, special frames and `Screen`. Command handlers become
  `func (e *Editor) ...` or take `*Editor`. This is where the encapsulation
  work naturally ends up, and it is what makes Phase 5 possible. Only the
  signal flags would stay global, and they become `atomic.Bool`.

## Phase 2 — Signatures (mechanical, one file per PR)

- Replace `**T` and `*int`/`*bool` out-parameters with multiple return
  values: `first, last, ok := frame.LineRange(rept, count)`.
- `MarkCreate(line, col, &m)` becomes `m = MarkCreate(line, col, m)` or
  `frame.SetMark(...)`.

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
| 0 Safety net | none | M | Makes everything else safe |
| 1 Globals → `Editor` | 0 | M–L (already started) | Unblocks 3, 5, 7 |
| 2 Signatures | none, can run alongside 1 | S–M | Quick wins |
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

Phase 2 on `mark.go`, `line.go` and `exec.go` (`ExecComputeLineRange`) is
small and low-risk, and makes a good template for the rest. Alongside it, add
the `Terminal` interface from Phase 0, because that is what makes Phase 3
safe to test.
