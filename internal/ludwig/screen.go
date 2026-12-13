// Map a range of lines onto the screen, or unmap the screen. Maintain that
// mapping. Also SCREEN supports the HARDCOPY/BATCH mode of editing, by
// providing methods of outputting lines and error messages under these
// circumstances as well.

package ludwig

import (
	"bufio"
	"fmt"
	"strings"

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
	Frame    *Frame
	TopLine  *text.Line
	BotLine  *text.Line
	MsgRow   int
	NeedsFix bool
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
		for i := 0; i < len(message); {
			ss.freeBottomLine()
			terminal.MoveCurs(1, terminal.TerminalInfo.Height)
			j := min(len(message)-i, terminal.TerminalInfo.Width-1)
			terminal.Bold()
			terminal.DisplayStr(message[i:i+j], true)
			terminal.Normal()
			i += j
		}
	} else {
		fmt.Println(message)
	}
}

// drawLine draws a line if it is on the screen
func (ss *ScreenState) drawLine(line *text.Line) {
	terminal.MoveCurs(1, line.ScrRowNr)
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
		if strlen > ss.Frame.ScrWidth {
			strlen = ss.Frame.ScrWidth
		}
		if eopLine {
			terminal.Dim()
			terminal.DisplayStr(line.Str.Slice(offset+1, strlen), true)
			terminal.Normal()
		} else if line.HlMatch != nil {
			syntaxDrawLine(line, offset, strlen)
			terminal.ClearEOL()
		} else {
			terminal.DisplayStr(line.Str.Slice(offset+1, strlen), true)
		}
	}

	if line.ScrRowNr == ss.MsgRow {
		ss.MsgRow++
	}
}

// redraw redraws the screen exactly as is
func (ss *ScreenState) redraw() {
	if ss.Frame != nil {
		terminal.ClearScr()
		ss.MsgRow = terminal.TerminalInfo.Height + 1
		ss.NeedsFix = false
		for line := range text.LinesBetween(ss.TopLine, ss.BotLine) {
			ss.drawLine(line)
		}
	}
}

// slideLine slides a line according to slide_dist and slide_state
func (ss *ScreenState) slideLine(line *text.Line, slideDist int, slideState slideKind) {
	if line.Next() == nil {
		return
	}

	offset := ss.Frame.ScrOffset
	width := ss.Frame.ScrWidth

	terminal.MoveCurs(1, line.ScrRowNr)

	if slideState == slideLeft {
		overlap := line.Used - offset
		if overlap > 0 {
			if overlap > slideDist {
				terminal.InsertChars(slideDist)
				overlap = slideDist
			}
			terminal.DisplayStr(line.Str.Slice(offset+1, overlap), false)
		}
	} else {
		if offset-slideDist < line.Used {
			overlap := line.Used - (offset - slideDist + width)
			if slideDist >= width {
				terminal.ClearEOL()
				slideDist = width
			} else {
				terminal.DeleteChars(slideDist)
				terminal.MoveCurs(width+1-slideDist, line.ScrRowNr)
			}
			if overlap > 0 {
				if overlap > slideDist {
					overlap = slideDist
				}
				terminal.DisplayStr(line.Str.Slice(offset+width+1-slideDist+1, overlap), false)
			}
		}
	}
}

// slide slides the whole screen the specified distance
func (ss *ScreenState) slide(dist int) {
	if ss.Frame != nil {
		if dist != 0 {
			ss.Frame.ScrOffset += dist
			var s slideKind
			if dist < 0 {
				s = slideLeft
				dist = -dist
			} else {
				s = slideRight
			}
			l := ss.TopLine
			for l != nil {
				ss.slideLine(l, dist, s)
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
		if ss.Frame.Dot.Line.ScrRowNr == 0 {
			ss.Frame.ScrDotLine =
				(ss.Frame.MarginTop+ss.Frame.ScrHeight-ss.Frame.MarginBottom+1)/2 +
					(terminal.TerminalInfo.Height-ss.Frame.ScrHeight)/2
		} else {
			ss.Frame.ScrDotLine = ss.Frame.Dot.Line.ScrRowNr
		}
		terminal.ClearScr()
		ss.MsgRow = terminal.TerminalInfo.Height + 1
		ss.NeedsFix = false
		ss.TopLine.ScrRowNr = 0
		for ss.TopLine != ss.BotLine {
			ss.TopLine = ss.TopLine.Next()
			ss.TopLine.ScrRowNr = 0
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
		// FORWARD DIRECTION
		var botLineNr int
		if expand {
			botLineNr = botLine.Number()
			eopLineNr := ss.Frame.LastGroup.FirstLineNr + ss.Frame.LastGroup.LastLine.OffsetNr
			remainingLines := eopLineNr - botLineNr
			if remainingLines < count {
				count = remainingLines
			}
			botLineRow := botLine.ScrRowNr
			freeLines := min(terminal.TerminalInfo.Height-botLineRow, count)
			if count-freeLines <= botLineRow {
				for rowNr := botLineRow + 1; rowNr <= botLineRow+freeLines; rowNr++ {
					botLine = botLine.Next()
					botLine.ScrRowNr = rowNr
					ss.drawLine(botLine)
				}
				ss.BotLine = botLine
				count -= freeLines
				if count == 0 {
					return
				}
			}
		}

		if count > botLine.ScrRowNr {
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
				botLine.ScrRowNr = terminal.TerminalInfo.Height
				ss.drawLine(botLine)
				ss.expand(true, false)
			}
			return
		}

		// SCROLL 'COUNT' LINES ONTO THE SCREEN
		for count > 0 {
			count--
			terminal.ScrollUp(1)
			if ss.MsgRow <= terminal.TerminalInfo.Height {
				ss.MsgRow--
			}

			if expand {
				botLine.Next().ScrRowNr = botLine.ScrRowNr
				ss.drawLine(botLine.Next())
				botLine = botLine.Next()
			} else {
				botLine.ScrRowNr--
			}

			topLine.ScrRowNr--
			if topLine.ScrRowNr == 0 {
				topLine.Next().ScrRowNr = 1
				topLine = topLine.Next()
			}
		}
	} else {
		// BACKWARD DIRECTION
		count = -count
		var topLineNr int
		if expand {
			topLineNr = topLine.Number()
			remainingLines := topLineNr - 1
			if remainingLines < count {
				count = remainingLines
			}
			topLineRow := topLine.ScrRowNr
			freeLines := min(topLineRow-1, count)

			if topLineRow+count-freeLines <= terminal.TerminalInfo.Height+1 {
				for rowNr := topLineRow - 1; rowNr >= topLineRow-freeLines; rowNr-- {
					topLine = topLine.Prev()
					topLine.ScrRowNr = rowNr
					ss.drawLine(topLine)
				}
				ss.TopLine = topLine
				count -= freeLines
				if count == 0 {
					return
				}
			}
		}

		if count+topLine.ScrRowNr > terminal.TerminalInfo.Height+1 {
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
				tmpTopLine.ScrRowNr = 1 + terminal.TerminalInfo.Height - ss.Frame.ScrHeight
				ss.drawLine(tmpTopLine)
				ss.expand(false, true)
			}
			return
		}

		// SCROLL 'COUNT' LINES ONTO THE SCREEN
		for count > 0 {
			count--
			terminal.MoveCurs(1, 1)
			terminal.InsertLines(1)
			if ss.MsgRow <= terminal.TerminalInfo.Height {
				ss.MsgRow++
			}

			if expand {
				topLine.Prev().ScrRowNr = topLine.ScrRowNr
				ss.drawLine(topLine.Prev())
				topLine = topLine.Prev()
			} else {
				topLine.ScrRowNr--
			}

			if botLine.ScrRowNr == terminal.TerminalInfo.Height {
				botLine.ScrRowNr = 0
				botLine.Prev().ScrRowNr = terminal.TerminalInfo.Height
				botLine = botLine.Prev()
			} else {
				botLine.ScrRowNr++
			}
		}
	}

	// NOW RESET THE DAMAGED SCREEN POINTERS AND LINE NUMBERS
	ss.TopLine = topLine
	ss.BotLine = botLine

	rowNr := topLine.ScrRowNr
	for topLine != botLine {
		topLine.ScrRowNr = rowNr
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

	linesOnScr := botLine.ScrRowNr + 1 - topLine.ScrRowNr

	for linesOnScr < height && (upwards || downwards) {
		if downwards {
			downwards = false
			curRow := botLine.ScrRowNr
			if botLine.Next() != nil {
				if curRow < terminal.TerminalInfo.Height {
					downwards = true
					linesOnScr++
					botLine = botLine.Next()
					botLine.ScrRowNr = curRow + 1
					ss.drawLine(botLine)
				}
			}
		}

		if upwards {
			upwards = false
			curRow := topLine.ScrRowNr
			if curRow > 1 {
				if topLine.Prev() != nil {
					upwards = true
					linesOnScr++
					topLine = topLine.Prev()
					topLine.ScrRowNr = curRow - 1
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
				linesOnScr = ss.BotLine.ScrRowNr + 1 - ss.TopLine.ScrRowNr
			}
		}
		if initUpwards && linesOnScr < height {
			nrLines := ss.TopLine.Number()
			if nrLines >= height-linesOnScr {
				nrLines = height - linesOnScr
			}
			ss.scroll(-nrLines, true)
		}
	}

	// Redraw the <TOP> and <BOTTOM> markers.
	if ss.BotLine.Next() != nil {
		curRow := ss.BotLine.ScrRowNr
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

	if ss.TopLine.ScrRowNr > 1 {
		terminal.MoveCurs(1, ss.TopLine.ScrRowNr-1)
		terminal.Bold()
		terminal.DisplayStr("<TOP>", true)
		terminal.Normal()
	}
}

// linesExtract extracts lines from the screen
func (ss *ScreenState) linesExtract(firstLine *text.Line, lastLine *text.Line) {
	if lastLine != ss.BotLine {
		// EXTRACTION NOT AT BOT-OF-SCR ACCOMPLISHED VIA TERMINAL H/W
		terminal.MoveCurs(1, firstLine.ScrRowNr)
		count := lastLine.ScrRowNr + 1 - firstLine.ScrRowNr
		terminal.DeleteLines(count)
		if ss.MsgRow <= terminal.TerminalInfo.Height {
			ss.MsgRow -= count
		}

		lineLimit := lastLine.Next()
		if firstLine == ss.TopLine {
			ss.TopLine = lineLimit
		}
		count = lineLimit.ScrRowNr - firstLine.ScrRowNr
		for {
			firstLine.ScrRowNr = 0
			firstLine = firstLine.Next()
			if firstLine == lineLimit {
				break
			}
		}
		lineLimit = ss.BotLine.Next()
		for {
			firstLine.ScrRowNr -= count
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
			ss.BotLine.ScrRowNr = 0
			ss.BotLine = ss.BotLine.Prev()
			if ss.BotLine == lineLimit {
				break
			}
		}
		terminal.MoveCurs(1, ss.BotLine.ScrRowNr+1)
		terminal.ClearEOS()
		ss.MsgRow = terminal.TerminalInfo.Height + 1
	}
}

// linesInject injects lines into the screen
func (ss *ScreenState) linesInject(firstLine *text.Line, count int, beforeLine *text.Line) {
	// HEURISTIC -- KEEP AS MANY LINES ON THE SCREEN AS POSSIBLE
	freeSpaceBelow := terminal.TerminalInfo.Height - ss.BotLine.ScrRowNr
	freeSpaceAbove := ss.TopLine.ScrRowNr - 1

	if freeSpaceAbove > 0 && beforeLine != ss.TopLine &&
		terminal.TerminalInfo.Height > beforeLine.ScrRowNr-freeSpaceAbove+count {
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
			rowNr := line.ScrRowNr - scrollupCount
			for {
				line.ScrRowNr = rowNr
				rowNr++
				line = line.Next()
				if line == firstLine {
					break
				}
			}

			ss.BotLine.ScrRowNr -= scrollupCount
			beforeLine.ScrRowNr = rowNr
		}
	}

	// The screen is now optimally placed for the insertion
	if beforeLine == ss.TopLine && freeSpaceAbove > 0 && count+1 <= terminal.TerminalInfo.Height {
		rowNr := ss.TopLine.ScrRowNr - 1
		for rowNr > 1 && count > 0 {
			ss.TopLine = ss.TopLine.Prev()
			ss.TopLine.ScrRowNr = rowNr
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
		rowNr := beforeLine.ScrRowNr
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
		for i := line.ScrRowNr + count; i >= terminal.TerminalInfo.Height+1; i-- {
			if line.ScrRowNr == 0 {
				break
			}
			line.ScrRowNr = 0
			line = line.Prev()
		}

		if line.ScrRowNr != 0 {
			// Lines were pushed but left on the screen
			ss.BotLine = line
			rowNr = line.ScrRowNr + count
			for {
				if line.ScrRowNr == 0 {
					line.ScrRowNr = rowNr
					ss.drawLine(line)
				} else {
					line.ScrRowNr = rowNr
				}
				rowNr--
				line = line.Prev()
				if line == firstLine {
					break
				}
			}
			line.ScrRowNr = rowNr
			ss.drawLine(line)
		} else {
			// No lines were left on the screen
			ss.BotLine = firstLine
			firstLine.ScrRowNr = rowNr
			ss.drawLine(firstLine)
			ss.expand(false, true)
		}
	}
}

// load loads a screen centered on the given line
func (ss *ScreenState) load(line *text.Line) {
	frame := frameOf(line.Group.Frame)

	switch terminal.LudwigMode {
	case terminal.LudwigBatch:
		// Do nothing

	case terminal.LudwigHardcopy:
		newRow := frame.ScrHeight / 2
		for newRow > 0 && line.Prev() != nil {
			line = line.Prev()
			newRow--
		}
		dotLine := frame.Dot.Line
		dotCol := frame.Dot.Col
		newRow = 1
		for newRow <= frame.ScrHeight && line != nil {
			if newRow == 1 {
				fmt.Println("WINDOW:")
			}
			buflen := line.Used
			if line.Next() == nil {
				buflen = line.Len()
			}
			if buflen > 0 && line.Str != nil {
				fmt.Println(line.Str.Slice(1, buflen))
			} else {
				fmt.Println("")
			}
			if line == dotLine {
				switch dotCol {
				case 1:
					fmt.Println("<")
				case text.MaxStrLenP:
					fmt.Print(strings.Repeat(" ", text.MaxStrLen-1))
					fmt.Println(">")
				default:
					fmt.Print(strings.Repeat(" ", dotCol-2))
					fmt.Println("><")
				}
			}
			newRow++
			line = line.Next()
		}

	case terminal.LudwigScreen:
		if ss.Frame != nil {
			ss.unload()
		} else {
			terminal.ClearScr()
			ss.MsgRow = terminal.TerminalInfo.Height + 1
			ss.NeedsFix = false
		}

		newRow := frame.ScrDotLine
		lineNr := line.Number()
		eopLineNr := frame.LastGroup.FirstLineNr + frame.LastGroup.NrLines - 1
		if (eopLineNr - lineNr) < (terminal.TerminalInfo.Height - newRow) {
			newRow = terminal.TerminalInfo.Height - (eopLineNr - lineNr)
		}
		if lineNr < newRow {
			newRow = lineNr
		}

		line.ScrRowNr = newRow

		// Move left or right in 1/2 window chunks until DOT on screen
		dotCol := frame.Dot.Col
		for dotCol <= frame.ScrOffset || dotCol > frame.ScrOffset+frame.ScrWidth {
			halfWidth := frame.ScrWidth / 2
			if halfWidth == 0 {
				halfWidth = 1
			}
			if dotCol <= frame.ScrOffset {
				if frame.ScrOffset > halfWidth {
					frame.ScrOffset -= halfWidth
				} else {
					frame.ScrOffset = 0
				}
			} else if frame.ScrOffset+halfWidth+frame.ScrWidth < text.MaxStrLenP {
				frame.ScrOffset += halfWidth
			} else {
				frame.ScrOffset = text.MaxStrLenP - frame.ScrWidth
			}
		}

		// Load the screen
		ss.Frame = frame
		ss.BotLine = line
		ss.TopLine = line
		ss.drawLine(line)
		ss.expand(true, true)
	}
}

// position positions the screen and cursor
func (ss *ScreenState) position(newLine *text.Line, newCol int) {
	if frameOf(newLine.Group.Frame) != ss.Frame {
		ss.load(newLine)
		return
	}

	offset := ss.Frame.ScrOffset
	width := ss.Frame.ScrWidth
	topMargin := ss.Frame.MarginTop
	botMargin := ss.Frame.MarginBottom

	// Check if position is already on screen between margins
	if newLine.ScrRowNr == 0 ||
		(newLine.ScrRowNr-ss.TopLine.ScrRowNr < topMargin && ss.TopLine.Prev() != nil) ||
		(ss.BotLine.ScrRowNr-newLine.ScrRowNr < botMargin && ss.BotLine.Next() != nil) ||
		newCol <= offset || newCol > offset+width {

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
			slideDist = newCol - (offset + width)
			if slideDist > 0 {
				slideState = slideRedraw
				if offset > text.MaxStrLenP-width/4 {
					slideState = slideRight
					slideDist = text.MaxStrLenP - (offset + width)
				}
			}
		}

		// Compute vertical adjusting needed
		scrollState := scrollDont
		var scrollDist int
		if slideState != slideRedraw &&
			(newLine.ScrRowNr == 0 ||
				(newLine.ScrRowNr-ss.TopLine.ScrRowNr < topMargin && ss.TopLine.Prev() != nil) ||
				(ss.BotLine.ScrRowNr-newLine.ScrRowNr < botMargin && ss.BotLine.Next() != nil)) {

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
					nrRows := terminal.TerminalInfo.Height - botLine.ScrRowNr
					var rowNr int
					if nrRows >= scrollDist {
						rowNr = 0
					} else {
						rowNr = scrollDist - nrRows
					}
					// Adjust lines that will be left on screen
					for line != nil {
						if line.ScrRowNr > rowNr {
							ss.slideLine(line, slideDist, slideState)
						}
						if line != botLine {
							line = line.Next()
						} else {
							line = nil
						}
					}

				case scrollBack:
					// Decide which lines will be left on screen
					nrRows := topLine.ScrRowNr - 1
					var rowNr int
					if nrRows < scrollDist {
						rowNr = terminal.TerminalInfo.Height
					} else {
						rowNr = terminal.TerminalInfo.Height - (scrollDist - nrRows)
					}
					// Adjust lines that will be left on screen
					for line != nil {
						if line.ScrRowNr <= rowNr {
							ss.slideLine(line, slideDist, slideState)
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
			if ss.TopLine.ScrRowNr == 1 {
				ss.drawLine(ss.TopLine)
			} else {
				terminal.MoveCurs(1, 1)
				terminal.ClearEOL()
				if ss.TopLine.ScrRowNr == 2 {
					ss.NeedsFix = true
				}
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
	ss.NeedsFix = false
	ss.expand(true, true)
	terminal.MoveCurs(
		frame.Dot.Col-frame.ScrOffset,
		frame.Dot.Line.ScrRowNr,
	)
}

func advance(line *text.Line, count int) *text.Line {
	for count > 0 && line != nil {
		line = line.Next()
		count--
	}
	return line
}

// Fixup makes sure the screen is correct
func (ss *ScreenState) Fixup(frame *Frame) {
	if terminal.TtWinChanged {
		ss.resize(frame)
	} else {
		if ss.Frame != frame {
			if ss.MsgRow <= terminal.TerminalInfo.Height {
				ss.ClearMsgs(true)
			}
			ss.load(frame.Dot.Line)
		} else {
			needsReposition := frame.Dot.Line.ScrRowNr == 0 ||
				(frame.Dot.Line.ScrRowNr-ss.TopLine.ScrRowNr < frame.MarginTop &&
					ss.TopLine.Prev() != nil) ||
				(terminal.TerminalInfo.Height-frame.Dot.Line.ScrRowNr < frame.MarginBottom &&
					advance(ss.BotLine.Next(), terminal.TerminalInfo.Height-ss.BotLine.ScrRowNr) != nil) ||
				frame.Dot.Col <= frame.ScrOffset ||
				frame.Dot.Col > frame.ScrOffset+frame.ScrWidth

			if needsReposition {
				if ss.MsgRow <= terminal.TerminalInfo.Height {
					ss.ClearMsgs(true)
				}
				ss.position(frame.Dot.Line, frame.Dot.Col)
			} else if ss.MsgRow <= terminal.TerminalInfo.Height {
				terminal.MoveCurs(
					frame.Dot.Col-frame.ScrOffset,
					frame.Dot.Line.ScrRowNr,
				)
				key := terminal.GetKey()
				ss.ClearMsgs(false)
				if terminal.Interrupted() {
					return
				}
				terminal.TakeBackKey(key)
			}
		}
		ss.NeedsFix = false
		syntaxApplyDirty(frame)
		ss.expand(true, true)
		terminal.MoveCurs(
			frame.Dot.Col-frame.ScrOffset,
			frame.Dot.Line.ScrRowNr,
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

	if ss.TopLine.ScrRowNr > maxTp {
		return
	}

	if ss.BotLine.ScrRowNr < ss.MsgRow-maxTp {
		promptRegion[thisTp].LineNr = ss.MsgRow - maxTp + thisTp - 1
		return
	}

	// Find the screen line that will be overwritten by this prompt row.
	tmpLine := ss.TopLine
	for index := ss.TopLine.ScrRowNr; index <= thisTp-1; index++ {
		tmpLine = tmpLine.Next()
	}
	promptRegion[thisTp].Redraw = tmpLine

	if ss.Frame.Dot.Line.ScrRowNr > 2 {
		return
	}

	// Dot is near the top of the screen; reposition the prompt to the bottom
	// to avoid obscuring it.
	tmpLine = ss.BotLine
	for index := terminal.TerminalInfo.Height - ss.BotLine.ScrRowNr; index <= maxTp-thisTp-1; index++ {
		tmpLine = tmpLine.Prev()
	}
	if terminal.TerminalInfo.Height-ss.BotLine.ScrRowNr > maxTp-thisTp {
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

// getLineP gets a line from the user
func (ss *ScreenState) getLineP(
	frame *Frame,
	prompt string,
	maxTp int,
	thisTp int,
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
	outbuf, outlen := terminal.GetInput(prompt, text.MaxStrLen)

	if terminal.Interrupted() {
		return nil, 0
	}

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
		// IF SCREEN NOT MAPPED.
		terminal.DisplayCrLf()
		terminal.DeleteLines(1)
		return
	}
	ss.NeedsFix = true
	// IF BOTTOM LINE FREE.
	// The bottom line is already free, so nothing needs clearing, but MsgRow
	// must still move up after the chain; an early return would skip that.
	if (ss.MsgRow > terminal.TerminalInfo.Height) && (ss.BotLine.ScrRowNr < terminal.TerminalInfo.Height) { //revive:disable-line:empty-block
	} else if ss.BotLine.ScrRowNr+2 < ss.MsgRow {
		// IF ROOM BELOW BOT LINE.
		// +2 because of <eos> line.
		terminal.MoveCurs(1, ss.BotLine.ScrRowNr+2)
		terminal.DeleteLines(1)
	} else if ss.TopLine.ScrRowNr != 1 {
		// IF TOP LINE FREE.
		ss.scroll(1, false)
	} else {
		if ss.BotLine.ScrRowNr+1 < ss.MsgRow {
			// IF ROOM FOR MORE MSGS.
			terminal.MoveCurs(1, ss.BotLine.ScrRowNr+1)
			terminal.DeleteLines(1)
		} else if (ss.Frame.Dot.Line != ss.TopLine) &&
			!((ss.Frame.Dot.Line != ss.BotLine) &&
				(ss.BotLine.ScrRowNr == terminal.TerminalInfo.Height)) {
			// IF DOT NOT ON TOP LINE,
			// AND WE CANT USE THE BOT.
			ss.scroll(1, false)
		} else if ss.MsgRow <= terminal.TerminalInfo.Height/2 {
			// 1/2 SCREEN ALREADY MSGS.
			terminal.MoveCurs(1, ss.MsgRow)
			terminal.DeleteLines(1)
			return
		} else {
			// CONTRACT SCREEN 1 LINE.
			ss.BotLine.ScrRowNr = 0
			ss.BotLine = ss.BotLine.Prev()
			terminal.MoveCurs(1, ss.MsgRow-1)
			terminal.DeleteLines(1)
		}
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
				frame.Dot.Col-frame.ScrOffset,
				frame.Dot.Line.ScrRowNr,
			)
			key = terminal.GetKey()
			if key >= 'a' && key <= 'z' {
				key = key - 'a' + 'A'
			}
			if key == 13 {
				key = 'N' // RETURN <=> NO
			}
			ss.ClearMsgs(false)

		case terminal.LudwigBatch, terminal.LudwigHardcopy:
			var response *text.Str
			var respLen int
			if usePrompt {
				response, respLen = ss.getLineP(frame, prompt, 1, 1)
			} else {
				response, respLen = ss.getLineP(frame, ynaqmMsg, 1, 1)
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
		if strings.IndexByte(ynaqmChars, byte(key)) != -1 {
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
				// MORE CONTEXT PLEASE
				if ss.TopLine != nil {
					frame.ScrHeight = ss.BotLine.ScrRowNr + 1 - ss.TopLine.ScrRowNr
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

// screenWriteInt writes an integer to screen
func screenWriteInt(intVal int, width int) {
	if terminal.LudwigMode == terminal.LudwigScreen {
		str := fmt.Sprintf("%*d", width, intVal)
		terminal.DisplayStr(str, false)
	} else {
		fmt.Printf("%d", intVal)
	}
}

// screenWriteCh writes a character with indent
func screenWriteCh(indent int, ch byte) {
	if terminal.LudwigMode == terminal.LudwigScreen {
		terminal.DisplayStr(spc(indent)+string(ch), false)
	} else {
		fmt.Print(spc(indent) + string(ch))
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
	case terminal.LudwigScreen, terminal.LudwigHardcopy:
		if terminal.LudwigMode == terminal.LudwigScreen {
			terminal.Bold()
		}
		screenWriteStr(0, prompt)
		if terminal.LudwigMode == terminal.LudwigScreen {
			terminal.Normal()
		}
		terminated := false
		for !terminated {
			key := terminal.GetKey()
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
			} else if text.IsPrintable(rune(key)) {
				ch := terminal.ReadChar(key)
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

// CharsInserted redraws line after count characters were inserted at col.
func (ss *ScreenState) CharsInserted(line *text.Line, col, count int) {
	frame := frameOf(line.Group.Frame)
	scrCol := col - frame.ScrOffset
	if scrCol > frame.ScrWidth {
		return
	}
	if scrCol <= 0 {
		scrCol = 1
	}
	terminal.MoveCurs(scrCol, line.ScrRowNr)
	firstColRedraw := col
	var lastColRedraw int
	if firstColRedraw <= frame.ScrOffset {
		firstColRedraw = frame.ScrOffset + 1
	}
	if (scrCol+count <= frame.ScrWidth) && (scrCol+frame.ScrOffset <= line.Used) {
		terminal.InsertChars(count)
		lastColRedraw = firstColRedraw + count - 1
	} else {
		lastColRedraw = line.Used
	}
	if lastColRedraw > frame.ScrWidth+frame.ScrOffset {
		lastColRedraw = frame.ScrWidth + frame.ScrOffset
	}
	lenRedraw := lastColRedraw - firstColRedraw + 1
	if lenRedraw > 0 {
		terminal.DisplayStr(line.Str.Slice(firstColRedraw, lenRedraw), false)
	}
}

// LineChanged redraws columns firstCol to lastCol of line.
func (ss *ScreenState) LineChanged(line *text.Line, firstCol, lastCol int) {
	frame := frameOf(line.Group.Frame)
	firstColOnScr := firstCol
	if firstColOnScr <= frame.ScrOffset {
		firstColOnScr = frame.ScrOffset + 1
	}
	lastColOnScr := lastCol + 1
	if lastColOnScr > frame.ScrWidth+frame.ScrOffset {
		lastColOnScr = frame.ScrWidth + frame.ScrOffset + 1
	}
	lenOnScr := lastColOnScr - firstColOnScr
	if lenOnScr > 0 {
		terminal.MoveCurs(firstColOnScr-frame.ScrOffset, line.ScrRowNr)
		terminal.DisplayStr(line.Str.Slice(firstColOnScr, lenOnScr), false)
	}
}

// CharsDeleted redraws line after count characters were removed at col,
// dragging the characters already on screen into place where it can.
func (ss *ScreenState) CharsDeleted(line *text.Line, col, count, oldUsed int) {
	frame := frameOf(line.Group.Frame)
	offsetPWidth := frame.ScrOffset + frame.ScrWidth
	if col > offsetPWidth {
		return
	}
	firstColOnScr := col
	if col <= frame.ScrOffset {
		firstColOnScr = frame.ScrOffset + 1
	}
	if (firstColOnScr+count <= offsetPWidth) && (firstColOnScr+count <= oldUsed) {
		terminal.MoveCurs(firstColOnScr-frame.ScrOffset, line.ScrRowNr)
		terminal.DeleteChars(count)
		firstColOnScr = offsetPWidth + 1 - count
		if firstColOnScr > line.Used {
			return
		}
	}
	terminal.MoveCurs(firstColOnScr-frame.ScrOffset, line.ScrRowNr)
	var bufLen int
	if line.Used <= frame.ScrOffset+frame.ScrWidth {
		bufLen = line.Used + 1 - firstColOnScr
	} else {
		bufLen = frame.ScrOffset + frame.ScrWidth + 1 - firstColOnScr
	}
	if bufLen <= 0 {
		terminal.ClearEOL()
	} else {
		terminal.DisplayStr(line.Str.Slice(firstColOnScr, bufLen), true)
	}
}

// LineTruncated clears the screen after the end of line.
func (ss *ScreenState) LineTruncated(line *text.Line) {
	frame := frameOf(line.Group.Frame)
	if line.Used <= frame.ScrOffset {
		terminal.MoveCurs(1, line.ScrRowNr)
		terminal.ClearEOL()
	} else if line.Used+1 <= frame.ScrOffset+frame.ScrWidth {
		terminal.MoveCurs(line.Used+1-frame.ScrOffset, line.ScrRowNr)
		terminal.ClearEOL()
	}
}

// LineRedrawn draws the whole of line again.
func (ss *ScreenState) LineRedrawn(line *text.Line) {
	ss.drawLine(line)
}

// LinesInserted shows lines inserted before beforeLine, unless they go
// before the top of the screen.
func (ss *ScreenState) LinesInserted(firstLine *text.Line, count int, beforeLine *text.Line) {
	if beforeLine.ScrRowNr != 0 && beforeLine != ss.TopLine {
		ss.linesInject(firstLine, count, beforeLine)
	}
}

// LinesRemoved takes off the screen whichever of firstLine to lastLine are
// on it, if frame is the one displayed.
func (ss *ScreenState) LinesRemoved(frame *text.Frame, firstLine, lastLine *text.Line) {
	if frameOf(frame) != ss.Frame {
		return
	}
	firstLineNr := firstLine.Group.FirstLineNr + firstLine.OffsetNr
	var firstScrLine, lastScrLine *text.Line
	if firstLine.ScrRowNr != 0 {
		firstScrLine = firstLine
	} else if firstLineNr < ss.TopLine.Group.FirstLineNr+ss.TopLine.OffsetNr {
		firstScrLine = ss.TopLine
	}
	if lastLine.ScrRowNr != 0 {
		lastScrLine = lastLine
	} else if lastLine.Group.FirstLineNr+lastLine.OffsetNr > ss.BotLine.Group.FirstLineNr+ss.BotLine.OffsetNr {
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
