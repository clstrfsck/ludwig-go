// Word Processing Commands for the new Ludwig command set.

package ludwig

import "ludwig-go/internal/text"

// currentWord positions the mark at the start of the current word
func currentWord(dot *text.Mark) bool {
	if isBlankLine(dot.Line) || dot.Col > wordsEnd(dot.Line)+2 && endsParagraph(dot.Line) {
		return false
	}
	line, col := wordAtOrBefore(dot.Line, dot.Col)
	if line == nil || line != dot.Line && startsParagraph(dot.Line) {
		return false
	}
	text.MarkCreate(line, col, dot)
	return true
}

// nextWord positions the mark at the start of the next word
func nextWord(dot *text.Mark) bool {
	if isBlankLine(dot.Line) {
		return false
	}
	line, col := wordAfter(dot.Line, dot.Col)
	if line == nil || line != dot.Line && endsParagraph(dot.Line) {
		return false
	}
	text.MarkCreate(line, col, dot)
	return true
}

// previousWord moves the mark from the start of a word to the start of the one
// before
func previousWord(dot *text.Mark) bool {
	line, col := wordAtOrBefore(dot.Line, dot.Col-1)
	if line == nil || line != dot.Line && startsParagraph(dot.Line) {
		return false
	}
	text.MarkCreate(line, col, dot)
	return true
}

// newwordAdvanceWord advances cursor by word count
func newwordAdvanceWord(frame *Frame, rept LeadParam, count int, mark *text.Mark) error {
	newDot := text.MarkCreate(frame.Dot.Line, frame.Dot.Col, nil)
	defer text.MarkDestroy(newDot)

	if rept == LeadParamMarker {
		text.MarkCreate(mark.Line, mark.Col, newDot)
		rept = LeadParamNInt
		count = 0
	}
	// 0AW goes to the start of the current word, which is where -nAW starts from.
	if rept == LeadParamPInt && count == 0 {
		rept = LeadParamNInt
	}
	switch rept {
	case LeadParamNone, LeadParamPlus, LeadParamPInt:
		for range count {
			if !nextWord(newDot) {
				return text.ErrQuiet
			}
		}
		frame.Dot = text.MarkCreate(newDot.Line, newDot.Col, frame.Dot)

	case LeadParamMinus, LeadParamNInt:
		if !currentWord(newDot) {
			return text.ErrQuiet
		}
		for range -count {
			if !previousWord(newDot) {
				return text.ErrQuiet
			}
		}
		frame.Dot = text.MarkCreate(newDot.Line, newDot.Col, frame.Dot)

	case LeadParamPIndef:
		end := wordsEnd(newDot.Line)
		if end == 0 || newDot.Col > end+2 && endsParagraph(newDot.Line) {
			return text.ErrQuiet
		}
		for !endsParagraph(newDot.Line) {
			text.MarkCreate(newDot.Line.Next(), 1, newDot)
		}
		col := min(wordsEnd(newDot.Line)+2, text.MaxStrLenP)
		frame.Dot = text.MarkCreate(newDot.Line, col, frame.Dot)

	case LeadParamNIndef:
		if !currentWord(newDot) {
			return text.ErrQuiet
		}
		frame.Dot = text.MarkCreate(newDot.Line, newDot.Col, frame.Dot)
		for previousWord(newDot) {
			frame.Dot = text.MarkCreate(newDot.Line, newDot.Col, frame.Dot)
		}

	default:
		return text.ErrQuiet
	}
	return nil
}

// newwordDeleteWord deletes the words that newwordAdvanceWord goes over.
func newwordDeleteWord(frame, oops *Frame, rept LeadParam, count int, mark *text.Mark) error {
	return deleteWords(frame, oops, rept, count, func(rept LeadParam, count int) error {
		return newwordAdvanceWord(frame, rept, count, mark)
	})
}

// currentParagraph positions the mark at the start of the current paragraph
func currentParagraph(dot *text.Mark) bool {
	line := lastLineWithText(dot.Line)
	if line == nil {
		return false
	}
	line = firstLineOfParagraph(line)
	text.MarkCreate(line, firstWord(line), dot)
	return true
}

// nextParagraph positions the mark at the start of the next paragraph, which is
// the one it is on if it is in the indentation of the first line.
func nextParagraph(dot *text.Mark) bool {
	line := dot.Line
	if startsParagraph(line) && !isBlankLine(line) && dot.Col < firstWord(line) {
		dot.Col = firstWord(line)
		return true
	}
	for !isBlankLine(line) {
		line = line.Next()
	}
	line = firstLineWithText(line)
	if line == nil {
		return false
	}
	text.MarkCreate(line, firstWord(line), dot)
	return true
}

// newwordAdvanceParagraph advances cursor by paragraph count
func newwordAdvanceParagraph(frame *Frame, rept LeadParam, count int, mark *text.Mark) error {
	newDot := text.MarkCreate(frame.Dot.Line, frame.Dot.Col, nil)
	defer text.MarkDestroy(newDot)

	if rept == LeadParamMarker {
		text.MarkCreate(mark.Line, mark.Col, newDot)
		rept = LeadParamNInt
		count = 0
	}
	// 0AP goes to the start of the current paragraph, which is where -nAP starts
	// from.
	if rept == LeadParamPInt && count == 0 {
		rept = LeadParamNInt
	}
	switch rept {
	case LeadParamNone, LeadParamPlus, LeadParamPInt:
		for range count {
			if !nextParagraph(newDot) {
				return text.ErrQuiet
			}
		}
		frame.Dot = text.MarkCreate(newDot.Line, newDot.Col, frame.Dot)

	case LeadParamMinus, LeadParamNInt:
		if !currentParagraph(newDot) {
			return text.ErrQuiet
		}
		for range -count {
			if newDot.Line.Prev() == nil {
				return text.ErrQuiet
			}
			text.MarkCreate(newDot.Line.Prev(), 1, newDot)
			if !currentParagraph(newDot) {
				return text.ErrQuiet
			}
		}
		frame.Dot = text.MarkCreate(newDot.Line, newDot.Col, frame.Dot)

	case LeadParamPIndef:
		frame.Dot = text.MarkCreate(frame.LastLine(), frame.MarginLeft, frame.Dot)

	case LeadParamNIndef:
		if lastLineWithText(newDot.Line) == nil {
			return text.ErrQuiet
		}
		line := firstLineWithText(frame.FirstLine())
		frame.Dot = text.MarkCreate(line, firstWord(line), frame.Dot)

	default:
		return text.ErrQuiet
	}
	return nil
}

// newwordDeleteParagraph deletes the paragraphs that newwordAdvanceParagraph
// goes over, as whole lines.
func newwordDeleteParagraph(frame, oops *Frame, rept LeadParam, count int, mark *text.Mark) error {
	return deleteFromStart(frame, rept, count, func(rept LeadParam, count int) error {
		return newwordAdvanceParagraph(frame, rept, count, mark)
	}, func(start *text.Mark) error {
		first := text.MarkCreate(start.Line, 1, nil)
		defer text.MarkDestroy(first)
		last := text.MarkCreate(frame.Dot.Line, 1, nil)
		defer text.MarkDestroy(last)
		return deleteBetween(frame, oops, first, last)
	})
}
