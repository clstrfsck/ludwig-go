// Commands that move Dot and the window.

package ludwig

import (
	"strconv"
	"strings"

	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// MsgInvalidPosition is shown when the parameter of UM is not a line and a
// column.
const MsgInvalidPosition text.Error = "The position must be a line and a column, such as +2,5."

// jumpTo moves Dot to column col of line, setting the Equals mark to where Dot
// was.
func (frame *Frame) jumpTo(line *text.Line, col int) {
	frame.Marks[text.MarkEquals] = text.MarkCreate(frame.Dot.Line, frame.Dot.Col, frame.Marks[text.MarkEquals])
	frame.Dot = text.MarkCreate(line, col, frame.Dot)
}

func execUserMoveDot(s *execState) {
	var request text.TPar
	if s.cmdErr = tparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr != nil {
		return
	}
	dot := s.currentFrame.Dot
	lineText, colText, _ := strings.Cut(request.Str.Slice(1, request.Len), ",")
	lineNr, lineOK := numberFrom(dot.Line.Number(), lineText)
	col, colOK := numberFrom(dot.Col, colText)
	if !lineOK || !colOK {
		s.cmdErr = MsgInvalidPosition
		return
	}
	line := s.currentFrame.LineFromNumber(lineNr)
	if line == nil || col < 1 || col > text.MaxStrLenP {
		return
	}
	s.currentFrame.jumpTo(line, col)
	s.cmdSuccess = true
}

// numberFrom returns the number written in str, counted from base if it has a
// sign, and whether it is one.
func numberFrom(base int, str string) (int, bool) {
	str = strings.TrimSpace(str)
	number, err := strconv.Atoi(str)
	if err != nil {
		return 0, false
	}
	if str[0] == '+' || str[0] == '-' {
		number += base
	}
	return number, true
}

func execAdvance(s *execState) {
	// Establish which line to advance to
	s.cmdSuccess = (s.rept == LeadParamPIndef || s.rept == LeadParamNIndef || s.rept == LeadParamMarker)
	newLine := s.currentFrame.Dot.Line
	switch s.rept {
	case LeadParamNone, LeadParamPlus, LeadParamPInt:
		if s.count < 20 {
			for s.count > 0 {
				s.count--
				newLine = newLine.Next()
				if newLine == nil {
					s.returned = true
					return
				}
			}
		} else {
			lineNr := newLine.Number()
			newLine = s.currentFrame.LineFromNumber(lineNr + s.count)
			if newLine == nil {
				s.returned = true
				return
			}
		}
		// if flink is nil we are on eop-line, so fail
		if newLine.Next() == nil {
			s.returned = true
			return
		}
		s.cmdSuccess = true

	case LeadParamMinus, LeadParamNInt:
		s.count = -s.count
		if s.count < 20 {
			for s.count > 0 {
				s.count--
				newLine = newLine.Prev()
				if newLine == nil {
					s.returned = true
					return
				}
			}
		} else {
			lineNr := newLine.Number()
			if s.count >= lineNr {
				s.returned = true
				return
			}
			newLine = s.currentFrame.LineFromNumber(lineNr - s.count)
			if newLine == nil {
				s.returned = true
				return
			}
		}
		s.cmdSuccess = true

	case LeadParamPIndef:
		newLine = s.currentFrame.LastLine()

	case LeadParamNIndef:
		newLine = s.currentFrame.FirstLine()

	case LeadParamMarker:
		newLine = s.theMark.Line
	}

	s.currentFrame.Marks[text.MarkEquals] = text.MarkCreate(s.currentFrame.Dot.Line, s.currentFrame.Dot.Col, s.currentFrame.Marks[text.MarkEquals])
	s.currentFrame.Dot = text.MarkCreate(newLine, 1, s.currentFrame.Dot)
}

func execNextBridge(s *execState) {
	var request text.TPar
	if s.cmdErr = tparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr == nil {
		s.cmdSuccess = nextbridgeCommand(s.currentFrame, s.count, &request, s.command == CmdBridge)
	}
}

func execArrowCommand(s *execState) {
	if s.command == CmdReturn && editMode == modeInsert &&
		s.currentFrame.Options.Has(text.OptNewLine) {
		if s.currentFrame.Dot.Line.Next() == nil {
			s.currentFrame.Dot.Line.RealizeNull()
			s.cmdSuccess = arrowCommand(s.currentFrame, s.command, s.rept, s.count, s.fromSpan)
		} else {
			s.currentFrame, s.cmdSuccess = s.ed.Execute(
				s.currentFrame,
				CmdSplitLine,
				s.rept,
				s.count,
				s.tparam,
				s.fromSpan,
			)
			recorder.tried(CmdSplitLine, LeadParamNone, 1, s.cmdSuccess)
		}
	} else {
		s.cmdSuccess = arrowCommand(s.currentFrame, s.command, s.rept, s.count, s.fromSpan)
	}
}

func execGet(s *execState) {
	defer func() {
		if !s.cmdSuccess {
			Screen.hideSearch()
		}
	}()
	tparam := s.tparam
	if findsAsTyped(s) {
		found, reply := Screen.findAsTyped(s.currentFrame, tparam, s.count)
		if reply == nil {
			s.cmdSuccess = found
			return
		}
		tparam = reply
	}
	var request text.TPar
	if s.cmdErr = tparGet1(s.currentFrame, tparam, s.command, &request); s.cmdErr == nil {
		if request.Len == 0 {
			// If didn't specify, use default
			request = s.currentFrame.GetTpar
			if request.Len == 0 {
				ShowMessage(MsgNoDefaultStr)
				s.returned = true
				return
			}
		} else {
			s.currentFrame.GetTpar = request // If did specify, save for next time
		}
		s.cmdSuccess = eqsGetRepGet(s.currentFrame, s.count, request, s.fromSpan)
	}
}

func execJump(s *execState) {
	switch s.rept {
	case LeadParamNone, LeadParamPlus, LeadParamPInt:
		if s.currentFrame.Dot.Col+s.count > text.MaxStrLenP {
			s.returned = true
			return
		}
	case LeadParamMinus, LeadParamNInt:
		if s.currentFrame.Dot.Col <= -s.count {
			s.returned = true
			return
		}
	case LeadParamPIndef:
		if s.currentFrame.Dot.Col > s.currentFrame.Dot.Line.Used+1 {
			s.returned = true
			return
		}
		s.count = 1 + s.currentFrame.Dot.Line.Used - s.currentFrame.Dot.Col
	case LeadParamNIndef:
		s.count = 1 - s.currentFrame.Dot.Col
	case LeadParamMarker:
		s.currentFrame.Dot = text.MarkCreate(s.theMark.Line, s.theMark.Col, s.currentFrame.Dot)
		s.count = 0
	}
	s.currentFrame.Dot.Col += s.count
	s.cmdSuccess = true
}

func execMark(s *execState) {
	s.cmdSuccess = true
	if s.count < 0 {
		s.currentFrame.Marks[-s.count] = text.MarkDestroy(s.currentFrame.Marks[-s.count])
	} else {
		s.currentFrame.Marks[s.count] = text.MarkCreate(s.currentFrame.Dot.Line, s.currentFrame.Dot.Col, s.currentFrame.Marks[s.count])
	}
}

func execPage(s *execState) {
	if !s.fromSpan {
		ShowMessage(MsgPaging)
		if terminal.LudwigMode == terminal.LudwigScreen {
			terminal.Flush()
		}
	}
	s.cmdSuccess = s.ed.Files().Page(s.currentFrame)
	// Clean up the PAGING message
	if !s.fromSpan {
		Screen.ClearMsgs(false)
	}
}

func execPositionColumn(s *execState) {
	if s.count > text.MaxStrLen || s.count < 1 {
		s.returned = true
		return
	}
	s.currentFrame.Dot.Col = s.count
	s.cmdSuccess = true
}

func execPositionLine(s *execState) {
	newLine := s.currentFrame.LineFromNumber(s.count)
	if newLine == nil {
		s.returned = true
		return
	}
	s.cmdSuccess = true
	s.currentFrame.Marks[text.MarkEquals] = text.MarkCreate(s.currentFrame.Dot.Line, s.currentFrame.Dot.Col, s.currentFrame.Marks[text.MarkEquals])
	s.currentFrame.Dot = text.MarkCreate(newLine, 1, s.currentFrame.Dot)
}

func execReplace(s *execState) {
	var request, request2 text.TPar
	if s.cmdErr = tparGet2(s.currentFrame, s.tparam, s.command, &request, &request2); s.cmdErr == nil {
		if request.Len == 0 { // If didn't specify, use default
			if s.currentFrame.Rep1Tpar.Len == 0 {
				ShowMessage(MsgNoDefaultStr)
				s.returned = true
				return
			}
		} else {
			s.currentFrame.Rep1Tpar = request // If did specify, save for next time
			s.currentFrame.Rep2Tpar = request2
			request2.Con = nil
		}
		s.cmdSuccess = eqsGetRepRep(
			s.currentFrame,
			s.rept,
			s.count,
			s.currentFrame.Rep1Tpar,
			s.currentFrame.Rep2Tpar,
			s.fromSpan,
		)
	}
}

func execWindowCommand(s *execState) {
	s.cmdSuccess = windowCommand(s.currentFrame, s.command, s.rept, s.count, s.fromSpan)
}

func execResizeWindow(s *execState) {
	Screen.resize(s.currentFrame)
	s.cmdSuccess = true
}
