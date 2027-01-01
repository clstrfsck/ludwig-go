// Saying where a command procedure that failed stopped.

package ludwig

import (
	"fmt"

	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// maxCommandShown is the most columns of a command that are shown in a message.
const maxCommandShown = 40

// sourceCommand is where in the text of a procedure a command was compiled from,
// and as much of its text as is shown. It is kept with the code because EN can
// run the code after the text has been changed or deleted.
type sourceCommand struct {
	line int // counted from 1 at the start of the span
	text string
}

// stoppedProcedure is a procedure that failed, and the command it failed at.
type stoppedProcedure struct {
	name string
	at   sourceCommand
}

func (s *stoppedProcedure) message() text.Error {
	return text.Error(fmt.Sprintf("Stopped at line %d of %s: %s", s.at.line, s.name, s.at.text))
}

// shownCommand returns the text between two points of a span to show as a
// command, which is at most one line of it.
func shownCommand(from, to text.Mark) string {
	const more = "..."
	end, cut := to.Col, ""
	if to.Line != from.Line {
		end, cut = from.Line.Used+1, more
	}
	whole := from.Line.Str.Slice(from.Col, end-from.Col)
	if shown := terminal.FirstCells(whole, maxCommandShown); shown != whole {
		return shown + more
	}
	return whole + cut
}

// runProcedure runs the compiled code of span as the command's procedure, and
// notes where it stopped if it fails.
func (s *execState) runProcedure(span *Span) {
	name := span.Name
	var at sourceCommand
	s.currentFrame, s.cmdSuccess, at = codeInterpret(s.currentFrame, s.ed, s.rept, s.count, span.Code, true)
	if !s.cmdSuccess || ExitAbort {
		s.ed.stopped = &stoppedProcedure{name, at}
	}
}

// reportStopped shows where the procedure that the last commands typed ran
// stopped, if that is why they failed. An interrupt needs no explaining.
func (ed *Editor) reportStopped(frame *Frame) {
	if ed.stopped == nil || terminal.Interrupted() {
		return
	}
	showAfterMoving(frame, ed.stopped.message())
}

// showAfterMoving shows err once the window is where Dot is in frame, the
// current one, as moving the window with a message on the screen asks for RETURN
// first.
func showAfterMoving(frame *Frame, err error) {
	if terminal.LudwigMode == terminal.LudwigScreen && Screen.MsgRow > terminal.TerminalInfo.Height {
		Screen.Fixup(frame)
	}
	ShowMessage(err)
}
