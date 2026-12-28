// Character Insert/Delete/Rubout commands.

package ludwig

import (
	"unicode"

	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// charcmdInsert handles character insertion commands
func charcmdInsert(frame *Frame, rept LeadParam, count int, fromSpan bool) (result bool) {
	cmdStatus := false
	if rept == LeadParamMinus {
		rept = LeadParamNInt
	}
	count = text.Abs(count)

	oldDotCol := frame.Dot.Col
	var maximum int
	if frame.Dot.Col <= frame.Dot.Line.Used {
		maximum = text.MaxStrLen - frame.Dot.Line.Used
	} else {
		maximum = text.MaxStrLen - frame.Dot.Col
	}

	inserted := 0
	var eqlCol int
	var key int

	defer func() {
		if terminal.Interrupted() {
			cmdStatus = false
			frame.Dot.Col = oldDotCol
			var tempMark *text.Mark
			tempMark = text.MarkCreate(frame.Dot.Line, frame.Dot.Col+inserted, tempMark)
			text.Remove(frame.Dot, tempMark)
			text.MarkDestroy(tempMark)
		} else if cmdStatus {
			frame.TextModified = true
			frame.Marks[text.MarkModified] = text.MarkCreate(frame.Dot.Line, frame.Dot.Col, frame.Marks[text.MarkModified])
			frame.Marks[text.MarkEquals] = text.MarkCreate(frame.Dot.Line, eqlCol, frame.Marks[text.MarkEquals])
		}
		result = cmdStatus || !fromSpan
	}()

	for {
		cmdValid := count <= maximum
		if cmdValid {
			maximum -= count
			inserted += count
			if !text.Insert(true, 1, blankString, count, frame.Dot) {
				return
			}
			if rept == LeadParamNInt {
				eqlCol = frame.Dot.Col - count
			} else {
				eqlCol = frame.Dot.Col
				frame.Dot.Col -= count
			}
			cmdStatus = true
		}
		if fromSpan {
			return
		}
		if cmdValid {
			Screen.Fixup(frame)
		} else {
			terminal.Beep()
		}
		key = terminal.GetKey()
		if terminal.Interrupted() {
			return
		}
		rept = LeadParamNone
		count = 1
		var cmd Commands
		if unicode.IsPrint(rune(key)) {
			cmd = CmdNoop
		} else {
			cmd = CmdTable.binding(key).Command
		}
		if cmd != CmdInsertChar {
			break
		}
	}
	terminal.TakeBackKey(key)
	return
}

func joinLines(frame *Frame) bool {
	// Only join lines if we are in the newline mode and there is a previous line to join to
	if !frame.Options.Has(text.OptNewLine) {
		return false
	}
	bLine := frame.Dot.Line.Prev()
	if bLine == nil {
		return false
	}
	var theOtherMark *text.Mark
	theOtherMark = text.MarkCreate(bLine, bLine.Used+1, theOtherMark)
	defer func() { theOtherMark = text.MarkDestroy(theOtherMark) }()
	if text.Remove(theOtherMark, frame.Dot) {
		frame.TextModified = true
		frame.Marks[text.MarkModified] = text.MarkCreate(frame.Dot.Line, frame.Dot.Col, frame.Marks[text.MarkModified])
		return true
	}
	return false
}

// charRange returns the columns a character command with lead rept and
// count works on in a line, given Dot's column: length characters from
// column from. A negative count reaches back from Dot. It returns false if
// the range would go past either end of a line.
func charRange(dotCol int, rept LeadParam, count int) (from, length int, ok bool) {
	switch rept {
	case LeadParamNone, LeadParamPlus, LeadParamPInt:
		return dotCol, count, count <= text.MaxStrLenP-dotCol
	case LeadParamPIndef:
		return dotCol, text.MaxStrLenP - dotCol, true
	case LeadParamMinus, LeadParamNInt:
		return dotCol + count, -count, -count < dotCol
	case LeadParamNIndef:
		return 1, dotCol - 1, true
	}
	return dotCol, 0, false
}

// charcmdDelete handles character deletion commands
func charcmdDelete(frame *Frame, rept LeadParam, count int, fromSpan bool) (result bool) {
	cmdStatus := false
	oldDotCol := frame.Dot.Col
	// An interrupt undoes what was deleted while waiting for keys. From a span
	// there is one deletion and no waiting, so an interrupt either stops it
	// here or is left to the caller, and the line need not be copied for each
	// match of a replace.
	var oldStr *text.Str
	if !fromSpan {
		used := frame.Dot.Line.Used
		oldStr = text.NewStrCopy(&frame.Dot.Line.Str, 1, used, used)
	} else if terminal.Interrupted() {
		return false
	}
	deleted := 0
	var key int

	defer func() {
		if !fromSpan && terminal.Interrupted() {
			cmdStatus = false
			frame.Dot.Col = 1
			text.Overtype(false, 1, oldStr, oldStr.Len(), frame.Dot)
			frame.Dot.Col = oldDotCol
		} else if cmdStatus {
			oldDotCol = frame.Dot.Col
			count = text.MaxStrLenP - oldDotCol
			if deleted > count {
				deleted = count
			}
			line := frame.Dot.Line
			text.MarksSqueeze(line, oldDotCol, line, oldDotCol+deleted)
			text.MarksShift(
				line,
				oldDotCol+deleted,
				text.MaxStrLenP-(oldDotCol+deleted)+1,
				line,
				oldDotCol,
			)
			frame.TextModified = true
			frame.Marks[text.MarkModified] = text.MarkCreate(line, frame.Dot.Col, frame.Marks[text.MarkModified])
			if frame.Marks[text.MarkEquals] != nil {
				frame.Marks[text.MarkEquals] = text.MarkDestroy(frame.Marks[text.MarkEquals])
			}
		}
		result = cmdStatus || !fromSpan
	}()

	for {
		dotCol := frame.Dot.Col
		from, length, cmdValid := charRange(dotCol, rept, count)
		if cmdValid {
			frame.Dot.Col, count = from, length
		} else if (rept == LeadParamMinus || rept == LeadParamNInt) &&
			!fromSpan && count == -1 && dotCol == 1 && joinLines(frame) {
			frame.Marks[text.MarkEquals] = text.MarkDestroy(frame.Marks[text.MarkEquals])
			return
		}

		if cmdValid {
			// Update the text of the line
			oldUsed := frame.Dot.Line.Used
			text.DeleteChars(frame.Dot, count)

			if (frame.Dot.Line.ScrRowNr() != 0) && (count != 0) && (frame.Dot.Col <= oldUsed) {
				Screen.drawLine(frame.Dot.Line)
			}
			deleted += count
			cmdStatus = true
		}

		if fromSpan {
			return
		}
		if cmdValid {
			Screen.Fixup(frame)
		} else {
			terminal.Beep()
		}
		key = terminal.GetKey()
		if terminal.Interrupted() {
			return
		}
		rept = LeadParamNone
		count = 1
		var cmd Commands
		if unicode.IsPrint(rune(key)) {
			cmd = CmdNoop
		} else {
			cmd = CmdTable.binding(key).Command
		}
		if (cmd == CmdRubout) && (editMode == modeInsert) {
			// In insert_mode treat RUBOUT as \-D
			rept = LeadParamMinus
			count = -1
			cmd = CmdDeleteChar
		}
		if cmd != CmdDeleteChar {
			break
		}
	}
	terminal.TakeBackKey(key)
	return
}

// charcmdRubout handles rubout commands
func charcmdRubout(frame *Frame, rept LeadParam, count int, fromSpan bool) (result bool) {
	var cmdStatus bool
	if editMode == modeInsert {
		if rept == LeadParamPIndef {
			rept = LeadParamNIndef
		} else {
			rept = LeadParamNInt
		}
		cmdStatus = charcmdDelete(frame, rept, -count, fromSpan)
		return cmdStatus || !fromSpan
	}
	oldDotCol := frame.Dot.Col
	dotUsed := frame.Dot.Line.Used
	oldStr := text.NewStrCopy(&frame.Dot.Line.Str, 1, dotUsed, dotUsed)
	var key int
	var eqlCol int

	defer func() {
		if terminal.Interrupted() {
			cmdStatus = false
			frame.Dot.Col = 1
			text.Overtype(false, 1, oldStr, dotUsed, frame.Dot)
			frame.Dot.Col = oldDotCol
		} else if cmdStatus {
			frame.TextModified = true
			frame.Marks[text.MarkModified] = text.MarkCreate(frame.Dot.Line, frame.Dot.Col, frame.Marks[text.MarkModified])
			frame.Marks[text.MarkEquals] = text.MarkCreate(frame.Dot.Line, eqlCol, frame.Marks[text.MarkEquals])
		}
		result = cmdStatus || !fromSpan
	}()

	for {
		if rept == LeadParamPIndef {
			count = frame.Dot.Col - 1
		}
		cmdValid := (count <= frame.Dot.Col-1)
		if cmdValid {
			eqlCol = frame.Dot.Col
			frame.Dot.Col -= count
			if !text.Overtype(true, 1, blankString, count, frame.Dot) {
				return
			}
			frame.Dot.Col -= count
			cmdStatus = true
		}
		if fromSpan {
			return
		}
		if cmdValid {
			Screen.Fixup(frame)
		} else {
			terminal.Beep()
		}
		key = terminal.GetKey()
		if terminal.Interrupted() {
			return
		}
		rept = LeadParamNone
		count = 1
		var cmd Commands
		if unicode.IsPrint(rune(key)) {
			cmd = CmdNoop
		} else {
			cmd = CmdTable.binding(key).Command
		}
		if cmd != CmdRubout {
			break
		}
	}
	terminal.TakeBackKey(key)
	return
}
