# Plan: improve testing in ludwig-go

Goal: tests that fail when the code is wrong, not just more coverage.
Baseline at `433cea7`: 83.5% unit coverage of `internal/`; 73% of sampled mutants in covered code caught.
Steps 1 and 2 are one PR. Step 3 is a series of small ones, a few files each, so that no branch is open for long.

## 1. Fix the known bad tests (done)
- Remove the check in `caseditto_test.go` that a list contains its own elements; it cannot fail.
- Merge `TestInsertModeRestrictions` into `TestCaseDittoCommandValidation`, keeping every distinct case.
- Review the 11 tests with only weak assertions; strengthen those where a specific result can be checked.
- The ditto tests to merge mostly had nothing to copy, so 18 of 25 cases passed with the check they were for removed. One table replaces them and `TestCaseDittoCommand`, which had the same fault.
- Two of the 11 were fine, as nil is the specific result. One was dropped, and the rest now check results.
- Found on the way: a pattern did not find a match that starts inside a failed one, so `'ab'` was not found in `aab`. That has since been fixed separately, along with how patterns match positionals.

## 2. Add mutation testing, with an existing tool if one fits (done)
- `gomagi` was chosen over `gomutants`. On `internal/pattern` it took 17s for comparable changes, against 473s; on `findtyped.go`, 19s against 233s.
- They disagreed about 23 changes that both made. `gomagi` was right about all of them; `gomutants` had given up on 22 that survive.
- `task mutation -- <package or file>` runs it, in `sandbox-exec` on macOS; on Linux it runs only in a container or CI.
- It is pinned in `tools/mutation/go.mod`, not `tools/go.mod`, as it needs a newer Go than `task lint` has in CI.
- It leaves out `sys.go`, `suspend.go`, the clipboard and `*_darwin.go`, which touch the real system.
- It makes the default changes, and removes calls, assignments, blocks and operands and returns zero values. `--include-mutators all` makes them all, but reports one gap many times.
- On macOS it does not limit memory, and took 11 GB with every kind of change. Use `--workers` if that is too much.
- A harmless survivor can only be recorded with a `//gomagi:ignore` comment on its line. None are, until step 3 shows how many there are.
- Baseline, about 14 minutes for all of `internal/`: 76.8% of the changes that tests ran and that did not time out were caught.

| Package | Caught | Survived | Not run | Timed out | Score |
|---|---|---|---|---|---|
| `ludwig` | 6431 | 2306 | 1776 | 324 | 73.6% |
| `text` | 1976 | 575 | 193 | 73 | 77.5% |
| `window` | 521 | 141 | 199 | 2 | 78.7% |
| `files` | 1009 | 262 | 476 | 29 | 79.4% |
| `terminal` | 1039 | 229 | 254 | 27 | 81.9% |
| `pattern` | 866 | 180 | 169 | 70 | 82.8% |
| `highlight` | 444 | 81 | 18 | 7 | 84.6% |
| `editorconfig` | 270 | 31 | 3 | 18 | 89.7% |
| `grammar` | 7 | 0 | 10 | 0 | 100% |
| `app` | 4 | 0 | 125 | 0 | 100% |

## 3. Close the gaps, weakest first (done)
- Commands whose work can be deleted unnoticed: `execMouse`, `execEqualString`, `execDeleteParagraph`.
- Then `findtyped.go`, `window/fonts.go`, `pattern/recognize.go`, `ludwig/screen.go`, `text/text.go`, `files/filesys.go`, `ludwig/caseditto.go`.
- For each file: run all its mutants, read the survivors, then add result checks or record them as harmless.
- Prefer new cases in existing table tests. If a survivor exposes a bug, report it before changing behaviour.
- New tests go in this repo; the system tests stay as oracles for the original editor.

## 4. Cover what is not run at all (done)
- `internal/app` (3% unit, 56% with system tests), then the unrun commands in `exec_misc.go`, `exec_edit.go` and `execimmed.go`.
- `internal/app` is done. A session ends by exiting, so its tests run each one in a process of its own, in batch mode or on a window's terminal with no window. That covers start-up and ways of stopping that no test in the process can.
- The commands are done. The keyboard loop never returns, so its tests end it with a panic once their keys run out; the batch loop reads its commands from a string.
- `window` is done where it needs no real window. Drawing, `Update`, `LayoutF` and reading the mouse are left to `task window-test`, as Ebitengine crashes if asked about the screen before it runs.

## 5. Keep it that way
- Keep mutation testing out of `task check`; consider a weekly CI run that reports and never blocks.
- Done when each file in step 3 has no unexplained survivors. No percentage target, and no deleting tests on coverage overlap alone.

## 6. Tidy what the tests repeat
- One small PR for `internal/ludwig`, changing only tests. It can go in at any time, as nothing else waits for it.
- 20 places in 11 files save and restore `editMode` by hand. Use `keepKeyboardMode`, which also covers `previousMode`; where other globals are saved with it, as in `commandFrame`, change it only if that is simpler.
- `buildWordFrame` is only another name for `contentLinesInFrame`. Replace its 75 uses, in `newword_test.go`, `word_test.go` and `wordlines_test.go`.
- The 21 subtests of `nextbridge_test.go` repeat the same setup. Turn each of its three tests into a table, keeping every distinct case.
- Run the mutants of `nextbridge.go` before and after, to show that the table catches as much.

## Decision for you
- Is a weekly CI run wanted, or only the local task? I suggest local only until the tool has proved useful.
