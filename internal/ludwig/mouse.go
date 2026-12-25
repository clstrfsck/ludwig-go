// Clicks and the wheel, which arrive as the MOUSE key.

package ludwig

import (
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// wheelLines is how many lines a step of the wheel scrolls.
const wheelLines = 3

func execMouse(s *execState) {
	s.cmdSuccess = mouseCommand(s.currentFrame, terminal.MouseEvent())
}

// mouseCommand acts on a mouse event in frame, if the screen shows it. A
// click moves Dot to the text clicked, setting the Equals mark to where Dot
// was, as a jump does; on or below the null line it beeps and leaves Dot
// alone, and outside the window it does nothing. A step of the wheel
// scrolls the window, leaving Dot where it is unless it would leave the
// screen, when it moves to the window's edge in the same column.
func mouseCommand(frame *Frame, ev terminal.Mouse) bool {
	if terminal.LudwigMode != terminal.LudwigScreen || frame != Screen.Frame {
		return true
	}
	if ev.Wheel != 0 {
		Screen.scroll(ev.Wheel*wheelLines, true)
		if frame.Dot.Line.ScrRowNr == 0 {
			edge := Screen.TopLine
			if ev.Wheel < 0 {
				edge = Screen.BotLine
			}
			frame.Dot = text.MarkCreate(edge, frame.Dot.Col, frame.Dot)
		}
		return true
	}
	line, col, inWindow := Screen.textAt(ev.X, ev.Y)
	switch {
	case !inWindow:
	case line == nil:
		terminal.Beep()
	default:
		frame.Marks[text.MarkEquals] = text.MarkCreate(frame.Dot.Line, frame.Dot.Col, frame.Marks[text.MarkEquals])
		frame.Dot = text.MarkCreate(line, col, frame.Dot)
	}
	return true
}

// textAt returns the line and column of the screen's frame drawn at the
// 1-based screen cell (x, y), and whether the cell is in the frame's window.
// A cell in the line-number gutter gives column 1 of its line. A cell on or
// below the null line is in the window but gives no line. A cell above the
// window, on a message row, or right of a window narrower than the screen is
// not in it.
func (ss *ScreenState) textAt(x, y int) (line *text.Line, col int, inWindow bool) {
	frame := ss.Frame
	if frame == nil || ss.TopLine == nil || y < ss.TopLine.ScrRowNr || y >= ss.MsgRow || x < 1 || x > frame.ScrWidth {
		return nil, 0, false
	}
	for line = ss.TopLine; line.ScrRowNr != y; line = line.Next() {
		if line == ss.BotLine {
			return nil, 0, true
		}
	}
	if line.Next() == nil {
		return nil, 0, true
	}
	if x <= ss.gutter {
		return line, 1, true
	}
	return line, colAtCell(line, frame.ScrOffset, x-ss.gutter), true
}
