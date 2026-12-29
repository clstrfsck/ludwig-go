// What the commands that go on working on Dot's line, while their key is
// pressed again, have in common.

package ludwig

import (
	"unicode"

	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// savedLine is the text of Dot's line, the tabs kept from its end, and the
// columns of the marks on it, Dot included, before a command. An interrupt puts
// them back while the command waits for a key. A command run from a span waits
// for none, so it need not save the line.
type savedLine struct {
	str  *text.Str
	kept text.KeptTabs
	cols map[*text.Mark]int
}

func saveDotLine(frame *Frame) *savedLine {
	line := frame.Dot.Line
	cols := make(map[*text.Mark]int)
	for _, mark := range line.Marks() {
		cols[mark] = mark.Col
	}
	return &savedLine{text.NewStrCopy(&line.Str, 1, line.Used, line.Used), text.SaveKeptTabs(), cols}
}

// restore puts the text and marks back.
func (s *savedLine) restore(frame *Frame) {
	line := frame.Dot.Line
	length := max(s.str.Len(), line.Used)
	frame.Dot.Col = 1
	text.Overtype(true, 1, text.NewStrCopy(s.str, 1, s.str.Len(), length), length, frame.Dot)
	for _, mark := range line.Marks() {
		if col, ok := s.cols[mark]; ok {
			mark.Col = col
		}
	}
	s.kept.Restore()
}

// removeInserted takes length characters inserted at column col out of Dot's
// line, which moves the marks after them back, and leaves Dot at col.
func removeInserted(frame *Frame, col, length int) {
	frame.Dot.Col = col
	end := text.MarkCreate(frame.Dot.Line, col+length, nil)
	text.Remove(frame.Dot, end)
	text.MarkDestroy(end)
}

// nextCharCommand fits the tabs that a character command moved, and shows
// what it did, or beeps if it was not valid, then waits for a key. It returns
// the key and its command, which is CmdNoop for a key that types a character.
// ok is false after an interrupt.
func nextCharCommand(frame *Frame, valid bool) (key int, cmd Commands, ok bool) {
	if valid {
		text.FitTabs()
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
