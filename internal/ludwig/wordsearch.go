// Searches for words and paragraphs, for the commands of both command sets.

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

// paragraphAtOrBefore returns the first line of the paragraph line is in, or if
// line is blank, of the one before. It is nil if there is none.
func paragraphAtOrBefore(line *text.Line) *text.Line {
	line = lastLineWithText(line)
	if line == nil {
		return nil
	}
	return firstLineOfParagraph(line)
}

// paragraphAfter returns the first line of the paragraph after the one line is
// in, or after line if it is blank. It is nil if there is none.
func paragraphAfter(line *text.Line) *text.Line {
	for !isBlankLine(line) {
		line = line.Next()
	}
	return firstLineWithText(line)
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
