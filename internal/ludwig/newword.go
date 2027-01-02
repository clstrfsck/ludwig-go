// Word Processing Commands for the new Ludwig command set.

package ludwig

import "ludwig-go/internal/text"

// isPastParagraph reports whether column col of line is in no paragraph: on a blank
// line, or beyond where >AW goes to on the last line of one.
func isPastParagraph(line *text.Line, col int) bool {
	return isBlankLine(line) || col > wordsEnd(line)+2 && endsParagraph(line)
}

// currentWord returns the place of the word at column col of line, or if there is
// none there, of the last word before it in the same paragraph. The line is nil if
// there is none.
func currentWord(line *text.Line, col int) (*text.Line, int) {
	if isPastParagraph(line, col) {
		return nil, 0
	}
	return previousWord(line, col+1)
}

// nextWord returns the place of the first word after column col of line, and after
// any word there, in the same paragraph. The line is nil if there is none.
func nextWord(line *text.Line, col int) (*text.Line, int) {
	if isBlankLine(line) {
		return nil, 0
	}
	next, nextCol := wordAfter(line, col)
	if next != line && endsParagraph(line) {
		return nil, 0
	}
	return next, nextCol
}

// previousWord returns the place of the last word to start before column col of
// line, in the same paragraph. The line is nil if there is none.
func previousWord(line *text.Line, col int) (*text.Line, int) {
	previous, previousCol := wordAtOrBefore(line, col-1)
	if previous != line && startsParagraph(line) {
		return nil, 0
	}
	return previous, previousCol
}

// advanceFrom returns the place that an advance starts from, with its leading
// parameter and count. Going to a mark, or with a count of 0, is to go to the start
// of what is there, which is where a negative count starts from.
func advanceFrom(
	dot, mark *text.Mark, rept LeadParam, count int,
) (line *text.Line, col int, fromRept LeadParam, fromCount int) {
	switch {
	case rept == LeadParamMarker:
		return mark.Line, mark.Col, LeadParamNInt, 0
	case rept == LeadParamPInt && count == 0:
		return dot.Line, dot.Col, LeadParamNInt, 0
	default:
		return dot.Line, dot.Col, rept, count
	}
}

// newwordAdvanceWord advances cursor by word count
func newwordAdvanceWord(frame *Frame, rept LeadParam, count int, mark *text.Mark) error {
	line, col, rept, count := advanceFrom(frame.Dot, mark, rept, count)
	switch rept {
	case LeadParamNone, LeadParamPlus, LeadParamPInt:
		for ; count > 0 && line != nil; count-- {
			line, col = nextWord(line, col)
		}

	case LeadParamMinus, LeadParamNInt:
		line, col = currentWord(line, col)
		for ; count < 0 && line != nil; count++ {
			line, col = previousWord(line, col)
		}

	case LeadParamPIndef:
		if isPastParagraph(line, col) {
			return text.ErrQuiet
		}
		for !endsParagraph(line) {
			line = line.Next()
		}
		col = min(wordsEnd(line)+2, text.MaxStrLenP)

	case LeadParamNIndef:
		line, _ = currentWord(line, col)
		if line == nil {
			return text.ErrQuiet
		}
		line = firstLineOfParagraph(line)
		col = firstWord(line)

	default:
		return text.ErrQuiet
	}
	if line == nil {
		return text.ErrQuiet
	}
	frame.Dot = text.MarkCreate(line, col, frame.Dot)
	return nil
}

// newwordDeleteWord deletes the words that newwordAdvanceWord goes over.
func newwordDeleteWord(frame, oops *Frame, rept LeadParam, count int, mark *text.Mark) error {
	return deleteWords(frame, oops, rept, count, func(rept LeadParam, count int) error {
		return newwordAdvanceWord(frame, rept, count, mark)
	})
}

// nextParagraph returns the place of the first word of the next paragraph, which is
// the one that line is in if column col is in the indentation of its first line.
// The line is nil if there is none.
func nextParagraph(line *text.Line, col int) (*text.Line, int) {
	if isBlankLine(line) || !startsParagraph(line) || col >= firstWord(line) {
		line = paragraphAfter(line)
	}
	if line == nil {
		return nil, 0
	}
	return line, firstWord(line)
}

// newwordAdvanceParagraph advances cursor by paragraph count
func newwordAdvanceParagraph(frame *Frame, rept LeadParam, count int, mark *text.Mark) error {
	line, col, rept, count := advanceFrom(frame.Dot, mark, rept, count)
	switch rept {
	case LeadParamNone, LeadParamPlus, LeadParamPInt:
		for ; count > 0 && line != nil; count-- {
			line, col = nextParagraph(line, col)
		}
		if line == nil {
			return text.ErrQuiet
		}

	case LeadParamMinus, LeadParamNInt:
		line = paragraphAtOrBefore(line)
		for ; count < 0 && line != nil; count++ {
			line = paragraphAtOrBefore(line.Prev())
		}
		if line == nil {
			return text.ErrQuiet
		}
		col = firstWord(line)

	case LeadParamPIndef:
		line, col = frame.LastLine(), frame.MarginLeft

	case LeadParamNIndef:
		if lastLineWithText(line) == nil {
			return text.ErrQuiet
		}
		line = firstLineWithText(frame.FirstLine())
		col = firstWord(line)

	default:
		return text.ErrQuiet
	}
	frame.Dot = text.MarkCreate(line, col, frame.Dot)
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
