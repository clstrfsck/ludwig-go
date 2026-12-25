// Clicks and the wheel, which arrive as the MOUSE key.

package ludwig

import "ludwig-go/internal/text"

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
