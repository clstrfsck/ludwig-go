// Text manipulation routines.

package text

import "math"

// Messages from the text operations.
const (
	MsgCantSplitNullLine Error = "Can't split the Null line."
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

	if line.Frame().Options.Has(OptAutoIndent) && (newLine.flink != nil) {
		str1 := &newLine.Str
		used1 := newLine.Used
		str2 := &newLine.Str
		used2 := newLine.Used

		if (newLine.flink.flink != nil) && !splitting {
			str2 = &newLine.flink.Str
			used2 = newLine.flink.Used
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
	newNull, _ := LinesCreate(1)
	LinesInject(newNull, newNull, line)
	MarksShift(line, 1, MaxStrLenP, newNull, 1)
	newNull.Frame().TextModified = true
	newNull.Frame().Marks[MarkModified] = MarkCreate(
		newNull.Frame().Dot.Line,
		newNull.Frame().Dot.Col,
		newNull.Frame().Marks[MarkModified],
	)
}

// Insert inserts text at a specified position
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

		finalLen := dstCol - 1 + insertLen
		tailLen := dstLine.Used + 1 - dstCol
		if tailLen <= 0 {
			tailLen = 0
		} else {
			finalLen += tailLen
		}
		if finalLen > MaxStrLen {
			return false
		}
		if dstLine.flink == nil {
			dstLine.RealizeNull()
			dstLine = dstLine.blink
		}
		recordLineChange(dstLine)

		if finalLen > dstLine.Len() {
			dstLine.ChangeLength(finalLen)
		}
		MarksShift(dstLine, dstCol, MaxStrLenP-dstCol, dstLine, dstCol+insertLen)
		if tailLen > 0 {
			// Shift tail to make room
			for i := dstLine.Used; i >= dstCol; i-- {
				dstLine.Str.Set(i+insertLen, dstLine.Str.Get(i))
			}
		}
		newCol := dstCol
		for range count {
			dstLine.Str.Copy(buf, 1, bufLen, newCol)
			newCol += bufLen
		}

		// Re-compute length of line, to remove trailing spaces
		if tailLen == 0 {
			dstLine.Used = dstLine.Str.TrimmedLen(' ', dstLine.Len())
		} else {
			dstLine.Used += insertLen
		}
		display.TextDirtied(dstLine.Frame(), dstLine)

		if updateScreen && dstLine.ScrRowNr() != 0 {
			display.CharsInserted(dstLine, dstCol, insertLen)
		}
	}
	return true
}

// Overtype overtypes text at a specified position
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
		if dstLine.flink == nil {
			dst.Line.RealizeNull()
			dstLine = dstLine.blink
		}
		recordLineChange(dstLine)

		if finalLen > dstLine.Len() {
			dstLine.ChangeLength(finalLen)
		}
		newCol := dst.Col
		for range count {
			dstLine.Str.Copy(buf, 1, bufLen, newCol)
			newCol += bufLen
		}

		// Re-compute length of line, to remove trailing spaces
		if newCol > dstLine.Used {
			dstLine.Used = dstLine.Str.TrimmedLen(' ', dstLine.Len())
		}
		display.TextDirtied(dstLine.Frame(), dstLine)

		if updateScreen && dstLine.ScrRowNr() != 0 {
			display.LineChanged(dstLine, dst.Col, newCol-1)
		}

		// Update the destination mark
		dst.Col += overtypeLen
	}
	return true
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
		if beforeMark.Col+tp.Len > MaxStrLen {
			return equalsMark, MsgNoRoomOnLine
		}
		lineCount := 0
		tmpTp := tp.Con
		for tmpTp.Con != nil {
			lineCount++
			tmpTp = tmpTp.Con
		}
		if tmpTp.Len+(beforeMark.Line.Used-beforeMark.Col) > MaxStrLen {
			return equalsMark, MsgNoRoomOnLine
		}
		firstLine, lastLine := LinesCreate(lineCount)
		if beforeMark.Line.flink == nil {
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
		tmpLine := firstLine
		for lc := 0; lc < lineCount; lc++ {
			tmpLine.ChangeLength(tmpTp.Len)
			tmpLine.Str.Copy(tmpTp.Str, 1, tmpTp.Len, 1)
			if tmpTp.Len == 0 {
				tmpLine.Used = 0
			} else {
				tmpLine.Used = tmpLine.Str.TrimmedLen(' ', tmpTp.Len)
			}
			tmpTp = tmpTp.Con
			tmpLine = tmpLine.flink
		}
		if lineCount != 0 {
			LinesInject(firstLine, lastLine, beforeMark.Line)
		}
		if !Insert(true, 1, tmpTp.Str, tmpTp.Len, beforeMark) {
			return equalsMark, ErrQuiet
		}
	}
	return equalsMark, nil
}

// DeleteChars deletes count characters at dot, closing up the rest of the
// line. Unlike Remove, it leaves the line's marks where they are, and it
// does not redraw the line.
func DeleteChars(dot *Mark, count int) {
	ln := dot.Line
	if ln.Used+1-(dot.Col+count) > 0 {
		recordLineChange(ln)
		ln.Str.Erase(count, dot.Col)
		ln.Str.FillN(' ', count, ln.Used+1-count)
		ln.Used -= count
	} else if dot.Col <= ln.Used {
		recordLineChange(ln)
		ln.Str.FillN(' ', ln.Used+1-dot.Col, dot.Col)
		ln.Used = ln.Str.TrimmedLen(' ', dot.Col)
	}
	display.TextDirtied(ln.Frame(), ln)
}

// textIntraRemove removes text within a single line
func textIntraRemove(markOne *Mark, size int) {
	ln := markOne.Line
	colOne := markOne.Col
	colTwo := colOne + size
	MarksSqueeze(ln, colOne, ln, colTwo)
	MarksShift(ln, colTwo, MaxStrLenP+1-colTwo, ln, colOne)
	if size == 0 {
		return
	}

	oldUsed := ln.Used
	if colOne > oldUsed {
		return
	}
	recordLineChange(ln)
	dstLen := oldUsed + 1 - colOne
	if colTwo <= oldUsed {
		// Shift data down
		for i := 0; i < oldUsed+1-colTwo; i++ {
			ln.Str.Set(colOne+i, ln.Str.Get(colTwo+i))
		}
		// Fill remainder with spaces
		for i := oldUsed + 1 - colTwo; i < dstLen; i++ {
			ln.Str.Set(colOne+i, ' ')
		}
	} else {
		// Fill with spaces
		for i := range dstLen {
			ln.Str.Set(colOne+i, ' ')
		}
	}
	ln.Used = ln.Str.TrimmedLen(' ', oldUsed)
	display.TextDirtied(ln.Frame(), ln)

	if ln.ScrRowNr() != 0 {
		display.CharsDeleted(ln, colOne, colTwo-colOne, oldUsed)
	}
}

// textInterRemove removes text spanning multiple lines
func textInterRemove(markOne *Mark, markTwo *Mark) bool {
	if (markTwo.Line.flink == nil) && (markOne.Col != 1) {
		lineOne := markOne.Line
		colOne := markOne.Col
		extrOne := lineOne.flink
		extrTwo := markTwo.Line
		textIntraRemove(markOne, MaxStrLenP-markOne.Col)
		MarksSqueeze(lineOne, colOne, markTwo.Line, markTwo.Col)
		MarksShift(markTwo.Line, markTwo.Col, MaxStrLenP+1-markTwo.Col, lineOne, colOne)
		if extrOne != extrTwo {
			LinesExtract(extrOne, extrTwo.blink)
		}
		return true
	}

	var markStart *Mark
	defer func() { markStart = MarkDestroy(markStart) }()

	// Bring the start of lineOne down to replace the start of lineTwo
	textLen := markOne.Line.Used
	if markOne.Col <= textLen {
		textLen = markOne.Col - 1
	}
	strng := NewBlankStr(MaxStrLen)
	if markOne.Col > 1 {
		strng.FillCopy(&markOne.Line.Str, 1, textLen, 1, markOne.Col-1, ' ')
	}
	textLen = markOne.Col - 1
	delta := markOne.Col - markTwo.Col
	if delta < 0 {
		markStart = MarkCreate(markTwo.Line, markOne.Col, markStart)
		textIntraRemove(markStart, markTwo.Col-markStart.Col)
	} else if delta > 0 {
		strngTail := NewBlankStr(MaxStrLen)
		strngTail.Copy(strng, markTwo.Col, delta, 1)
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
	colOne := markOne.Col
	extrOne := markOne.Line
	extrTwo := markTwo.Line.blink
	MarksSqueeze(extrOne, colOne, markTwo.Line, markTwo.Col)
	if colOne > 1 {
		MarksShift(extrOne, 1, colOne-1, markTwo.Line, 1)
	}
	LinesExtract(extrOne, extrTwo)
	return true
}

// Remove removes text between two marks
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

	fullLen := colTwo - colOne
	textStr := NewBlankStr(MaxStrLen)
	if fullLen != 0 {
		if fullLen*count > MaxStrLen {
			return newStart, newEnd, false
		}
		textLen := fullLen
		if colOne > markOne.Line.Used {
			textLen = 0
		} else {
			if colTwo > markOne.Line.Used {
				textLen = markOne.Line.Used + 1 - colOne
			}
		}
		textStr.FillCopy(&markOne.Line.Str, colOne, textLen, 1, fullLen, ' ')
		textLen = fullLen
		for i := 1; i < count; i++ {
			textStr.Copy(textStr, 1, textLen, 1+fullLen)
			fullLen += textLen
			if Interrupted() {
				return newStart, newEnd, false
			}
		}
	}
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
		if !Insert(true, 1, textStr, fullLen, dst) {
			return newStart, newEnd, false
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
	textStr := NewBlankStr(MaxStrLen)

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
	if (colTwo <= lineTwo.Used) && (colOne+lineTwo.Used-colTwo > MaxStrLenP) {
		return newStart, newEnd, false
	}
	if (colOne <= lineOne.Used) && (dstCol+lineOne.Used-colOne > MaxStrLenP) {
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
	firstLine, lastLine := LinesCreate(linesRequired)

	// Copy end of first line
	textLen := 0
	if colOne <= lineOne.Used {
		textLen = lineOne.Used + 1 - colOne
		textStr.Copy(&lineOne.Str, colOne, textLen, 1)
	}

	// Take count copies
	nextDstLine := firstLine
	for i := count - 1; i >= 0; i-- {
		if Interrupted() {
			return newStart, newEnd, false
		}
		nextSrcLine := lineOne.flink
		if i == 0 {
			if !copying && (lineTwoNr-lineOneNr > 1) {
				firstNicked := lineOne.flink
				lastNicked := lineTwo.blink
				MarksSqueeze(firstNicked, 1, lastNicked.flink, 1)
				LinesExtract(firstNicked, lastNicked)
				lastNicked.flink = nextDstLine
				firstNicked.blink = nextDstLine.blink
				if firstNicked.blink != nil {
					firstNicked.blink.flink = firstNicked
				}
				nextDstLine.blink = lastNicked
				if nextDstLine == firstLine {
					firstLine = firstNicked
				}
				nextSrcLine = lineTwo
			}
		}

		// Copy interior lines
		for nextSrcLine != lineTwo {
			nextDstLine.ChangeLength(nextSrcLine.Used)
			nextDstLine.Str.Copy(&nextSrcLine.Str, 1, nextSrcLine.Used, 1)
			nextDstLine.Used = nextSrcLine.Used
			nextSrcLine = nextSrcLine.flink
			nextDstLine = nextDstLine.flink
		}

		// Copy the last line
		if i != 0 {
			nextDstLine.ChangeLength(colTwo - 1 + textLen)
			nextDstLine.Str.Copy(textStr, 1, textLen, colTwo)
		} else {
			nextDstLine.ChangeLength(colTwo - 1)
		}
		if colTwo > 1 {
			if colTwo <= nextSrcLine.Used {
				nextDstLine.Str.Copy(&nextSrcLine.Str, 1, colTwo-1, 1)
			} else {
				nextDstLine.Str.FillCopy(&nextSrcLine.Str, 1, nextSrcLine.Used, 1, colTwo-1, ' ')
			}
		}
		if i != 0 {
			// An empty copy has no text to trim: ChangeLength(0) leaves
			// it none.
			nextDstLine.Used = 0
			if length := colTwo - 1 + textLen; length > 0 {
				nextDstLine.Used = nextDstLine.Str.TrimmedLen(' ', length)
			}
		} else {
			nextDstLine.Used = colTwo - 1
		}
		nextDstLine = nextDstLine.flink
	}

	// Remove original if necessary
	if !copying && !textInterRemove(markOne, markTwo) {
		return newStart, newEnd, false
	}

	// Insert source text into destination
	dstLine := dst.Line
	dstCol = dst.Col

	// Complete the last line with rest of destination line
	lastLineLength := lastLine.Used
	i := dstLine.Used + 1 - dstCol
	if i > 0 {
		lastLine.ChangeLength(lastLine.Used + i)
		lastLine.Str.Copy(&dstLine.Str, dstCol, i, lastLineLength+1)
		lastLine.Used = lastLine.Str.TrimmedLen(' ', lastLineLength+i)
	} else if lastLineLength > 0 {
		lastLine.Used = lastLine.Str.TrimmedLen(' ', lastLineLength)
	}

	// Special case for NULL line
	if dstLine.flink == nil {
		if (dstCol != 1) || (lastLineLength != 0) {
			dstLine.RealizeNull()
			dstLine = dstLine.blink
		} else {
			if firstLine != lastLine {
				firstNicked := lastLine
				lastLine = lastLine.blink
				lastLine.flink = nil
				firstNicked.blink = nil
				firstNicked.flink = firstLine
				firstLine.blink = firstNicked
				firstLine = firstNicked
			}

			if textLen > 0 {
				firstLine.ChangeLength(textLen)
				firstLine.Str.FillCopy(textStr, 1, textLen, 1, firstLine.Len(), ' ')
				firstLine.Used = textLen
			}
			LinesInject(firstLine, lastLine, dstLine)

			lastLine = dstLine
			dstLine = firstLine
			firstLine = nil
			newStart = MarkCreate(dstLine, dstCol, newStart)
			newEnd = MarkCreate(lastLine, colTwo, newEnd)
			return newStart, newEnd, true
		}
	}

	LinesInject(firstLine, lastLine, dstLine.flink)
	MarksShift(dstLine, dstCol, MaxStrLenP+1-dstCol, lastLine, colTwo)
	firstLine = nil
	if textLen > 0 {
		recordLineChange(dstLine)
		dstLine.ChangeLength(dstCol + textLen - 1)
		dstLine.Str.FillCopy(textStr, 1, textLen, dstCol, dstLine.Len()+1-dstCol, ' ')
		dstLine.Used = dstCol + textLen - 1
		display.TextDirtied(dstLine.Frame(), dstLine)
		if dstLine.ScrRowNr() != 0 {
			display.LineRedrawn(dstLine)
		}
	} else if dstCol <= dstLine.Used {
		recordLineChange(dstLine)
		dstLine.Str.Fill(' ', dstCol, dstLine.Used)
		dstLine.Used = dstLine.Str.TrimmedLen(' ', dstCol)
		display.TextDirtied(dstLine.Frame(), dstLine)
		if dstLine.ScrRowNr() != 0 {
			display.LineRedrawn(dstLine)
		}
	}

	newStart = MarkCreate(dstLine, dstCol, newStart)
	newEnd = MarkCreate(lastLine, colTwo, newEnd)
	return newStart, newEnd, true
}

// Move moves or copies text between two marks to a destination. It
// returns newStart and newEnd, created or moved to the start and end of the
// text at the destination. The returned marks should always be assigned back,
// even on failure.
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
		var cmdSuccess bool
		if markOne.Line == markTwo.Line {
			newStart, newEnd, cmdSuccess = textIntraMove(copying, count, markOne, markTwo, dst, newStart, newEnd)
		} else {
			newStart, newEnd, cmdSuccess = textInterMove(copying, count, markOne, markTwo, dst, newStart, newEnd)
		}
		if Interrupted() {
			return newStart, newEnd, ErrQuiet
		}
		if !cmdSuccess {
			return newStart, newEnd, MsgNoRoomOnLine
		}
		if !copying {
			markTwo.Line.Frame().TextModified = true
			markTwo.Line.Frame().Marks[MarkModified] = MarkCreate(markTwo.Line, markTwo.Col, markTwo.Line.Frame().Marks[MarkModified])
		}
		newEnd.Line.Frame().TextModified = true
		newEnd.Line.Frame().Marks[MarkModified] = MarkCreate(newEnd.Line, newEnd.Col, newEnd.Line.Frame().Marks[MarkModified])
	}
	return newStart, newEnd, nil
}

// SplitLine splits a line at a mark position. It returns equalsMark,
// created or moved to where the split happened. The returned mark should
// always be assigned back, even on failure.
func SplitLine(beforeMark *Mark, newCol int, equalsMark *Mark) (*Mark, error) {
	if beforeMark.Line.flink == nil {
		return equalsMark, MsgCantSplitNullLine
	}
	if newCol == 0 {
		newCol = beforeMark.Line.ReturnCol(beforeMark.Col, true)
	}
	length := beforeMark.Line.Used + 1 - beforeMark.Col
	if length <= 0 {
		length = 0
	} else {
		if (newCol + length) > MaxStrLenP {
			return equalsMark, MsgNoRoomOnLine
		}
	}

	newLine, _ := LinesCreate(1)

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
			recordLineChange(beforeMark.Line)
			newLine.ChangeLength(newCol + length - 1)
			newLine.Str.FillN(' ', newCol-1, 1)
			newLine.Str.Copy(&beforeMark.Line.Str, beforeMark.Col, length, newCol)
			beforeMark.Line.Str.Fill(' ', beforeMark.Col, beforeMark.Col+length-1)
			beforeMark.Line.Used = beforeMark.Line.Str.TrimmedLen(' ', beforeMark.Line.Used)
			display.TextDirtied(beforeMark.Line.Frame(), beforeMark.Line)
			newLine.Used = newCol + length - 1
			if beforeMark.Line.ScrRowNr() != 0 {
				display.LineTruncated(beforeMark.Line)
			}
		}
		LinesInject(newLine, newLine, beforeMark.Line.flink)
		MarksShift(beforeMark.Line, beforeMark.Col, MaxStrLenP+1-beforeMark.Col, newLine, newCol)
	} else {
		// Move front up and adjust rest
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
			newLine.Used = newLine.Str.TrimmedLen(' ', shift)
		}
		LinesInject(newLine, newLine, beforeMark.Line)
		display.TextDirtied(newLine.Frame(), newLine)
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
				if !Overtype(true, 1, blankString, newCol-1, beforeMark) {
					return equalsMark, ErrQuiet
				}
				beforeMark.Col = saveCol
			}
		} else {
			if !Insert(true, 1, blankString, shift, beforeMark) {
				return equalsMark, ErrQuiet
			}
			if newCol > 1 {
				saveCol := beforeMark.Col
				beforeMark.Col = 1
				if !Overtype(true, 1, blankString, newCol-1, beforeMark) {
					return equalsMark, ErrQuiet
				}
				beforeMark.Col = saveCol
			}
		}
	}
	beforeMark.Line.Frame().Marks[MarkModified] = MarkCreate(beforeMark.Line, beforeMark.Col, beforeMark.Line.Frame().Marks[MarkModified])
	beforeMark.Line.Frame().TextModified = true
	equalsMark = MarkCreate(equalsLine, equalsCol, equalsMark)
	return equalsMark, nil
}
