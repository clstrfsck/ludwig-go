# Technical debt found with the tabs work

> **Archived.** All four items are fixed, and this is kept as a historical
> record, not a list of work. The oddity of `YF` that item 2 leaves is item 21
> of `IMPROVEMENTS.md`.

Found while reviewing the `tabs` branch, and left out of it because most of it was there before, or because fixing it would touch code that has nothing to do with tabs. None of it is a known bug that users have met.

The items are independent. All of them are fixed.

## 1. Marking a frame as modified was written out 33 times (fixed)

`text.Frame` now has `ModifiedAt(line, col)`, which sets `TextModified` and moves the Modified mark, and `ModifiedAtDot()` for the usual case. They replace the 29 copies left in `internal/ludwig` after the word-processing commands were made to share their loop, and the four in `internal/text/text.go`.

That left a modified frame with no Modified mark after some `FF` commands, and after undoing past a save, and quitting could then crash. A modified frame now always has the mark, and `validate.go` checks it.

## 2. `wordFill` had its own copy of the word-processing loop (fixed)

In `internal/ludwig/word.go`, `wordCentre`, `wordJustify`, `wordSqueeze`, `wordRight` and `wordLeft` shared `layOutLines`, which checks the leading parameter, goes through the lines, moves Dot and marks the frame as modified. `wordFill` did all of that itself.

It is now split into smaller functions, and shares the loop through `layOutLinesCounted`, which `layOutLines` also uses. What lays out a line there returns how many lines it did: none if it split the line, and more than one if it joined others to it. If it joined all that were left, Dot stays at the end of the line they were joined to.

Nothing `YF` does has changed: the old and new code gave the same text, marks, Dot, errors and screen for 48,000 random frames. `TestWordFillLinesAndDot` and the tests after it cover the counts, Dot, the margins and the marks.

One oddity was kept: a line of one character that starts before the left margin, and is not the first of its paragraph, is not indented to the margin if `YF` starts on it, or if the line before is too full to take the character.

## 3. An interrupted insert was taken back in two ways (fixed)

`charcmdInsert` put the line back with `savedLine.restore` for a command typed at the keyboard, but deleted the columns inserted, with `removeInserted`, for one run from a span. That turned part of a tab into spaces if the insert was inside one, and left blanks at the end of the line if it was past the end. It now always uses `savedLine`, and `removeInserted` is gone.

Saving the line takes about 0.1 µs for each insert on a line of 80 characters, and 4 µs on one of 30,000. `TestAnInterruptPutsBackALineAProcedureInsertsIn` covers it.

## 4. `YJ` did not widen the gap before a last word of one character (fixed)

`countHoles` in `internal/ludwig/word.go` left that gap out, as `word_justify` in the original's `word.pas` does: it stops counting at the last character of the line, even if that starts a word. The other gaps took all the space, and if it was the only gap, as in `hello a`, the line was not justified at all.

It is now widened like any other, which differs from the original on purpose. Keeping a word of one letter off the end of a line, if that is ever wanted, is a job for `YF`, which decides where lines break, and not for `YJ`, which only fits them to the margins. `WidensGapBeforeOneLetterLastWord` in `word_test.go` covers it.

## Not covered

The tests changed on the branch were only spot-checked for duplication.
