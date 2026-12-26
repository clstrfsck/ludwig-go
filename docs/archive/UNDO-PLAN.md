# Undo and Redo Plan

Undo by recording each change in the `text` package's own operations and
reversing it through the same operations, rather than by replacing the
line storage with a persistent structure. Work goes on one branch, `undo`,
one commit per step, merged when all steps are done.

## Behaviour

- A step is one top-level command: a key, a command line, or a whole span.
  A run of typed characters is one step, ended by a cursor move or RETURN.
- Each frame has its own history; undo and redo act on the current frame.
- The command is `UU`, which is not bound at present. It takes `signedOrAll`:
  `UU` or `nUU` undoes n steps, `-UU` or `-nUU` redoes n, `>UU` undoes all
  and `<UU` redoes all. It fails, doing nothing, if fewer steps are there.
- Undo puts back the text, Dot, the Modified mark and `TextModified`.
- Any new edit after an undo discards the steps that could be redone.

## Steps

1. **Route every edit through `text`.** Move the direct line edits in
   `charcmd.go` (delete character) and the hand-built lines handed to
   `LinesInject` (`code.go`, `frame.go`, `exec_edit.go`, `exec_misc.go`)
   onto `text` functions, so `text` sees every change to a frame's text.
2. **Record changes.** Add a `History` to `text.Frame` holding changes by
   line number and column, never `*Line`: insert, delete with the removed
   text, overtype with the old characters, lines injected or extracted.
   Record in `Insert`, `Overtype`, `Remove`, `Move`, `SplitLine`,
   `InsertTpar`, `LinesInject` and `LinesExtract`. A move between frames is
   a delete in one and an insert in the other.
3. **Undo and redo in `text`.** Replay a step's changes backwards, each by
   its opposite operation, with recording off, so marks, the display,
   highlighting and `SpaceLeft` follow by the existing paths. Redo replays
   forwards. A property test applies random edits, undoes all, checks the
   text and Dot, then redoes all and checks again.
4. **Step boundaries.** Open a step at a top-level `Execute` (from
   `execimmed.go` and `main.go`, not from inside a span), saving Dot and the
   Modified state; merge typed characters into one step.
5. **What is not an edit.** Do not record lines read in from the input file
   as Dot moves; clear a frame's history when its text is written out by
   paging; record nothing for OOPS; drop the history when a frame is
   killed; cap each history by character count, dropping the oldest steps.
6. **The command.** Bind `UU` to `CmdUserUndo` with `signedOrAll`, replace
   the stub `userUndo`, add system tests, and document it in
   `SPECIFICATION.md` and the help. Mark item 3 done in `IMPROVEMENTS.md`.
