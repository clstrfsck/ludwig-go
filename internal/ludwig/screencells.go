// Where a line's columns fall on the screen.
//
// A column holds one character, but a character can take zero, one or two
// screen cells (see terminal.CharWidth). The window shows a line from column
// ScrOffset+1, across the cells of its text area: ScrWidth cells, less any
// line-number gutter at the left. These functions convert between the two.

package ludwig

import (
	"strconv"

	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

const (
	// minGutterDigits keeps the gutter from changing width, and so moving
	// all the text on screen, each time a small file grows past a power of
	// ten.
	minGutterDigits = 4
	// minTextWidth is the narrowest text area a gutter may leave, the
	// narrowest window EP W= allows.
	minTextWidth = 10
	// gutterRule separates the line numbers from the text, which a space
	// alone does poorly where the numbers cannot be coloured and a line
	// starts with digits.
	gutterRule = "│ "
)

// gutterWidth returns how many cells at the left of frame's window show line
// numbers: enough for the frame's last line and the rule after it, or none
// if the frame does not show line numbers or its window is too narrow to
// spare the cells.
func gutterWidth(frame *Frame) int {
	if !frame.Options.Has(text.OptLineNumbers) {
		return 0
	}
	lastNr := frame.LastGroup.LastLine.Number() - 1
	width := max(len(strconv.Itoa(lastNr)), minGutterDigits) + terminal.StringWidth(gutterRule)
	if frame.ScrWidth-width < minTextWidth {
		return 0
	}
	return width
}

// textWidth returns how many cells of frame's window show text, right of any
// line-number gutter.
func textWidth(frame *Frame) int {
	return frame.ScrWidth - gutterWidth(frame)
}

// charCells returns how many screen cells the character at column col of
// line takes. Past the end of the text, each column is a one-cell blank.
func charCells(line *text.Line, col int) int {
	if col < 1 || col > line.Used || line.Str == nil {
		return 1
	}
	return terminal.CharWidth(line.Str.Get(col))
}

// allOneCell reports whether every character of line takes exactly one
// screen cell.
func allOneCell(line *text.Line) bool {
	for col := 1; col <= line.Used; col++ {
		if charCells(line, col) != 1 {
			return false
		}
	}
	return true
}

// cellsAt returns how many screen cells column col of line takes in a
// window that starts at column offset+1. It is charCells, except that a
// combining mark in the window's first column, whose base character is off
// the left, has nothing to be drawn over; drawLine draws it over a space,
// so it takes a cell.
func cellsAt(line *text.Line, offset, col int) int {
	cells := charCells(line, col)
	if cells == 0 && col == offset+1 {
		return 1
	}
	return cells
}

// cellOf returns the window cell, counting from 1, at which column col of
// line is drawn when the window starts at column offset+1. A column at or
// before offset is off the left of the window and gives 0 or less.
func cellOf(line *text.Line, offset, col int) int {
	if col <= offset {
		return col - offset
	}
	cell := 1
	for c := offset + 1; c < col; c++ {
		cell += cellsAt(line, offset, c)
	}
	return cell
}

// colAtCell returns the column of line drawn at window cell cell, counting
// from 1, when the window starts at column offset+1: the inverse of cellOf.
// Either cell of a wide character gives its column, and a combining mark is
// never given, as it is drawn over the character before it. Past the end of
// the text, each cell is a column.
func colAtCell(line *text.Line, offset, cell int) int {
	col, start := offset+1, 1
	for {
		cells := cellsAt(line, offset, col)
		if cells > 0 && cell < start+cells {
			return col
		}
		start += cells
		col++
	}
}

// dotCell returns the cell of the text area where frame's Dot is drawn.
func dotCell(frame *Frame) int {
	return cellOf(frame.Dot.Line, frame.ScrOffset, frame.Dot.Col)
}

// dotScreenCol returns the screen column where frame's Dot is drawn, for
// placing the cursor.
func dotScreenCol(frame *Frame) int {
	return gutterWidth(frame) + dotCell(frame)
}

// onScreen reports whether column col of line lies wholly within a window
// width cells wide that starts at column offset+1. The window's first
// column always counts, so even a window too narrow for a wide character
// shows where Dot is.
func onScreen(line *text.Line, offset, width, col int) bool {
	if col <= offset {
		return false
	}
	if col == offset+1 {
		return true
	}
	return cellOf(line, offset, col)+max(cellsAt(line, offset, col), 1)-1 <= width
}

// lastOnScreen returns the last column of line wholly within a window width
// cells wide that starts at column offset+1.
func lastOnScreen(line *text.Line, offset, width int) int {
	col := offset + 1
	for onScreen(line, offset, width, col+1) {
		col++
	}
	return col
}

// offsetToShow returns the smallest offset, no less than offset, at which
// column col of line is on screen in a window width cells wide. Column col
// must be right of the window's left edge, beyond offset.
func offsetToShow(line *text.Line, offset, width, col int) int {
	// A window starting further right shows no fewer of the columns up to
	// col, so the smallest offset showing col is found by moving left from
	// col, which looks only at the columns that fit, however long the line.
	least := col - 1
	for least > offset && onScreen(line, least-1, width, col) {
		least--
	}
	return least
}

// offsetInStepsToShow returns the offset at which column col of line is on
// screen in a window width cells wide, moving right from offset in steps of
// step but stopping at limit, past which it moves only as far as wide
// characters need. It never passes col, so col is in the window's first
// column at worst.
func offsetInStepsToShow(line *text.Line, offset, width, step, limit, col int) int {
	least := offsetToShow(line, offset, width, col)
	stepped := offset + (least-offset+step-1)/step*step
	if stepped > limit {
		stepped = max(limit, least)
	}
	return min(stepped, col-1)
}

// fittingChars returns how many of the n characters of line from column
// from, the first column in the window, fit in cells screen cells. A wide
// character that would only half fit is left out.
func fittingChars(line *text.Line, from, n, cells int) int {
	used := 0
	for i := range n {
		used += cellsAt(line, from-1, from+i)
		if used > cells {
			return i
		}
	}
	return n
}
