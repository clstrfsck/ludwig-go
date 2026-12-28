// What the commands that go on working on Dot's line, while their key is
// pressed again, have in common.

package ludwig

import (
	"unicode"

	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// savedLine is the text of Dot's line, and Dot's column, before a command.
type savedLine struct {
	str *text.Str
	col int
}

func saveDotLine(frame *Frame) *savedLine {
	used := frame.Dot.Line.Used
	return &savedLine{text.NewStrCopy(&frame.Dot.Line.Str, 1, used, used), frame.Dot.Col}
}

// restore puts the text and Dot back. It leaves other marks where they are.
func (s *savedLine) restore(frame *Frame) {
	length := max(s.str.Len(), frame.Dot.Line.Used)
	frame.Dot.Col = 1
	text.Overtype(true, 1, text.NewStrCopy(s.str, 1, s.str.Len(), length), length, frame.Dot)
	frame.Dot.Col = s.col
}

// undoOnInterrupt returns a function for a command to call when it ends, which
// puts Dot's line back if there has been an interrupt, and reports whether it
// did. From a span a command does its work once and waits for no key, so there
// an interrupt is left to the caller, and the line need not be copied.
func undoOnInterrupt(frame *Frame, fromSpan bool) func() bool {
	if fromSpan {
		return func() bool { return false }
	}
	saved := saveDotLine(frame)
	return func() bool {
		if !terminal.Interrupted() {
			return false
		}
		saved.restore(frame)
		return true
	}
}

// nextCharCommand shows what a character command did, or beeps if it was not
// valid, then waits for a key. It returns the key and its command, which is
// CmdNoop for a key that types a character. ok is false after an interrupt.
func nextCharCommand(frame *Frame, valid bool) (key int, cmd Commands, ok bool) {
	if valid {
		Screen.Fixup(frame)
	} else {
		terminal.Beep()
	}
	key = terminal.GetKey()
	if terminal.Interrupted() {
		return key, CmdNoop, false
	}
	if unicode.IsPrint(rune(key)) {
		return key, CmdNoop, true
	}
	return key, CmdTable.binding(key).Command, true
}
