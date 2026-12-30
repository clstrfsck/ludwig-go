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
	var here *text.Mark
	var there *text.Mark
	defer func() {
		here = text.MarkDestroy(here)
		there = text.MarkDestroy(there)
	}()

	leaveDotAlone := false
	if rept == LeadParamPIndef {
		count = maxInt
	}
	if rept == LeadParamNone {
		count = 1
		rept = LeadParamPInt
	}
	if rept == LeadParamPInt {
		lineCount := count
		thisLine := frame.Dot.Line
		for (lineCount > 0) && (wordsEnd(thisLine) > 0) {
			thisLine = thisLine.Next()
			lineCount--
			if thisLine == nil {
				return text.ErrQuiet
			}
		}
		if lineCount != 0 {
			return text.ErrQuiet
		}
	}
	for (count > 0) && (wordsEnd(frame.Dot.Line) > 0) {
		if frame.Dot.Line.Next() == nil {
			return text.ErrQuiet
		}
		frame.Dot.Line.TrimBlanks()
		// Adjust the current line to the margins
		if frame.Dot.Line.Prev() != nil {
			if wordsEnd(frame.Dot.Line.Prev()) != 0 {
				// Not the first line of a paragraph, adjust to left margin
				startChar := 1
				for (frame.Dot.Line.Str.Get(startChar) == ' ') &&
					(startChar < wordsEnd(frame.Dot.Line)) {
					startChar++
				}
				if (startChar < frame.MarginLeft) &&
					(startChar < wordsEnd(frame.Dot.Line)) {
					here = text.MarkCreate(frame.Dot.Line, startChar, here)
					if !text.InsertSpaces(frame.MarginLeft-startChar, here) {
						return text.ErrQuiet
					}
					here = text.MarkDestroy(here)
				} else {
					// Might have to remove some spaces
					endChar := frame.MarginLeft
					if endChar < wordsEnd(frame.Dot.Line) {
						for (frame.Dot.Line.Str.Get(endChar) == ' ') &&
							(endChar < wordsEnd(frame.Dot.Line)) {
							endChar++
						}
						if endChar > 1 {
							here = text.MarkCreate(frame.Dot.Line, frame.MarginLeft, here)
							there = text.MarkCreate(frame.Dot.Line, endChar, there)
							if !text.Remove(here, there) {
								return text.ErrQuiet
							}
							here = text.MarkDestroy(here)
							there = text.MarkDestroy(there)
						}
					}
				}
			}
		}
		if wordsEnd(frame.Dot.Line) > frame.MarginRight {
			// Must split this line if possible
			// 1. Scan back for first non-blank
			endChar := frame.MarginRight + 1
			if frame.Dot.Line.Str.Get(endChar) != ' ' {
				for (frame.Dot.Line.Str.Get(endChar) != ' ') &&
					(endChar > frame.MarginLeft) {
					endChar--
				}
				if endChar == frame.MarginLeft {
					return text.ErrQuiet
				}
			}
			startChar := endChar
			for (frame.Dot.Line.Str.Get(endChar) == ' ') &&
				(endChar > frame.MarginLeft) {
				endChar--
			}
			if endChar == frame.MarginLeft {
				return text.ErrQuiet
			}
			// 2. Scan forward for first non-blank
			for frame.Dot.Line.Str.Get(startChar) == ' ' {
				startChar++
			}
			// 3. Split the line and ensure new line starts at margin_left
			here = text.MarkCreate(frame.Dot.Line, startChar, here)
			if frame.Dot.Col > endChar {
				frame.Dot = text.MarkCreate(frame.Dot.Line, endChar, frame.Dot)
			}
			var err error
			if there, err = text.SplitLine(here, frame.MarginLeft, there); err != nil {
				return err
			}
			frame.Dot.Line.TrimBlanks()
			here = text.MarkDestroy(here)
			there = text.MarkDestroy(there)
			if rept != LeadParamPIndef {
				count++
			}
		} else {
			// Need to get stuff from the next line
			for {
				// 1. Figure out how many chars we can fit in
				spaceToAdd := frame.MarginRight - wordsEnd(frame.Dot.Line) - 1
				// 2. See if we can find a word to fit
				if (spaceToAdd > 0) && (wordsEnd(frame.Dot.Line.Next()) != 0) {
					startChar := 1
					for frame.Dot.Line.Next().Str.Get(startChar) == ' ' {
						startChar++
					}
					endChar := startChar
					oldEnd := endChar
					for endChar <= wordsEnd(frame.Dot.Line.Next()) {
						for frame.Dot.Line.Next().Str.Get(endChar) == ' ' {
							endChar++
						}
						for (frame.Dot.Line.Next().Str.Get(endChar) != ' ') &&
							(endChar < wordsEnd(frame.Dot.Line.Next())) {
							endChar++
						}
						if endChar == wordsEnd(frame.Dot.Line.Next()) {
							endChar++
						}
						if spaceToAdd < (endChar - startChar) {
							endChar = wordsEnd(frame.Dot.Line.Next()) + 1
						} else {
							oldEnd = endChar
						}
					}
					if ((oldEnd - startChar) <= spaceToAdd) && (oldEnd != startChar) {
						// It will fit
						var oldHere *text.Mark
						var oldThere *text.Mark
						here = text.MarkCreate(frame.Dot.Line.Next(), startChar, here)
						oldHere = text.MarkCreate(frame.Dot.Line.Next(), startChar, oldHere)
						there = text.MarkCreate(frame.Dot.Line.Next(), oldEnd, there)
						oldThere = text.MarkCreate(frame.Dot.Line.Next(), oldEnd, oldThere)
						frame.Dot.Col = wordsEnd(frame.Dot.Line) + 2
						// Copy the text
						var moveErr error
						if here, there, moveErr = text.Move(true, 1, here, there, frame.Dot, here, there); moveErr != nil {
							text.MarkDestroy(oldHere)
							text.MarkDestroy(oldThere)
							return moveErr
						}
						// Copy the marks
						text.MarksShift(frame.Dot.Line.Next(), oldHere.Col, oldThere.Col-oldHere.Col, here.Line, here.Col)
						// Wipe out the old text
						oldHere = text.MarkCreate(frame.Dot.Line.Next(), 1, oldHere)
						oldThere = text.MarkCreate(frame.Dot.Line.Next(), oldEnd, oldThere)
						if !text.Remove(oldHere, oldThere) {
							text.MarkDestroy(oldHere)
							text.MarkDestroy(oldThere)
							return text.ErrQuiet
						}
						text.MarkDestroy(oldHere)
						text.MarkDestroy(oldThere)
						// If next line is now empty, delete it
						if wordsEnd(frame.Dot.Line.Next()) == 0 {
							thisLine := frame.Dot.Line.Next()
							text.MarksSqueeze(frame.Dot.Line.Next(), 1, frame.Dot.Line.Next().Next(), 1)
							text.LinesExtract(thisLine, thisLine)
							count--
							if count > 0 {
								continue
							}
							leaveDotAlone = true
						}
					}
					// Make sure first char in next line is at left margin
					if (count > 0) && (wordsEnd(frame.Dot.Line.Next()) != 0) {
						startChar := 1
						for frame.Dot.Line.Next().Str.Get(startChar) == ' ' {
							startChar++
						}
						there = text.MarkCreate(frame.Dot.Line.Next(), startChar, there)
						if startChar < frame.MarginLeft {
							// Must insert some chars
							if !text.InsertSpaces(frame.MarginLeft-startChar, there) {
								return text.ErrQuiet
							}
						} else {
							here = text.MarkCreate(frame.Dot.Line.Next(), frame.MarginLeft, here)
							if !text.Remove(here, there) {
								return text.ErrQuiet
							}
						}
					}
				}
				here = text.MarkDestroy(here)
				there = text.MarkDestroy(there)
				break
			}
		}
		count--
		if !leaveDotAlone {
			frame.Dot = text.MarkCreate(frame.Dot.Line.Next(), frame.MarginLeft, frame.Dot)
		}
		frame.TextModified = true
		frame.Marks[text.MarkModified] = text.MarkCreate(frame.Dot.Line, frame.Dot.Col, frame.Marks[text.MarkModified])
	}
	if count > 0 && rept != LeadParamPIndef {
		return text.ErrQuiet
	}
	return nil
}

// layOutLines runs layOut on each of the lines that rept and count give,
// starting at Dot's, and moves Dot past them. A count of more lines than are
// left in the paragraph does nothing. If layOut refuses a line, those before it
// stay laid out and Dot stays on it.
func layOutLines(frame *Frame, rept LeadParam, count int, layOut func(line *text.Line) bool) bool {
	toParagraphEnd := rept == LeadParamPIndef
	if toParagraphEnd {
		count = maxInt
	} else if !hasLinesToLayOut(frame.Dot.Line, count) {
		return false
	}
	for ; count > 0 && wordsEnd(frame.Dot.Line) > 0; count-- {
		line := frame.Dot.Line
		if line.Next() == nil || !layOut(line) {
			return false
		}
		frame.Dot = text.MarkCreate(line.Next(), frame.MarginLeft, frame.Dot)
		frame.TextModified = true
		frame.Marks[text.MarkModified] = text.MarkCreate(frame.Dot.Line, frame.Dot.Col, frame.Marks[text.MarkModified])
	}
	return count <= 0 || toParagraphEnd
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
// column start to column end of line. It leaves out the one before a last word
// of a single character, which is therefore never widened.
func countHoles(line *text.Line, start, end int) int {
	holes := 0
	for col := start + 1; col < end; col++ {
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
		start := wordsStart(line)
		line.TrimBlanks()
		if start < frame.MarginLeft {
			return insertBlanks(line, start, frame.MarginLeft-start)
		}
		if start > frame.MarginLeft {
			removeColumns(line, frame.MarginLeft, start)
		}
		return true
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
