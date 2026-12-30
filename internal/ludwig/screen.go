// Map a range of lines onto the screen, or unmap the screen. Maintain that
// mapping. Also provide prompts and output that work in batch mode, where
// there is no screen.

package ludwig

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"ludwig-go/internal/files"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// Constants
const (
	pauseMsg   = "Pausing until RETURN pressed: "
	ynaqmMsg   = "Reply Y(es),N(o),A(lways),Q(uit),M(ore)"
	ynaqmChars = " YNAQM123456789"
)

// textPos is a place in a frame's text.
type textPos struct {
	line *text.Line
	col  int
}

// ScreenState holds all screen display state
// promptRegion records, for each trailing-parameter prompt, the screen row
// it was shown on and the line it covered, so the line can be redrawn when
// the prompt is cleared.
var promptRegion [maxTpCount + 1]promptRegionAttrib

// promptRegionAttrib is one entry of PromptRegion.
type promptRegionAttrib struct {
	LineNr int
	Redraw *text.Line
}

// ScreenState is the editor's view of the terminal: which lines are shown,
// where the message area is, and the defaults new frames start from. It
// implements text.Display so the text operations can report their edits.
type ScreenState struct {
	Frame   *Frame
	TopLine *text.Line
	BotLine *text.Line
	MsgRow  int
	// gutter is the width of the line-number gutter the screen is drawn
	// with, which differs from gutterWidth(Frame) once the frame's options
	// or its number of lines call for a different one.
	gutter int
	// matches are the brackets marked as matching those by Dot.
	matches []textPos
	// searchFrame is the frame searchTarget is shown in, wherever it
	// matches, or nil.
	searchFrame  *Frame
	searchTarget searchTarget
	// searchCurrent is the match that stands out from the others, if its
	// line is not nil.
	searchCurrent searchHit
	// selectionFrame is the frame that shows the text between Dot and the
	// Equals mark as selected, or nil.
	selectionFrame *Frame
	// typingBlanks is the column Dot was last shown at, if past the last
	// character of its line that is not a blank. The blanks before it are
	// not marked.
	typingBlanks textPos
	// replies are the replies given to each kind of prompt, oldest first.
	replies map[Prompt][]string
}

// Slide types
type slideKind int

const (
	slideDont slideKind = iota
	slideLeft
	slideRight
	slideRedraw
)

// Scroll types
type scrollKind int

const (
	scrollDont scrollKind = iota
	scrollForward
	scrollBack
	scrollRedraw
)

func spc(count int) string {
	return strings.Repeat(" ", count)
}

// messageText shows a message that is built at run time, such as one that
// includes a file name.
func (ss *ScreenState) messageText(message string) {
	if Hangup {
		return
	}

	if terminal.LudwigMode == terminal.LudwigScreen {
		for message != "" {
			ss.freeBottomLine()
			terminal.MoveCurs(1, terminal.TerminalInfo.Height)
			piece := terminal.FirstCells(message, terminal.TerminalInfo.Width-1)
			if piece == "" {
				_, size := utf8.DecodeRuneInString(message)
				piece = message[:size]
			}
			terminal.Bold()
			terminal.DisplayStr(piece, true)
			terminal.Normal()
			message = message[len(piece):]
		}
	} else {
		fmt.Println(message)
	}
}

// drawLine draws a line if it is on the screen
func (ss *ScreenState) drawLine(line *text.Line) {
	terminal.MoveCurs(1, line.ScrRowNr())
	gutter := gutterWidth(ss.Frame)
	if gutter > 0 {
		drawGutter(line, gutter)
	}
	offset := ss.Frame.ScrOffset
	var strlen int

	eopLine := false
	if line.Next() != nil {
		strlen = line.Used - offset
	} else {
		strlen = line.Len()
		offset = 0
		eopLine = true
	}

	if strlen <= 0 {
		terminal.ClearEOL()
	} else {
		strlen = fittingChars(line, offset+1, strlen, ss.Frame.ScrWidth-gutter)
		if !eopLine && charCells(line, offset+1) == 0 {
			// A combining mark whose base is off the left of the window;
			// see cellsAt.
			terminal.DisplayCh(' ')
		}
		if !eopLine {
			syntaxHighlightThrough(ss.Frame, line)
		}
		if eopLine {
			terminal.Dim()
			terminal.DisplayStr(line.Str.Slice(offset+1, strlen), true)
			terminal.Normal()
		} else if line.HlRuns() != nil {
			syntaxDrawLine(line, offset, strlen)
			terminal.ClearEOL()
		} else {
			terminal.DisplayStr(line.Str.Slice(offset+1, strlen), true)
		}
	}
	if !eopLine {
		ss.drawTrailingBlanks(line)
		ss.drawSearchMatches(line)
		ss.drawSelection(line)
	}
	ss.drawBracketMatches(line)

	if line.ScrRowNr() == ss.MsgRow {
		ss.MsgRow++
	}
}

// drawGutter draws line's number, right-aligned in a gutter width cells
// wide and followed by the rule, and leaves the cursor just right of it. The
// null line past the end of the frame has the rule but no number.
func drawGutter(line *text.Line, width int) {
	line.SetGutterNr(0)
	label := ""
	if line.Next() != nil {
		line.SetGutterNr(line.Number())
		label = strconv.Itoa(line.GutterNr())
	}
	if lineNumberStyle != 0 {
		terminal.SetStyle(lineNumberStyle)
		defer terminal.SetStyle(0)
	} else {
		terminal.Dim()
		defer terminal.Normal()
	}
	digits := width - terminal.StringWidth(gutterRule)
	terminal.DisplayStr(fmt.Sprintf("%*s", digits, label)+gutterRule, false)
}

// refreshGutter redraws the numbers that lines inserted or removed have made
// wrong. The screen makes room for inserted lines, and closes up after
// removed ones, by moving the rows below, numbers and all; and lines
// inserted or removed above the screen move nothing on it. If the gutter's
// width has changed, so has the text area's, and every line is redrawn.
func (ss *ScreenState) refreshGutter() {
	width := gutterWidth(ss.Frame)
	if width != ss.gutter {
		ss.gutter = width
		for line := range text.LinesBetween(ss.TopLine, ss.BotLine) {
			ss.drawLine(line)
		}
		return
	}
	if width == 0 {
		return
	}
	for line := range text.LinesBetween(ss.TopLine, ss.BotLine) {
		if line.Next() != nil && line.GutterNr() != line.Number() {
			terminal.MoveCurs(1, line.ScrRowNr())
			drawGutter(line, width)
		}
	}
}

// redraw redraws the screen exactly as is
func (ss *ScreenState) redraw() {
	if ss.Frame != nil {
		terminal.ClearScr()
		ss.MsgRow = terminal.TerminalInfo.Height + 1
		ss.gutter = gutterWidth(ss.Frame)
		for line := range text.LinesBetween(ss.TopLine, ss.BotLine) {
			ss.drawLine(line)
		}
	}
}

// redrawShown draws again the lines from one of from and to to the other that
// are on the screen.
func (ss *ScreenState) redrawShown(from, to *text.Line) {
	if ss.Frame == nil || ss.TopLine == nil {
		return
	}
	first, last := min(from.Number(), to.Number()), max(from.Number(), to.Number())
	for line := range text.LinesBetween(ss.TopLine, ss.BotLine) {
		if nr := line.Number(); nr >= first && nr <= last && ss.isShown(line) {
			ss.drawLine(line)
		}
	}
}

// slideLine redraws line after the window has moved sideways. Redrawing the
// whole line, rather than moving the cells already on screen, keeps wide and
// zero-width characters right; tcell only sends the cells that changed.
func (ss *ScreenState) slideLine(line *text.Line) {
	if line.Next() == nil {
		return
	}
	ss.drawLine(line)
}

// slide slides the whole screen the specified distance
func (ss *ScreenState) slide(dist int) {
	if ss.Frame != nil {
		if dist != 0 {
			ss.Frame.ScrOffset += dist
			l := ss.TopLine
			for l != nil {
				ss.slideLine(l)
				if l == ss.BotLine {
					l = nil
				} else {
					l = l.Next()
				}
			}
		}
	}
}

// unload unloads the screen
func (ss *ScreenState) unload() {
	if ss.Frame != nil {
		if ss.Frame.Dot.Line.ScrRowNr() == 0 {
			ss.Frame.ScrDotLine =
				(ss.Frame.MarginTop+ss.Frame.ScrHeight-ss.Frame.MarginBottom+1)/2 +
					(terminal.TerminalInfo.Height-ss.Frame.ScrHeight)/2
		} else {
			ss.Frame.ScrDotLine = ss.Frame.Dot.Line.ScrRowNr()
		}
		terminal.ClearScr()
		ss.MsgRow = terminal.TerminalInfo.Height + 1
		ss.TopLine.SetScrRowNr(0)
		for ss.TopLine != ss.BotLine {
			ss.TopLine = ss.TopLine.Next()
			ss.TopLine.SetScrRowNr(0)
		}
		ss.Frame = nil
		ss.BotLine = nil
		ss.TopLine = nil
	}
}

// scroll scrolls the screen forward or back
func (ss *ScreenState) scroll(count int, expand bool) {
	if ss.Frame == nil {
		return
	}

	botLine := ss.BotLine
	topLine := ss.TopLine

	if count >= 0 {
		var botLineNr int
		if expand {
			botLineNr = botLine.Number()
			eopLineNr := ss.Frame.LastLine().Number()
			remainingLines := eopLineNr - botLineNr
			if remainingLines < count {
				count = remainingLines
			}
			botLineRow := botLine.ScrRowNr()
			freeLines := min(terminal.TerminalInfo.Height-botLineRow, count)
			if count-freeLines <= botLineRow {
				for rowNr := botLineRow + 1; rowNr <= botLineRow+freeLines; rowNr++ {
					botLine = botLine.Next()
					botLine.SetScrRowNr(rowNr)
					ss.drawLine(botLine)
				}
				ss.BotLine = botLine
				count -= freeLines
				if count == 0 {
					return
				}
			}
		}

		if count > botLine.ScrRowNr() {
			// Would have to scroll too far, redraw instead
			var frame *Frame
			if expand {
				frame = ss.Frame
				botLineNr += count
				botLine = ss.Frame.LineFromNumber(botLineNr)
			}
			ss.unload()
			if expand {
				ss.Frame = frame
				ss.TopLine = botLine
				ss.BotLine = botLine
				botLine.SetScrRowNr(terminal.TerminalInfo.Height)
				ss.drawLine(botLine)
				ss.expand(true, false)
			}
			return
		}

		for count > 0 {
			count--
			terminal.ScrollUp(1)
			if ss.MsgRow <= terminal.TerminalInfo.Height {
				ss.MsgRow--
			}

			if expand {
				botLine.Next().SetScrRowNr(botLine.ScrRowNr())
				ss.drawLine(botLine.Next())
				botLine = botLine.Next()
			} else {
				botLine.SetScrRowNr(botLine.ScrRowNr() - 1)
			}

			topLine.SetScrRowNr(topLine.ScrRowNr() - 1)
			if topLine.ScrRowNr() == 0 {
				topLine.Next().SetScrRowNr(1)
				topLine = topLine.Next()
			}
		}
	} else {
		count = -count
		var topLineNr int
		if expand {
			topLineNr = topLine.Number()
			remainingLines := topLineNr - 1
			if remainingLines < count {
				count = remainingLines
			}
			topLineRow := topLine.ScrRowNr()
			freeLines := min(topLineRow-1, count)

			if topLineRow+count-freeLines <= terminal.TerminalInfo.Height+1 {
				for rowNr := topLineRow - 1; rowNr >= topLineRow-freeLines; rowNr-- {
					topLine = topLine.Prev()
					topLine.SetScrRowNr(rowNr)
					ss.drawLine(topLine)
				}
				ss.TopLine = topLine
				count -= freeLines
				if count == 0 {
					return
				}
			}
		}

		if count+topLine.ScrRowNr() > terminal.TerminalInfo.Height+1 {
			// REDRAW
			var frame *Frame
			var tmpTopLine *text.Line
			if expand {
				frame = ss.Frame
				topLineNr -= count
				tmpTopLine = ss.Frame.LineFromNumber(topLineNr)
			}
			ss.unload()
			if expand {
				ss.Frame = frame
				ss.TopLine = tmpTopLine
				ss.BotLine = tmpTopLine
				tmpTopLine.SetScrRowNr(1 + terminal.TerminalInfo.Height - ss.Frame.ScrHeight)
				ss.drawLine(tmpTopLine)
				ss.expand(false, true)
			}
			return
		}

		for count > 0 {
			count--
			terminal.MoveCurs(1, 1)
			terminal.InsertLines(1)
			if ss.MsgRow <= terminal.TerminalInfo.Height {
				ss.MsgRow++
			}

			if expand {
				topLine.Prev().SetScrRowNr(topLine.ScrRowNr())
				ss.drawLine(topLine.Prev())
				topLine = topLine.Prev()
			} else {
				topLine.SetScrRowNr(topLine.ScrRowNr() - 1)
			}

			if botLine.ScrRowNr() == terminal.TerminalInfo.Height {
				botLine.SetScrRowNr(0)
				botLine.Prev().SetScrRowNr(terminal.TerminalInfo.Height)
				botLine = botLine.Prev()
			} else {
				botLine.SetScrRowNr(botLine.ScrRowNr() + 1)
			}
		}
	}

	ss.TopLine = topLine
	ss.BotLine = botLine

	rowNr := topLine.ScrRowNr()
	for topLine != botLine {
		topLine.SetScrRowNr(rowNr)
		topLine = topLine.Next()
		rowNr++
	}
}

// expand expands a screen out to at least the frame's specified screen height
func (ss *ScreenState) expand(initUpwards bool, initDownwards bool) {
	upwards := initUpwards
	downwards := initDownwards

	height := ss.Frame.ScrHeight
	botLine := ss.BotLine
	topLine := ss.TopLine

	linesOnScr := botLine.ScrRowNr() + 1 - topLine.ScrRowNr()

	for linesOnScr < height && (upwards || downwards) {
		if downwards {
			downwards = false
			curRow := botLine.ScrRowNr()
			if botLine.Next() != nil {
				if curRow < terminal.TerminalInfo.Height {
					downwards = true
					linesOnScr++
					botLine = botLine.Next()
					botLine.SetScrRowNr(curRow + 1)
					ss.drawLine(botLine)
				}
			}
		}

		if upwards {
			upwards = false
			curRow := topLine.ScrRowNr()
			if curRow > 1 {
				if topLine.Prev() != nil {
					upwards = true
					linesOnScr++
					topLine = topLine.Prev()
					topLine.SetScrRowNr(curRow - 1)
					ss.drawLine(topLine)
				}
			}
		}
	}

	ss.BotLine = botLine
	ss.TopLine = topLine

	// If just expanding wasn't enough then try scrolling to get the lines.
	if linesOnScr < height {
		if initDownwards {
			if botLine.Next() != nil {
				ss.scroll(height-linesOnScr, true)
				linesOnScr = ss.BotLine.ScrRowNr() + 1 - ss.TopLine.ScrRowNr()
			}
		}
		if initUpwards && linesOnScr < height {
			nrLines := min(ss.TopLine.Number(), height-linesOnScr)
			ss.scroll(-nrLines, true)
		}
	}

	// Redraw the <TOP> and <BOTTOM> markers.
	if ss.BotLine.Next() != nil {
		curRow := ss.BotLine.ScrRowNr()
		if curRow < terminal.TerminalInfo.Height {
			curRow++
			terminal.MoveCurs(1, curRow)
			terminal.Bold()
			terminal.DisplayStr("<BOTTOM>", true)
			terminal.Normal()
			if curRow == ss.MsgRow {
				ss.MsgRow++
			}
		}
	}

	if ss.TopLine.ScrRowNr() > 1 {
		terminal.MoveCurs(1, ss.TopLine.ScrRowNr()-1)
		terminal.Bold()
		terminal.DisplayStr("<TOP>", true)
		terminal.Normal()
	}
}

// linesExtract extracts lines from the screen
func (ss *ScreenState) linesExtract(firstLine *text.Line, lastLine *text.Line) {
	if lastLine != ss.BotLine {
		// Away from the bottom of the screen, the terminal deletes the lines.
		terminal.MoveCurs(1, firstLine.ScrRowNr())
		count := lastLine.ScrRowNr() + 1 - firstLine.ScrRowNr()
		terminal.DeleteLines(count)
		if ss.MsgRow <= terminal.TerminalInfo.Height {
			ss.MsgRow -= count
		}

		lineLimit := lastLine.Next()
		if firstLine == ss.TopLine {
			ss.TopLine = lineLimit
		}
		count = lineLimit.ScrRowNr() - firstLine.ScrRowNr()
		for {
			firstLine.SetScrRowNr(0)
			firstLine = firstLine.Next()
			if firstLine == lineLimit {
				break
			}
		}
		lineLimit = ss.BotLine.Next()
		for {
			firstLine.SetScrRowNr(firstLine.ScrRowNr() - count)
			firstLine = firstLine.Next()
			if firstLine == lineLimit {
				break
			}
		}
		return
	}

	if firstLine == ss.TopLine {
		ss.unload()
	} else {
		lineLimit := firstLine.Prev()
		for {
			ss.BotLine.SetScrRowNr(0)
			ss.BotLine = ss.BotLine.Prev()
			if ss.BotLine == lineLimit {
				break
			}
		}
		terminal.MoveCurs(1, ss.BotLine.ScrRowNr()+1)
		terminal.ClearEOS()
		ss.MsgRow = terminal.TerminalInfo.Height + 1
	}
}

// linesInject injects lines into the screen
func (ss *ScreenState) linesInject(firstLine *text.Line, count int, beforeLine *text.Line) {
	// Keep as many lines on the screen as possible.
	freeSpaceBelow := terminal.TerminalInfo.Height - ss.BotLine.ScrRowNr()
	freeSpaceAbove := ss.TopLine.ScrRowNr() - 1

	if freeSpaceAbove > 0 && beforeLine != ss.TopLine &&
		terminal.TerminalInfo.Height > beforeLine.ScrRowNr()-freeSpaceAbove+count {
		scrollupCount := count - freeSpaceBelow
		if scrollupCount > 0 {
			if scrollupCount > freeSpaceAbove {
				scrollupCount = freeSpaceAbove
			}
			terminal.ScrollUp(scrollupCount)
			if ss.MsgRow <= terminal.TerminalInfo.Height {
				ss.MsgRow = ss.MsgRow - scrollupCount
			}

			line := ss.TopLine
			rowNr := line.ScrRowNr() - scrollupCount
			for {
				line.SetScrRowNr(rowNr)
				rowNr++
				line = line.Next()
				if line == firstLine {
					break
				}
			}

			ss.BotLine.SetScrRowNr(ss.BotLine.ScrRowNr() - scrollupCount)
			beforeLine.SetScrRowNr(rowNr)
		}
	}

	// The screen is now optimally placed for the insertion
	if beforeLine == ss.TopLine && freeSpaceAbove > 0 && count+1 <= terminal.TerminalInfo.Height {
		rowNr := ss.TopLine.ScrRowNr() - 1
		for rowNr > 1 && count > 0 {
			ss.TopLine = ss.TopLine.Prev()
			ss.TopLine.SetScrRowNr(rowNr)
			ss.drawLine(ss.TopLine)
			rowNr--
			count--
		}
		beforeLine = ss.TopLine
	}

	// Finally do the insert if necessary
	if count > 0 {
		if beforeLine == ss.TopLine {
			ss.TopLine = firstLine
		}
		rowNr := beforeLine.ScrRowNr()
		terminal.MoveCurs(1, rowNr)
		terminal.InsertLines(count)
		if ss.MsgRow <= terminal.TerminalInfo.Height {
			ss.MsgRow = ss.MsgRow + count
			if ss.MsgRow > terminal.TerminalInfo.Height {
				ss.MsgRow = terminal.TerminalInfo.Height + 1
			}
		}

		// Patch up the pointers and scr_row_nr's of lines pushed off screen
		line := ss.BotLine
		for i := line.ScrRowNr() + count; i >= terminal.TerminalInfo.Height+1; i-- {
			if line.ScrRowNr() == 0 {
				break
			}
			line.SetScrRowNr(0)
			line = line.Prev()
		}

		if line.ScrRowNr() != 0 {
			// Lines were pushed but left on the screen
			ss.BotLine = line
			rowNr = line.ScrRowNr() + count
			for {
				if line.ScrRowNr() == 0 {
					line.SetScrRowNr(rowNr)
					ss.drawLine(line)
				} else {
					line.SetScrRowNr(rowNr)
				}
				rowNr--
				line = line.Prev()
				if line == firstLine {
					break
				}
			}
			line.SetScrRowNr(rowNr)
			ss.drawLine(line)
		} else {
			// No lines were left on the screen
			ss.BotLine = firstLine
			firstLine.SetScrRowNr(rowNr)
			ss.drawLine(firstLine)
			ss.expand(false, true)
		}
	}
}

// load loads a screen centered on the given line
func (ss *ScreenState) load(line *text.Line) {
	frame := frameOf(line.Frame())

	switch terminal.LudwigMode {
	case terminal.LudwigBatch:
		// Do nothing

	case terminal.LudwigScreen:
		if ss.Frame != nil {
			ss.unload()
		} else {
			terminal.ClearScr()
			ss.MsgRow = terminal.TerminalInfo.Height + 1
		}

		newRow := frame.ScrDotLine
		if newRow > terminal.TerminalInfo.Height {
			// The screen has shrunk since the frame was last on it.
			newRow = max(terminal.TerminalInfo.Height-frame.MarginBottom, 1)
		}
		lineNr := line.Number()
		eopLineNr := frame.LastLine().Number()
		if (eopLineNr - lineNr) < (terminal.TerminalInfo.Height - newRow) {
			newRow = terminal.TerminalInfo.Height - (eopLineNr - lineNr)
		}
		if lineNr < newRow {
			newRow = lineNr
		}

		line.SetScrRowNr(newRow)

		// Move left or right in 1/2 window chunks until DOT on screen
		width := textWidth(frame)
		halfWidth := max(width/2, 1)
		dotCol := frame.Dot.Col
		for dotCol <= frame.ScrOffset {
			frame.ScrOffset = max(frame.ScrOffset-halfWidth, 0)
		}
		if !onScreen(frame.Dot.Line, frame.ScrOffset, width, dotCol) {
			frame.ScrOffset = offsetInStepsToShow(frame.Dot.Line, frame.ScrOffset, width,
				halfWidth, text.MaxStrLenP-width, dotCol)
		}

		// Load the screen
		ss.Frame = frame
		ss.gutter = gutterWidth(frame)
		ss.BotLine = line
		ss.TopLine = line
		ss.drawLine(line)
		ss.expand(true, true)
	}
}

// position positions the screen and cursor
func (ss *ScreenState) position(newLine *text.Line, newCol int) {
	if frameOf(newLine.Frame()) != ss.Frame {
		ss.load(newLine)
		return
	}

	offset := ss.Frame.ScrOffset
	width := textWidth(ss.Frame)
	topMargin, botMargin := ss.margins(ss.Frame)

	// Check if position is already on screen between margins
	if newLine.ScrRowNr() == 0 ||
		(newLine.ScrRowNr()-ss.TopLine.ScrRowNr() < topMargin && ss.TopLine.Prev() != nil) ||
		(ss.BotLine.ScrRowNr()-newLine.ScrRowNr() < botMargin && ss.BotLine.Next() != nil) ||
		!onScreen(newLine, offset, width, newCol) {

		height := ss.Frame.ScrHeight
		botLine := ss.BotLine
		topLine := ss.TopLine

		// Compute horizontal adjusting needed
		slideState := slideDont
		slideDist := offset + 1 - newCol
		if slideDist > 0 {
			slideState = slideRedraw
			if offset < width/4 {
				slideState = slideLeft
				slideDist = offset
			}
		} else {
			slideDist = offsetToShow(newLine, offset, width, newCol) - offset
			if slideDist > 0 {
				slideState = slideRedraw
				if offset > text.MaxStrLenP-width/4 {
					slideState = slideRight
					slideDist = max(slideDist, text.MaxStrLenP-(offset+width))
				}
			}
		}

		// Compute vertical adjusting needed
		scrollState := scrollDont
		var scrollDist int
		if slideState != slideRedraw &&
			(newLine.ScrRowNr() == 0 ||
				(newLine.ScrRowNr()-ss.TopLine.ScrRowNr() < topMargin && ss.TopLine.Prev() != nil) ||
				(ss.BotLine.ScrRowNr()-newLine.ScrRowNr() < botMargin && ss.BotLine.Next() != nil)) {

			botLineNr := botLine.Number()
			newLineNr := newLine.Number()
			topLineNr := topLine.Number()

			scrollState = scrollRedraw
			if newLineNr < topLineNr ||
				(newLineNr < topLineNr+topMargin && newLineNr < botLineNr) {
				scrollState = scrollBack
				scrollDist = topLineNr + topMargin - newLineNr
				if scrollDist >= topLineNr {
					scrollDist = topLineNr - 1
				}
			} else {
				scrollState = scrollForward
				scrollDist = newLineNr - (botLineNr - botMargin)
				if scrollDist <= 0 {
					scrollState = scrollDont
				}
			}
			if scrollState != scrollRedraw && scrollDist > height {
				scrollState = scrollRedraw
			}
		}

		// Execute the scroll and slide operations
		if scrollState == scrollRedraw || slideState == slideRedraw {
			ss.load(newLine)
		} else {
			if slideState != slideDont {
				// Adjust the screen offset
				if slideState == slideLeft {
					ss.Frame.ScrOffset -= slideDist
				} else {
					ss.Frame.ScrOffset += slideDist
				}

				line := topLine
				switch scrollState {
				case scrollDont, scrollForward:
					if scrollState == scrollDont {
						scrollDist = 0
					}
					// Predict which lines will be left on screen
					nrRows := terminal.TerminalInfo.Height - botLine.ScrRowNr()
					var rowNr int
					if nrRows >= scrollDist {
						rowNr = 0
					} else {
						rowNr = scrollDist - nrRows
					}
					// Adjust lines that will be left on screen
					for line != nil {
						if line.ScrRowNr() > rowNr {
							ss.slideLine(line)
						}
						if line != botLine {
							line = line.Next()
						} else {
							line = nil
						}
					}

				case scrollBack:
					// Decide which lines will be left on screen
					nrRows := topLine.ScrRowNr() - 1
					var rowNr int
					if nrRows < scrollDist {
						rowNr = terminal.TerminalInfo.Height
					} else {
						rowNr = terminal.TerminalInfo.Height - (scrollDist - nrRows)
					}
					// Adjust lines that will be left on screen
					for line != nil {
						if line.ScrRowNr() <= rowNr {
							ss.slideLine(line)
						}
						if line != topLine {
							line = line.Prev()
						} else {
							line = nil
						}
					}
				}
			}

			switch scrollState {
			case scrollForward:
				ss.scroll(scrollDist, true)
			case scrollBack:
				ss.scroll(-scrollDist, true)
			}
		}
	}
	ss.expand(true, true)
}

// pause waits until user types RETURN
func (ss *ScreenState) pause() {
	if terminal.LudwigMode == terminal.LudwigScreen {
		if ss.Frame != nil {
			terminal.MoveCurs(1, 1)
		} else {
			terminal.DisplayCrLf()
		}
		terminal.GetInput(pauseMsg, text.MaxStrLen)
		if ss.TopLine != nil {
			if ss.TopLine.ScrRowNr() == 1 {
				ss.drawLine(ss.TopLine)
			} else {
				terminal.MoveCurs(1, 1)
				terminal.ClearEOL()
			}
		}
	}
}

// ClearMsgs clears any messages off the screen
func (ss *ScreenState) ClearMsgs(pause bool) {
	if ss.MsgRow <= terminal.TerminalInfo.Height {
		if pause {
			ss.pause()
		}
		if ss.Frame == nil {
			terminal.ClearScr()
		} else {
			terminal.MoveCurs(1, ss.MsgRow)
			terminal.ClearEOS()
		}
		ss.MsgRow = terminal.TerminalInfo.Height + 1
	}
}

// changeFrameSize changes frame size based on terminal
func changeFrameSize(frm *Frame, band int, halfScreen int) {
	if frm.ScrHeight == Defaults.ScrHeight || frm.ScrHeight > terminal.TerminalInfo.Height {
		frm.ScrHeight = terminal.TerminalInfo.Height
	}
	if frm.ScrWidth == Defaults.ScrWidth || frm.ScrWidth > terminal.TerminalInfo.Width {
		frm.ScrWidth = terminal.TerminalInfo.Width
	}
	if frm.MarginTop == Defaults.MarginTop || frm.MarginTop >= halfScreen {
		frm.MarginTop = band
	}
	if frm.MarginBottom == Defaults.MarginBottom || frm.MarginBottom >= halfScreen {
		frm.MarginBottom = band
	}
	if frm.MarginLeft > terminal.TerminalInfo.Width {
		frm.MarginLeft = 1
	}
	if frm.MarginRight == Defaults.MarginRight || frm.MarginRight > terminal.TerminalInfo.Width {
		frm.MarginRight = terminal.TerminalInfo.Width
	}
}

// resize handles screen resize
func (ss *ScreenState) resize(frame *Frame) {
	terminal.TtWinChanged = false
	terminal.TerminalInfo.Width, terminal.TerminalInfo.Height = terminal.GetNewDimensions()
	ss.MsgRow = terminal.TerminalInfo.Height + 1
	terminal.ClearScr()

	band := terminal.TerminalInfo.Height / 6
	halfScreen := terminal.TerminalInfo.Height / 2
	for span := range spans.frames() {
		changeFrameSize(span.Frame, band, halfScreen)
	}

	Defaults.MarginRight = terminal.TerminalInfo.Width
	Defaults.MarginBottom = band
	Defaults.MarginTop = band
	Defaults.ScrWidth = terminal.TerminalInfo.Width
	Defaults.ScrHeight = terminal.TerminalInfo.Height

	ss.load(frame.Dot.Line)
	ss.expand(true, true)
	terminal.MoveCurs(
		dotScreenCol(frame),
		frame.Dot.Line.ScrRowNr(),
	)
}

func advance(line *text.Line, count int) *text.Line {
	for count > 0 && line != nil {
		line = line.Next()
		count--
	}
	return line
}

// margins returns how many lines at the top and bottom of the window Dot is
// kept out of in frame. While it shows a selection there are none, as the text
// must not move under the mouse that is selecting it.
func (ss *ScreenState) margins(frame *Frame) (top, bottom int) {
	if ss.selectionFrame == frame {
		return 0, 0
	}
	return frame.MarginTop, frame.MarginBottom
}

// keepsDotOn reports whether the window can stay where it is with frame's
// Dot on line: line is shown, and outside the top and bottom margins, unless
// the window already shows the frame's first or last line on that side.
func (ss *ScreenState) keepsDotOn(frame *Frame, line *text.Line) bool {
	if line.ScrRowNr() == 0 {
		return false
	}
	topMargin, botMargin := ss.margins(frame)
	inTopMargin := line.ScrRowNr()-ss.TopLine.ScrRowNr() < topMargin && ss.TopLine.Prev() != nil
	inBottomMargin := terminal.TerminalInfo.Height-line.ScrRowNr() < botMargin &&
		advance(ss.BotLine.Next(), terminal.TerminalInfo.Height-ss.BotLine.ScrRowNr()) != nil
	return !inTopMargin && !inBottomMargin
}

// showAtDot updates what is drawn differently because of where Dot is.
func (ss *ScreenState) showAtDot(frame *Frame) {
	ss.showTrailingBlanks(frame)
	ss.showBracketMatch(frame)
}

// Fixup makes sure the screen is correct
func (ss *ScreenState) Fixup(frame *Frame) {
	showDocument(frame, false)
	if terminal.TtWinChanged {
		ss.resize(frame)
	} else {
		if ss.Frame != frame {
			if ss.MsgRow <= terminal.TerminalInfo.Height {
				ss.ClearMsgs(true)
			}
			ss.load(frame.Dot.Line)
		} else {
			ss.refreshGutter()
			needsReposition := !ss.keepsDotOn(frame, frame.Dot.Line) ||
				!onScreen(frame.Dot.Line, frame.ScrOffset, textWidth(frame), frame.Dot.Col)

			if needsReposition {
				if ss.MsgRow <= terminal.TerminalInfo.Height {
					ss.ClearMsgs(true)
				}
				ss.position(frame.Dot.Line, frame.Dot.Col)
			} else if ss.MsgRow <= terminal.TerminalInfo.Height {
				terminal.MoveCurs(
					dotScreenCol(frame),
					frame.Dot.Line.ScrRowNr(),
				)
				key := terminal.GetKey()
				ss.ClearMsgs(false)
				if terminal.Interrupted() {
					return
				}
				terminal.TakeBackKey(key)
			}
		}
		syntaxApplyDirty(frame)
		ss.expand(true, true)
		ss.showAtDot(frame)
		terminal.MoveCurs(
			dotScreenCol(frame),
			frame.Dot.Line.ScrRowNr(),
		)
	}
}

// computePromptPosition sets PromptRegion[thisTp].LineNr and .Redraw to
// determine where to display the prompt on screen. When the screen is not
// yet initialised (ss.TopLine == nil) or the content fits entirely above or
// below the prompt band, only LineNr is set. When the prompt must overwrite
// an existing screen line, Redraw records that line so it can be restored
// after input is complete.
func (ss *ScreenState) computePromptPosition(frame *Frame, thisTp, maxTp int) {
	promptRegion[thisTp].LineNr = 0
	promptRegion[thisTp].Redraw = nil

	if ss.TopLine == nil {
		return
	}

	ss.Fixup(frame)
	promptRegion[thisTp].LineNr = thisTp

	if ss.TopLine.ScrRowNr() > maxTp {
		return
	}

	if ss.BotLine.ScrRowNr() < ss.MsgRow-maxTp {
		promptRegion[thisTp].LineNr = ss.MsgRow - maxTp + thisTp - 1
		return
	}

	// Find the screen line that will be overwritten by this prompt row.
	tmpLine := ss.TopLine
	for index := ss.TopLine.ScrRowNr(); index <= thisTp-1; index++ {
		tmpLine = tmpLine.Next()
	}
	promptRegion[thisTp].Redraw = tmpLine

	if ss.Frame.Dot.Line.ScrRowNr() > 2 {
		return
	}

	// Dot is near the top of the screen; reposition the prompt to the bottom
	// to avoid obscuring it.
	tmpLine = ss.BotLine
	for index := terminal.TerminalInfo.Height - ss.BotLine.ScrRowNr(); index <= maxTp-thisTp-1; index++ {
		tmpLine = tmpLine.Prev()
	}
	if terminal.TerminalInfo.Height-ss.BotLine.ScrRowNr() > maxTp-thisTp {
		tmpLine = nil
	}
	promptRegion[thisTp].Redraw = tmpLine
	promptRegion[thisTp].LineNr = terminal.TerminalInfo.Height - maxTp + thisTp
}

// restorePromptLines redraws or clears any screen lines that were displaced
// by prompt regions during multi-line input.
func (ss *ScreenState) restorePromptLines(maxTp int) {
	for index := 1; index <= maxTp; index++ {
		if promptRegion[index].Redraw != nil {
			ss.drawLine(promptRegion[index].Redraw)
		} else if promptRegion[index].LineNr != 0 {
			terminal.MoveCurs(1, promptRegion[index].LineNr)
			terminal.ClearEOL()
		}
	}
}

// keepReply keeps a reply to be recalled, as the latest given to its kind of
// prompt.
func (ss *ScreenState) keepReply(kind Prompt, reply string) {
	const maxReplies = 100
	if kind == NoPrompt || reply == "" {
		return
	}
	if ss.replies == nil {
		ss.replies = map[Prompt][]string{}
	}
	// A new slice, as the same reply is moved up from where it was.
	var kept []string
	for _, earlier := range ss.replies[kind] {
		if earlier != reply {
			kept = append(kept, earlier)
		}
	}
	kept = append(kept, reply)
	ss.replies[kind] = kept[max(len(kept)-maxReplies, 0):]
}

// getLineP gets a line from the user. In screen mode, help helps with it.
func (ss *ScreenState) getLineP(
	frame *Frame,
	prompt string,
	maxTp int,
	thisTp int,
	help promptHelp,
) (*text.Str, int) {
	maxTp = text.Abs(maxTp)

	if terminal.Interrupted() {
		return nil, 0
	}

	if terminal.LudwigMode != terminal.LudwigScreen {
		fmt.Print(prompt)

		var sb strings.Builder
		for {
			chunk, err := files.Stdin.ReadString('\n')
			// We will discard everything >MaxStrLen later anyway
			if sb.Len() < text.MaxStrLen {
				sb.WriteString(chunk)
			}
			if err == nil {
				break
			}
			if err != bufio.ErrBufferFull {
				// EOF or real error — if nothing was read at all, bail
				if sb.Len() == 0 {
					return nil, 0
				}
				break
			}
			// ErrBufferFull: partial line, keep reading
		}
		str := text.NewStrFrom(strings.TrimRight(sb.String(), "\r\n"))
		if str.Len() > text.MaxStrLen {
			str = text.NewStrCopy(str, 1, text.MaxStrLen, text.MaxStrLen)
		}
		return str, str.Len()
	}

	ss.computePromptPosition(frame, thisTp, maxTp)
	if promptRegion[thisTp].LineNr != 0 {
		terminal.MoveCurs(1, promptRegion[thisTp].LineNr)
	}
	matchesRow := 0
	if help.matches != nil {
		matchesRow = ss.matchesRow(thisTp, maxTp)
	}
	if matchesRow != 0 {
		// Below a display the row may hold a message about the last reply.
		waiting := ss.TopLine == nil
		first := ""
		if help.ShowLast && len(ss.replies[help.keptAs]) > 0 {
			first = ss.replies[help.keptAs][len(ss.replies[help.keptAs])-1]
		}
		help.Changed = func(typed, reply string) {
			if waiting = waiting && reply == first; !waiting {
				ss.showMatches(matchesRow, help.matches(typed, reply), reply)
			}
		}
	}
	help.Earlier = ss.replies[help.keptAs]
	outbuf, outlen := terminal.GetHelpedInput(prompt, text.MaxStrLen, help.ReplyHelp)

	if terminal.Interrupted() {
		return nil, 0
	}
	if matchesRow != 0 {
		ss.restoreRow(matchesRow)
	}
	ss.keepReply(help.keptAs, outbuf.Slice(1, outlen))

	if outlen == 0 {
		for index := thisTp + 1; index <= maxTp; index++ {
			promptRegion[index].LineNr = 0
			promptRegion[index].Redraw = nil
		}
	}
	if thisTp == maxTp || outlen == 0 {
		ss.restorePromptLines(maxTp)
	}
	return outbuf, outlen
}

// freeBottomLine frees the bottom line of the screen
func (ss *ScreenState) freeBottomLine() {
	// This routine assumes that the editor is in SCREEN mode.
	// This routine frees the bottom line of the screen for use by the caller.
	// The main use of the area is the outputting of messages.
	if ss.Frame == nil {
		// The screen is not mapped.
		terminal.DisplayCrLf()
		terminal.DeleteLines(1)
		return
	}
	height := terminal.TerminalInfo.Height
	switch {
	case ss.MsgRow > height && ss.BotLine.ScrRowNr() < height:
		// The bottom line is already free, so nothing needs clearing.
	case ss.BotLine.ScrRowNr()+2 < ss.MsgRow:
		// There is room below the bottom line; +2 for the <eos> line.
		terminal.MoveCurs(1, ss.BotLine.ScrRowNr()+2)
		terminal.DeleteLines(1)
	case ss.TopLine.ScrRowNr() != 1:
		// The top line is free.
		ss.scroll(1, false)
	case ss.BotLine.ScrRowNr()+1 < ss.MsgRow:
		// There is room for another message.
		terminal.MoveCurs(1, ss.BotLine.ScrRowNr()+1)
		terminal.DeleteLines(1)
	case ss.Frame.Dot.Line != ss.TopLine &&
		(ss.Frame.Dot.Line == ss.BotLine || ss.BotLine.ScrRowNr() != height):
		// Dot is not on the top line, and the bottom line cannot be used.
		ss.scroll(1, false)
	case ss.MsgRow <= height/2:
		// Half the screen is already messages.
		terminal.MoveCurs(1, ss.MsgRow)
		terminal.DeleteLines(1)
		return
	default:
		// Shrink the screen by a line.
		ss.BotLine.SetScrRowNr(0)
		ss.BotLine = ss.BotLine.Prev()
		terminal.MoveCurs(1, ss.MsgRow-1)
		terminal.DeleteLines(1)
	}
	ss.MsgRow--
}

// verify gets verification from user
func (ss *ScreenState) verify(frame *Frame, prompt string) verifyResponse {
	const verHeight = 4

	verify := verifyReplyQuit

	oldHeight := frame.ScrHeight
	oldTopM := frame.MarginTop
	oldBotM := frame.MarginBottom
	if oldHeight > verHeight {
		frame.MarginTop = verHeight / 2
		frame.ScrHeight = verHeight
		frame.MarginBottom = verHeight / 2
	}

	usePrompt := true
	var key int
	var more bool

	for {
		switch terminal.LudwigMode {
		case terminal.LudwigScreen:
			ss.Fixup(frame)
			terminal.Bold()
			if usePrompt {
				ss.messageText(prompt)
			} else {
				ss.messageText(ynaqmMsg)
			}
			terminal.Normal()
			terminal.MoveCurs(
				dotScreenCol(frame),
				frame.Dot.Line.ScrRowNr(),
			)
			key = terminal.GetPromptKey()
			if key >= 'a' && key <= 'z' {
				key = key - 'a' + 'A'
			}
			if key == 13 {
				key = 'N' // RETURN <=> NO
			}
			ss.ClearMsgs(false)

		case terminal.LudwigBatch:
			var response *text.Str
			var respLen int
			if usePrompt {
				response, respLen = ss.getLineP(frame, prompt, 1, 1, promptHelp{})
			} else {
				response, respLen = ss.getLineP(frame, ynaqmMsg, 1, 1, promptHelp{})
			}
			if respLen == 0 {
				key = 'N'
			} else {
				k := response.Get(1)
				if k >= 'a' && k <= 'z' {
					key = int(k - 'a' + 'A')
				} else {
					key = int(k)
				}
			}
		}

		if terminal.Interrupted() {
			break
		}

		more = false
		if strings.ContainsRune(ynaqmChars, rune(key)) {
			switch key {
			case ' ', 'Y':
				verify = verifyReplyYes
			case 'N':
				verify = verifyReplyNo
			case 'A':
				verify = verifyReplyAlways
			case 'Q':
				verify = verifyReplyQuit
			case '1', '2', '3', '4', '5', '6', '7', '8', '9', 'M':
				// A digit asks for that many more lines of context, and M for one.
				if ss.TopLine != nil {
					frame.ScrHeight = ss.BotLine.ScrRowNr() + 1 - ss.TopLine.ScrRowNr()
				}
				if key == 'M' {
					key = '1'
				}
				if key-'0'+frame.ScrHeight < terminal.TerminalInfo.Height {
					frame.ScrHeight += key - '0'
				} else {
					frame.ScrHeight = terminal.TerminalInfo.Height
				}
				if ss.TopLine == nil {
					ss.load(frame.Dot.Line)
				} else {
					ss.expand(true, true)
				}
				more = true
				usePrompt = true
			}
		} else {
			ScreenBeep()
			more = true
			usePrompt = false
		}

		if !more {
			break
		}
	}

	frame.ScrHeight = oldHeight
	frame.MarginTop = oldTopM
	frame.MarginBottom = oldBotM

	if verify == verifyReplyQuit {
		ExitAbort = true
	}
	return verify
}

// ScreenBeep produces a beep
func ScreenBeep() {
	if terminal.LudwigMode == terminal.LudwigScreen {
		terminal.Beep()
	}
}

// screenHome moves cursor to home position
func screenHome(clearScreen bool) {
	if terminal.LudwigMode == terminal.LudwigScreen {
		terminal.MoveCurs(1, 1)
		if clearScreen {
			terminal.ClearScr()
		}
		terminal.Flush()
	} else {
		fmt.Println("")
		fmt.Println("")
	}
}

// screenWriteStr writes a string with indent
func screenWriteStr(indent int, str string) {
	if terminal.LudwigMode == terminal.LudwigScreen {
		terminal.DisplayStr(spc(indent)+str, true)
		terminal.Flush()
	} else {
		fmt.Print(spc(indent) + str)
	}
}

// screenWriteStrWidth writes a string with indent and width
func screenWriteStrWidth(indent int, str string, width int) {
	if terminal.LudwigMode == terminal.LudwigScreen {
		strLen := min(len(str), width)
		trailingSpaces := width - strLen
		terminal.DisplayStr(spc(indent)+str[:strLen]+spc(trailingSpaces), true)
	} else {
		fmt.Print(spc(indent) + str)
	}
}

// screenWriteNameStr writes a name string with indent and width
func screenWriteNameStr(indent int, str string, width int) {
	chars := []rune(str)
	strLen := min(len(chars), width)
	trailingSpaces := width - strLen
	shown := string(chars[:strLen])
	if terminal.LudwigMode == terminal.LudwigScreen {
		terminal.DisplayStr(spc(indent)+shown+spc(trailingSpaces), true)
	} else {
		fmt.Print(spc(indent))
		fmt.Print(shown)
		fmt.Print(spc(trailingSpaces))
	}
}

// screenWriteFileNameStr writes a file name with the given indent
func screenWriteFileNameStr(indent int, str string) {
	if terminal.LudwigMode == terminal.LudwigScreen {
		terminal.DisplayStr(spc(indent), false)
		terminal.DisplayStr(str, false)
	} else {
		fmt.Print(spc(indent))
		fmt.Print(str)
	}
}

// screenWriteln writes a newline
func screenWriteln() {
	if terminal.LudwigMode == terminal.LudwigScreen {
		terminal.DisplayCrLf()
	} else {
		fmt.Println("")
	}
}

// screenWriteLines writes each of lines on a line of its own, clearing what
// was there.
func screenWriteLines(lines ...string) {
	for _, line := range lines {
		screenWriteStr(0, line)
		screenWritelnClel()
	}
}

// screenWritelnClel writes newline and clears to end of line
func screenWritelnClel() {
	if terminal.LudwigMode == terminal.LudwigScreen {
		terminal.ClearEOL()
		terminal.DisplayCrLf()
	} else {
		fmt.Println("")
	}
}

// screenHelpPrompt displays help prompt
func screenHelpPrompt(prompt string) string {
	var reply []rune

	switch terminal.LudwigMode {
	case terminal.LudwigScreen:
		terminal.Bold()
		screenWriteStr(0, prompt)
		terminal.Normal()
		terminated := false
		for !terminated {
			key := terminal.GetPromptKey()
			// GetKey returns at once while an interrupt is pending, so this
			// loop would spin if it waited for a terminator; the caller
			// sees the interrupt and abandons the help.
			if terminal.Interrupted() {
				break
			}
			if key == 13 {
				terminated = true
			} else if key == 127 {
				if len(reply) > 0 {
					reply = reply[:len(reply)-1]
					terminal.DisplayCh(8)
					terminal.DisplayCh(' ')
					terminal.DisplayCh(8)
				}
			} else if unicode.IsPrint(rune(key)) {
				ch := rune(key)
				terminal.DisplayCh(ch)
				reply = append(reply, ch)
				terminated = (ch == ' ') || len(reply) == terminal.KeyLen
			}
		}
		screenWriteln()

	case terminal.LudwigBatch:
		reply = nil
	}

	return string(reply)
}

// The Display methods below report a change to one line. Each redraws the
// whole line rather than moving the cells already on screen, which would
// assume one cell to a character and go wrong for wide and zero-width ones;
// tcell only sends the cells that changed, so this costs no more.

// CharsInserted redraws line after count characters were inserted at col.
func (ss *ScreenState) CharsInserted(line *text.Line, _, _ int) {
	ss.drawLine(line)
}

// LineChanged redraws line after columns firstCol to lastCol changed.
func (ss *ScreenState) LineChanged(line *text.Line, _, _ int) {
	ss.drawLine(line)
}

// CharsDeleted redraws line after count characters were removed at col.
func (ss *ScreenState) CharsDeleted(line *text.Line, _, _, _ int) {
	ss.drawLine(line)
}

// LineTruncated redraws line after the text past its end was removed.
func (ss *ScreenState) LineTruncated(line *text.Line) {
	ss.drawLine(line)
}

// LineRedrawn draws the whole of line again.
func (ss *ScreenState) LineRedrawn(line *text.Line) {
	ss.drawLine(line)
}

// LinesInserted shows lines inserted before beforeLine, unless they go
// before the top of the screen.
func (ss *ScreenState) LinesInserted(firstLine *text.Line, count int, beforeLine *text.Line) {
	syntaxLinesInserted(frameOf(firstLine.Frame()), firstLine, count)
	if beforeLine.ScrRowNr() != 0 && beforeLine != ss.TopLine {
		ss.linesInject(firstLine, count, beforeLine)
	}
}

// LinesRemoved takes off the screen whichever of firstLine to lastLine are
// on it, if frame is the one displayed.
func (ss *ScreenState) LinesRemoved(frame *text.Frame, firstLine, lastLine *text.Line) {
	syntaxLinesRemoved(frameOf(frame), firstLine, lastLine)
	if frameOf(frame) != ss.Frame {
		return
	}
	var firstScrLine, lastScrLine *text.Line
	if firstLine.ScrRowNr() != 0 {
		firstScrLine = firstLine
	} else if firstLine.Number() < ss.TopLine.Number() {
		firstScrLine = ss.TopLine
	}
	if lastLine.ScrRowNr() != 0 {
		lastScrLine = lastLine
	} else if lastLine.Number() > ss.BotLine.Number() {
		lastScrLine = ss.BotLine
	}
	if firstScrLine != nil && lastScrLine != nil {
		ss.linesExtract(firstScrLine, lastScrLine)
	}
}

// TextDirtied records that line needs its syntax highlighting recomputed.
func (ss *ScreenState) TextDirtied(frame *text.Frame, line *text.Line) {
	syntaxMarkLineDirty(frameOf(frame), line)
}

// Screen is the editor's one screen handler.
var Screen ScreenState
