/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         ARROW
//
// Description:  The arrow key, TAB, and BACKTAB commands.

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

// ArrowCommand handles arrow key, TAB, and BACKTAB commands
func ArrowCommand(frame *Frame, command Commands, rept LeadParam, count int, fromSpan bool) bool {
	cmdStatus := false
	var newEql text.Mark
	oldDot := *frame.Dot
	eopLineNr := frame.LastGroup.FirstLineNr + frame.LastGroup.LastLine.OffsetNr

	var key int
	for {
		cmdValid := false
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
		if !cmdValid || ((command == CmdDown) && (rept != LeadParamPIndef) &&
			(frame.Dot.Line.Next() == nil)) {
			terminal.Beep()
		}
		key = terminal.GetKey()
		if TtControlC {
			break
		}
		rept = LeadParamNone
		count = 1
		command = CmdTable.Keys[key].Command
		if (command == CmdReturn) && (EditMode == ModeInsert) {
			command = CmdSplitLine
		}
		if !isArrowCommand(command) {
			terminal.TakeBackKey(key)
			break
		}
	}

	if TtControlC {
		frame.Dot = text.MarkCreate(oldDot.Line, oldDot.Col, frame.Dot)
	} else {
		// Define Equals.
		if cmdStatus {
			frame.Marks[text.MarkEquals] = text.MarkCreate(newEql.Line, newEql.Col, frame.Marks[text.MarkEquals])
			if (command == CmdDown) && (rept != LeadParamPIndef) &&
				(frame.Dot.Line.Next() == nil) {
				cmdStatus = false
			}
		}
	}
	return cmdStatus || !fromSpan
}

func doCmdDown(frame *Frame, rept LeadParam, count int, newEql *text.Mark, eopLineNr int) bool {
	dotLine := frame.Dot.Line
	lineNr := dotLine.Number()
	switch rept {
	case LeadParamNone, LeadParamPlus, LeadParamPInt:
		if lineNr+count <= eopLineNr {
			if count < text.MaxGroupLines/2 {
				for counter := 1; dotLine != nil && counter <= count; counter++ {
					dotLine = dotLine.Next()
				}
			} else {
				dotLine = frame.LineFromNumber(lineNr + count)
			}
		}
	case LeadParamPIndef:
		dotLine = frame.LastGroup.LastLine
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

func doCmdTabBacktab(frame *Frame, step, count int, newEql *text.Mark) bool {
	*newEql = *frame.Dot
	newCol := frame.Dot.Col
	for counter := 1; counter <= count; counter++ {
		for {
			newCol += step
			if newCol <= 0 || newCol >= text.MaxStrLenP ||
				frame.TabStops[newCol] ||
				(newCol == frame.MarginLeft) ||
				(newCol == frame.MarginRight) {
				break
			}
		}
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
			if count < text.MaxGroupLines/2 {
				for counter := 1; counter <= count; counter++ {
					dotLine = dotLine.Prev()
				}
			} else {
				dotLine = frame.LineFromNumber(lineNr - count)
			}
		} else {
			return false
		}
	case LeadParamPIndef:
		dotLine = frame.FirstGroup.FirstLine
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
		if TtControlC {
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
