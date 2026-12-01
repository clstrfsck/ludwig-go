/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         EXEC_FRAME
//
// Description:  Commands on spans, frames and files.

package ludwig

import "ludwig-go/internal/text"

func execFileCommand(s *execState) {
	s.cmdSuccess = s.ed.Files().Command(s.currentFrame, s.command, s.rept, s.count, s.tparam, s.fromSpan)
}

func execFileExecute(s *execState) {
	if s.currentFrame == s.ed.Cmd() {
		Screen.Message(MsgNotWhileEditingCmd)
		s.returned = true
		return
	}
	var request text.TPar
	if s.cmdErr = TparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr == nil {
		newTparam := request
		s.ed.Cmd().ReturnFrame = s.currentFrame
		s.currentFrame = s.ed.Cmd()
		// Zap frame COMMAND's current contents
		firstLine := s.ed.Cmd().FirstGroup.FirstLine
		lastLine := s.ed.Cmd().LastGroup.LastLine.Prev()
		if lastLine != nil {
			text.MarksSqueeze(firstLine, 1, lastLine.Next(), 1)
			text.LinesExtract(firstLine, lastLine)
		}
		if s.ed.Files().Command(s.currentFrame, CmdFileExecute, LeadParamNone, 0, &newTparam, false) {
			s.currentFrame = s.currentFrame.ReturnFrame
			// Recompile and execute frame COMMAND
			if _, ok := Spans.Find(s.ed.Cmd().Span.Name); ok {
				var ok bool
				s.currentFrame, ok = CodeCompile(s.currentFrame, s.ed.Compiler(), s.ed.Cmd().Span, true)
				if ok {
					s.currentFrame, s.cmdSuccess = CodeInterpret(
						s.currentFrame,
						s.ed,
						s.rept,
						s.count,
						s.ed.Cmd().Span.Code,
						true,
					)
				}
			}
		} else {
			s.currentFrame = s.currentFrame.ReturnFrame
		}
	}
}

func execFileTable(s *execState) {
	s.ed.Files().Table()
	s.cmdSuccess = true
}

func execFrameEdit(s *execState) {
	var request text.TPar
	if s.cmdErr = TparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr == nil {
		newName := request.Str.Slice(1, request.Len)
		if newFrame, ok := FrameEdit(s.currentFrame, newName); ok {
			s.currentFrame = newFrame
			s.cmdSuccess = true
		} else {
			s.cmdSuccess = false
		}
	}
}

func execFrameKill(s *execState) {
	var request text.TPar
	if s.cmdErr = TparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr == nil {
		newName := request.Str.Slice(1, request.Len)
		s.cmdErr = FrameKill(s.currentFrame, s.ed.Compiler(), newName)
		s.cmdSuccess = s.cmdErr == nil
	}
}

func execFrameParameters(s *execState) {
	s.cmdErr = s.currentFrame.Parameter(s.tparam)
	s.cmdSuccess = s.cmdErr == nil
}

func execFrameReturn(s *execState) {
	for i := 1; i <= s.count; i++ {
		if s.currentFrame.ReturnFrame == nil {
			s.currentFrame = s.oldFrame
			s.returned = true
			return
		}
		s.currentFrame = s.currentFrame.ReturnFrame
	}
	s.cmdSuccess = true
}

func execSpanCommand(s *execState) {
	var request text.TPar
	if s.cmdErr = TparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr == nil {
		newName := request.Str.Slice(1, request.Len)
		switch s.command {
		case CmdSpanDefine:
			if s.rept == LeadParamMinus {
				if newSpan, ok := Spans.Find(newName); ok {
					s.cmdErr = Spans.Destroy(s.ed.Compiler(), newSpan)
					s.cmdSuccess = s.cmdErr == nil
				} else {
					s.cmdErr = MsgNoSuchSpan
				}
			} else {
				s.cmdErr = Spans.Create(s.ed.Compiler(), newName, s.theMark, s.currentFrame.Dot)
				s.cmdSuccess = s.cmdErr == nil
			}

		case CmdSpanJump:
			if newSpan, ok := Spans.Find(newName); ok {
				var newCol int
				var newLine *text.Line
				if s.rept == LeadParamMinus {
					newCol = newSpan.MarkOne.Col
					newLine = newSpan.MarkOne.Line
				} else {
					newCol = newSpan.MarkTwo.Col
					newLine = newSpan.MarkTwo.Line
				}
				if frameOf(newLine.Group.Frame) == s.currentFrame {
					s.currentFrame.Marks[text.MarkEquals] = text.MarkCreate(s.currentFrame.Dot.Line, s.currentFrame.Dot.Col, s.currentFrame.Marks[text.MarkEquals])
					s.currentFrame.Dot = text.MarkCreate(newLine, newCol, s.currentFrame.Dot)
					s.cmdSuccess = true
				} else {
					fr := frameOf(newLine.Group.Frame)

					if newFrame, ok := FrameEdit(s.currentFrame, fr.Span.Name); ok {
						s.currentFrame = newFrame
						if fr.Marks[text.MarkEquals] != nil {
							fr.Marks[text.MarkEquals] = text.MarkDestroy(fr.Marks[text.MarkEquals])
						}
						fr.Dot = text.MarkCreate(newLine, newCol, fr.Dot)
						s.cmdSuccess = true
					}
				}
			} else {
				Screen.Message(MsgNoSuchSpan)
			}

		case CmdSpanCopy, CmdSpanTransfer:
			if newSpan, ok := Spans.Find(newName); ok {
				s.currentFrame.Marks[text.MarkEquals], s.currentFrame.Dot, s.cmdErr = text.Move(
					s.command == CmdSpanCopy,
					s.count,
					newSpan.MarkOne,
					newSpan.MarkTwo,
					s.currentFrame.Dot,                    // Dest
					s.currentFrame.Marks[text.MarkEquals], // New_Start
					s.currentFrame.Dot,                    // New_End
				)
				s.cmdSuccess = s.cmdErr == nil
				if s.command == CmdSpanTransfer && newSpan.Frame == nil && s.cmdSuccess {
					newSpan.MarkOne = text.MarkCreate(
						s.currentFrame.Marks[text.MarkEquals].Line,
						s.currentFrame.Marks[text.MarkEquals].Col,
						newSpan.MarkOne,
					)
					newSpan.MarkTwo = text.MarkCreate(s.currentFrame.Dot.Line, s.currentFrame.Dot.Col, newSpan.MarkTwo)
				}
			} else {
				Screen.Message(MsgNoSuchSpan)
			}

		case CmdSpanCompile, CmdSpanExecute, CmdSpanExecuteNoRecompile:
			if newSpan, ok := Spans.Find(newName); ok {
				if newSpan.Code == nil || s.command != CmdSpanExecuteNoRecompile {
					var ok bool
					s.currentFrame, ok = CodeCompile(s.currentFrame, s.ed.Compiler(), newSpan, true)
					if !ok {
						s.returned = true
						return
					}
				}
				if s.command == CmdSpanCompile {
					s.cmdSuccess = true
				} else {
					s.currentFrame, s.cmdSuccess = CodeInterpret(
						s.currentFrame,
						s.ed,
						s.rept,
						s.count,
						newSpan.Code,
						true,
					)
				}
			} else {
				Screen.Message(MsgNoSuchSpan)
			}
		}
	}
}

func execSpanIndex(s *execState) {
	s.cmdSuccess = SpanIndex(&Spans)
}

func execSpanAssign(s *execState) {
	var request, request2 text.TPar
	if s.cmdErr = TparGet2(s.currentFrame, s.tparam, s.command, &request, &request2); s.cmdErr != nil {
		s.returned = true
		return
	}
	if request.Len == 0 {
		s.returned = true
		return
	}
	newName := request.Str.Slice(1, request.Len)
	newSpan, found := Spans.Find(newName)
	if found {
		// Grunge the old one
		if newSpan == s.ed.Oops().Span {
			if !text.Remove(s.ed.Oops().Span.MarkOne, s.ed.Oops().Span.MarkTwo) {
				s.returned = true
				return
			}
		} else {
			// Make sure oops_span is okay
			s.ed.Oops().Span.MarkTwo = text.MarkCreate(s.ed.Oops().LastGroup.LastLine, 1, s.ed.Oops().Span.MarkTwo)
			if s.ed.Oops().Marks[text.MarkEquals], s.ed.Oops().Dot, s.cmdErr = text.Move(
				false, // Don't copy, transfer
				1,     // One instance of
				newSpan.MarkOne,
				newSpan.MarkTwo,
				s.ed.Oops().Span.MarkTwo,           // destination
				s.ed.Oops().Marks[text.MarkEquals], // leave at start
				s.ed.Oops().Dot,                    // leave at end
			); s.cmdErr != nil {
				s.returned = true
				return
			}
		}
	} else {
		// Create a span in frame "HEAP"
		s.ed.Heap().Span.MarkTwo = text.MarkCreate(s.ed.Heap().LastGroup.LastLine, 1, s.ed.Heap().Span.MarkTwo)
		if s.cmdErr = Spans.Create(s.ed.Compiler(), newName, s.ed.Heap().Span.MarkTwo, s.ed.Heap().Span.MarkTwo); s.cmdErr != nil {
			s.returned = true
			return
		}
		if newSpan, found = Spans.Find(newName); !found {
			s.returned = true
			return
		}
	}
	// Now copy the tpar into the span
	if newSpan.MarkOne, s.cmdErr = text.InsertTpar(&request2, newSpan.MarkTwo, newSpan.MarkOne); s.cmdErr != nil {
		s.returned = true
		return
	}
	fr := frameOf(newSpan.MarkTwo.Line.Group.Frame)
	fr.TextModified = true
	fr.Marks[text.MarkModified] = text.MarkCreate(newSpan.MarkTwo.Line, newSpan.MarkTwo.Col, fr.Marks[text.MarkModified])
	s.cmdSuccess = true
}
