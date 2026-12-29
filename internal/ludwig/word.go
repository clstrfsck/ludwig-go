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

// wordCentre centers text between margins
func wordCentre(frame *Frame, rept LeadParam, count int) bool {
	var here *text.Mark
	var there *text.Mark

	defer func() {
		here = text.MarkDestroy(here)
		there = text.MarkDestroy(there)
	}()

	if rept == LeadParamPIndef {
		count = maxInt
	}
	if (rept == LeadParamNone) || (rept == LeadParamPlus) {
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
				return false
			}
		}
		if lineCount != 0 {
			return false
		}
	}
	for (count > 0) && (wordsEnd(frame.Dot.Line) > 0) {
		if frame.Dot.Line.Next() == nil {
			return false
		}
		if (wordsEnd(frame.Dot.Line) < frame.MarginLeft) ||
			(wordsEnd(frame.Dot.Line) > frame.MarginRight) {
			return false
		}
		startChar := 1
		for frame.Dot.Line.Str.Get(startChar) == ' ' {
			startChar++
		}
		if startChar < frame.MarginLeft {
			return false
		}
		frame.Dot.Line.TrimBlanks()
		spaceToAdd := (frame.MarginRight-frame.MarginLeft-
			(wordsEnd(frame.Dot.Line)-startChar))/2 -
			(startChar - frame.MarginLeft)
		if spaceToAdd > 0 {
			here = text.MarkCreate(frame.Dot.Line, frame.MarginLeft, here)
			if !text.InsertSpaces(spaceToAdd, here) {
				return false
			}
			here = text.MarkDestroy(here)
		} else if spaceToAdd < 0 {
			here = text.MarkCreate(frame.Dot.Line, frame.MarginLeft, here)
			there = text.MarkCreate(frame.Dot.Line, frame.MarginLeft-spaceToAdd, there)
			if !text.Remove(here, there) {
				return false
			}
			here = text.MarkDestroy(here)
			there = text.MarkDestroy(there)
		}
		count--
		frame.Dot = text.MarkCreate(frame.Dot.Line.Next(), frame.MarginLeft, frame.Dot)
		frame.TextModified = true
		frame.Marks[text.MarkModified] = text.MarkCreate(frame.Dot.Line, frame.Dot.Col, frame.Marks[text.MarkModified])
	}
	return (count <= 0) || (rept == LeadParamPIndef)
}

// wordJustify space-justifies text between margins
func wordJustify(frame *Frame, rept LeadParam, count int) bool {
	var here *text.Mark
	defer func() { here = text.MarkDestroy(here) }()

	if rept == LeadParamPIndef {
		count = maxInt
	}
	if (rept == LeadParamNone) || (rept == LeadParamPlus) {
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
				return false
			}
		}
		if lineCount != 0 {
			return false
		}
	}
	for (count > 0) && (wordsEnd(frame.Dot.Line) > 0) {
		if frame.Dot.Line.Next() == nil {
			return false
		}
		frame.Dot.Line.TrimBlanks()
		if wordsEnd(frame.Dot.Line.Next()) != 0 {
			if wordsEnd(frame.Dot.Line) > frame.MarginRight {
				return false
			}

			// Figure out how many spaces to add
			spaceToAdd := frame.MarginRight - wordsEnd(frame.Dot.Line)
			// Find number of holes for space distribution
			startChar := frame.MarginLeft
			for (frame.Dot.Line.Str.Get(startChar) == ' ') &&
				(startChar < wordsEnd(frame.Dot.Line)) {
				startChar++
			}
			endChar := startChar
			holes := 0
			for {
				for (frame.Dot.Line.Str.Get(startChar) != ' ') &&
					(startChar < wordsEnd(frame.Dot.Line)) {
					startChar++
				}
				for (frame.Dot.Line.Str.Get(startChar) == ' ') &&
					(startChar < wordsEnd(frame.Dot.Line)) {
					startChar++
				}
				holes++
				if !(startChar < wordsEnd(frame.Dot.Line)) {
					break
				}
			}
			holes--
			fillRatio := 0.0
			if holes > 0 {
				fillRatio = float64(spaceToAdd) / float64(holes)
			}
			debit := 0.0
			startChar = endChar
			for i := 1; i <= holes; i++ {
				// Find a hole
				for frame.Dot.Line.Str.Get(startChar) != ' ' {
					startChar++
				}
				debit += fillRatio
				spaceToAdd = int(debit + 0.5)
				if spaceToAdd > 0 {
					here = nil
					here = text.MarkCreate(frame.Dot.Line, startChar, here)
					if !text.InsertSpaces(spaceToAdd, here) {
						return false
					}
					here = text.MarkDestroy(here)
					debit -= float64(spaceToAdd)
				}
				for frame.Dot.Line.Str.Get(startChar) == ' ' {
					startChar++
				}
			}
		}
		count--
		frame.Dot = text.MarkCreate(frame.Dot.Line.Next(), frame.MarginLeft, frame.Dot)
		frame.TextModified = true
		frame.Marks[text.MarkModified] = text.MarkCreate(frame.Dot.Line, frame.Dot.Col, frame.Marks[text.MarkModified])
	}
	return (count <= 0) || (rept == LeadParamPIndef)
}

// wordSqueeze removes multiple spaces from lines
func wordSqueeze(frame *Frame, rept LeadParam, count int) bool {
	var here *text.Mark
	var there *text.Mark

	defer func() {
		here = text.MarkDestroy(here)
		there = text.MarkDestroy(there)
	}()

	if rept == LeadParamPIndef {
		count = maxInt
	}
	if (rept == LeadParamNone) || (rept == LeadParamPlus) {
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
				return false
			}
		}
		if lineCount != 0 {
			return false
		}
	}
	for (count > 0) && (wordsEnd(frame.Dot.Line) > 0) {
		if frame.Dot.Line.Next() == nil {
			// on EOP line so abort
			return false
		}
		frame.Dot.Line.TrimBlanks()
		startChar := 1
		for frame.Dot.Line.Str.Get(startChar) == ' ' {
			startChar++
		}
		for {
			for frame.Dot.Line.Str.Get(startChar) != ' ' &&
				startChar < wordsEnd(frame.Dot.Line) {
				startChar++
			}
			if frame.Dot.Line.Str.Get(startChar) != ' ' {
				break // Nothing more to do
			}
			endChar := startChar
			for frame.Dot.Line.Str.Get(endChar) == ' ' {
				endChar++
			}
			if (endChar - startChar) > 1 {
				here = nil
				here = text.MarkCreate(frame.Dot.Line, startChar, here)
				there = nil
				there = text.MarkCreate(frame.Dot.Line, endChar-1, there)
				if !text.Remove(here, there) {
					return false
				}
				startChar = here.Col
			} else {
				startChar = endChar
			}
		}

		count--
		frame.Dot = text.MarkCreate(frame.Dot.Line.Next(), frame.MarginLeft, frame.Dot)
		frame.TextModified = true
		frame.Marks[text.MarkModified] = text.MarkCreate(frame.Dot.Line, frame.Dot.Col, frame.Marks[text.MarkModified])
	}
	return (count <= 0) || (rept == LeadParamPIndef)
}

// wordRight right-aligns text
func wordRight(frame *Frame, rept LeadParam, count int) bool {
	var here *text.Mark
	var there *text.Mark
	defer func() {
		here = text.MarkDestroy(here)
		there = text.MarkDestroy(there)
	}()

	if rept == LeadParamPIndef {
		count = maxInt
	}
	if (rept == LeadParamNone) || (rept == LeadParamPlus) {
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
				return false
			}
		}
		if lineCount != 0 {
			return false
		}
	}
	for (count > 0) && (wordsEnd(frame.Dot.Line) > 0) {
		if frame.Dot.Line.Next() == nil {
			return false
		}
		if (wordsEnd(frame.Dot.Line) < frame.MarginLeft) ||
			(wordsEnd(frame.Dot.Line) > frame.MarginRight) {
			return false
		}
		startChar := 1
		for frame.Dot.Line.Str.Get(startChar) == ' ' {
			startChar++
		}
		if startChar < frame.MarginLeft {
			return false
		}
		frame.Dot.Line.TrimBlanks()
		spaceToAdd := frame.MarginRight - wordsEnd(frame.Dot.Line)
		if spaceToAdd > 0 {
			here = text.MarkCreate(frame.Dot.Line, startChar, here)
			if !text.InsertSpaces(spaceToAdd, here) {
				return false
			}
			here = text.MarkDestroy(here)
		} else if spaceToAdd < 0 {
			there = text.MarkCreate(frame.Dot.Line, startChar, there)
			here = text.MarkCreate(frame.Dot.Line, startChar-spaceToAdd, here)
			if !text.Remove(there, here) {
				return false
			}
			here = text.MarkDestroy(here)
			there = text.MarkDestroy(there)
		}
		count--
		frame.Dot = text.MarkCreate(frame.Dot.Line.Next(), frame.MarginLeft, frame.Dot)
		frame.TextModified = true
		frame.Marks[text.MarkModified] = text.MarkCreate(frame.Dot.Line, frame.Dot.Col, frame.Marks[text.MarkModified])
	}
	return (count <= 0) || (rept == LeadParamPIndef)
}

// wordLeft left-aligns text
func wordLeft(frame *Frame, rept LeadParam, count int) bool {
	var here *text.Mark
	var there *text.Mark
	defer func() {
		here = text.MarkDestroy(here)
		there = text.MarkDestroy(there)
	}()

	if rept == LeadParamPIndef {
		count = maxInt
	}
	if (rept == LeadParamNone) || (rept == LeadParamPlus) {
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
				return false
			}
		}
		if lineCount != 0 {
			return false
		}
	}
	for (count > 0) && (wordsEnd(frame.Dot.Line) > 0) {
		if frame.Dot.Line.Next() == nil {
			return false
		}
		if (wordsEnd(frame.Dot.Line) < frame.MarginLeft) ||
			(wordsEnd(frame.Dot.Line) > frame.MarginRight) {
			return false
		}
		startChar := 1
		for frame.Dot.Line.Str.Get(startChar) == ' ' {
			startChar++
		}
		frame.Dot.Line.TrimBlanks()
		if startChar != frame.MarginLeft {
			if startChar < frame.MarginLeft {
				here = text.MarkCreate(frame.Dot.Line, startChar, here)
				if !text.InsertSpaces(frame.MarginLeft-startChar, here) {
					return false
				}
				here = text.MarkDestroy(here)
			} else {
				here = text.MarkCreate(frame.Dot.Line, frame.MarginLeft, here)
				there = text.MarkCreate(frame.Dot.Line, startChar, there)
				if !text.Remove(here, there) {
					return false
				}
				here = text.MarkDestroy(here)
				there = text.MarkDestroy(there)
			}
		}
		count--
		frame.Dot = text.MarkCreate(frame.Dot.Line.Next(), frame.MarginLeft, frame.Dot)
		frame.TextModified = true
		frame.Marks[text.MarkModified] = text.MarkCreate(frame.Dot.Line, frame.Dot.Col, frame.Marks[text.MarkModified])
	}
	return (count <= 0) || (rept == LeadParamPIndef)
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
