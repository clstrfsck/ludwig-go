/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         WORD
//
// Description:  Word Processing Commands in Ludwig.

package ludwig

import "ludwig-go/internal/text"

// WordFill fills/wraps text within margins
func WordFill(frame *Frame, rept LeadParam, count int) error {
	var here *text.Mark
	var there *text.Mark
	defer func() {
		here = text.MarkDestroy(here)
		there = text.MarkDestroy(there)
	}()

	leaveDotAlone := false
	if rept == LeadParamPIndef {
		count = MaxInt
	}
	if rept == LeadParamNone {
		count = 1
		rept = LeadParamPInt
	}
	if rept == LeadParamPInt {
		lineCount := count
		thisLine := frame.Dot.Line
		for (lineCount > 0) && (thisLine.Used > 0) {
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
	for (count > 0) && (frame.Dot.Line.Used > 0) {
		if frame.Dot.Line.Next() == nil {
			return text.ErrQuiet
		}
		// Adjust the current line to the margins
		if frame.Dot.Line.Prev() != nil {
			if frame.Dot.Line.Prev().Used != 0 {
				// Not the first line of a paragraph, adjust to left margin
				startChar := 1
				for (frame.Dot.Line.Str.Get(startChar) == ' ') &&
					(startChar < frame.Dot.Line.Used) {
					startChar++
				}
				if (startChar < frame.MarginLeft) &&
					(startChar < frame.Dot.Line.Used) {
					here = text.MarkCreate(frame.Dot.Line, startChar, here)
					if !text.Insert(
						true, 1, BlankString, frame.MarginLeft-startChar, here,
					) {
						return text.ErrQuiet
					}
					here = text.MarkDestroy(here)
				} else {
					// Might have to remove some spaces
					endChar := frame.MarginLeft
					if endChar < frame.Dot.Line.Used {
						for (frame.Dot.Line.Str.Get(endChar) == ' ') &&
							(endChar < frame.Dot.Line.Used) {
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
		if frame.Dot.Line.Used > frame.MarginRight {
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
			here = text.MarkDestroy(here)
			there = text.MarkDestroy(there)
			if rept != LeadParamPIndef {
				count++
			}
		} else {
			// Need to get stuff from the next line
			for {
				// 1. Figure out how many chars we can fit in
				spaceToAdd := frame.MarginRight - frame.Dot.Line.Used - 1
				// 2. See if we can find a word to fit
				if (spaceToAdd > 0) && (frame.Dot.Line.Next().Used != 0) {
					startChar := 1
					for frame.Dot.Line.Next().Str.Get(startChar) == ' ' {
						startChar++
					}
					endChar := startChar
					oldEnd := endChar
					for endChar <= frame.Dot.Line.Next().Used {
						for frame.Dot.Line.Next().Str.Get(endChar) == ' ' {
							endChar++
						}
						for (frame.Dot.Line.Next().Str.Get(endChar) != ' ') &&
							(endChar < frame.Dot.Line.Next().Used) {
							endChar++
						}
						if endChar == frame.Dot.Line.Next().Used {
							endChar++
						}
						if spaceToAdd < (endChar - startChar) {
							endChar = frame.Dot.Line.Next().Used + 1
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
						frame.Dot.Col = frame.Dot.Line.Used + 2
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
						if frame.Dot.Line.Next().Used == 0 {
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
					if (count > 0) && (frame.Dot.Line.Next().Used != 0) {
						startChar := 1
						for frame.Dot.Line.Next().Str.Get(startChar) == ' ' {
							startChar++
						}
						there = text.MarkCreate(frame.Dot.Line.Next(), startChar, there)
						if startChar < frame.MarginLeft {
							// Must insert some chars
							if !text.Insert(
								true,
								1,
								BlankString,
								frame.MarginLeft-startChar,
								there,
							) {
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

// WordCentre centers text between margins
func WordCentre(frame *Frame, rept LeadParam, count int) bool {
	var here *text.Mark
	var there *text.Mark

	defer func() {
		here = text.MarkDestroy(here)
		there = text.MarkDestroy(there)
	}()

	if rept == LeadParamPIndef {
		count = MaxInt
	}
	if (rept == LeadParamNone) || (rept == LeadParamPlus) {
		count = 1
		rept = LeadParamPInt
	}
	if rept == LeadParamPInt {
		lineCount := count
		thisLine := frame.Dot.Line
		for (lineCount > 0) && (thisLine.Used > 0) {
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
	for (count > 0) && (frame.Dot.Line.Used > 0) {
		if frame.Dot.Line.Next() == nil {
			return false
		}
		if (frame.Dot.Line.Used < frame.MarginLeft) ||
			(frame.Dot.Line.Used > frame.MarginRight) {
			return false
		}
		startChar := 1
		for frame.Dot.Line.Str.Get(startChar) == ' ' {
			startChar++
		}
		if startChar < frame.MarginLeft {
			return false
		}
		spaceToAdd := (frame.MarginRight-frame.MarginLeft-
			(frame.Dot.Line.Used-startChar))/2 -
			(startChar - frame.MarginLeft)
		if spaceToAdd > 0 {
			here = text.MarkCreate(frame.Dot.Line, frame.MarginLeft, here)
			if !text.Insert(true, 1, BlankString, spaceToAdd, here) {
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

// WordJustify space-justifies text between margins
func WordJustify(frame *Frame, rept LeadParam, count int) bool {
	var here *text.Mark
	defer func() { here = text.MarkDestroy(here) }()

	if rept == LeadParamPIndef {
		count = MaxInt
	}
	if (rept == LeadParamNone) || (rept == LeadParamPlus) {
		count = 1
		rept = LeadParamPInt
	}
	if rept == LeadParamPInt {
		lineCount := count
		thisLine := frame.Dot.Line
		for (lineCount > 0) && (thisLine.Used > 0) {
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
	for (count > 0) && (frame.Dot.Line.Used > 0) {
		if frame.Dot.Line.Next() == nil {
			return false
		}
		if frame.Dot.Line.Next().Used != 0 {
			if frame.Dot.Line.Used > frame.MarginRight {
				return false
			}

			// Figure out how many spaces to add
			spaceToAdd := frame.MarginRight - frame.Dot.Line.Used
			// Find number of holes for space distribution
			startChar := frame.MarginLeft
			for (frame.Dot.Line.Str.Get(startChar) == ' ') &&
				(startChar < frame.Dot.Line.Used) {
				startChar++
			}
			endChar := startChar
			holes := 0
			for {
				for (frame.Dot.Line.Str.Get(startChar) != ' ') &&
					(startChar < frame.Dot.Line.Used) {
					startChar++
				}
				for (frame.Dot.Line.Str.Get(startChar) == ' ') &&
					(startChar < frame.Dot.Line.Used) {
					startChar++
				}
				holes++
				if !(startChar < frame.Dot.Line.Used) {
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
					if !text.Insert(true, 1, BlankString, spaceToAdd, here) {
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

// WordSqueeze removes multiple spaces from lines
func WordSqueeze(frame *Frame, rept LeadParam, count int) bool {
	var here *text.Mark
	var there *text.Mark

	defer func() {
		here = text.MarkDestroy(here)
		there = text.MarkDestroy(there)
	}()

	if rept == LeadParamPIndef {
		count = MaxInt
	}
	if (rept == LeadParamNone) || (rept == LeadParamPlus) {
		count = 1
		rept = LeadParamPInt
	}
	if rept == LeadParamPInt {
		lineCount := count
		thisLine := frame.Dot.Line
		for (lineCount > 0) && (thisLine.Used > 0) {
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
	for (count > 0) && (frame.Dot.Line.Used > 0) {
		if frame.Dot.Line.Next() == nil {
			// on EOP line so abort
			return false
		}
		startChar := 1
		for frame.Dot.Line.Str.Get(startChar) == ' ' {
			startChar += 1
		}
		for {
			for frame.Dot.Line.Str.Get(startChar) != ' ' &&
				startChar < frame.Dot.Line.Used {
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

		count -= 1
		frame.Dot = text.MarkCreate(frame.Dot.Line.Next(), frame.MarginLeft, frame.Dot)
		frame.TextModified = true
		frame.Marks[text.MarkModified] = text.MarkCreate(frame.Dot.Line, frame.Dot.Col, frame.Marks[text.MarkModified])
	}
	return (count <= 0) || (rept == LeadParamPIndef)
}

// WordRight right-aligns text
func WordRight(frame *Frame, rept LeadParam, count int) bool {
	var here *text.Mark
	var there *text.Mark
	defer func() {
		here = text.MarkDestroy(here)
		there = text.MarkDestroy(there)
	}()

	if rept == LeadParamPIndef {
		count = MaxInt
	}
	if (rept == LeadParamNone) || (rept == LeadParamPlus) {
		count = 1
		rept = LeadParamPInt
	}
	if rept == LeadParamPInt {
		lineCount := count
		thisLine := frame.Dot.Line
		for (lineCount > 0) && (thisLine.Used > 0) {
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
	for (count > 0) && (frame.Dot.Line.Used > 0) {
		if frame.Dot.Line.Next() == nil {
			return false
		}
		if (frame.Dot.Line.Used < frame.MarginLeft) ||
			(frame.Dot.Line.Used > frame.MarginRight) {
			return false
		}
		startChar := 1
		for frame.Dot.Line.Str.Get(startChar) == ' ' {
			startChar++
		}
		if startChar < frame.MarginLeft {
			return false
		}
		spaceToAdd := frame.MarginRight - frame.Dot.Line.Used
		if spaceToAdd > 0 {
			here = text.MarkCreate(frame.Dot.Line, startChar, here)
			if !text.Insert(true, 1, BlankString, spaceToAdd, here) {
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

// WordLeft left-aligns text
func WordLeft(frame *Frame, rept LeadParam, count int) bool {
	var here *text.Mark
	var there *text.Mark
	defer func() {
		here = text.MarkDestroy(here)
		there = text.MarkDestroy(there)
	}()

	if rept == LeadParamPIndef {
		count = MaxInt
	}
	if (rept == LeadParamNone) || (rept == LeadParamPlus) {
		count = 1
		rept = LeadParamPInt
	}
	if rept == LeadParamPInt {
		lineCount := count
		thisLine := frame.Dot.Line
		for (lineCount > 0) && (thisLine.Used > 0) {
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
	for (count > 0) && (frame.Dot.Line.Used > 0) {
		if frame.Dot.Line.Next() == nil {
			return false
		}
		if (frame.Dot.Line.Used < frame.MarginLeft) ||
			(frame.Dot.Line.Used > frame.MarginRight) {
			return false
		}
		startChar := 1
		for frame.Dot.Line.Str.Get(startChar) == ' ' {
			startChar++
		}
		if startChar != frame.MarginLeft {
			if startChar < frame.MarginLeft {
				here = text.MarkCreate(frame.Dot.Line, startChar, here)
				if !text.Insert(
					true, 1, BlankString, frame.MarginLeft-startChar, here,
				) {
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

// WordAdvanceWord advances cursor to start of a word
func WordAdvanceWord(frame *Frame, rept LeadParam, count int) error {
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
			for (thisLine.Used != 0) && (thisLine.Next() != nil) {
				thisLine = thisLine.Next()
			}
			pos = 1
			count = 1
		}
	outerLoop:
		for count > 0 {
			// Move forwards - locate next whitespace
			for {
				if pos < thisLine.Used {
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
			if pos >= thisLine.Used {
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
					if !(thisLine.Used <= 0) {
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
		for (thisLine.Used == 0) && (thisLine.Prev() != nil) {
			thisLine = thisLine.Prev()
		}
		// Find blank line separating this para from previous
		for (thisLine.Used != 0) && (thisLine.Prev() != nil) {
			thisLine = thisLine.Prev()
		}
		// Find first non-blank
		pos = 1
		for thisLine.Used == 0 {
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
		if pos > thisLine.Used {
			pos = thisLine.Used
		}
		for {
			// If at start of line or on eop-line, go back
			if (pos == 0) || (thisLine.Next() == nil) {
				for {
					if thisLine.Prev() == nil {
						return text.ErrQuiet
					}
					thisLine = thisLine.Prev()
					pos = thisLine.Used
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
					pos = thisLine.Used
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

// WordDeleteWord deletes words at cursor.
// Note that frameOops must not be nil.
func WordDeleteWord(frame *Frame, frameOops *Frame, rept LeadParam, count int) error {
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
	if err := WordAdvanceWord(frame, LeadParamPInt, 0); err != nil {
		return err
	}
	here = text.MarkCreate(frame.Dot.Line, frame.Dot.Col, here)
	if err := WordAdvanceWord(frame, rept, count); err != nil {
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
		frameOops.Span.MarkTwo = text.MarkCreate(frameOops.LastGroup.LastLine, 1, frameOops.Span.MarkTwo)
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
