// Commands for the user interface, the system and the editor itself.

package ludwig

import (
	"ludwig-go/internal/files"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// execDump fails. The original's dump of the screen's line bookkeeping was
// only built into its debugging versions.
func execDump(s *execState) {
	s.cmdErr = MsgNotImplemented
}

func execStringCommand(s *execState) {
	if s.currentFrame == s.ed.cmdFrame() {
		ShowMessage(MsgNotWhileEditingCmd)
		recorder.refusedHere()
		s.returned = true
		return
	}
	if s.command == CmdExecuteString {
		var request text.TPar
		if s.cmdErr = tparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr != nil {
			s.returned = true
			return
		}

		s.ed.cmdFrame().ReturnFrame = s.currentFrame
		s.currentFrame = s.ed.cmdFrame()

		// Zap frame COMMAND's current contents
		s.ed.cmdFrame().removeLines()

		// Insert the new tpar into frame COMMAND
		if s.ed.cmdFrame().Marks[text.MarkEquals], s.cmdErr = text.InsertTpar(&request, s.ed.cmdFrame().Dot, s.ed.cmdFrame().Marks[text.MarkEquals]); s.cmdErr != nil {
			s.returned = true
			return
		}

		s.currentFrame = s.currentFrame.ReturnFrame
	}

	// Recompile and execute frame COMMAND
	if _, ok := spans.find(s.ed.cmdFrame().Span.Name); ok {
		var ok bool
		s.currentFrame, ok = codeCompile(s.currentFrame, s.ed.codeStore(), s.ed.cmdFrame().Span, true)
		if !ok {
			s.returned = true
			return
		}
		s.runProcedure(s.ed.cmdFrame().Span)
	}
}

func execHelp(s *execState) {
	if terminal.LudwigMode == terminal.LudwigBatch {
		ShowMessage(MsgInteractiveModeOnly)
		s.returned = true
		return
	}
	var request text.TPar
	if s.cmdErr = tparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr == nil {
		helpHelp(string(request.Str.Slice(1, request.Len)))
		s.cmdSuccess = true // Never fails
	}
}

func execNoop(*execState) {}

func execCommand(s *execState) {
	if s.rept == LeadParamMinus {
		if editMode != modeCommand {
			previousMode = editMode
			editMode = modeCommand
			recorder.modeSet(anyMode, true)
		} else {
			s.returned = true
			return
		}
	} else {
		if editMode == modeCommand {
			editMode = previousMode
			recorder.modeSet(anyMode, false)
		} else {
			if terminal.LudwigMode != terminal.LudwigScreen {
				ShowMessage(MsgScreenModeOnly)
				s.returned = true
				return
			}
			if s.cmdErr = userCommandIntroducer(s.currentFrame); s.cmdErr != nil {
				s.returned = true
				return
			}
			recorder.typedText(s.currentFrame, 1)
			recorder.equalsLeft()
		}
	}
	s.cmdSuccess = true
}

func execOpSysCommand(s *execState) {
	var request text.TPar
	if s.cmdErr = tparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr == nil {
		lines, ok := files.Command(&request)
		if !ok {
			s.returned = true
			return
		}
		if len(lines) > 0 {
			firstLine, lastLine := lines[0], lines[len(lines)-1]
			text.LinesInject(lines, s.currentFrame.Dot.Line)
			s.currentFrame.Marks[text.MarkEquals] = text.MarkCreate(firstLine, 1, s.currentFrame.Marks[text.MarkEquals])
			s.currentFrame.ModifiedAt(lastLine.Next(), 1)
			s.currentFrame.Dot = text.MarkCreate(lastLine.Next(), 1, s.currentFrame.Dot)
			s.cmdSuccess = true
		}
	}
}

func execQuit(s *execState) {
	s.currentFrame, s.cmdSuccess = quitCommand(s.currentFrame, s.ed.Files())
}

func execUserCommandIntroducer(s *execState) {
	if terminal.LudwigMode != terminal.LudwigScreen {
		ShowMessage(MsgScreenModeOnly)
		s.returned = true
		return
	}
	s.cmdErr = userCommandIntroducer(s.currentFrame)
	s.cmdSuccess = s.cmdErr == nil
	if s.cmdSuccess {
		recorder.typedText(s.currentFrame, 1)
	}
}

func execUserTrimBlanks(s *execState) {
	frame := s.currentFrame
	first, last, ok := computeLineRange(frame, s.rept, s.count, s.theMark)
	if !ok {
		return
	}
	s.cmdSuccess = true
	if first == nil {
		return
	}
	for line := range text.LinesBetween(first, last) {
		if terminal.Interrupted() {
			s.cmdSuccess = false
			return
		}
		if line.TrimBlanks() {
			frame.ModifiedAt(line, line.Used+1)
		}
	}
}

func execUserInsertTab(s *execState) {
	frame := s.currentFrame
	if !text.InsertTabs(s.count, frame.Dot) {
		s.cmdErr = text.MsgNoRoomOnLine
		return
	}
	s.cmdSuccess = true
	if s.count > 0 {
		frame.ModifiedAtDot()
	}
}

func execUserKey(s *execState) {
	if terminal.LudwigMode != terminal.LudwigScreen {
		ShowMessage(MsgScreenModeOnly)
		s.returned = true
		return
	}
	var request, request2 text.TPar
	if s.cmdErr = tparGet2(s.currentFrame, s.tparam, s.command, &request, &request2); s.cmdErr == nil {
		if request.Len == 0 {
			s.cmdSuccess = false
		} else {
			s.currentFrame, s.cmdErr = userKey(s.currentFrame, s.ed.codeStore(), s.ed.heapFrame(), &request, &request2)
			s.cmdSuccess = s.cmdErr == nil
		}
	}
}

func execUserParent(s *execState) {
	if terminal.LudwigMode == terminal.LudwigBatch {
		ShowMessage(MsgInteractiveModeOnly)
		s.returned = true
		return
	}
	s.cmdSuccess = userParent()
}

func execUserSubprocess(s *execState) {
	if terminal.LudwigMode == terminal.LudwigBatch {
		ShowMessage(MsgInteractiveModeOnly)
		s.returned = true
		return
	}
	s.cmdSuccess = userSubprocess()
}

func execUserUndo(s *execState) {
	history := s.currentFrame.History
	before := history.Steps()
	s.cmdSuccess = userUndo(s.currentFrame, s.rept, s.count)
	recorder.undid(s.currentFrame, before-history.Steps())
}

func execValidate(s *execState) {
	s.cmdErr = validateCommand(s.currentFrame, s.ed)
	s.cmdSuccess = s.cmdErr == nil
}

func execBlockCommand(*execState) {
	ShowMessage(MsgNotImplemented)
}
