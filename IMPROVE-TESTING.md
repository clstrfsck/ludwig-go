# Plan: improve testing in ludwig-go

Goal: tests that fail when the code is wrong, not just more coverage.
Baseline at `433cea7`: 83.5% unit coverage of `internal/`; 73% of sampled mutants in covered code caught.
The work is one branch, one commit per step, merged when all are done.

## 1. Fix the known bad tests (done)
- Remove the check in `caseditto_test.go` that a list contains its own elements; it cannot fail.
- Merge `TestInsertModeRestrictions` into `TestCaseDittoCommandValidation`, keeping every distinct case.
- Review the 11 tests with only weak assertions; strengthen those where a specific result can be checked.
- The ditto tests to merge mostly had nothing to copy, so 18 of 25 cases passed with the check they were for removed. One table replaces them and `TestCaseDittoCommand`, which had the same fault.
- Two of the 11 were fine, as nil is the specific result. One was dropped, and the rest now check results.
- Found on the way: a pattern did not find a match that starts inside a failed one, so `'ab'` was not found in `aab`. That has since been fixed separately, along with how patterns match positionals.

## 2. Add mutation testing, with an existing tool if one fits
- Trial `gomagi` and `gomutants` side by side on `internal/pattern`, in a scratch copy of the repo.
- Turn on `gomagi`'s opt-in removal of calls, assignments and `&&`/`||` operands, so that the two are comparable.
- Compare known survivors found, run time, memory limits, and how easy the results are to use.
- Time both on one file of `internal/ludwig` too, as `gomutants` appears to build each mutant separately.
- If neither fits, trial `gomu` the same way. Write our own in `tools/mutation` only if all three fail.
- `ooze` is ruled out: it runs the whole test command for every mutant and has no statement removal.
- Pin the chosen tool in `tools/go.mod`, like `staticcheck`.
- Exclude code that touches the real system: `sys.go`, `suspend.go`, clipboard and `*_darwin.go` files.
- Run it inside `sandbox-exec` on macOS; on Linux, only in a container or CI.
- Add `task mutation`, taking a package or file so that a normal run stays short.
- Record reviewed harmless survivors with a reason, using the tool's own mechanism if it has one.
- Take a new baseline score with the chosen tool; its mutants differ, so 73% is not comparable.

## 3. Close the gaps, weakest first
- Commands whose work can be deleted unnoticed: `execMouse`, `execEqualString`, `execDeleteParagraph`.
- Then `findtyped.go`, `window/fonts.go`, `pattern/recognize.go`, `ludwig/screen.go`, `text/text.go`.
- For each file: run all its mutants, read the survivors, then add result checks or record them as harmless.
- Prefer new cases in existing table tests. If a survivor exposes a bug, report it before changing behaviour.
- New tests go in this repo; the system tests stay as oracles for the original editor.

## 4. Cover what is not run at all
- `internal/app` (3% unit, 56% with system tests), then the unrun commands in `exec_misc.go`, `exec_edit.go` and `execimmed.go`.
- In `window`, test only logic that needs no real window; leave the rest to `task window-test`.

## 5. Keep it that way
- Keep mutation testing out of `task check`; consider a weekly CI run that reports and never blocks.
- Done when each file in step 3 has no unexplained survivors. No percentage target, and no deleting tests on coverage overlap alone.

## Decision for you
- Is a weekly CI run wanted, or only the local task? I suggest local only until the tool has proved useful.
