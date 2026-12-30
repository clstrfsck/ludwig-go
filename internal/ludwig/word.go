// Word Processing Commands in Ludwig.

package ludwig

import "ludwig-go/internal/text"

// wordsEnd returns the column of the last character on line that is not a blank,
// or 0 if the line separates paragraphs: it is empty, or has only blanks, form
// feeds and vertical tabs.
func wordsEnd(line *text.Line) int {
	end := line.TextEnd()
	for col := end; col > 0; col-- {
		if ch := line.Str.Get(col); ch != ' ' && ch != '\f' && ch != '\v' {
			return end
		}
	}
	return 0
}

// wordFill fills/wraps text within margins
func wordFill(frame *Frame, rept LeadParam, count int) error {
	return layOutLinesCounted(frame, rept, count, func(line *text.Line, left int) (int, error) {
		line.TrimBlanks()
		if !indentToFill(frame, line) {
			return 0, text.ErrQuiet
		}
		if wordsEnd(line) > frame.MarginRight {
			// What is split off is one more line to fill.
			return 0, splitAtMargin(frame, line)
		}
		joined, err := fillFromNextLines(frame, line, left)
		return joined + 1, err
	})
}

// indentToFill moves line's text to the left margin, unless line is the first
// of its paragraph, which keeps its indentation. So does a line of one
// character before the margin, as in the original.
func indentToFill(frame *Frame, line *text.Line) bool {
	if line.Prev() == nil || wordsEnd(line.Prev()) == 0 {
		return true
	}
	if start := wordsStart(line); start < frame.MarginLeft && start == wordsEnd(line) {
		return true
	}
	return moveToLeftMargin(frame, line)
}

// splitAtMargin moves the words of line that are past the right margin to a new
// line. Dot stays with the words before them. The line it is on may not be line,
// as text.SplitLine can put either half in the new one.
func splitAtMargin(frame *Frame, line *text.Line) error {
	gap := frame.MarginRight + 1
	for line.Str.Get(gap) != ' ' && gap > frame.MarginLeft {
		gap--
	}
	end := gap
	for line.Str.Get(end) == ' ' && end > frame.MarginLeft {
		end--
	}
	if end == frame.MarginLeft {
		return text.ErrQuiet
	}
	if frame.Dot.Col > end {
		frame.Dot = text.MarkCreate(line, end, frame.Dot)
	}
	here := text.MarkCreate(line, skipBlanks(line, gap), nil)
	defer text.MarkDestroy(here)
	there, err := text.SplitLine(here, frame.MarginLeft, nil)
	defer text.MarkDestroy(there)
	if err != nil {
		return err
	}
	frame.Dot.Line.TrimBlanks()
	return nil
}

// fillFromNextLines moves words up to the end of line for as long as they fit,
// and returns how many lines that used up, which are deleted. It stops when
// that makes left lines, and otherwise leaves the next line at the left margin.
func fillFromNextLines(frame *Frame, line *text.Line, left int) (int, error) {
	for joined := 0; ; {
		width := frame.MarginRight - wordsEnd(line) - 1
		next := line.Next()
		if width <= 0 || wordsEnd(next) == 0 {
			return joined, nil
		}
		start := wordsStart(next)
		if end := endOfWordsThatFit(next, start, width); end > start {
			if err := moveWordsUp(frame, line, start, end); err != nil {
				return joined, err
			}
		}
		if wordsEnd(next) != 0 {
			if !moveToLeftMargin(frame, next) {
				return joined, text.ErrQuiet
			}
			return joined, nil
		}
		text.MarksSqueeze(next, 1, next.Next(), 1)
		text.LinesExtract(next, next)
		joined++
		if joined == left {
			return joined, nil
		}
	}
}

// endOfWordsThatFit returns the column after the last of the words from column
// start of line that fit in width columns, or start if none do.
func endOfWordsThatFit(line *text.Line, start, width int) int {
	fit := start
	for col, end := start, wordsEnd(line); col <= end; {
		col = skipBlanks(line, col)
		for col <= end && line.Str.Get(col) != ' ' {
			col++
		}
		if col-start > width {
			break
		}
		fit = col
	}
	return fit
}

// moveWordsUp moves the words in columns start to end of the line after line,
// and their marks, to the end of line, and puts Dot there.
func moveWordsUp(frame *Frame, line *text.Line, start, end int) error {
	next := line.Next()
	from := text.MarkCreate(next, start, nil)
	defer text.MarkDestroy(from)
	to := text.MarkCreate(next, end, nil)
	defer text.MarkDestroy(to)
	frame.Dot = text.MarkCreate(line, wordsEnd(line)+2, frame.Dot)
	newStart, newEnd, err := text.Move(true, 1, from, to, frame.Dot, nil, nil)
	defer text.MarkDestroy(newStart)
	defer text.MarkDestroy(newEnd)
	if err != nil {
		return err
	}
	text.MarksShift(next, start, end-start, newStart.Line, newStart.Col)
	removeColumns(next, 1, end)
	return nil
}

// layOutLines is layOutLinesCounted for a layOut that keeps to its line, and
// reports only whether it could lay it out.
func layOutLines(frame *Frame, rept LeadParam, count int, layOut func(line *text.Line) bool) bool {
	return layOutLinesCounted(frame, rept, count, func(line *text.Line, _ int) (int, error) {
		if !layOut(line) {
			return 0, text.ErrQuiet
		}
		return 1, nil
	}) == nil
}

// layOutLinesCounted runs layOut on each of the lines that rept and count give,
// starting at Dot's, and moves Dot past them. A count of more lines than are
// left in the paragraph does nothing. If layOut refuses a line, those before it
// stay laid out and Dot stays on it.
//
// layOut is given the number of lines left to lay out, and returns how many it
// did: none if it split its line, as the rest is still to do, or more than one
// if it joined others to it. If it joined all that were left, that is one more
// than it was given, and Dot stays where it put it.
func layOutLinesCounted(
	frame *Frame, rept LeadParam, count int, layOut func(line *text.Line, left int) (int, error),
) error {
	toParagraphEnd := rept == LeadParamPIndef
	if toParagraphEnd {
		count = maxInt
	} else if !hasLinesToLayOut(frame.Dot.Line, count) {
		return text.ErrQuiet
	}
	for count > 0 && wordsEnd(frame.Dot.Line) > 0 {
		if frame.Dot.Line.Next() == nil {
			return text.ErrQuiet
		}
		done, err := layOut(frame.Dot.Line, count)
		if err != nil {
			return err
		}
		count -= done
		if count >= 0 {
			frame.Dot = text.MarkCreate(frame.Dot.Line.Next(), frame.MarginLeft, frame.Dot)
		}
		frame.ModifiedAtDot()
	}
	if count > 0 && !toParagraphEnd {
		return text.ErrQuiet
	}
	return nil
}

func hasLinesToLayOut(line *text.Line, count int) bool {
	for ; count > 0; count-- {
		if wordsEnd(line) == 0 || line.Next() == nil {
			return false
		}
		line = line.Next()
	}
	return true
}

func wordsStart(line *text.Line) int {
	return line.Str.LeadingBlanks(line.Used) + 1
}

func skipBlanks(line *text.Line, col int) int {
	for line.Str.Get(col) == ' ' {
		col++
	}
	return col
}

func endsWithinMargins(frame *Frame, line *text.Line) bool {
	end := wordsEnd(line)
	return end >= frame.MarginLeft && end <= frame.MarginRight
}

func insertBlanks(line *text.Line, col, count int) bool {
	here := text.MarkCreate(line, col, nil)
	defer text.MarkDestroy(here)
	return text.InsertSpaces(count, here)
}

func removeColumns(line *text.Line, from, to int) {
	here := text.MarkCreate(line, from, nil)
	defer text.MarkDestroy(here)
	there := text.MarkCreate(line, to, nil)
	defer text.MarkDestroy(there)
	text.Remove(here, there)
}

func moveToLeftMargin(frame *Frame, line *text.Line) bool {
	start := wordsStart(line)
	if start < frame.MarginLeft {
		return insertBlanks(line, start, frame.MarginLeft-start)
	}
	if start > frame.MarginLeft {
		removeColumns(line, frame.MarginLeft, start)
	}
	return true
}

// wordCentre centers text between margins
func wordCentre(frame *Frame, rept LeadParam, count int) bool {
	return layOutLines(frame, rept, count, func(line *text.Line) bool {
		start := wordsStart(line)
		if !endsWithinMargins(frame, line) || start < frame.MarginLeft {
			return false
		}
		line.TrimBlanks()
		spaceToAdd := (frame.MarginRight-frame.MarginLeft-(wordsEnd(line)-start))/2 -
			(start - frame.MarginLeft)
		if spaceToAdd > 0 {
			return insertBlanks(line, frame.MarginLeft, spaceToAdd)
		}
		if spaceToAdd < 0 {
			removeColumns(line, frame.MarginLeft, frame.MarginLeft-spaceToAdd)
		}
		return true
	})
}

// wordJustify space-justifies text between margins
func wordJustify(frame *Frame, rept LeadParam, count int) bool {
	return layOutLines(frame, rept, count, func(line *text.Line) bool {
		line.TrimBlanks()
		lastOfParagraph := wordsEnd(line.Next()) == 0
		if lastOfParagraph {
			return true
		}
		end := wordsEnd(line)
		if end > frame.MarginRight {
			return false
		}
		start := frame.MarginLeft
		for line.Str.Get(start) == ' ' && start < end {
			start++
		}
		holes := countHoles(line, start, end)
		if holes == 0 {
			return true
		}
		fillRatio := float64(frame.MarginRight-end) / float64(holes)
		debit := 0.0
		col := start
		for range holes {
			for line.Str.Get(col) != ' ' {
				col++
			}
			debit += fillRatio
			if spaceToAdd := int(debit + 0.5); spaceToAdd > 0 {
				if !insertBlanks(line, col, spaceToAdd) {
					return false
				}
				debit -= float64(spaceToAdd)
			}
			col = skipBlanks(line, col)
		}
		return true
	})
}

// countHoles returns how many runs of blanks there are between the words from
// column start to column end of line.
func countHoles(line *text.Line, start, end int) int {
	holes := 0
	for col := start + 1; col <= end; col++ {
		if line.Str.Get(col) != ' ' && line.Str.Get(col-1) == ' ' {
			holes++
		}
	}
	return holes
}

// wordSqueeze removes multiple spaces from lines
func wordSqueeze(frame *Frame, rept LeadParam, count int) bool {
	return layOutLines(frame, rept, count, func(line *text.Line) bool {
		line.TrimBlanks()
		for col := wordsStart(line); col < wordsEnd(line); col++ {
			if line.Str.Get(col) != ' ' {
				continue
			}
			if next := skipBlanks(line, col); next-col > 1 {
				removeColumns(line, col, next-1)
			}
		}
		return true
	})
}

// wordRight right-aligns text
func wordRight(frame *Frame, rept LeadParam, count int) bool {
	return layOutLines(frame, rept, count, func(line *text.Line) bool {
		start := wordsStart(line)
		if !endsWithinMargins(frame, line) || start < frame.MarginLeft {
			return false
		}
		line.TrimBlanks()
		spaceToAdd := frame.MarginRight - wordsEnd(line)
		return spaceToAdd == 0 || insertBlanks(line, start, spaceToAdd)
	})
}

// wordLeft left-aligns text
func wordLeft(frame *Frame, rept LeadParam, count int) bool {
	return layOutLines(frame, rept, count, func(line *text.Line) bool {
		if !endsWithinMargins(frame, line) {
			return false
		}
		line.TrimBlanks()
		return moveToLeftMargin(frame, line)
	})
}

// wordAdvanceWord advances cursor to start of a word
func wordAdvanceWord(frame *Frame, rept LeadParam, count int) error {
	thisLine := frame.Dot.Line
	pos := frame.Dot.Col

	if rept == LeadParamMarker {
		return MsgSyntaxError
	}
	if rept == LeadParamNone || rept == LeadParamPlus || rept == LeadParamPIndef ||
		((rept == LeadParamPInt) && (count != 0)) {
		// Handle PINDEF case
		if rept == LeadParamPIndef {
			// Get to blank line between paragraphs
			for (wordsEnd(thisLine) != 0) && (thisLine.Next() != nil) {
				thisLine = thisLine.Next()
			}
			pos = 1
			count = 1
		}
	outerLoop:
		for count > 0 {
			// Move forwards - locate next whitespace
			for {
				if pos < wordsEnd(thisLine) {
					if thisLine.Str.Get(pos) != ' ' {
						pos++
					} else {
						break
					}
				} else {
					break
				}
			}
			// Skip whitespace until non-space
			if pos >= wordsEnd(thisLine) {
				// Must move to next line
				pos = 1
				// Get next line with something on it
				for {
					if thisLine.Next() == nil {
						if rept == LeadParamPIndef {
							break outerLoop
						}
						return text.ErrQuiet
					}
					thisLine = thisLine.Next()
					if !(wordsEnd(thisLine) <= 0) {
						break
					}
				}
			}
			for thisLine.Str.Get(pos) == ' ' {
				pos++
			}
			count--
		}
		frame.Dot = text.MarkCreate(thisLine, pos, frame.Dot)
	} else if rept == LeadParamNIndef {
		// Find non-blank line in paragraph
		for (wordsEnd(thisLine) == 0) && (thisLine.Prev() != nil) {
			thisLine = thisLine.Prev()
		}
		// Find blank line separating this para from previous
		for (wordsEnd(thisLine) != 0) && (thisLine.Prev() != nil) {
			thisLine = thisLine.Prev()
		}
		// Find first non-blank
		pos = 1
		for wordsEnd(thisLine) == 0 {
			if thisLine.Next() == nil {
				return text.ErrQuiet
			}
			thisLine = thisLine.Next()
		}
		for thisLine.Str.Get(pos) == ' ' {
			pos++
		}
		frame.Dot = text.MarkCreate(thisLine, pos, frame.Dot)
	} else {
		// Move backwards
		count = -count
		if pos > wordsEnd(thisLine) {
			pos = wordsEnd(thisLine)
		}
		for {
			// If at start of line or on eop-line, go back
			if (pos == 0) || (thisLine.Next() == nil) {
				for {
					if thisLine.Prev() == nil {
						return text.ErrQuiet
					}
					thisLine = thisLine.Prev()
					pos = wordsEnd(thisLine)
					if pos > 0 {
						break
					}
				}
			}
			// Skip whitespace
			for (thisLine.Str.Get(pos) == ' ') && (pos > 1) {
				pos--
			}
			if (pos == 1) && (thisLine.Str.Get(1) == ' ') {
				for {
					if thisLine.Prev() == nil {
						return text.ErrQuiet
					}
					thisLine = thisLine.Prev()
					pos = wordsEnd(thisLine)
					if !(pos <= 0) {
						break
					}
				}
			}
			// Find start of word
			for (thisLine.Str.Get(pos) != ' ') && (pos > 1) {
				pos--
			}
			count--
			if count < 0 {
				if thisLine.Str.Get(pos) == ' ' {
					pos++
				}
			} else {
				pos--
			}
			if !(count >= 0) {
				break
			}
		}
		frame.Dot = text.MarkCreate(thisLine, pos, frame.Dot)
	}
	return nil
}

// wordDeleteWord deletes words at cursor.
// Note that frameOops must not be nil.
func wordDeleteWord(frame *Frame, frameOops *Frame, rept LeadParam, count int) error {
	var oldPos *text.Mark
	var here *text.Mark
	var theOtherMark *text.Mark
	defer func() {
		oldPos = text.MarkDestroy(oldPos)
		here = text.MarkDestroy(here)
		theOtherMark = text.MarkDestroy(theOtherMark)
	}()

	if rept == LeadParamMarker {
		return MsgSyntaxError
	}
	oldPos = text.MarkCreate(frame.Dot.Line, frame.Dot.Col, oldPos)
	// Get to beginning of word if in middle
	if err := wordAdvanceWord(frame, LeadParamPInt, 0); err != nil {
		return err
	}
	here = text.MarkCreate(frame.Dot.Line, frame.Dot.Col, here)
	if err := wordAdvanceWord(frame, rept, count); err != nil {
		// Put dot back and bail out
		frame.Dot = text.MarkCreate(oldPos.Line, oldPos.Col, frame.Dot)
		return err
	}
	// Wipe out everything from dot to here
	oldDotCol := frame.Dot.Col
	theOtherMark = text.MarkCreate(frame.Dot.Line, frame.Dot.Col, theOtherMark)
	lineNr := frame.Dot.Line.Number()
	newLineNr := here.Line.Number()
	if (lineNr > newLineNr) ||
		((lineNr == newLineNr) && (frame.Dot.Col > here.Col)) {
		// Reverse mark pointers
		anotherMark := here
		here = theOtherMark
		theOtherMark = anotherMark
	}
	result := false
	var moveErr error
	if frame != frameOops {
		// Make sure oops_span is okay
		frameOops.Span.MarkTwo = text.MarkCreate(frameOops.LastLine(), 1, frameOops.Span.MarkTwo)
		frameOops.Marks[text.MarkEquals], frameOops.Dot, moveErr = text.Move(
			false,
			1,
			theOtherMark,
			here,
			frameOops.Span.MarkTwo,
			frameOops.Marks[text.MarkEquals],
			frameOops.Dot,
		)
		result = moveErr == nil
	} else {
		result = text.Remove(theOtherMark, here)
		moveErr = text.ErrQuiet
	}
	if lineNr != newLineNr {
		var err error
		here, err = text.SplitLine(frame.Dot, oldDotCol, here)
		return err
	}
	if !result {
		return moveErr
	}
	return nil
}
