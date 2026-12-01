/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         EXEC_MISC
//
// Description:  Commands for the user interface, the system and the editor itself.

package ludwig

import (
	"ludwig-go/internal/files"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

func execDump(s *execState) {
	// TODO: Implement this in a sensible way for golang
	s.cmdSuccess = false
}

func execStringCommand(s *execState) {
	if s.currentFrame == s.ed.Cmd() {
		Screen.Message(MsgNotWhileEditingCmd)
		s.returned = true
		return
	}
	if s.command == CmdExecuteString {
		var request text.TPar
		if s.cmdErr = TparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr != nil {
			s.returned = true
			return
		}

		s.ed.Cmd().ReturnFrame = s.currentFrame
		s.currentFrame = s.ed.Cmd()

		// Zap frame COMMAND's current contents
		firstLine := s.ed.Cmd().FirstGroup.FirstLine
		lastLine := s.ed.Cmd().LastGroup.LastLine.Prev()
		if lastLine != nil {
			text.MarksSqueeze(firstLine, 1, lastLine.Next(), 1)
			text.LinesExtract(firstLine, lastLine)
		}

		// Insert the new tpar into frame COMMAND
		if s.ed.Cmd().Marks[text.MarkEquals], s.cmdErr = text.InsertTpar(&request, s.ed.Cmd().Dot, s.ed.Cmd().Marks[text.MarkEquals]); s.cmdErr != nil {
			s.returned = true
			return
		}

		s.currentFrame = s.currentFrame.ReturnFrame
	}

	// Recompile and execute frame COMMAND
	if _, ok := Spans.Find(s.ed.Cmd().Span.Name); ok {
		var ok bool
		s.currentFrame, ok = CodeCompile(s.currentFrame, s.ed.Compiler(), s.ed.Cmd().Span, true)
		if !ok {
			s.returned = true
			return
		}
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

func execHelp(s *execState) {
	if terminal.LudwigMode == terminal.LudwigBatch {
		Screen.Message(MsgInteractiveModeOnly)
		s.returned = true
		return
	}
	var request text.TPar
	if s.cmdErr = TparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr == nil {
		HelpHelp(string(request.Str.Slice(1, request.Len)))
		s.cmdSuccess = true // Never fails
	}
}

func execNoop(*execState) {}

func execCommand(s *execState) {
	if s.rept == LeadParamMinus {
		if EditMode != ModeCommand {
			PreviousMode = EditMode
			EditMode = ModeCommand
		} else {
			s.returned = true
			return
		}
	} else {
		if EditMode == ModeCommand {
			EditMode = PreviousMode
		} else {
			if terminal.LudwigMode != terminal.LudwigScreen {
				Screen.Message(MsgScreenModeOnly)
				s.returned = true
				return
			}
			if s.cmdErr = UserCommandIntroducer(s.currentFrame); s.cmdErr != nil {
				s.returned = true
				return
			}
		}
	}
	s.cmdSuccess = true
}

func execOpSysCommand(s *execState) {
	var request text.TPar
	if s.cmdErr = TparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr == nil {
		var firstLine, lastLine *text.Line
		var ok bool
		if firstLine, lastLine, _, ok = files.Command(&request); !ok {
			s.returned = true
			return
		}
		if firstLine != nil {
			text.LinesInject(firstLine, lastLine, s.currentFrame.Dot.Line)
			s.currentFrame.Marks[text.MarkEquals] = text.MarkCreate(firstLine, 1, s.currentFrame.Marks[text.MarkEquals])
			s.currentFrame.TextModified = true
			s.currentFrame.Marks[text.MarkModified] = text.MarkCreate(lastLine.Next(), 1, s.currentFrame.Marks[text.MarkModified])
			s.currentFrame.Dot = text.MarkCreate(lastLine.Next(), 1, s.currentFrame.Dot)
			s.cmdSuccess = true
		}
	}
}

func execQuit(s *execState) {
	s.currentFrame, s.cmdSuccess = QuitCommand(s.currentFrame, s.ed.Files())
}

func execUserCommandIntroducer(s *execState) {
	if terminal.LudwigMode != terminal.LudwigScreen {
		Screen.Message(MsgScreenModeOnly)
		s.returned = true
		return
	}
	s.cmdErr = UserCommandIntroducer(s.currentFrame)
	s.cmdSuccess = s.cmdErr == nil
}

func execUserKey(s *execState) {
	if terminal.LudwigMode != terminal.LudwigScreen {
		Screen.Message(MsgScreenModeOnly)
		s.returned = true
		return
	}
	var request, request2 text.TPar
	if s.cmdErr = TparGet2(s.currentFrame, s.tparam, s.command, &request, &request2); s.cmdErr == nil {
		if request.Len == 0 {
			s.cmdSuccess = false
		} else {
			s.currentFrame, s.cmdErr = UserKey(s.currentFrame, s.ed.Compiler(), s.ed.Heap(), &request, &request2)
			s.cmdSuccess = s.cmdErr == nil
		}
	}
}

func execUserParent(s *execState) {
	if terminal.LudwigMode == terminal.LudwigBatch {
		Screen.Message(MsgInteractiveModeOnly)
		s.returned = true
		return
	}
	s.cmdSuccess = UserParent()
}

func execUserSubprocess(s *execState) {
	if terminal.LudwigMode == terminal.LudwigBatch {
		Screen.Message(MsgInteractiveModeOnly)
		s.returned = true
		return
	}
	s.cmdSuccess = UserSubprocess()
}

func execUserUndo(s *execState) {
	s.cmdErr = UserUndo()
	s.cmdSuccess = s.cmdErr == nil
}

func execValidate(s *execState) {
	s.cmdErr = ValidateCommand(s.currentFrame, s.ed)
	s.cmdSuccess = s.cmdErr == nil
}

func execBlockCommand(s *execState) {
	Screen.Message(MsgNotImplemented)
}
