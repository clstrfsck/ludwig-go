// Commands on spans, frames and files.

package ludwig

import "ludwig-go/internal/text"

func execFileCommand(s *execState) {
	s.cmdSuccess = s.ed.Files().command(s.currentFrame, s.command, s.rept, s.count, s.theMark, s.tparam, s.fromSpan)
}

// ExecuteStartUpFile executes the file name as FX does, except that it is not an
// error for the file to have no commands in it. It returns the frame that is
// current afterwards, and whether it succeeded.
func ExecuteStartUpFile(frame *Frame, ed *Editor, name string) (*Frame, bool) {
	s := &execState{
		ed:           ed,
		command:      CmdFileExecute,
		rept:         LeadParamNone,
		count:        1,
		tparam:       &text.TPar{Len: len(name), Dlm: text.TpdExact, Str: text.NewStrFrom(name)},
		fromSpan:     true,
		oldFrame:     frame,
		currentFrame: frame,
	}
	s.executeFile(true)
	ShowMessage(s.cmdErr)
	return s.currentFrame, s.cmdSuccess
}

func execFileExecute(s *execState) {
	s.executeFile(false)
}

func (s *execState) executeFile(mayHaveNoCommands bool) {
	if s.currentFrame == s.ed.cmdFrame() {
		ShowMessage(MsgNotWhileEditingCmd)
		s.returned = true
		return
	}
	var request text.TPar
	if s.cmdErr = tparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr == nil {
		newTparam := request
		s.ed.cmdFrame().ReturnFrame = s.currentFrame
		s.currentFrame = s.ed.cmdFrame()
		// Zap frame COMMAND's current contents
		s.ed.cmdFrame().removeLines()
		if s.ed.Files().command(s.currentFrame, CmdFileExecute, LeadParamNone, 0, nil, &newTparam, false) {
			s.currentFrame = s.currentFrame.ReturnFrame
			// Recompile and execute frame COMMAND
			if span, ok := spans.find(s.ed.cmdFrame().Span.Name); ok {
				if mayHaveNoCommands && !span.hasCommands() {
					s.cmdSuccess = true
					return
				}
				var ok bool
				s.currentFrame, ok = codeCompile(s.currentFrame, s.ed.codeStore(), s.ed.cmdFrame().Span, true)
				if ok {
					s.currentFrame, s.cmdSuccess = codeInterpret(
						s.currentFrame,
						s.ed,
						s.rept,
						s.count,
						s.ed.cmdFrame().Span.Code,
						true,
					)
				}
			}
		} else {
			s.currentFrame = s.currentFrame.ReturnFrame
		}
	}
}

func execFileSettings(s *execState) {
	s.cmdErr = s.currentFrame.fileSettings(s.tparam)
	s.cmdSuccess = s.cmdErr == nil
}

func execFileTable(s *execState) {
	s.ed.Files().table()
	s.cmdSuccess = true
}

func execFrameEdit(s *execState) {
	var request text.TPar
	if s.cmdErr = tparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr == nil {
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
	if s.cmdErr = tparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr == nil {
		newName := request.Str.Slice(1, request.Len)
		s.cmdErr = frameKill(s.currentFrame, s.ed.codeStore(), newName)
		s.cmdSuccess = s.cmdErr == nil
	}
}

func execFrameParameters(s *execState) {
	s.cmdErr = s.currentFrame.parameter(s.tparam)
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
	kind := CmdTable.Attributes[s.command].TparInfo[1].Names
	if s.command == CmdSpanDefine && s.rept == LeadParamMinus {
		kind = spanToDelete
	}
	if s.cmdErr = tparGetNaming(s.currentFrame, s.tparam, s.command, &request, kind); s.cmdErr == nil {
		newName := request.Str.Slice(1, request.Len)
		switch s.command {
		case CmdSpanDefine:
			if s.rept == LeadParamMinus {
				if newSpan, ok := spans.find(newName); ok {
					s.cmdErr = spans.destroy(s.ed.codeStore(), newSpan)
					s.cmdSuccess = s.cmdErr == nil
				} else {
					s.cmdErr = MsgNoSuchSpan
				}
			} else {
				s.cmdErr = spans.create(s.ed.codeStore(), newName, s.theMark, s.currentFrame.Dot)
				s.cmdSuccess = s.cmdErr == nil
			}

		case CmdSpanJump:
			if newSpan, ok := spans.find(newName); ok {
				var newCol int
				var newLine *text.Line
				if s.rept == LeadParamMinus {
					newCol = newSpan.MarkOne.Col
					newLine = newSpan.MarkOne.Line
				} else {
					newCol = newSpan.MarkTwo.Col
					newLine = newSpan.MarkTwo.Line
				}
				if frameOf(newLine.Frame()) == s.currentFrame {
					s.currentFrame.Marks[text.MarkEquals] = text.MarkCreate(s.currentFrame.Dot.Line, s.currentFrame.Dot.Col, s.currentFrame.Marks[text.MarkEquals])
					s.currentFrame.Dot = text.MarkCreate(newLine, newCol, s.currentFrame.Dot)
					s.cmdSuccess = true
				} else {
					fr := frameOf(newLine.Frame())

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
				ShowMessage(MsgNoSuchSpan)
			}

		case CmdSpanCopy, CmdSpanTransfer:
			if newSpan, ok := spans.find(newName); ok {
				if s.command == CmdSpanTransfer {
					if s.cmdErr = checkEditable(frameOf(newSpan.MarkOne.Line.Frame())); s.cmdErr != nil {
						return
					}
				}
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
				ShowMessage(MsgNoSuchSpan)
			}

		case CmdSpanCompile, CmdSpanExecute, CmdSpanExecuteNoRecompile:
			if newSpan, ok := spans.find(newName); ok {
				if newSpan.Code == nil || s.command != CmdSpanExecuteNoRecompile {
					var ok bool
					s.currentFrame, ok = codeCompile(s.currentFrame, s.ed.codeStore(), newSpan, true)
					if !ok {
						s.returned = true
						return
					}
				}
				if s.command == CmdSpanCompile {
					s.cmdSuccess = true
				} else {
					s.currentFrame, s.cmdSuccess = codeInterpret(
						s.currentFrame,
						s.ed,
						s.rept,
						s.count,
						newSpan.Code,
						true,
					)
				}
			} else {
				ShowMessage(MsgNoSuchSpan)
			}
		}
	}
}

func execSpanIndex(s *execState) {
	s.cmdSuccess = spanIndex(&spans)
}

func execSpanAssign(s *execState) {
	var request, request2 text.TPar
	if s.cmdErr = tparGet2(s.currentFrame, s.tparam, s.command, &request, &request2); s.cmdErr != nil {
		s.returned = true
		return
	}
	if request.Len == 0 {
		s.returned = true
		return
	}
	newName := request.Str.Slice(1, request.Len)
	newSpan, found := spans.find(newName)
	if found {
		if s.cmdErr = checkEditable(frameOf(newSpan.MarkOne.Line.Frame())); s.cmdErr != nil {
			s.returned = true
			return
		}
		// Grunge the old one
		if newSpan == s.ed.oopsFrame().Span {
			if !text.Remove(s.ed.oopsFrame().Span.MarkOne, s.ed.oopsFrame().Span.MarkTwo) {
				s.returned = true
				return
			}
		} else {
			// Make sure oops_span is okay
			s.ed.oopsFrame().Span.MarkTwo = text.MarkCreate(s.ed.oopsFrame().LastLine(), 1, s.ed.oopsFrame().Span.MarkTwo)
			if s.ed.oopsFrame().Marks[text.MarkEquals], s.ed.oopsFrame().Dot, s.cmdErr = text.Move(
				false, // Don't copy, transfer
				1,     // One instance of
				newSpan.MarkOne,
				newSpan.MarkTwo,
				s.ed.oopsFrame().Span.MarkTwo,           // destination
				s.ed.oopsFrame().Marks[text.MarkEquals], // leave at start
				s.ed.oopsFrame().Dot,                    // leave at end
			); s.cmdErr != nil {
				s.returned = true
				return
			}
		}
	} else {
		// Create a span in frame "HEAP"
		s.ed.heapFrame().Span.MarkTwo = text.MarkCreate(s.ed.heapFrame().LastLine(), 1, s.ed.heapFrame().Span.MarkTwo)
		if s.cmdErr = spans.create(s.ed.codeStore(), newName, s.ed.heapFrame().Span.MarkTwo, s.ed.heapFrame().Span.MarkTwo); s.cmdErr != nil {
			s.returned = true
			return
		}
		if newSpan, found = spans.find(newName); !found {
			s.returned = true
			return
		}
	}
	// Now copy the tpar into the span
	if newSpan.MarkOne, s.cmdErr = text.InsertTpar(&request2, newSpan.MarkTwo, newSpan.MarkOne); s.cmdErr != nil {
		s.returned = true
		return
	}
	fr := frameOf(newSpan.MarkTwo.Line.Frame())
	fr.TextModified = true
	fr.Marks[text.MarkModified] = text.MarkCreate(newSpan.MarkTwo.Line, newSpan.MarkTwo.Col, fr.Marks[text.MarkModified])
	s.cmdSuccess = true
}
