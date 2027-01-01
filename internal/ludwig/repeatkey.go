// What the commands that go on working on Dot's line, while their key is
// pressed again, have in common.

package ludwig

import (
	"unicode"

	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// savedLine is the text of Dot's line, and the columns of the marks on it, Dot
// included, before a command. They are put back if the command is abandoned,
// which matters most while it waits for a key. A command run from a span waits
// for none, so all but charcmdInsert then leave out saving the line.
type savedLine struct {
	str  *text.Str
	cols map[*text.Mark]int
}

func saveDotLine(frame *Frame) *savedLine {
	line := frame.Dot.Line
	cols := make(map[*text.Mark]int)
	for _, mark := range line.Marks() {
		cols[mark] = mark.Col
	}
	return &savedLine{text.NewStrCopy(&line.Str, 1, line.Used, line.Used), cols}
}

// abandoned reports whether an interrupt has asked for what the command has done
// to be undone. The interrupt of a windup only ends the command, and leaves what
// it has done to be saved.
func abandoned() bool {
	return terminal.Interrupted() && !terminal.WindingUp()
}

// restore puts the text and marks back.
func (s *savedLine) restore(frame *Frame) {
	line := frame.Dot.Line
	length := s.str.Len()
	frame.Dot.Col = length + 1
	text.DeleteChars(frame.Dot, line.Used-length)
	frame.Dot.Col = 1
	text.Overtype(true, 1, s.str, length, frame.Dot)
	if line.ScrRowNr() != 0 {
		Screen.drawLine(line)
	}
	for _, mark := range line.Marks() {
		if col, ok := s.cols[mark]; ok {
			mark.Col = col
		}
	}
}

// restoreIfAbandoned puts the text and marks back if the command is abandoned,
// and reports whether it was.
func (s *savedLine) restoreIfAbandoned(frame *Frame) bool {
	if !abandoned() {
		return false
	}
	s.restore(frame)
	recorder.rolledBack()
	return true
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
