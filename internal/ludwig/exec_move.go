/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         EXEC_MOVE
//
// Description:  Commands that move Dot and the window.

package ludwig

import (
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

func execAdvance(s *execState) {
	// Establish which line to advance to
	s.cmdSuccess = (s.rept == LeadParamPIndef || s.rept == LeadParamNIndef || s.rept == LeadParamMarker)
	newLine := s.currentFrame.Dot.Line
	switch s.rept {
	case LeadParamNone, LeadParamPlus, LeadParamPInt:
		if s.count < 20 {
			for s.count > 0 {
				s.count--
				newLine = newLine.FLink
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
		if newLine.FLink == nil {
			s.returned = true
			return
		}
		s.cmdSuccess = true

	case LeadParamMinus, LeadParamNInt:
		s.count = -s.count
		if s.count < 20 {
			for s.count > 0 {
				s.count--
				newLine = newLine.BLink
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
		newLine = s.currentFrame.LastGroup.LastLine

	case LeadParamNIndef:
		newLine = s.currentFrame.FirstGroup.FirstLine

	case LeadParamMarker:
		newLine = s.theMark.Line
	}

	s.currentFrame.Marks[text.MarkEquals] = text.MarkCreate(s.currentFrame.Dot.Line, s.currentFrame.Dot.Col, s.currentFrame.Marks[text.MarkEquals])
	s.currentFrame.Dot = text.MarkCreate(newLine, 1, s.currentFrame.Dot)
}

func execNextBridge(s *execState) {
	var request text.TPar
	if s.cmdErr = TparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr == nil {
		s.cmdSuccess = NextbridgeCommand(s.currentFrame, s.count, &request, s.command == CmdBridge)
	}
}

func execArrowCommand(s *execState) {
	if s.command == CmdReturn && EditMode == ModeInsert &&
		s.currentFrame.Options.Has(text.OptNewLine) {
		if s.currentFrame.Dot.Line.FLink == nil {
			s.currentFrame.Dot.Line.RealizeNull()
			s.cmdSuccess = ArrowCommand(s.currentFrame, s.command, s.rept, s.count, s.fromSpan)
		} else {
			s.currentFrame, s.cmdSuccess = Execute(
				s.currentFrame,
				s.ed,
				CmdSplitLine,
				s.rept,
				s.count,
				s.tparam,
				s.fromSpan,
			)
		}
	} else {
		s.cmdSuccess = ArrowCommand(s.currentFrame, s.command, s.rept, s.count, s.fromSpan)
	}
}

func execGet(s *execState) {
	var request text.TPar
	if s.cmdErr = TparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr == nil {
		if request.Len == 0 {
			// If didn't specify, use default
			request = s.currentFrame.GetTpar
			if request.Len == 0 {
				Screen.Message(MsgNoDefaultStr)
				s.returned = true
				return
			}
		} else {
			s.currentFrame.GetTpar = request // If did specify, save for next time
		}
		s.cmdSuccess = EqsGetRepGet(s.currentFrame, s.count, request, s.fromSpan)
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
		Screen.Message(MsgPaging)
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
	if s.count > text.MaxStrLen {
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
	if s.cmdErr = TparGet2(s.currentFrame, s.tparam, s.command, &request, &request2); s.cmdErr == nil {
		if request.Len == 0 { // If didn't specify, use default
			if s.currentFrame.Rep1Tpar.Len == 0 {
				Screen.Message(MsgNoDefaultStr)
				s.returned = true
				return
			}
		} else {
			s.currentFrame.Rep1Tpar = request // If did specify, save for next time
			s.currentFrame.Rep2Tpar = request2
			request2.Con = nil
		}
		s.cmdSuccess = EqsGetRepRep(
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
	s.cmdSuccess = WindowCommand(s.currentFrame, s.command, s.rept, s.count, s.fromSpan)
}

func execResizeWindow(s *execState) {
	Screen.Resize(s.currentFrame)
	s.cmdSuccess = true
}
