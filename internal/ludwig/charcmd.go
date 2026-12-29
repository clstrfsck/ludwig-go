// Character Insert/Delete/Rubout commands.

package ludwig

import (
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

	var saved *savedLine
	if !fromSpan {
		saved = saveDotLine(frame)
	}
	inserted := 0
	var eqlCol int

	defer func() {
		if terminal.Interrupted() {
			cmdStatus = false
			if saved != nil {
				saved.restore(frame)
			} else {
				removeInserted(frame, oldDotCol, inserted)
			}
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
			if !text.InsertSpaces(count, frame.Dot) {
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
		key, cmd, ok := nextCharCommand(frame, cmdValid)
		if !ok {
			return
		}
		rept = LeadParamNone
		count = 1
		if cmd != CmdInsertChar {
			terminal.TakeBackKey(key)
			return
		}
	}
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
	var saved *savedLine
	if !fromSpan {
		saved = saveDotLine(frame)
	}

	defer func() {
		if cmdStatus {
			frame.TextModified = true
			frame.Marks[text.MarkModified] = text.MarkCreate(frame.Dot.Line, frame.Dot.Col, frame.Marks[text.MarkModified])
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
			line := frame.Dot.Line
			oldUsed := line.Used
			to := from + length
			text.DeleteChars(frame.Dot, count)
			text.MarksSqueeze(line, from, line, to)
			text.MarksShift(line, to, text.MaxStrLenP-to+1, line, from)

			if (line.ScrRowNr() != 0) && (count != 0) && (from <= oldUsed) {
				Screen.drawLine(line)
			}
			cmdStatus = true
		}

		if fromSpan {
			return
		}
		key, cmd, ok := nextCharCommand(frame, cmdValid)
		if !ok {
			saved.restore(frame)
			cmdStatus = false
			return
		}
		rept = LeadParamNone
		count = 1
		if (cmd == CmdRubout) && (editMode == modeInsert) {
			// In insert_mode treat RUBOUT as \-D
			rept = LeadParamMinus
			count = -ruboutWidth(frame.Dot, 1)
			cmd = CmdDeleteChar
		}
		if cmd != CmdDeleteChar {
			terminal.TakeBackKey(key)
			return
		}
	}
}

// ruboutWidth returns how many columns before dot rubbing out count characters
// takes, a tab being one character. It is more than there are if there are too
// few characters.
func ruboutWidth(dot *text.Mark, count int) int {
	col := dot.Col
	for ; count > 0 && col > 1; count-- {
		col = dot.Line.Str.CharBefore(col)
	}
	return dot.Col - col + count
}

// charcmdRubout handles rubout commands
func charcmdRubout(frame *Frame, rept LeadParam, count int, fromSpan bool) (result bool) {
	var cmdStatus bool
	if editMode == modeInsert {
		if rept == LeadParamPIndef {
			rept = LeadParamNIndef
		} else {
			rept = LeadParamNInt
			count = ruboutWidth(frame.Dot, count)
		}
		cmdStatus = charcmdDelete(frame, rept, -count, fromSpan)
		return cmdStatus || !fromSpan
	}
	var saved *savedLine
	if !fromSpan {
		saved = saveDotLine(frame)
	}
	var eqlCol int

	defer func() {
		if cmdStatus {
			frame.TextModified = true
			frame.Marks[text.MarkModified] = text.MarkCreate(frame.Dot.Line, frame.Dot.Col, frame.Marks[text.MarkModified])
			frame.Marks[text.MarkEquals] = text.MarkCreate(frame.Dot.Line, eqlCol, frame.Marks[text.MarkEquals])
		}
		result = cmdStatus || !fromSpan
	}()

	for {
		if rept == LeadParamPIndef {
			count = frame.Dot.Col - 1
		} else {
			count = ruboutWidth(frame.Dot, count)
		}
		cmdValid := (count <= frame.Dot.Col-1)
		if cmdValid {
			eqlCol = frame.Dot.Col
			line := frame.Dot.Line
			atEnd := frame.Dot.Col > line.Used
			frame.Dot.Col -= count
			if atEnd {
				text.DeleteChars(frame.Dot, count)
				if line.ScrRowNr() != 0 {
					Screen.drawLine(line)
				}
			} else {
				if !text.OvertypeSpaces(count, frame.Dot) {
					return
				}
				frame.Dot.Col -= count
			}
			cmdStatus = true
		}
		if fromSpan {
			return
		}
		key, cmd, ok := nextCharCommand(frame, cmdValid)
		if !ok {
			saved.restore(frame)
			cmdStatus = false
			return
		}
		rept = LeadParamNone
		count = 1
		if cmd != CmdRubout {
			terminal.TakeBackKey(key)
			return
		}
	}
}
