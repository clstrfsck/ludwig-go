# Real tabs in Ludwig, and unedited lines saved exactly as they were read

> **Archived.** This plan is complete and kept as a historical record, not a
> list of work. It differs from the result in three ways. A line holds its
> record itself, which is only two bytes now that trailing blanks are text,
> so there are none to share, and `lineExtras` is still 72 bytes. And a line
> of more than 32,000 characters is still split, so it is not saved as it
> was read. Last, a vertical tab or form feed no longer ends a line, so the
> record never holds one.

**Result:** a tab is a real tab: you can type one, edit around it, and see at once where it puts the text. The cursor still steps through its columns. A line you don't touch is saved byte for byte.

## How a tab is held
- It still fills every column up to the next tab stop, but with marker characters instead of spaces: LF for all but the last column, TAB for the last. Neither can get into a line as text, since reading and pasting split lines at LF and expand tabs. NUL and VT would not do: both keep NUL as text, and a paste can put VT in a line.
- `Str` shows the markers as spaces to everything that reads text (drawing, words, search, patterns, highlighting). Only saving, undo and copying between lines see them.
- Columns keep their meaning, so `EQC`, margins, ditto and existing command procedures still work.

## Editing around tabs
- **Tabs adjust as you edit:** type before a tab and it narrows, so the text after it stays put until the tab is used up, then jumps to the next stop. What you see is what is saved.
- They adjust after each typed character, and at the end of a command line or key, so columns don't move under a procedure while it runs.
- **Overtyping or inserting inside a tab:** columns before the change become spaces, and the rest stays a tab.
- **Deleting part of a tab:** what is left becomes spaces. Deleting all its columns removes it.
- **Backspace just after a tab:** deletes the whole tab (decided after step 11). In overtype mode a tab before other text becomes spaces instead, and Dot goes to its start. `ZZ`/`KX` do the same; `D` still counts columns.
- **Indentation:** as now, spaces you type become tabs on saving if the file is indented with tabs. `-t` and `-T` keep their meanings, and with `-T` tabs become spaces on reading.

## Typing a tab
- A new command, `UI`, inserts a tab at Dot. It can be bound to any key, and works in procedures.
- A new frame option `T`, off by default, makes the Tab key do that in insert mode. Otherwise, and in overtype mode, the key moves Dot as now.
- Tabs follow the file's tab width (`-w`), not the frame's own tab stops (`EP'T=...'`), which still set where the Tab key moves Dot.

## What else is kept
- A small record, only on lines that need one, holds an unusual line break (CR, VT, FF, or the other of LF/CRLF), a missing final newline, and space indentation in a tabbed file.
- `lineExtras` points to the record, so `Line` stays at 64 bytes. The pointer takes `lineExtras` from 72 bytes to 80, which is what Go already allocates for it.
- Lines with identical records share one, as most will be alike ("one trailing space", "ends in CRLF"). A shared record is never changed: an edit gives the line another, or none.
- Mixed LF/CRLF files are then saved as they were, so the warning added in #232 goes away.

## Steps: one branch, one commit each
1. Round-trip tests: read a file, edit one line, save, and compare the bytes of all the others.
2. Tab markers in `Str`, with every direct reader of its characters checked (`SearchStr`, `Compare`, `EqualAt`, history).
3. Reading and saving tabs, the edit rules, undo and paging (`FP`).
4. Tabs that adjust, while typing and after commands.
5. The `UI` command and option `T`.
6. The per-line record for trailing blanks, line breaks and the final newline.
7. Pasting and mouse copying keep tabs, so tab-separated data can go to and from a spreadsheet.
8. Specification, help and `NEW-FEATURES.md`; measure time and memory on 100 MB files: plain, tab-heavy, and with trailing blanks on every line. The last is the worst case for the record, at about 80 bytes a line, or 104 MB for 1.3 million lines.

Added after step 8, on the same branch, before it is merged:

9. Trailing blanks as text: stop trimming on reading and editing, and remove the tabs kept only while Dot is on their line, and trailing blanks from the per-line record (which still holds unusual line breaks and untouched indentation). A line of only blanks counts as empty for the word and paragraph commands; tests for that come first. Wrap and fill leave no blank where they break a line.
10. Draw trailing blanks, with the frame option, `V`.
11. A command to remove trailing blanks, `UB`, with `K`'s leading parameters; `(<UB>UB)` does the whole frame. Editing a line no longer does.

Each step updates the specification, help and `NEW-FEATURES.md` itself. The system tests that expect trimming need `pascal_only`, merged in `ludwig-system-test` before CI can pass.

What changes for the user: `>J` and `>D` go to the end of the blanks; deleting a line's last word leaves the space before it; pasted rows keep their empty cells at the end; command procedures that rely on trimming behave differently.

## Risks
- Step 2 touches the most-used code. If search or loading gets noticeably slower, I'll stop and tell you.
- Step 4 is the hardest: marks, the selection, undo and the drawn line must all follow a tab that changes width.
- At least two system tests expect trailing blanks to be removed from unedited lines. They would need `pascal_only`, merged in `ludwig-system-test` before CI can pass.

## Decided
- **Blanks at the end of a line are text like any other** (decided after step 8, replacing "removed from a line you edit"). Nothing removes them but deleting them, or a command that lays out text, such as wrap or fill. See steps 9 to 11.
- **Trailing blanks are shown** by default, by a background colour from the theme, or by `·` and `→` where there is no suitable colour. A frame option turns this off. Blanks just before Dot are not marked while typing.
- **Option `T`** is off by default for every file, for now.
- **The insert-tab command is `UI`** in both command sets, beside `UC`. It takes a count, so `3UI` types three tabs.

## Notes for starting
- **Where characters are read directly:** `internal/text/str.go`; `SearchStr` in `ch.go`, which compares bytes; `lineedit.go` and `text()` in `history.go`, which hold undo's text and need the markers; `LoadText` in `blocks.go`. Everything else goes through `Get`, `Slice` or `Runes`.
- **Where text changes:** `Insert`, `Overtype`, removal and the span move in `internal/text/text.go` all call `recordLineChange`. `EndStep` in `history.go` already tidies edited lines (`trimSlack`), so it is a likely place to adjust tabs after a command. Typing is drawn as it is typed in `execimmed.go`.
- **Files:** `readPhysicalLine`, `finishLineBreak`, `CopyRest`, `Write` and `Save` in `internal/files/filesys.go`; `fileRead` and `fileWrite` in `internal/ludwig/fyle.go`. `fileRead` trims trailing blanks. Pasted tabs are expanded by `pasteTpar` in `paste.go`, and copied text comes from `textBetween` in `termcopy.go`.
- **Indentation today:** spaces are turned into tabs on saving by `entabs` and `Write`, even on lines nobody edited.
- **Baseline to compare with:** a 100 MB file of 1.3 million lines loaded in about 0.6 s, with a peak of 255 MB, in batch mode (`ludwig -M -I`, commands on standard input). Measure `main` again on the same machine and files.
- **Checks for each step:** `task lint`, `task test`, `task system-test` and `task interactive-test`, which can run together after a build; then the window test on its own, in Docker, as it fails under load.
- **After step 3, stop** and report speed and memory before starting step 4.
- Commit each step on the branch `tabs`, from `main`. Do not push, and leave this file out of the commits, unless asked.
