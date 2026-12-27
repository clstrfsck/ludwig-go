// Showing the status of a frame on request (ES).

package ludwig

import (
	"fmt"
	"unicode/utf8"

	"ludwig-go/internal/terminal"
)

const (
	// minStatusNameWidth is the fewest columns ES cuts a file's name to, even
	// if the message then takes a second row.
	minStatusNameWidth = 10

	cutMark = "..."
)

var statusModeNames = map[keyboardMode]string{
	modeOvertype: "overtype",
	modeInsert:   "insert",
	modeCommand:  "command",
}

func execFrameStatus(s *execState) {
	width := maxInt
	if terminal.LudwigMode == terminal.LudwigScreen {
		width = terminal.TerminalInfo.Width - 1
	}
	showMessageText(frameStatus(s.currentFrame, width))
	s.cmdSuccess = true
}

// frameStatus describes frame's file, Dot, whether it has unsaved edits, and
// the keyboard mode, cutting the start of a long file name to fit in width
// columns.
func frameStatus(frame *Frame, width int) string {
	state := "unmodified"
	if refusesEdits(frame) {
		state = "read-only"
	} else if hasUnsavedEdits(frame) {
		state = "modified"
	}
	rest := fmt.Sprintf(": line %d, column %d, %s, %s",
		frame.Dot.Line.Number(), frame.Dot.Col, state, statusModeNames[editMode])

	f := editedFileObj(frame)
	if f == nil {
		return fmt.Sprintf("Frame %s, no file%s", frame.Span.Name, rest)
	}
	room := max(width-terminal.StringWidth(rest), minStatusNameWidth)
	return cutStart(f.Filename, room) + rest
}

// cutStart returns name, or if it is wider than width columns, as much of its
// end as fits after a mark that it was cut.
func cutStart(name string, width int) string {
	if terminal.StringWidth(name) <= width {
		return name
	}
	room := width - len(cutMark)
	start := len(name)
	for i := len(name); i > 0; {
		r, size := utf8.DecodeLastRuneInString(name[:i])
		i -= size
		cells := terminal.CharWidth(r)
		if cells > room {
			break
		}
		room -= cells
		// A combining mark is kept only with the character it is drawn over.
		if cells > 0 {
			start = i
		}
	}
	return cutMark + name[start:]
}
