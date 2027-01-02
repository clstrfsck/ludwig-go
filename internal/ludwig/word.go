// Word Processing Commands in Ludwig.

package ludwig

import (
	"unicode"

	"ludwig-go/internal/text"
)

// wordsEnd returns the column of the last character on line that is not white
// space, or 0 if there is none.
func wordsEnd(line *text.Line) int {
	for col := line.TextEnd(); col > 0; col-- {
		if !unicode.IsSpace(line.Str.Get(col)) {
			return col
		}
	}
	return 0
}

// isBlankLine reports whether line separates paragraphs, as one with only white
// space does.
func isBlankLine(line *text.Line) bool {
	return wordsEnd(line) == 0
}

func startsParagraph(line *text.Line) bool {
	return line.Prev() == nil || isBlankLine(line.Prev())
}

func endsParagraph(line *text.Line) bool {
	return line.Next() == nil || isBlankLine(line.Next())
}

func firstLineOfParagraph(line *text.Line) *text.Line {
	for !startsParagraph(line) {
		line = line.Prev()
	}
	return line
}

// firstLineWithText returns line, or if it is blank the nearest line after it
// that is not, or nil if there is none.
func firstLineWithText(line *text.Line) *text.Line {
	for line != nil && isBlankLine(line) {
		line = line.Next()
	}
	return line
}

// lastLineWithText returns line, or if it is blank the nearest line before it
// that is not, or nil if there is none.
func lastLineWithText(line *text.Line) *text.Line {
	for line != nil && isBlankLine(line) {
		line = line.Prev()
	}
	return line
}

// wordFrom returns the first column of line, from col on, that is not white
// space. There must be one.
func wordFrom(line *text.Line, col int) int {
	for unicode.IsSpace(line.Str.Get(col)) {
		col++
	}
	return col
}

func firstWord(line *text.Line) int {
	return wordFrom(line, 1)
}

// wordAfter returns the place of the first word that starts after the one at
// column col of line, or after the white space there. The line is nil if there
// is none.
func wordAfter(line *text.Line, col int) (*text.Line, int) {
	end := wordsEnd(line)
	for col <= end && !unicode.IsSpace(line.Str.Get(col)) {
		col++
	}
	if col > end {
		line, col = firstLineWithText(line.Next()), 1
		if line == nil {
			return nil, 0
		}
	}
	return line, wordFrom(line, col)
}

// wordAtOrBefore returns the place of the start of the word at column col of
// line, or if there is none there, of the last word before. The line is nil if
// there is none.
func wordAtOrBefore(line *text.Line, col int) (*text.Line, int) {
	col = min(col, wordsEnd(line))
	for col > 0 && unicode.IsSpace(line.Str.Get(col)) {
		col--
	}
	if col == 0 {
		line = lastLineWithText(line.Prev())
		if line == nil {
			return nil, 0
		}
		col = wordsEnd(line)
	}
	for col > 1 && !unicode.IsSpace(line.Str.Get(col-1)) {
		col--
	}
	return line, col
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
// of its paragraph, which keeps its indentation.
func indentToFill(frame *Frame, line *text.Line) bool {
	if startsParagraph(line) {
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
	if end == frame.MarginLeft || end < firstWord(line) {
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
		width := frame.MarginRight - line.TextEnd() - 1
		next := line.Next()
		if width <= 0 || isBlankLine(next) {
			return joined, nil
		}
		start := wordsStart(next)
		if end := endOfWordsThatFit(next, start, width); end > start {
			if err := moveWordsUp(frame, line, start, end); err != nil {
				return joined, err
			}
		}
		if !isBlankLine(next) {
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
// start of line that fit in width columns, or start if none do. White space after
// the last word goes with it, whether or not that fits.
func endOfWordsThatFit(line *text.Line, start, width int) int {
	fit := start
	last := wordsEnd(line)
	for col := start; col <= last; {
		col = skipBlanks(line, col)
		for col <= last && line.Str.Get(col) != ' ' {
			col++
		}
		if col-start > width {
			break
		}
		fit = col
	}
	if fit > last {
		return line.TextEnd() + 1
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
	frame.Dot = text.MarkCreate(line, line.TextEnd()+2, frame.Dot)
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
// stay laid out and Dot stays on it. The frame is marked as modified if any line
// was changed, even by a layOut that then failed.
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
	defer frame.ModifiedAtDotSince(frame.Edits())
	for count > 0 && !isBlankLine(frame.Dot.Line) {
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
	}
	if count > 0 && !toParagraphEnd {
		return text.ErrQuiet
	}
	return nil
}

func hasLinesToLayOut(line *text.Line, count int) bool {
	for ; count > 0; count-- {
		if isBlankLine(line) || line.Next() == nil {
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
		if endsParagraph(line) {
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
		for col := wordsStart(line); col < line.TextEnd(); col++ {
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
	line, col := frame.Dot.Line, frame.Dot.Col
	switch rept {
	case LeadParamNone, LeadParamPlus, LeadParamPInt:
		if count == 0 {
			line, col = wordAtOrBefore(line, col)
		}
		for ; count > 0 && line != nil; count-- {
			line, col = wordAfter(line, col)
		}

	case LeadParamMinus, LeadParamNInt:
		line, col = wordAtOrBefore(line, col)
		for ; count < 0 && line != nil; count++ {
			line, col = wordAtOrBefore(line, col-1)
		}

	case LeadParamPIndef:
		line, col = startOfNextParagraph(frame, line)

	case LeadParamNIndef:
		line, col = startOfParagraph(frame, line)

	default:
		return MsgSyntaxError
	}
	if line == nil {
		return text.ErrQuiet
	}
	frame.Dot = text.MarkCreate(line, col, frame.Dot)
	return nil
}

// startOfNextParagraph returns the place of the first word of the paragraph
// after the one line is in, or the start of the null line if there is none.
func startOfNextParagraph(frame *Frame, line *text.Line) (*text.Line, int) {
	for !isBlankLine(line) {
		line = line.Next()
	}
	next := firstLineWithText(line)
	if next == nil {
		return frame.LastLine(), 1
	}
	return next, firstWord(next)
}

// startOfParagraph returns the place of the first word of the paragraph line is
// in, or of the one before if line is blank, or of the first in the frame if
// there is none before. The line is nil if the frame has no paragraphs.
func startOfParagraph(frame *Frame, line *text.Line) (*text.Line, int) {
	start := lastLineWithText(line)
	if start == nil {
		start = firstLineWithText(frame.FirstLine())
	}
	if start == nil {
		return nil, 0
	}
	start = firstLineOfParagraph(start)
	return start, firstWord(start)
}

// wordDeleteWord deletes the words that wordAdvanceWord goes over.
func wordDeleteWord(frame, oops *Frame, rept LeadParam, count int) error {
	if rept == LeadParamMarker {
		return MsgSyntaxError
	}
	return deleteWords(frame, oops, rept, count, func(rept LeadParam, count int) error {
		return wordAdvanceWord(frame, rept, count)
	})
}
