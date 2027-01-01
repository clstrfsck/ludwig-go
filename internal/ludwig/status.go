// Showing the status of a frame on request (ES).

package ludwig

import (
	"fmt"
	"strings"

	"ludwig-go/internal/files"
	"ludwig-go/internal/terminal"
)

// minStatusNameWidth is the fewest columns ES cuts a file's name to, even if
// the message then takes a second row.
const minStatusNameWidth = 10

func execFrameStatus(s *execState) {
	width := maxInt
	if terminal.LudwigMode == terminal.LudwigScreen {
		width = terminal.TerminalInfo.Width - 1
	}
	showMessageText(frameStatus(s.currentFrame, width))
	s.cmdSuccess = true
}

// frameStatus describes frame's file, Dot, whether it has unsaved edits, the
// keyboard mode, and whether what is typed is being recorded, cutting the start
// of a long file name to fit in width columns.
func frameStatus(frame *Frame, width int) string {
	state := "unmodified"
	if refusesEdits(frame) {
		state = "read-only"
	} else if hasUnsavedEdits(frame) {
		state = "modified"
	}
	rest := fmt.Sprintf(": line %d, column %d, %s, %s",
		frame.Dot.Line.Number(), frame.Dot.Col, state, strings.ToLower(keyboardModeNames[editMode]))
	if recorder != nil {
		rest += ", recording"
	}

	f := frame.editedFileObj()
	if f == nil {
		return fmt.Sprintf("Frame %s, no file%s", frame.Span.Name, rest)
	}
	room := max(width-terminal.StringWidth(rest), minStatusNameWidth)
	name := files.DisplayPath(f.Filename)
	if terminal.StringWidth(name) > room {
		const cut = "..."
		name = cut + terminal.LastCells(name, room-len(cut))
	}
	return name + rest
}
