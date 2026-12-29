// Commands that insert, delete and change text.

package ludwig

import (
	"unicode"

	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

func execCaseDittoCommand(s *execState) {
	if s.rept == LeadParamMarker {
		s.cmdSuccess = changeCaseToMark(s.currentFrame, s.command, s.theMark)
		return
	}
	s.cmdSuccess = caseDittoCommand(s.currentFrame, s.command, s.rept, s.count, s.fromSpan)
}

func execDeleteChar(s *execState) {
	if s.rept != LeadParamMarker {
		s.cmdSuccess = charcmdDelete(s.currentFrame, s.rept, s.count, s.fromSpan)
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
		if s.currentFrame != s.ed.oopsFrame() {
			// Make sure oops_span is okay
			s.ed.oopsFrame().Span.MarkTwo = text.MarkCreate(s.ed.oopsFrame().LastLine(), 1, s.ed.oopsFrame().Span.MarkTwo)
			s.ed.oopsFrame().Marks[text.MarkEquals], s.ed.oopsFrame().Dot, s.cmdErr = text.Move(
				false,                                   // Don't copy, transfer
				1,                                       // One instance of
				theOtherMark,                            // starting pos
				s.theMark,                               // ending pos
				s.ed.oopsFrame().Span.MarkTwo,           // destination
				s.ed.oopsFrame().Marks[text.MarkEquals], // leave at start
				s.ed.oopsFrame().Dot,                    // leave at end
			)
			s.cmdSuccess = s.cmdErr == nil
			s.ed.oopsFrame().TextModified = true
			s.ed.oopsFrame().Marks[text.MarkModified] = text.MarkCreate(
				s.ed.oopsFrame().Dot.Line,
				s.ed.oopsFrame().Dot.Col,
				s.ed.oopsFrame().Marks[text.MarkModified],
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
	firstLine, lastLine, ok := computeLineRange(s.currentFrame, s.rept, s.count, s.theMark)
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
		lines := text.LinesExtract(firstLine, lastLine)
		if s.currentFrame != s.ed.oopsFrame() {
			text.LinesInject(lines, s.ed.oopsFrame().LastLine())
			s.ed.oopsFrame().Marks[text.MarkEquals] = text.MarkCreate(firstLine, 1, s.ed.oopsFrame().Marks[text.MarkEquals])
			s.ed.oopsFrame().Dot = text.MarkCreate(s.ed.oopsFrame().LastLine(), 1, s.ed.oopsFrame().Dot)
			s.ed.oopsFrame().TextModified = true
			s.ed.oopsFrame().Marks[text.MarkModified] = text.MarkCreate(
				s.ed.oopsFrame().Dot.Line,
				s.ed.oopsFrame().Dot.Col,
				s.ed.oopsFrame().Marks[text.MarkModified],
			)
		}
		s.currentFrame.Dot.Col = dotCol
		s.currentFrame.TextModified = true
		s.currentFrame.Marks[text.MarkModified] = text.MarkCreate(s.currentFrame.Dot.Line, s.currentFrame.Dot.Col, s.currentFrame.Marks[text.MarkModified])
	}
	s.cmdSuccess = true
}

func execInsertChar(s *execState) {
	s.cmdSuccess = charcmdInsert(s.currentFrame, s.rept, s.count, s.fromSpan)
}

func execInsertLine(s *execState) {
	if s.count != 0 {
		lines := text.LinesCreate(text.Abs(s.count))
		firstLine := lines[0]
		text.LinesInject(lines, s.currentFrame.Dot.Line)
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
	editMode = modeInsert
	s.cmdSuccess = true
}

func execInsertText(s *execState) {
	if FileData.OldCmds && !s.fromSpan {
		if s.rept == LeadParamNone {
			editMode = modeInsert
			s.cmdSuccess = true
		} else {
			ShowMessage(MsgSyntaxError)
		}
	} else {
		var request text.TPar
		if s.cmdErr = tparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr == nil {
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
	newStr := text.EmptyStr()
	i = 0
	for i < s.count {
		key := terminal.GetPromptKey()
		if terminal.Interrupted() {
			s.returned = true
			return
		}
		if unicode.IsPrint(rune(key)) {
			i++
			newStr.SetGrowing(i, rune(key))
		} else if key == 13 {
			if s.rept == LeadParamPIndef {
				s.count = i
			} else {
				i = s.count
				newStr.SetGrowing(i, ' ')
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
	s.cmdSuccess = wordCentre(s.currentFrame, s.rept, s.count)
}

func execLineFill(s *execState) {
	s.cmdErr = wordFill(s.currentFrame, s.rept, s.count)
	s.cmdSuccess = s.cmdErr == nil
}

func execLineJustify(s *execState) {
	s.cmdSuccess = wordJustify(s.currentFrame, s.rept, s.count)
}

func execLineSquash(s *execState) {
	s.cmdSuccess = wordSqueeze(s.currentFrame, s.rept, s.count)
}

func execLineLeft(s *execState) {
	s.cmdSuccess = wordLeft(s.currentFrame, s.rept, s.count)
}

func execLineRight(s *execState) {
	s.cmdSuccess = wordRight(s.currentFrame, s.rept, s.count)
}

func execWordAdvance(s *execState) {
	if FileData.OldCmds {
		s.cmdErr = wordAdvanceWord(s.currentFrame, s.rept, s.count)
		s.cmdSuccess = s.cmdErr == nil
	} else {
		s.cmdSuccess = newwordAdvanceWord(s.currentFrame, s.rept, s.count, s.theMark)
	}
}

func execWordDelete(s *execState) {
	if FileData.OldCmds {
		s.cmdErr = wordDeleteWord(s.currentFrame, s.ed.oopsFrame(), s.rept, s.count)
		s.cmdSuccess = s.cmdErr == nil
	} else {
		s.cmdErr = newwordDeleteWord(s.currentFrame, s.ed.oopsFrame(), s.rept, s.count, s.theMark)
		s.cmdSuccess = s.cmdErr == nil
	}
}

func execAdvanceParagraph(s *execState) {
	s.cmdSuccess = newwordAdvanceParagraph(s.currentFrame, s.rept, s.count, s.theMark)
}

func execDeleteParagraph(s *execState) {
	s.cmdErr = newwordDeleteParagraph(s.currentFrame, s.ed.oopsFrame(), s.rept, s.count, s.theMark)
	s.cmdSuccess = s.cmdErr == nil
}

func execOvertypeMode(s *execState) {
	editMode = modeOvertype
	s.cmdSuccess = true
}

func execOvertypeText(s *execState) {
	if FileData.OldCmds && !s.fromSpan {
		if s.rept == LeadParamNone {
			editMode = modeOvertype
			s.cmdSuccess = true
		} else {
			ShowMessage(MsgSyntaxError)
		}
	} else {
		var request text.TPar
		if s.cmdErr = tparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr == nil {
			s.cmdSuccess = text.Overtype(true, s.count, request.Str, request.Len, s.currentFrame.Dot)
			if s.cmdSuccess && (s.count*request.Len != 0) {
				s.currentFrame.TextModified = true
				s.currentFrame.Marks[text.MarkModified] = text.MarkCreate(s.currentFrame.Dot.Line, s.currentFrame.Dot.Col, s.currentFrame.Marks[text.MarkModified])
			}
		}
	}
}

func execRubout(s *execState) {
	s.cmdSuccess = charcmdRubout(s.currentFrame, s.rept, s.count, s.fromSpan)
}

func execSetMarginLeft(s *execState) {
	if s.rept == LeadParamMinus {
		s.currentFrame.MarginLeft = Defaults.MarginLeft
	} else {
		if s.currentFrame.Dot.Col >= s.currentFrame.MarginRight {
			ShowMessage(MsgLeftMarginGeRight)
			s.returned = true
			return
		}
		s.currentFrame.MarginLeft = s.currentFrame.Dot.Col
	}
	s.cmdSuccess = true
}

func execSetMarginRight(s *execState) {
	if s.rept == LeadParamMinus {
		s.currentFrame.MarginRight = Defaults.MarginRight
	} else {
		if s.currentFrame.Dot.Col <= s.currentFrame.MarginLeft {
			ShowMessage(MsgLeftMarginGeRight)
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
	s.cmdErr = swapLine(s.currentFrame, s.rept, s.count, s.theMark)
	s.cmdSuccess = s.cmdErr == nil
}
