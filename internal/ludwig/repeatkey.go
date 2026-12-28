// What the commands that go on working on Dot's line, while their key is
// pressed again, have in common.

package ludwig

import (
	"unicode"

	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// savedLine is the text of Dot's line, and Dot's column, before a command. An
// interrupt puts them back while the command waits for a key. A command run
// from a span waits for none, so it need not copy the line.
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

// removeInserted takes length characters inserted at column col out of Dot's
// line, which moves the marks after them back, and leaves Dot at col.
func removeInserted(frame *Frame, col, length int) {
	frame.Dot.Col = col
	end := text.MarkCreate(frame.Dot.Line, col+length, nil)
	text.Remove(frame.Dot, end)
	text.MarkDestroy(end)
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
