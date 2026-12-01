/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         EXEC_EDIT
//
// Description:  Commands that insert, delete and change text.

package ludwig

import (
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

func execCaseDittoCommand(s *execState) {
	s.cmdSuccess = CaseDittoCommand(s.currentFrame, s.command, s.rept, s.count, s.fromSpan)
}

func execDeleteChar(s *execState) {
	if s.rept != LeadParamMarker {
		s.cmdSuccess = CharcmdDelete(s.currentFrame, s.rept, s.count, s.fromSpan)
	} else {
		theOtherMark := s.currentFrame.Dot
		lineNr := s.currentFrame.Dot.Line.Number()
		line2Nr := s.theMark.Line.Number()
		if lineNr > line2Nr || (lineNr == line2Nr && s.currentFrame.Dot.Col > s.theMark.Col) {
			// Reverse mark pointers to get theOtherMark first
			anotherMark := s.theMark
			s.theMark = theOtherMark
			theOtherMark = anotherMark
		}
		if s.currentFrame != s.ed.Oops() {
			// Make sure oops_span is okay
			s.ed.Oops().Span.MarkTwo = text.MarkCreate(s.ed.Oops().LastGroup.LastLine, 1, s.ed.Oops().Span.MarkTwo)
			s.ed.Oops().Marks[text.MarkEquals], s.ed.Oops().Dot, s.cmdErr = text.Move(
				false,                              // Don't copy, transfer
				1,                                  // One instance of
				theOtherMark,                       // starting pos
				s.theMark,                          // ending pos
				s.ed.Oops().Span.MarkTwo,           // destination
				s.ed.Oops().Marks[text.MarkEquals], // leave at start
				s.ed.Oops().Dot,                    // leave at end
			)
			s.cmdSuccess = s.cmdErr == nil
			s.ed.Oops().TextModified = true
			s.ed.Oops().Marks[text.MarkModified] = text.MarkCreate(
				s.ed.Oops().Dot.Line,
				s.ed.Oops().Dot.Col,
				s.ed.Oops().Marks[text.MarkModified],
			)
		} else {
			s.cmdSuccess = text.Remove(theOtherMark, s.theMark)
		}
		s.currentFrame.TextModified = true
		s.currentFrame.Marks[text.MarkModified] = text.MarkCreate(s.currentFrame.Dot.Line, s.currentFrame.Dot.Col, s.currentFrame.Marks[text.MarkModified])
	}
}

func execDeleteLine(s *execState) {
	// Establish which lines to kill, this is common to K and FW cmds
	firstLine, lastLine, ok := ComputeLineRange(s.currentFrame, s.rept, s.count)
	if !ok {
		s.returned = true
		return
	}
	if firstLine != nil {
		dotCol := s.currentFrame.Dot.Col
		if lastLine.Next() == nil {
			s.returned = true
			return
		}
		text.MarksSqueeze(firstLine, 1, lastLine.Next(), 1)
		text.LinesExtract(firstLine, lastLine)
		if s.currentFrame != s.ed.Oops() {
			text.LinesInject(firstLine, lastLine, s.ed.Oops().LastGroup.LastLine)
			s.ed.Oops().Marks[text.MarkEquals] = text.MarkCreate(firstLine, 1, s.ed.Oops().Marks[text.MarkEquals])
			s.ed.Oops().Dot = text.MarkCreate(s.ed.Oops().LastGroup.LastLine, 1, s.ed.Oops().Dot)
			s.ed.Oops().TextModified = true
			s.ed.Oops().Marks[text.MarkModified] = text.MarkCreate(
				s.ed.Oops().Dot.Line,
				s.ed.Oops().Dot.Col,
				s.ed.Oops().Marks[text.MarkModified],
			)
		}
		s.currentFrame.Dot.Col = dotCol
		s.currentFrame.TextModified = true
		s.currentFrame.Marks[text.MarkModified] = text.MarkCreate(s.currentFrame.Dot.Line, s.currentFrame.Dot.Col, s.currentFrame.Marks[text.MarkModified])
	}
	s.cmdSuccess = true
}

func execInsertChar(s *execState) {
	s.cmdSuccess = CharcmdInsert(s.currentFrame, s.rept, s.count, s.fromSpan)
}

func execInsertLine(s *execState) {
	if s.count != 0 {
		firstLine, lastLine := text.LinesCreate(text.Abs(s.count))
		text.LinesInject(firstLine, lastLine, s.currentFrame.Dot.Line)
		if s.count > 0 {
			s.currentFrame.Marks[text.MarkEquals] = text.MarkCreate(s.currentFrame.Dot.Line, s.currentFrame.Dot.Col, s.currentFrame.Marks[text.MarkEquals])
			s.currentFrame.Dot = text.MarkCreate(firstLine, s.currentFrame.Dot.Col, s.currentFrame.Dot)
		} else {
			s.currentFrame.Marks[text.MarkEquals] = text.MarkCreate(firstLine, s.currentFrame.Dot.Col, s.currentFrame.Marks[text.MarkEquals])
		}
		s.currentFrame.TextModified = true
		s.currentFrame.Marks[text.MarkModified] = text.MarkCreate(s.currentFrame.Dot.Line, s.currentFrame.Dot.Col, s.currentFrame.Marks[text.MarkModified])
	} else {
		s.currentFrame.Marks[text.MarkEquals] = text.MarkCreate(s.currentFrame.Dot.Line, s.currentFrame.Dot.Col, s.currentFrame.Marks[text.MarkEquals])
	}
	s.cmdSuccess = true
}

func execInsertMode(s *execState) {
	EditMode = ModeInsert
	s.cmdSuccess = true
}

func execInsertText(s *execState) {
	if FileData.OldCmds && !s.fromSpan {
		if s.rept == LeadParamNone {
			EditMode = ModeInsert
			s.cmdSuccess = true
		} else {
			Screen.Message(MsgSyntaxError)
		}
	} else {
		var request text.TPar
		if s.cmdErr = TparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr == nil {
			if request.Con == nil {
				s.cmdSuccess = text.Insert(true, s.count, request.Str, request.Len, s.currentFrame.Dot)
				if s.cmdSuccess && (s.count*request.Len != 0) {
					s.currentFrame.TextModified = true
					s.currentFrame.Marks[text.MarkModified] = text.MarkCreate(s.currentFrame.Dot.Line, s.currentFrame.Dot.Col, s.currentFrame.Marks[text.MarkModified])
				}
			} else {
				for i := 1; i <= s.count; i++ {
					if s.currentFrame.Marks[text.MarkEquals], s.cmdErr = text.InsertTpar(&request, s.currentFrame.Dot, s.currentFrame.Marks[text.MarkEquals]); s.cmdErr != nil {
						s.returned = true
						return
					}
				}
				s.currentFrame.TextModified = true
				s.currentFrame.Marks[text.MarkModified] = text.MarkCreate(s.currentFrame.Dot.Line, s.currentFrame.Dot.Col, s.currentFrame.Marks[text.MarkModified])
				s.cmdSuccess = true
			}
		}
	}
}

func execInsertInvisible(s *execState) {
	if terminal.LudwigMode != terminal.LudwigScreen {
		s.returned = true
		return
	}
	var i int
	if s.currentFrame.Dot.Col > s.currentFrame.Dot.Line.Used {
		i = text.MaxStrLenP - s.currentFrame.Dot.Col
	} else {
		i = text.MaxStrLen - s.currentFrame.Dot.Line.Used
	}
	if s.rept == LeadParamPIndef {
		s.count = i
	}
	if s.count > i {
		s.returned = true
		return
	}
	newStr := BlankString.Clone()
	i = 0
	for i < s.count {
		key := terminal.GetKey()
		if TtControlC {
			s.returned = true
			return
		}
		if text.IsPrintable(rune(key)) {
			i++
			newStr.Set(i, byte(key))
		} else if key == 13 {
			if s.rept == LeadParamPIndef {
				s.count = i
			} else {
				i = s.count
			}
		} else {
			terminal.Beep()
		}
	}
	s.cmdSuccess = text.Insert(true, 1, newStr, s.count, s.currentFrame.Dot)
	if s.cmdSuccess && s.count != 0 {
		s.currentFrame.TextModified = true
		s.currentFrame.Marks[text.MarkModified] = text.MarkCreate(s.currentFrame.Dot.Line, s.currentFrame.Dot.Col, s.currentFrame.Marks[text.MarkModified])
	}
}

func execLineCentre(s *execState) {
	s.cmdSuccess = WordCentre(s.currentFrame, s.rept, s.count)
}

func execLineFill(s *execState) {
	s.cmdErr = WordFill(s.currentFrame, s.rept, s.count)
	s.cmdSuccess = s.cmdErr == nil
}

func execLineJustify(s *execState) {
	s.cmdSuccess = WordJustify(s.currentFrame, s.rept, s.count)
}

func execLineSquash(s *execState) {
	s.cmdSuccess = WordSqueeze(s.currentFrame, s.rept, s.count)
}

func execLineLeft(s *execState) {
	s.cmdSuccess = WordLeft(s.currentFrame, s.rept, s.count)
}

func execLineRight(s *execState) {
	s.cmdSuccess = WordRight(s.currentFrame, s.rept, s.count)
}

func execWordAdvance(s *execState) {
	if FileData.OldCmds {
		s.cmdErr = WordAdvanceWord(s.currentFrame, s.rept, s.count)
		s.cmdSuccess = s.cmdErr == nil
	} else {
		s.cmdSuccess = NewwordAdvanceWord(s.currentFrame, s.rept, s.count)
	}
}

func execWordDelete(s *execState) {
	if FileData.OldCmds {
		s.cmdErr = WordDeleteWord(s.currentFrame, s.ed.Oops(), s.rept, s.count)
		s.cmdSuccess = s.cmdErr == nil
	} else {
		s.cmdErr = NewwordDeleteWord(s.currentFrame, s.ed.Oops(), s.rept, s.count)
		s.cmdSuccess = s.cmdErr == nil
	}
}

func execAdvanceParagraph(s *execState) {
	s.cmdSuccess = NewwordAdvanceParagraph(s.currentFrame, s.rept, s.count)
}

func execDeleteParagraph(s *execState) {
	s.cmdErr = NewwordDeleteParagraph(s.currentFrame, s.ed.Oops(), s.rept, s.count)
	s.cmdSuccess = s.cmdErr == nil
}

func execOvertypeMode(s *execState) {
	EditMode = ModeOvertype
	s.cmdSuccess = true
}

func execOvertypeText(s *execState) {
	if FileData.OldCmds && !s.fromSpan {
		if s.rept == LeadParamNone {
			EditMode = ModeOvertype
			s.cmdSuccess = true
		} else {
			Screen.Message(MsgSyntaxError)
		}
	} else {
		var request text.TPar
		if s.cmdErr = TparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr == nil {
			s.cmdSuccess = text.Overtype(true, s.count, request.Str, request.Len, s.currentFrame.Dot)
			if s.cmdSuccess && (s.count*request.Len != 0) {
				s.currentFrame.TextModified = true
				s.currentFrame.Marks[text.MarkModified] = text.MarkCreate(s.currentFrame.Dot.Line, s.currentFrame.Dot.Col, s.currentFrame.Marks[text.MarkModified])
			}
		}
	}
}

func execRubout(s *execState) {
	s.cmdSuccess = CharcmdRubout(s.currentFrame, s.rept, s.count, s.fromSpan)
}

func execSetMarginLeft(s *execState) {
	if s.rept == LeadParamMinus {
		s.currentFrame.MarginLeft = Screen.Defaults.MarginLeft
	} else {
		if s.currentFrame.Dot.Col >= s.currentFrame.MarginRight {
			Screen.Message(MsgLeftMarginGeRight)
			s.returned = true
			return
		}
		s.currentFrame.MarginLeft = s.currentFrame.Dot.Col
	}
	s.cmdSuccess = true
}

func execSetMarginRight(s *execState) {
	if s.rept == LeadParamMinus {
		s.currentFrame.MarginRight = Screen.Defaults.MarginRight
	} else {
		if s.currentFrame.Dot.Col <= s.currentFrame.MarginLeft {
			Screen.Message(MsgLeftMarginGeRight)
			s.returned = true
			return
		}
		s.currentFrame.MarginRight = s.currentFrame.Dot.Col
	}
	s.cmdSuccess = true
}

func execSplitLine(s *execState) {
	if s.currentFrame.Dot.Line.Next() == nil {
		s.currentFrame.Dot.Line.RealizeNull()
	}
	s.currentFrame.Marks[text.MarkEquals], s.cmdErr = text.SplitLine(s.currentFrame.Dot, 0, s.currentFrame.Marks[text.MarkEquals])
	s.cmdSuccess = s.cmdErr == nil
}

func execSwapLine(s *execState) {
	s.cmdErr = SwapLine(s.currentFrame, s.rept, s.count)
	s.cmdSuccess = s.cmdErr == nil
}
