// Word Processing Commands for the new Ludwig command set.

package ludwig

import "ludwig-go/internal/text"

func startsParagraph(line *text.Line) bool {
	return line.Prev() == nil || wordsEnd(line.Prev()) == 0
}

func endsParagraph(line *text.Line) bool {
	return line.Next() == nil || wordsEnd(line.Next()) == 0
}

// currentWord positions the mark at the start of the current word
func currentWord(dot *text.Mark) bool {
	end := wordsEnd(dot.Line)
	if dot.Col > end+2 && endsParagraph(dot.Line) {
		return false
	}
	dot.Col = min(dot.Col, end)
	if dot.Col == 0 {
		return false
	}
	for dot.Col > 1 && text.IsWordElement(0, dot.Line.Str.Get(dot.Col)) {
		dot.Col--
	}
	if text.IsWordElement(0, dot.Line.Str.Get(dot.Col)) {
		if startsParagraph(dot.Line) {
			return false
		}
		text.MarkCreate(dot.Line.Prev(), wordsEnd(dot.Line.Prev()), dot)
	}
	element := 0
	for !text.IsWordElement(element, dot.Line.Str.Get(dot.Col)) {
		element++
	}
	for dot.Col > 1 && text.IsWordElement(element, dot.Line.Str.Get(dot.Col)) {
		dot.Col--
	}
	if !text.IsWordElement(element, dot.Line.Str.Get(dot.Col)) {
		dot.Col++
	}
	return true
}

// nextWord positions the mark at the start of the next word
func nextWord(dot *text.Mark) bool {
	end := wordsEnd(dot.Line)
	if end == 0 {
		return false
	}
	dot.Col = min(dot.Col, end)
	element := 0
	for !text.IsWordElement(element, dot.Line.Str.Get(dot.Col)) {
		element++
	}
	for dot.Col < end && text.IsWordElement(element, dot.Line.Str.Get(dot.Col)) {
		dot.Col++
	}
	if text.IsWordElement(element, dot.Line.Str.Get(dot.Col)) {
		if endsParagraph(dot.Line) {
			return false
		}
		text.MarkCreate(dot.Line.Next(), 1, dot)
	}
	for text.IsWordElement(0, dot.Line.Str.Get(dot.Col)) {
		dot.Col++
	}
	return true
}

// previousWord positions the mark at the start of the previous word
func previousWord(dot *text.Mark) bool {
	element := 0
	for !text.IsWordElement(element, dot.Line.Str.Get(dot.Col)) {
		element++
	}
	for dot.Col > 1 && text.IsWordElement(element, dot.Line.Str.Get(dot.Col)) {
		dot.Col--
	}
	if text.IsWordElement(element, dot.Line.Str.Get(dot.Col)) {
		if startsParagraph(dot.Line) {
			return false
		}
		text.MarkCreate(dot.Line.Prev(), wordsEnd(dot.Line.Prev()), dot)
	}
	return currentWord(dot)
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

// firstWord returns the column of the first word on line, which must have one.
func firstWord(line *text.Line) int {
	col := 1
	for text.IsWordElement(0, line.Str.Get(col)) {
		col++
	}
	return col
}

// lastLineWithText returns line, or if it is blank the nearest line before it
// that is not, or nil if there is none.
func lastLineWithText(line *text.Line) *text.Line {
	for line != nil && wordsEnd(line) == 0 {
		line = line.Prev()
	}
	return line
}

// currentParagraph positions the mark at the start of the current paragraph
func currentParagraph(dot *text.Mark) bool {
	line := lastLineWithText(dot.Line)
	if line == nil {
		return false
	}
	for !startsParagraph(line) {
		line = line.Prev()
	}
	text.MarkCreate(line, firstWord(line), dot)
	return true
}

// nextParagraph positions the mark at the start of the next paragraph, which is
// the one it is on if it is in the indentation of the first line.
func nextParagraph(dot *text.Mark) bool {
	line := dot.Line
	// A line of only Unicode spaces has an end but no first word, so look for the
	// word only if the mark is before the end.
	if startsParagraph(line) && dot.Col < wordsEnd(line) && dot.Col < firstWord(line) {
		dot.Col = firstWord(line)
		return true
	}
	for wordsEnd(line) != 0 {
		line = line.Next()
	}
	for line != nil && wordsEnd(line) == 0 {
		line = line.Next()
	}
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
		line := frame.FirstLine()
		for wordsEnd(line) == 0 {
			line = line.Next()
		}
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
