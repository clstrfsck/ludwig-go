// The arrow key, TAB, and BACKTAB commands.

package ludwig

import (
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

func isArrowCommand(command Commands) bool {
	switch command {
	case CmdReturn,
		CmdHome,
		CmdTab,
		CmdBacktab,
		CmdLeft,
		CmdRight,
		CmdDown,
		CmdUp:
		return true
	}
	return false
}

// tabInserts reports whether a key that does command is to insert white space in
// frame instead.
func tabInserts(frame *Frame, command Commands) bool {
	return command == CmdTab && editMode == modeInsert &&
		frame.Options.Has(text.OptTabKeyInserts) && !refusesEdits(frame)
}

// insertToTabStop inserts white space at Dot up to the frame's count'th tab stop
// after it, which unlike ZT takes no account of the margins. It reports whether
// there is such a stop, and room for the text after Dot.
func (frame *Frame) insertToTabStop(count int) bool {
	col := frame.Dot.Col
	for range count {
		if col = frame.TabStops.next(col, 1); col > text.MaxStrLen {
			return false
		}
	}
	if !text.InsertBlanksTo(col, frame.Dot) {
		ShowMessage(text.MsgNoRoomOnLine)
		return false
	}
	frame.ModifiedAtDot()
	return true
}

// arrowCommand handles arrow key, TAB, and BACKTAB commands
func arrowCommand(frame *Frame, command Commands, rept LeadParam, count int, fromSpan bool) bool {
	cmdStatus := false
	var newEql text.Mark
	oldDot := *frame.Dot
	eopLineNr := frame.LastLine().Number()
	refused, stuck := false, false

	var key int
	for {
		if command == CmdReturn && refusesEdits(frame) && frame.Dot.Line.Number()+count > eopLineNr {
			// RETURN from the null line makes a line of it.
			ShowMessage(readOnlyError(frame))
			refused = true
			break
		}
		cmdValid := false
		from := frame.Dot.Line
		switch command {
		case CmdReturn:
			cmdValid, eopLineNr = doCmdReturn(frame, count, &newEql, eopLineNr)

		case CmdHome:
			cmdValid = doCmdHome(frame, &newEql)

		case CmdTab:
			cmdValid = doCmdTabBacktab(frame, 1, count, &newEql)

		case CmdBacktab:
			cmdValid = doCmdTabBacktab(frame, -1, count, &newEql)

		case CmdLeft:
			cmdValid = doCmdLeft(frame, rept, count, &newEql)

		case CmdRight:
			cmdValid = doCmdRight(frame, rept, count, &newEql)

		case CmdDown:
			cmdValid = doCmdDown(frame, rept, count, &newEql, eopLineNr)

		case CmdUp:
			cmdValid = doCmdUp(frame, rept, count, &newEql)
		}

		if cmdValid {
			cmdStatus = true
		}
		if fromSpan {
			break
		}
		Screen.Fixup(frame)
		// Moving down onto the null line does move, but counts as a failure.
		failsThere := command == CmdDown && rept != LeadParamPIndef && frame.Dot.Line.Next() == nil
		if !cmdValid || failsThere {
			terminal.Beep()
		}
		stuck = !cmdValid || command == CmdDown && frame.Dot.Line == from
		if failsThere && !stuck {
			recorder.movedDown(count)
		} else {
			recorder.tried(command, rept, count, !stuck)
		}
		key = terminal.GetKey()
		if terminal.Interrupted() {
			break
		}
		rept = LeadParamNone
		count = 1
		command = CmdTable.binding(key).Command
		if (command == CmdReturn) && (editMode == modeInsert) {
			command = CmdSplitLine
		}
		if !isArrowCommand(command) || tabInserts(frame, command) || frame.ownKey(key) != nil {
			terminal.TakeBackKey(key)
			break
		}
	}

	if terminal.Interrupted() {
		reached := recordedPlaceOf(frame.Dot)
		frame.Dot = text.MarkCreate(oldDot.Line, oldDot.Col, frame.Dot)
		recorder.moveInterrupted(reached)
	} else {
		// Define Equals.
		if cmdStatus {
			frame.Marks[text.MarkEquals] = text.MarkCreate(newEql.Line, newEql.Col, frame.Marks[text.MarkEquals])
			if stuck {
				recorder.equalsLeft()
			}
			if (command == CmdDown) && (rept != LeadParamPIndef) &&
				(frame.Dot.Line.Next() == nil) {
				cmdStatus = false
			}
		}
	}
	return !refused && (cmdStatus || !fromSpan)
}

func doCmdDown(frame *Frame, rept LeadParam, count int, newEql *text.Mark, eopLineNr int) bool {
	dotLine := frame.Dot.Line
	lineNr := dotLine.Number()
	switch rept {
	case LeadParamNone, LeadParamPlus, LeadParamPInt:
		if lineNr+count <= eopLineNr {
			dotLine = frame.LineFromNumber(lineNr + count)
		}
	case LeadParamPIndef:
		dotLine = frame.LastLine()
	}
	if dotLine == nil {
		return false
	}
	*newEql = *frame.Dot
	frame.Dot = text.MarkCreate(dotLine, frame.Dot.Col, frame.Dot)
	return true
}

func doCmdHome(frame *Frame, newEql *text.Mark) bool {
	*newEql = *frame.Dot
	if frame == Screen.Frame {
		frame.Dot = text.MarkCreate(Screen.TopLine, frame.ScrOffset+1, frame.Dot)
	}
	return true
}

func doCmdLeft(frame *Frame, rept LeadParam, count int, newEql *text.Mark) bool {
	*newEql = *frame.Dot
	switch rept {
	case LeadParamNone, LeadParamPlus, LeadParamPInt:
		if frame.Dot.Col-count >= 1 {
			frame.Dot.Col -= count
			return true
		}
	case LeadParamPIndef:
		if frame.Dot.Col >= frame.MarginLeft {
			frame.Dot.Col = frame.MarginLeft
			return true
		}
	}
	return false
}

func doCmdRight(frame *Frame, rept LeadParam, count int, newEql *text.Mark) bool {
	*newEql = *frame.Dot
	switch rept {
	case LeadParamNone, LeadParamPlus, LeadParamPInt:
		if frame.Dot.Col+count <= text.MaxStrLenP {
			frame.Dot.Col += count
			return true
		}
	case LeadParamPIndef:
		if frame.Dot.Col <= frame.MarginRight {
			frame.Dot.Col = frame.MarginRight
			return true
		}
	}
	return false
}

// nextTabCol returns the nearest tab stop or margin to col, on the same terms
// as tabStops.next.
func (frame *Frame) nextTabCol(col, step int) int {
	next := frame.TabStops.next(col, step)
	for _, margin := range []int{frame.MarginLeft, frame.MarginRight} {
		if (margin-col)*step > 0 && (next-margin)*step > 0 {
			next = margin
		}
	}
	return next
}

func doCmdTabBacktab(frame *Frame, step, count int, newEql *text.Mark) bool {
	*newEql = *frame.Dot
	newCol := frame.Dot.Col
	for counter := 1; counter <= count; counter++ {
		newCol = frame.nextTabCol(newCol, step)
		if (newCol <= 0) || (newCol >= text.MaxStrLenP) {
			return false
		}
	}
	frame.Dot.Col = newCol
	return true
}

func doCmdUp(frame *Frame, rept LeadParam, count int, newEql *text.Mark) bool {
	dotLine := frame.Dot.Line
	lineNr := dotLine.Number()
	switch rept {
	case LeadParamNone, LeadParamPlus, LeadParamPInt:
		if lineNr-count > 0 {
			dotLine = frame.LineFromNumber(lineNr - count)
		} else {
			return false
		}
	case LeadParamPIndef:
		dotLine = frame.FirstLine()
	}
	if dotLine == nil {
		return false
	}
	*newEql = *frame.Dot
	frame.Dot = text.MarkCreate(dotLine, frame.Dot.Col, frame.Dot)
	return true
}

// doCmdReturn moves Dot down count lines, realizing the null line if
// necessary. It returns whether the command succeeded and the updated
// line number of the end-of-page line.
func doCmdReturn(frame *Frame, count int, newEql *text.Mark, eopLineNr int) (bool, int) {
	*newEql = *frame.Dot
	dotLine := frame.Dot.Line
	dotCol := frame.Dot.Col
	for counter := 1; counter <= count; counter++ {
		if terminal.Interrupted() {
			return false, eopLineNr
		}
		if dotLine.Next() == nil {
			dotLine.RealizeNull()
			eopLineNr++
			dotLine = dotLine.Prev()
			if counter == 1 {
				newEql.Line = dotLine
			}
		}
		dotCol = dotLine.ReturnCol(dotCol, false)
		dotLine = dotLine.Next()
	}
	frame.Dot = text.MarkCreate(dotLine, dotCol, frame.Dot)
	return true, eopLineNr
}
