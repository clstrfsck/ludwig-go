// Clicks, drags and the wheel, which arrive as the MOUSE key.

package ludwig

import (
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// wheelLines is how many lines a step of the wheel scrolls. One line at a
// time is the easiest to follow, and a trackpad sends many steps for one
// swipe, so more would race through the text.
const wheelLines = 1

// mouseReporting is whether the terminal reports the mouse, which EP P sets
// for the whole editor rather than a frame, as the terminal has one setting.
var mouseReporting bool

// SetMouseReporting turns the reporting of the mouse on or off.
// The terminal is told at once in screen mode, the only mode with a mouse.
func SetMouseReporting(on bool) {
	mouseReporting = on
	if terminal.LudwigMode == terminal.LudwigScreen {
		terminal.SetMouse(on)
	}
}

func execMouse(s *execState) {
	s.cmdErr = mouseCommand(s.currentFrame, terminal.MouseEvent())
	s.cmdSuccess = s.cmdErr == nil
}

// mouseCommand acts on a mouse event in frame, if the screen shows it. A
// click moves Dot to the text clicked, setting the Equals mark to where Dot
// was, as a jump does; on or below the null line it beeps and leaves Dot
// alone, and outside the window it does nothing. A step of the wheel
// scrolls the window, leaving Dot where it is unless it would leave the
// screen or come within its margins, which would scroll the window back to
// it, when it moves, in the same column, to the nearest line that does
// not, and no selection is shown any more. A drag selects text, as
// dragCommand does. A click of the secondary button copies or pastes, as
// secondaryClick does.
func mouseCommand(frame *Frame, ev terminal.Mouse) error {
	if terminal.LudwigMode != terminal.LudwigScreen || frame != Screen.Frame {
		return nil
	}
	if ev.Secondary {
		return secondaryClick(frame, ev)
	}
	if ev.Drag != terminal.NoDrag {
		dragCommand(frame, ev)
		return nil
	}
	if ev.Wheel != 0 {
		Screen.scroll(ev.Wheel*wheelLines, true)
		if !Screen.keepsDotOn(frame, frame.Dot.Line) {
			Screen.hideSelection()
			if line := Screen.nearestLineForDot(frame, ev.Wheel > 0); line != nil {
				frame.Dot = text.MarkCreate(line, frame.Dot.Col, frame.Dot)
			}
		}
		return nil
	}
	line, col, inWindow := Screen.textAt(ev.X, ev.Y)
	switch {
	case !inWindow:
	case line == nil:
		terminal.Beep()
	default:
		Screen.hideSelection()
		frame.Marks[text.MarkEquals] = text.MarkCreate(frame.Dot.Line, frame.Dot.Col, frame.Marks[text.MarkEquals])
		frame.Dot = text.MarkCreate(line, col, frame.Dot)
	}
	return nil
}

// secondaryClick copies the selection to the clipboard and stops showing it.
// If there is none, it pastes the clipboard at the cell clicked, or on a new
// line at the end of the frame if that is below its text. Dot is left after the
// paste and the Equals mark where Dot was, as by a click.
func secondaryClick(frame *Frame, ev terminal.Mouse) error {
	if Screen.hasSelection(frame) {
		if err := copySelection(frame); err != nil {
			return err
		}
		Screen.hideSelection()
		return nil
	}
	line, col, inWindow := Screen.textAt(ev.X, ev.Y)
	if !inWindow {
		return nil
	}
	if line == nil {
		line, col = frame.LastLine(), 1
	}
	if err := checkEditable(frame); err != nil {
		return err
	}
	copied, ok := terminal.Clipboard()
	if !ok {
		return MsgNothingToPaste
	}
	Screen.hideSearch()
	Screen.hideSelection()
	// The paste sets the Equals mark itself, and may move the text Dot was in.
	from := text.MarkCreate(frame.Dot.Line, frame.Dot.Col, nil)
	defer text.MarkDestroy(from)
	frame.Dot = text.MarkCreate(line, col, frame.Dot)
	err := insertPasted(frame, terminal.Paste{Text: copied})
	frame.Marks[text.MarkEquals] = text.MarkCreate(from.Line, from.Col, frame.Marks[text.MarkEquals])
	return err
}

// nearestLineForDot returns the line nearest the top of the window, or the
// bottom if fromTop is false, on which Dot can be without the window moving,
// or nil if there is none.
func (ss *ScreenState) nearestLineForDot(frame *Frame, fromTop bool) *text.Line {
	line, last, step := ss.TopLine, ss.BotLine, (*text.Line).Next
	if !fromTop {
		line, last, step = ss.BotLine, ss.TopLine, (*text.Line).Prev
	}
	for ; line != nil; line = step(line) {
		if ss.keepsDotOn(frame, line) {
			return line
		}
		if line == last {
			break
		}
	}
	return nil
}

// textAt returns the line and column of the screen's frame drawn at the
// 1-based screen cell (x, y), and whether the cell is in the frame's window.
// A cell in the line-number gutter gives column 1 of its line. A cell on or
// below the null line is in the window but gives no line. A cell above the
// window, on a message row, or right of a window narrower than the screen is
// not in it.
func (ss *ScreenState) textAt(x, y int) (line *text.Line, col int, inWindow bool) {
	frame := ss.Frame
	if frame == nil || ss.TopLine == nil || y < ss.TopLine.ScrRowNr() || y >= ss.MsgRow || x < 1 || x > frame.ScrWidth {
		return nil, 0, false
	}
	for line = ss.TopLine; line.ScrRowNr() != y; line = line.Next() {
		if line == ss.BotLine {
			return nil, 0, true
		}
	}
	if line.Next() == nil {
		return nil, 0, true
	}
	return line, ss.colAt(line, x), true
}

// colAt returns the column of line that is, or would be, drawn at the 1-based
// screen column x: 1 in the line-number gutter.
func (ss *ScreenState) colAt(line *text.Line, x int) int {
	if x <= ss.gutter {
		return 1
	}
	return colAtCell(line, ss.Frame.ScrOffset, x-ss.gutter)
}
