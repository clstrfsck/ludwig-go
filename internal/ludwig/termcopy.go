package ludwig

import (
	"strings"

	"ludwig-go/internal/text"
)

// lineText returns up to length characters of line from column from,
// stopping at the end of its text.
func lineText(line *text.Line, from, length int) string {
	length = min(length, line.Used-from+1)
	if length <= 0 {
		return ""
	}
	return line.Str.Slice(from, length)
}

// textBetween returns the text from whichever of a and b comes first up
// to, but not including, the other, with a newline between lines.
// Columns past the end of a line's text add nothing.
func textBetween(a, b *text.Mark) string {
	aNr, bNr := a.Line.Number(), b.Line.Number()
	if aNr > bNr || (aNr == bNr && a.Col > b.Col) {
		a, b = b, a
	}
	if a.Line == b.Line {
		return lineText(a.Line, a.Col, b.Col-a.Col)
	}
	var out strings.Builder
	out.WriteString(lineText(a.Line, a.Col, a.Line.Used))
	for line := range text.LinesBetween(a.Line.Next(), b.Line) {
		out.WriteByte('\n')
		if line == b.Line {
			out.WriteString(lineText(line, 1, b.Col-1))
		} else {
			out.WriteString(lineText(line, 1, line.Used))
		}
	}
	return out.String()
}
