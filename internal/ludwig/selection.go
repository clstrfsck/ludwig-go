// The selection a drag of the mouse makes.

package ludwig

import (
	"unicode"

	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// startSelection sets the Equals mark and Dot to column col of line, and
// shows the text between them, none as yet, as selected until hideSelection.
func (ss *ScreenState) startSelection(frame *Frame, line *text.Line, col int) {
	ss.hideSelection()
	frame.Marks[text.MarkEquals] = text.MarkCreate(line, col, frame.Marks[text.MarkEquals])
	frame.Dot = text.MarkCreate(line, col, frame.Dot)
	ss.selectionFrame = frame
}

// extendSelection moves Dot to column col of line, leaving the other end of
// the selection where it is.
func (ss *ScreenState) extendSelection(frame *Frame, line *text.Line, col int) {
	first, last := frame.Dot.Line, line
	if first.Number() > last.Number() {
		first, last = last, first
	}
	frame.Dot = text.MarkCreate(line, col, frame.Dot)
	ss.redrawShown(first, last)
}

// hideSelection stops showing the selection, and leaves Dot and the Equals
// mark at its ends. Whatever is to move either of them, or edit the text,
// must hide it first.
func (ss *ScreenState) hideSelection() {
	frame := ss.selectionFrame
	if frame == nil {
		return
	}
	ss.selectionFrame = nil
	if ss.Frame == frame && frame.Marks[text.MarkEquals] != nil {
		first, last := inOrder(frame.Dot, frame.Marks[text.MarkEquals])
		ss.redrawShown(first.Line, last.Line)
	}
}

// hasSelection reports whether frame shows a selection that has something in
// it.
func (ss *ScreenState) hasSelection(frame *Frame) bool {
	equals := frame.Marks[text.MarkEquals]
	return ss.selectionFrame == frame && equals != nil &&
		(equals.Line != frame.Dot.Line || equals.Col != frame.Dot.Col)
}

// actsOnSelection reports whether key, pressed in frame, copies or cuts the
// selection, or is to delete it: a key bound to delete a character, if there
// is a selection. A character is not, even where it is a command.
func actsOnSelection(frame *Frame, key int) bool {
	if key == terminal.CopyKey || key == terminal.CutKey {
		return true
	}
	if unicode.IsPrint(rune(key)) || key == CommandIntroducer || frame.ownKey(key) != nil || !Screen.hasSelection(frame) {
		return false
	}
	command := CmdTable.binding(key).Command
	return command == CmdRubout || command == CmdDeleteChar
}

// selectionCommand does what key, for which actsOnSelection holds, does.
func selectionCommand(frame *Frame, ed *Editor, key int) (*Frame, bool) {
	if !Screen.hasSelection(frame) {
		ShowMessage(MsgNothingSelected)
		return frame, false
	}
	if key == terminal.CopyKey || key == terminal.CutKey {
		if key == terminal.CutKey && refusesEdits(frame) {
			ShowMessage(readOnlyError(frame))
			return frame, false
		}
		if err := copySelection(frame); err != nil {
			ShowMessage(err)
			return frame, false
		}
		if key == terminal.CopyKey {
			return frame, true
		}
	}
	return deleteSelection(frame, ed)
}

// copySelection copies the selection, which there must be, to the clipboard.
func copySelection(frame *Frame) error {
	copied := textBetween(frame.Dot, frame.Marks[text.MarkEquals])
	if copied == "" {
		return MsgNothingToCopy
	}
	terminal.SetClipboard(copied)
	return nil
}

// deleteSelection deletes the selection as =D does, which keeps its text in
// frame OOPS.
func deleteSelection(frame *Frame, ed *Editor) (*Frame, bool) {
	return ed.Execute(frame, CmdDeleteChar, LeadParamMarker, text.MarkEquals, nil, false)
}

// pasteCommand inserts the paste that GetKey last returned, in place of the
// selection if there is one.
func pasteCommand(frame *Frame, ed *Editor) (*Frame, bool) {
	if Screen.hasSelection(frame) && terminal.Pasted().Text != "" {
		var ok bool
		if frame, ok = deleteSelection(frame, ed); !ok {
			return frame, false
		}
	}
	Screen.hideSelection()
	err := insertPaste(frame)
	ShowMessage(err)
	return frame, err == nil
}

// redrawShown draws again the lines from first to last that are on the screen.
func (ss *ScreenState) redrawShown(first, last *text.Line) {
	if ss.Frame == nil || ss.TopLine == nil {
		return
	}
	firstNr, lastNr := first.Number(), last.Number()
	for line := range text.LinesBetween(ss.TopLine, ss.BotLine) {
		if nr := line.Number(); nr >= firstNr && nr <= lastNr && ss.isShown(line) {
			ss.drawLine(line)
		}
	}
}

// drawSelection draws what is selected of line over its place, which drawLine
// has just drawn. A line whose end is selected has a blank marked after its
// text, so that an empty line is seen to be selected.
func (ss *ScreenState) drawSelection(line *text.Line) {
	frame := ss.selectionFrame
	if frame == nil || frame != ss.Frame || frame.Marks[text.MarkEquals] == nil {
		return
	}
	from, to := inOrder(frame.Dot, frame.Marks[text.MarkEquals])
	nr, fromNr, toNr := line.Number(), from.Line.Number(), to.Line.Number()
	if nr < fromNr || nr > toNr {
		return
	}
	first, last := 1, line.Used
	if nr == fromNr {
		first = from.Col
	}
	if nr == toNr {
		last = to.Col - 1
	}
	ss.drawMarked(line, first, last, false)
	if end := line.Used + 1; nr < toNr && onScreen(line, frame.ScrOffset, textWidth(frame), end) {
		terminal.MoveCurs(gutterWidth(frame)+cellOf(line, frame.ScrOffset, end), line.ScrRowNr())
		setMarkedStyle(0, false)
		terminal.DisplayStr(" ", false)
		terminal.Normal()
		terminal.SetStyle(0)
	}
}

// inOrder returns a and b, whichever comes first in their frame first.
func inOrder(a, b *text.Mark) (first, last *text.Mark) {
	aNr, bNr := a.Line.Number(), b.Line.Number()
	if aNr > bNr || (aNr == bNr && a.Col > b.Col) {
		return b, a
	}
	return a, b
}

// dragCommand acts on a drag of the mouse in frame, which the screen shows. A
// drag that starts outside the window, or whose selection something has hidden
// since, selects nothing. One held at the top or bottom of the window goes on
// to the next line off it, which scrolls the window.
func dragCommand(frame *Frame, ev terminal.Mouse) {
	if ev.Drag == terminal.DragStart {
		Screen.hideSelection()
		if _, _, inWindow := Screen.textAt(ev.X, ev.Y); !inWindow {
			return
		}
	} else if Screen.selectionFrame != frame {
		return
	}
	line, col := Screen.nearestTextAt(ev.X, ev.Y)
	if ev.Drag == terminal.DragHold {
		if next := Screen.lineBeyond(ev.Y); next != nil {
			line, col = next, min(Screen.colAt(next, ev.X), next.Used+1)
		}
	}
	switch {
	case line == nil:
	case ev.Drag == terminal.DragStart:
		Screen.startSelection(frame, line, col)
	default:
		Screen.extendSelection(frame, line, col)
	}
}

// lineBeyond returns the line of text just above the window if row y is its
// top row or above it, or just below if y is its bottom row or below it, or
// nil.
func (ss *ScreenState) lineBeyond(y int) *text.Line {
	switch {
	case y <= ss.TopLine.ScrRowNr():
		return ss.TopLine.Prev()
	case y >= ss.BotLine.ScrRowNr():
		if line := ss.BotLine.Next(); line != nil && line.Next() != nil {
			return line
		}
	}
	return nil
}

// nearestTextAt returns the line and column nearest the 1-based screen cell
// (x, y) that have text or are just past the end of a line's. It gives no line
// if the frame has none, or messages cover the window.
func (ss *ScreenState) nearestTextAt(x, y int) (*text.Line, int) {
	if ss.Frame == nil || ss.TopLine == nil {
		return nil, 0
	}
	x = min(max(x, 1), ss.Frame.ScrWidth)
	y = min(max(y, ss.TopLine.ScrRowNr()), ss.BotLine.ScrRowNr(), ss.MsgRow-1)
	line, col, inWindow := ss.textAt(x, y)
	if !inWindow {
		return nil, 0
	}
	if line != nil {
		return line, min(col, line.Used+1)
	}
	if line = ss.Frame.LastLine().Prev(); line == nil {
		return nil, 0
	}
	return line, line.Used + 1
}
