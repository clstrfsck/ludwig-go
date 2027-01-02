// Text manipulation routines.

package text

import (
	"math"
	"slices"
)

// Messages from the text operations.
const (
	MsgCantSplitNullLine Error = "Can't split the null line."
	MsgNoRoomOnLine      Error = "Operation would cause a line to become too long."
)

// ReturnCol calculates which column to place dot on after a return or split
func (line *Line) ReturnCol(curCol int, splitting bool) int {
	newLine := line
	var newCol int

	if curCol >= line.Frame().MarginLeft {
		newCol = line.Frame().MarginLeft
	} else {
		newCol = 1
	}

	if line.Frame().Options.Has(OptAutoIndent) && (newLine.Next() != nil) {
		str1 := &newLine.Str
		used1 := newLine.TextEnd()
		str2 := &newLine.Str
		used2 := newLine.TextEnd()

		if next := newLine.Next(); next.Next() != nil && !splitting {
			str2 = &next.Str
			used2 = next.TextEnd()
		}

		for {
			if newCol <= used1 {
				if str1.Get(newCol) != ' ' {
					break
				}
			}
			if newCol <= used2 {
				if str2.Get(newCol) != ' ' {
					break
				}
			} else {
				if newCol >= used1 {
					break
				}
			}
			newCol++
		}
	}
	return newCol
}

// RealizeNull converts the null line into a real line
func (line *Line) RealizeNull() {
	newNull := NewLine()
	LinesInject([]*Line{newNull}, line)
	MarksShift(line, 1, MaxStrLenP, newNull, 1)
	newNull.Frame().ModifiedAtDot()
}

// Insert inserts text at a specified position. Inside a tab, the tab's columns
// before the text become spaces, and the rest stays a tab.
func Insert(
	updateScreen bool,
	count int,
	buf *Str,
	bufLen int,
	dst *Mark,
) bool {
	insertLen := count * bufLen
	if insertLen > 0 {
		dstLine := dst.Line
		dstCol := dst.Col

		tailLen := dstLine.usedFrom(dstCol)
		finalLen := dstCol - 1 + insertLen + tailLen
		if finalLen > MaxStrLen {
			return false
		}
		if dstLine.Next() == nil {
			dstLine.RealizeNull()
			dstLine = dstLine.Prev()
		}
		dstLine.cutTabBefore(dstCol)
		recordLineChange(dstLine, dstCol, 0, insertLen)

		dstLine.grow(finalLen)
		MarksShift(dstLine, dstCol, MaxStrLenP-dstCol, dstLine, dstCol+insertLen)
		dstLine.Str.Copy(&dstLine.Str, dstCol, tailLen, dstCol+insertLen)
		newCol := dstCol
		for range count {
			dstLine.Str.Copy(buf, 1, bufLen, newCol)
			newCol += bufLen
		}

		dstLine.Used = finalLen
		dstLine.changed()

		if updateScreen && dstLine.ScrRowNr() != 0 {
			display.CharsInserted(dstLine, dstCol, insertLen)
		}
	}
	return true
}

// Overtype overtypes text at a specified position. Of a tab it covers part of,
// the columns before the text become spaces, and those after it stay a tab.
func Overtype(
	updateScreen bool,
	count int,
	buf *Str,
	bufLen int,
	dst *Mark,
) bool {
	overtypeLen := count * bufLen
	if overtypeLen > 0 {
		dstLine := dst.Line
		finalLen := dst.Col + overtypeLen - 1
		if finalLen > MaxStrLen {
			return false
		}
		if dstLine.Next() == nil {
			dst.Line.RealizeNull()
			dstLine = dstLine.Prev()
		}
		recordLineChange(dstLine, dst.Col, overtypeLen, overtypeLen)

		dstLine.grow(finalLen)
		newCol := dst.Col
		for range count {
			dstLine.Str.Copy(buf, 1, bufLen, newCol)
			newCol += bufLen
		}
		dstLine.clearBrokenTab(dst.Col)
		dstLine.clearBrokenTab(newCol)

		dstLine.Used = max(dstLine.Used, finalLen)
		dstLine.changed()

		if updateScreen && dstLine.ScrRowNr() != 0 {
			display.LineChanged(dstLine, dst.Col, newCol-1)
		}

		// Update the destination mark
		dstLine.noteMove(dst)
		dst.Col += overtypeLen
	}
	return true
}

// InsertSpaces inserts count spaces at dst, and draws them.
func InsertSpaces(count int, dst *Mark) bool {
	return Insert(true, 1, NewBlankStr(count), count, dst)
}

// OvertypeSpaces overtypes count characters at dst with spaces, and draws them.
func OvertypeSpaces(count int, dst *Mark) bool {
	return Overtype(true, 1, NewBlankStr(count), count, dst)
}

// InsertTpar inserts a trailing parameter at a mark position. It returns
// equalsMark, created or moved to the start of the inserted text. The
// returned mark should always be assigned back, even on failure.
func InsertTpar(tp *TPar, beforeMark *Mark, equalsMark *Mark) (*Mark, error) {
	// Check for the simple case
	if tp.Con == nil {
		if !Insert(true, 1, tp.Str, tp.Len, beforeMark) {
			return equalsMark, MsgNoRoomOnLine
		}
		equalsMark = MarkCreate(beforeMark.Line, beforeMark.Col-tp.Len, equalsMark)
	} else {
		if beforeMark.Col-1+tp.Len > MaxStrLen {
			return equalsMark, MsgNoRoomOnLine
		}
		lineCount := 0
		tmpTp := tp.Con
		for tmpTp.Con != nil {
			lineCount++
			tmpTp = tmpTp.Con
		}
		if tmpTp.Len+beforeMark.Line.usedFrom(beforeMark.Col) > MaxStrLen {
			return equalsMark, MsgNoRoomOnLine
		}
		lines := LinesCreate(lineCount)
		if beforeMark.Line.Next() == nil {
			beforeMark.Line.RealizeNull()
		}
		var err error
		if equalsMark, err = SplitLine(beforeMark, 1, equalsMark); err != nil {
			return equalsMark, err
		}
		if !Insert(true, 1, tp.Str, tp.Len, equalsMark) {
			return equalsMark, ErrQuiet
		}
		equalsMark.Col -= tp.Len
		tmpTp = tp.Con
		for _, tmpLine := range lines {
			tmpLine.ChangeLength(tmpTp.Len)
			tmpLine.Str.Copy(tmpTp.Str, 1, tmpTp.Len, 1)
			tmpLine.Used = tmpTp.Len
			tmpTp = tmpTp.Con
		}
		LinesInject(lines, beforeMark.Line)
		if !Insert(true, 1, tmpTp.Str, tmpTp.Len, beforeMark) {
			return equalsMark, ErrQuiet
		}
	}
	return equalsMark, nil
}

// DeleteChars deletes count characters at dot, closing up the rest of the
// line. What is left of a tab it takes part of becomes spaces. Unlike Remove,
// it leaves the line's marks where they are, and it does not redraw the line.
func DeleteChars(dot *Mark, count int) {
	dot.Line.eraseChars(dot.Col, count)
}

// eraseChars takes size characters out of line from col, closing up the rest
// of its text, and reports whether there was any text to take. It neither moves
// the line's marks nor redraws it.
func (line *Line) eraseChars(col, size int) bool {
	if size <= 0 || col > line.Used {
		return false
	}
	line.cutTab(col)
	line.cutTab(col + size)
	recordLineChange(line, col, size, 0)
	tailLen := line.usedFrom(col + size)
	line.Str.Copy(&line.Str, col+size, tailLen, col)
	line.Str.Fill(' ', col+tailLen, line.Used)
	line.Used = col + tailLen - 1
	line.noteSlack()
	line.changed()
	return true
}

// textIntraRemove removes text within a single line
func textIntraRemove(markOne *Mark, size int) {
	ln := markOne.Line
	colOne := markOne.Col
	colTwo := colOne + size
	MarksSqueeze(ln, colOne, ln, colTwo)
	MarksShift(ln, colTwo, MaxStrLenP+1-colTwo, ln, colOne)

	oldUsed := ln.Used
	if ln.eraseChars(colOne, size) && ln.ScrRowNr() != 0 {
		display.CharsDeleted(ln, colOne, size, oldUsed)
	}
}

// textInterRemove removes text spanning multiple lines
func textInterRemove(markOne *Mark, markTwo *Mark) bool {
	if (markTwo.Line.Next() == nil) && (markOne.Col != 1) {
		lineOne := markOne.Line
		colOne := markOne.Col
		extrOne := lineOne.Next()
		extrTwo := markTwo.Line
		textIntraRemove(markOne, MaxStrLenP-markOne.Col)
		MarksSqueeze(lineOne, colOne, markTwo.Line, markTwo.Col)
		MarksShift(markTwo.Line, markTwo.Col, MaxStrLenP+1-markTwo.Col, lineOne, colOne)
		if extrOne != extrTwo {
			LinesExtract(extrOne, extrTwo.Prev())
		}
		return true
	}

	var markStart *Mark
	defer func() { markStart = MarkDestroy(markStart) }()

	markTwo.Line.cutTab(markTwo.Col)

	// Bring the start of lineOne down to replace the start of lineTwo
	textLen := markOne.Col - 1
	strng := markOne.Line.TextFrom(1, textLen)
	oneUsed := markOne.Line.Used
	nothingAfter := markTwo.Col > markTwo.Line.Used
	delta := markOne.Col - markTwo.Col
	if delta < 0 {
		markStart = MarkCreate(markTwo.Line, markOne.Col, markStart)
		textIntraRemove(markStart, markTwo.Col-markStart.Col)
	} else if delta > 0 {
		strngTail := NewStrCopy(strng, markTwo.Col, delta, delta)
		if !Insert(true, 1, strngTail, delta, markTwo) {
			return false
		}
		textLen -= delta
	}
	markStart = MarkCreate(markTwo.Line, 1, markStart)
	if textLen > 0 {
		if !Overtype(true, 1, strng, textLen, markStart) {
			return false
		}
	}
	if nothingAfter && markTwo.Line.eraseChars(oneUsed+1, markOne.Col-1-oneUsed) {
		markTwo.Line.redraw()
	}
	colOne := markOne.Col
	extrOne := markOne.Line
	extrTwo := markTwo.Line.Prev()
	MarksSqueeze(extrOne, colOne, markTwo.Line, markTwo.Col)
	if colOne > 1 {
		MarksShift(extrOne, 1, colOne-1, markTwo.Line, 1)
	}
	LinesExtract(extrOne, extrTwo)
	return true
}

// isTextBetween reports whether there is any text, or a line break, from first
// to last. Columns past the end of a line are not text.
func isTextBetween(first, last *Mark) bool {
	if first.Line != last.Line {
		return true
	}
	return first.Col < last.Col && first.Col <= first.Line.Used
}

// Remove removes text between two marks. What is left of a tab it takes part
// of becomes spaces.
func Remove(markOne *Mark, markTwo *Mark) bool {
	if markOne.Line == markTwo.Line {
		textIntraRemove(markOne, markTwo.Col-markOne.Col)
		return true
	}
	return textInterRemove(markOne, markTwo)
}

// textIntraMove moves/copies text within a single line
func textIntraMove(
	copying bool,
	count int,
	markOne *Mark,
	markTwo *Mark,
	dst *Mark,
	newStart *Mark,
	newEnd *Mark,
) (*Mark, *Mark, bool) {
	colOne := markOne.Col
	colTwo := markTwo.Col

	copyLen := colTwo - colOne
	if copyLen > 0 && count > MaxStrLen/copyLen {
		return newStart, newEnd, false
	}
	fullLen := copyLen * count
	textStr := markOne.Line.TextFrom(colOne, copyLen)
	textLen := min(copyLen, markOne.Line.usedFrom(colOne))
	if !copying {
		dstCol := dst.Col
		dstUsed := dst.Line.Used
		if markOne.Line == dst.Line {
			if dstCol > colTwo {
				dstCol = dstCol - (colTwo - colOne)
			} else if dstCol > colOne {
				dstCol = colOne
			}
			if dstUsed > colTwo {
				dstUsed -= colTwo - colOne
			} else {
				dstUsed = colOne - 1
			}
		}
		tailLen := 0
		if dstCol <= dstUsed {
			tailLen = dstUsed + 1 - dstCol
		}
		if dstCol+fullLen+tailLen > MaxStrLenP {
			return newStart, newEnd, false
		}
		if fullLen != 0 {
			textIntraRemove(markOne, markTwo.Col-markOne.Col)
		}
	}
	if fullLen != 0 {
		dstUsed := dst.Line.Used
		if !Insert(true, count, textStr, copyLen, dst) {
			return newStart, newEnd, false
		}
		if dst.Col > dst.Line.Used {
			// Columns past the end of the text copied are not text.
			textEnd := dst.Col - 1 - (copyLen - textLen)
			if textLen == 0 {
				textEnd = dstUsed
			}
			dst.Line.eraseChars(textEnd+1, dst.Col-1-textEnd)
		}
	}
	dstCol := dst.Col
	newStart = MarkCreate(dst.Line, dstCol-fullLen, newStart)
	newEnd = MarkCreate(dst.Line, dstCol, newEnd)
	return newStart, newEnd, true
}

// textInterMove moves/copies text spanning multiple lines
func textInterMove(
	copying bool,
	count int,
	markOne *Mark,
	markTwo *Mark,
	dst *Mark,
	newStart *Mark,
	newEnd *Mark,
) (*Mark, *Mark, bool) {
	lineOne := markOne.Line
	colOne := markOne.Col
	lineTwo := markTwo.Line
	colTwo := markTwo.Col
	lineOneNr := lineOne.Number()
	lineTwoNr := lineTwo.Number()

	// Predict dst.Col and dst.Line.Used just before insertion
	dstCol := dst.Col
	dstUsed := dst.Line.Used
	if !copying && dst.Line.Frame() == lineOne.Frame() {
		lineDstNr := dst.Line.Number()
		if (lineOneNr <= lineDstNr) && (lineDstNr <= lineTwoNr) {
			if (lineTwoNr == lineDstNr) && (dstCol >= colTwo) {
				dstCol = colOne + dstCol - colTwo
			} else if (lineOneNr != lineDstNr) || (dstCol >= colOne) {
				dstCol = colOne
			}
			tempLen := 0
			if colTwo <= lineTwo.Used {
				tempLen = lineTwo.Used + 1 - colTwo
			}
			dstUsed = colOne - 1 + tempLen
		}
	}
	if !copying && (colTwo <= lineTwo.Used) && (colOne+lineTwo.Used-colTwo > MaxStrLen) {
		return newStart, newEnd, false
	}
	if (colOne <= lineOne.Used) && (dstCol+lineOne.Used-colOne > MaxStrLen) {
		return newStart, newEnd, false
	}
	if (dstCol <= dstUsed) && (colTwo+dstUsed-dstCol > MaxStrLen) {
		return newStart, newEnd, false
	}
	if (count > 1) && (colOne <= lineOne.Used) && (colTwo+lineOne.Used-colOne > MaxStrLen) {
		return newStart, newEnd, false
	}

	// Create extra lines required
	linesRequired := count * (lineTwoNr - lineOneNr)
	if !copying {
		linesRequired -= lineTwoNr - lineOneNr - 1
	}
	run := LinesCreate(linesRequired)

	// A line moved whole keeps its line break, though its text is copied.
	firstBreak, keepFirst := lineOne.Break(), !copying && count == 1 && colOne == 1 && dst.Col == 1

	// Copy end of first line
	textLen := lineOne.usedFrom(colOne)
	textStr := lineOne.TextFrom(colOne, textLen)
	lastStart := lineTwo.TextFrom(1, colTwo-1)
	lastUsed := min(colTwo-1, lineTwo.Used)

	// Take count copies. d is the place in run of the next line to fill.
	d := 0
	for i := count - 1; i >= 0; i-- {
		if count > 1 && Interrupted() {
			return newStart, newEnd, false
		}
		nextSrcLine := lineOne.Next()
		if i == 0 {
			if !copying && (lineTwoNr-lineOneNr > 1) {
				// The last copy moves the interior lines themselves.
				MarksSqueeze(nextSrcLine, 1, lineTwo, 1)
				nicked := LinesExtract(nextSrcLine, lineTwo.Prev())
				run = slices.Insert(run, d, nicked...)
				d += len(nicked)
				nextSrcLine = lineTwo
			}
		}

		// Copy interior lines
		for nextSrcLine != lineTwo {
			nextDstLine := run[d]
			nextDstLine.ChangeLength(nextSrcLine.Used)
			nextDstLine.Str.Copy(&nextSrcLine.Str, 1, nextSrcLine.Used, 1)
			nextDstLine.Used = nextSrcLine.Used
			nextSrcLine = nextSrcLine.Next()
			d++
		}

		// Copy the last line
		nextDstLine := run[d]
		if i != 0 {
			nextDstLine.ChangeLength(colTwo - 1 + textLen)
			nextDstLine.Str.Copy(textStr, 1, textLen, colTwo)
		} else {
			nextDstLine.ChangeLength(colTwo - 1)
		}
		nextDstLine.Str.Copy(lastStart, 1, colTwo-1, 1)
		if i != 0 {
			nextDstLine.Used = lastUsed
			if textLen > 0 {
				nextDstLine.Used = colTwo - 1 + textLen
			}
		} else {
			nextDstLine.Used = colTwo - 1
		}
		d++
	}
	firstLine, lastLine := run[0], run[len(run)-1]

	// Remove original if necessary
	if !copying && !textInterRemove(markOne, markTwo) {
		return newStart, newEnd, false
	}

	// Insert source text into destination
	dstLine := dst.Line
	dstCol = dst.Col
	dstLine.cutTab(dstCol)

	// Complete the last line with rest of destination line
	lastLineLength := lastLine.Used
	lastLine.Used = lastUsed
	i := dstLine.Used + 1 - dstCol
	if i > 0 {
		lastLine.ChangeLength(lastLineLength + i)
		lastLine.Str.Copy(&dstLine.Str, dstCol, i, lastLineLength+1)
		lastLine.Used = lastLineLength + i
	}

	// Special case for NULL line
	if dstLine.Next() == nil {
		if (dstCol != 1) || (lastLineLength != 0) {
			dstLine.RealizeNull()
			dstLine = dstLine.Prev()
		} else {
			if firstLine != lastLine {
				run = append([]*Line{lastLine}, run[:len(run)-1]...)
				firstLine = run[0]
			}

			if textLen > 0 {
				firstLine.ChangeLength(textLen)
				firstLine.Str.FillCopy(textStr, 1, textLen, 1, firstLine.Len(), ' ')
				firstLine.Used = textLen
			}
			if keepFirst {
				firstLine.SetBreak(firstBreak)
			}
			LinesInject(run, dstLine)

			lastLine = dstLine
			dstLine = firstLine
			firstLine = nil
			newStart = MarkCreate(dstLine, dstCol, newStart)
			newEnd = MarkCreate(lastLine, colTwo, newEnd)
			return newStart, newEnd, true
		}
	}

	dstLine.passBreakTo(lastLine, i > 0 || dstCol == 1)
	LinesInject(run, dstLine.Next())
	MarksShift(dstLine, dstCol, MaxStrLenP+1-dstCol, lastLine, colTwo)
	firstLine = nil
	if textLen > 0 {
		recordLineChange(dstLine, dstCol, dstLine.Used, textLen)
		dstLine.ChangeLength(dstCol + textLen - 1)
		dstLine.Str.FillCopy(textStr, 1, textLen, dstCol, dstLine.Len()+1-dstCol, ' ')
		dstLine.Used = dstCol + textLen - 1
		dstLine.changed()
		dstLine.redraw()
	} else if dstLine.eraseChars(dstCol, MaxStrLen) {
		dstLine.redraw()
	}
	if keepFirst {
		recordLineChange(dstLine, dstLine.Used+1, 0, 0)
		dstLine.SetBreak(firstBreak)
	}

	newStart = MarkCreate(dstLine, dstCol, newStart)
	newEnd = MarkCreate(lastLine, colTwo, newEnd)
	return newStart, newEnd, true
}

// Move moves or copies text between two marks to a destination. It
// returns newStart and newEnd, created or moved to the start and end of the
// text at the destination. The returned marks should always be assigned back,
// even on failure. A frame is marked as modified only if its text changes, so
// not for an empty move, or for columns past the end of a line. If it returns an
// error, the text is unchanged. An interrupt stops it, with ErrQuiet, only while it
// makes several copies of text over more than one line.
func Move(
	copying bool,
	count int,
	markOne *Mark,
	markTwo *Mark,
	dst *Mark,
	newStart *Mark,
	newEnd *Mark,
) (*Mark, *Mark, error) {
	if count > 0 {
		oneLine := markOne.Line == markTwo.Line
		isText := isTextBetween(markOne, markTwo)
		// Columns past the end of a line become blanks before text, and make
		// a line of the null line.
		makesText := isText || markOne.Col < markTwo.Col && (dst.Col <= dst.Line.Used || dst.Line.Next() == nil)
		var cmdSuccess bool
		if oneLine {
			newStart, newEnd, cmdSuccess = textIntraMove(copying, count, markOne, markTwo, dst, newStart, newEnd)
		} else {
			newStart, newEnd, cmdSuccess = textInterMove(copying, count, markOne, markTwo, dst, newStart, newEnd)
		}
		if cmdSuccess && !copying && isText {
			markTwo.Line.Frame().ModifiedAt(markTwo.Line, markTwo.Col)
		}
		if cmdSuccess && makesText {
			newEnd.Line.Frame().ModifiedAt(newEnd.Line, newEnd.Col)
		}
		if !cmdSuccess {
			if Interrupted() {
				return newStart, newEnd, ErrQuiet
			}
			return newStart, newEnd, MsgNoRoomOnLine
		}
	}
	return newStart, newEnd, nil
}

// SplitLine splits a line at a mark position. It returns equalsMark,
// created or moved to where the split happened. A tab that is split becomes
// spaces. If newCol is 0 the new line starts where RETURN would put it, with
// the frame's new indentation if auto-indent is on; otherwise it is indented
// with spaces. The returned mark should always be assigned back, even on
// failure.
func SplitLine(beforeMark *Mark, newCol int, equalsMark *Mark) (*Mark, error) {
	if beforeMark.Line.Next() == nil {
		return equalsMark, MsgCantSplitNullLine
	}
	frame := beforeMark.Line.Frame()
	tabs := false
	if newCol == 0 {
		newCol = beforeMark.Line.ReturnCol(beforeMark.Col, true)
		tabs = newCol > 1 && frame.Options.Has(OptAutoIndent) && frame.IndentsWithTabs(beforeMark.Line)
	}
	length := beforeMark.Line.Used + 1 - beforeMark.Col
	if length <= 0 {
		length = 0
	} else {
		if (newCol + length) > MaxStrLenP {
			return equalsMark, MsgNoRoomOnLine
		}
	}

	beforeMark.Line.cutTab(beforeMark.Col)
	newLine := NewLine()

	// Heuristic to decide which way to do the split
	shift := newCol - beforeMark.Col
	cost := math.MaxInt
	if (beforeMark.Col <= beforeMark.Line.Used) && (beforeMark.Line.ScrRowNr() != 0) {
		if shift == 0 {
			cost = beforeMark.Col + beforeMark.Col
		} else if shift > 0 {
			cost = beforeMark.Col + beforeMark.Col + 3*shift
		} else {
			cost = beforeMark.Col + beforeMark.Col - 3*shift
		}
	}

	// Do the split
	var equalsCol int
	var equalsLine *Line
	if 2*length < cost {
		// Move end to next (new) line
		equalsCol = beforeMark.Col
		equalsLine = beforeMark.Line
		if length > 0 {
			newLine.ChangeLength(newCol + length - 1)
			newLine.Str.FillN(' ', newCol-1, 1)
			newLine.Str.Copy(&beforeMark.Line.Str, beforeMark.Col, length, newCol)
			newLine.Used = newCol + length - 1
		}
		beforeMark.Line.passBreakTo(newLine, length > 0 || beforeMark.Col == 1 && newCol == 1)
		if length > 0 {
			beforeMark.Line.eraseChars(beforeMark.Col, length)
			if beforeMark.Line.ScrRowNr() != 0 {
				display.LineTruncated(beforeMark.Line)
			}
		}
		LinesInject([]*Line{newLine}, beforeMark.Line.Next())
		MarksShift(beforeMark.Line, beforeMark.Col, MaxStrLenP+1-beforeMark.Col, newLine, newCol)
	} else {
		// Move front up and adjust rest
		beforeMark.Line.noteMove(beforeMark)
		equalsCol = beforeMark.Col
		equalsLine = newLine
		if beforeMark.Col <= beforeMark.Line.Used {
			shift = beforeMark.Col - 1
		} else {
			beforeMark.Col = beforeMark.Line.Used
		}
		if shift > 0 {
			newLine.ChangeLength(shift)
			newLine.Str.Copy(&beforeMark.Line.Str, 1, shift, 1)
			newLine.Used = shift
		}
		LinesInject([]*Line{newLine}, beforeMark.Line)
		newLine.changed()
		if beforeMark.Col > 1 {
			MarksShift(beforeMark.Line, 1, beforeMark.Col-1, newLine, 1)
		}
		shift = newCol - beforeMark.Col
		if shift <= 0 {
			if shift < 0 {
				beforeMark.Col += shift
				textIntraRemove(beforeMark, -shift)
			}
			if newCol > 1 {
				saveCol := beforeMark.Col
				beforeMark.Col = 1
				if !OvertypeSpaces(newCol-1, beforeMark) {
					return equalsMark, ErrQuiet
				}
				beforeMark.Col = saveCol
			}
		} else {
			if !InsertSpaces(shift, beforeMark) {
				return equalsMark, ErrQuiet
			}
			if newCol > 1 {
				saveCol := beforeMark.Col
				beforeMark.Col = 1
				if !OvertypeSpaces(newCol-1, beforeMark) {
					return equalsMark, ErrQuiet
				}
				beforeMark.Col = saveCol
			}
		}
	}
	if tabs {
		indented := newLine
		if equalsLine == newLine {
			indented = beforeMark.Line
		}
		indented.spacesToTabs(1, min(newCol, indented.Used+1))
	}
	frame.ModifiedAt(beforeMark.Line, beforeMark.Col)
	equalsMark = MarkCreate(equalsLine, equalsCol, equalsMark)
	return equalsMark, nil
}
