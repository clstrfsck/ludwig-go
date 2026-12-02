# Encapsulation Improvement Plan for ludwig-go

> **Archived.** This plan is complete and kept as a historical record, not
> a list of work. It explains why the code is shaped as it is, and why
> several things were measured and deliberately not done. Paths and counts
> reflect the code at the time each section was written.

## Background

Phases 1–6 of the previous encapsulation work have been completed:

- **Phase 1** — All command handlers take explicit `frame *FrameObject`
- **Phase 2** — `Execute()` takes `frame *FrameObject`
- **Phase 3** — Main input loop uses a local `frame` variable
- **Phase 4** — `CurrentFrame` global removed
- **Phase 5** — Screen state encapsulated in `ScreenState` (`var Screen ScreenState`), with receiver methods
- **Phase 6** — `FrameOops`/`FrameCmd`/`FrameHeap` encapsulated in `SpecialFrames` (since renamed `Editor`), passed as a parameter

Phases A–D below have also been done. Each section now records what was
built, and where it differs from the original proposal.

---

## Globals that should remain global

Some globals are appropriate as globals and should not be refactored:

- **Signal/interrupt flags** (`TtControlC`, `TtWinChanged`) — set by OS signal handlers; cannot be threaded as parameters
- **Session lifecycle flags** (`LudwigAborted`, `ExitAbort`, `Hangup`, `VduFreeFlag`) — cross-cutting abort conditions; threading them everywhere would add noise for little gain
- **`Screen`** — already well-encapsulated with receiver methods; threading `*ScreenState` as a parameter to every function that calls `Screen.Message(...)` would be extremely invasive for minimal benefit. Phase C changed the calculation: `Screen` now also holds the frame defaults. See "What remains".
- **`TerminalInfo`, `FileData`, `LudwigMode`** — set once during startup, read widely as configuration; fine as globals
- **`BlankString`** — immutable shared value

---

## Phase A — Compiler state — **done**

**Variables:** `CodeList`, `CodeTop`, `CompilerCode`

As proposed, these became a `Compiler` (code array, free pointer, header
list), now with unexported fields. `CodeDiscard` became `Compiler.Discard`,
which returns the pointer to assign back rather than taking `**CodeHeader`.

The `Compiler` is owned by `Editor` (`ed.Compiler()`), which is what
`SpecialFrames` was renamed to, since it was already passed down
`ExecuteImmed` → `Execute` → `CodeCompile`/`CodeInterpret`. Inside `code.go`
the compiler travels on `parseState`.

More functions needed it than expected: `CodeDiscard` is reached from
`SpanCreate`, `SpanDestroy`, `FrameKill` and `UserKey`, which now take a
`*Compiler`. Creating the automatically defined frames needs the compiler,
so `NewEditor` creates it first and the frames are recorded afterwards with
`SetFrames`.

---

## Phase B — Command and key dispatch tables — **done, grouped only**

**Variables:** `Lookup`, `LookupExp`, `LookupExpPtr`, `CmdAttrib`, `DfltPrompts`

These became the fields of a `CommandTable` (`Keys`, `Expansions`,
`ExpansionStart`, `Attributes`, `Prompts`) in a package-level `CmdTable`.

They were not threaded as a parameter. The estimate of 5 files was low: they
are read from 18 functions in 13 files, most of them command handlers with
no `Editor`.

`loadCommandTable` moved from `cmd/ludwig` into the package as
`CommandTable.LoadKeysAndNames`. The two-character command names are now
declared as entries grouped by prefix, with `ExpansionStart` computed
instead of hardcoded.

---

## Phase C — Frame defaults — **done, grouped only**

**Variables:** the `Initial*` globals and `DefaultTabStops`

These became `FrameDefaults`, held as `Screen.Defaults`.
`DefaultTabStops` was renamed `RegularTabStops`, since it holds the evenly
spaced stops that `EP T=D` restores. `InitialVerify` was removed: it was
never written, so it was always zero.

It lives on `ScreenState` rather than being passed to `FrameEdit`, because
`Screen.Resize` updates the defaults, and `Resize` is reached through
`Screen.Fixup` from command handlers that have no `Editor`.

---

## Phase D — File and span state — **done**

**Variables:** `Files`, `FilesFrames`, `FgiFile`, `FgoFile`, `FirstSpan`

The four file variables became `FileState` (`Files`, `Frames`,
`GlobalInput`, `GlobalOutput`), owned by `Editor` (`ed.Files()`). The slot
helpers and file commands are now its methods: `FileCommand` became
`FileState.Command`, and `FilePage`, `FileTable` and `FileWindthru` became
`Page`, `Table` and `Windthru`. `QuitCommand` and `QuitCloseFiles` take it as
a parameter. `main` creates the `Editor`, so that its panic handler can close
the files.

Frames also hold direct pointers to their own files (`InputFileObj`,
`OutputFileObj`), kept in step with the slot numbers by `FileState.Attach`
and `DetachInput`/`DetachOutput`. This kept trailing-parameter parsing,
syntax highlighting and the span index from needing the whole table, which
cut the functions that need an `Editor` from 29 to 14.

`FirstSpan` was not put in `FileState`. It heads the list of every span and
every frame, which has nothing to do with open files. It became `SpanList`
(package-level `Spans`), with `Insert` and `Remove` replacing hand-written
linking in `SpanCreate`, `FrameEdit` and `SpanDestroy`, and iterators `All`
and `Frames` replacing five hand-written list walks.

---

## What remains

A and the file table from D are off package scope. The command table (B), the
frame defaults (C) and the span list (D) are grouped but still package-level.

The plan was to pass `*Editor` into the command handlers and move the rest
onto it, estimated at about 12 functions. Following calls rather than just
direct readers, it is much larger: about 32 functions for the command table
and 47 for the span list, with about 300 test call sites between them,
because they are reached through `TparGet1` (used by most commands), span
lookup, `Screen.Fixup` and the compiler's parser. That is not planned for
now. The file table showed that narrowing what each reader needs can shrink
the work a lot, so look for a similar step first.

Whether `Screen` should follow is an open question. The reason for keeping it
global still holds: about 200 `Screen.Message` calls would need an `Editor`.
MIGRATION.md Phase 3 removes most of them, by returning errors and showing
them once at the command boundary. After that, moving `Screen` is a much
smaller change, so it is best decided then.

### State after Phase 5

Phase 5 split `text`, `pattern`, `terminal` and `files` out into their own
packages, and that is where it stopped. Those four depended on the editor
through narrow hooks (`text.SetDisplay`, `files.ShowMessage` and so on),
which made them cheap to cut. What is left in `internal/ludwig` is held
together by package-level variables that every remaining layer reads.

`Screen` was then measured the same way as `CmdTable` and `Spans`. Of its
214 references, 127 were not about the screen at all: 66 were the frame
defaults, which now live in their own `Defaults`, and 61 were messages,
which now go through the `ShowMessage` hook. That left 87 genuine screen
operations, read by 30 functions. 23 of those are command entry points
with no `Editor` to carry the screen, the same functions that made
`CmdTable` and `Spans` too costly, so `Screen` was declined for the same
reason.

Today the blockers are `Screen` 89, `CmdTable` 84, `Defaults` 74, `Spans`
32 and `FileData` 27 references, counting every identifier in the
non-test files of `internal/ludwig` and `cmd/ludwig`. The estimate above
for `CmdTable` and `Spans` still applies. Splitting `internal/ludwig`
further means threading these first, which is recorded as not planned in
MIGRATION.md, Phase 5 step 4.
