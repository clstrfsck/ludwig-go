package ludwig

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// maxTerminalCopy is the most text UT sends, in bytes of UTF-8. Terminals
// limit the OSC 52 sequences they accept, many to 64 KiB or a little more,
// and those that cut a sequence short give no sign of it.
const maxTerminalCopy = 64 * 1024

// execUserTerminalCopy sends the text D would delete to the terminal, for
// it to put on the clipboard, and changes nothing in the frame.
func execUserTerminalCopy(s *execState) {
	if terminal.LudwigMode != terminal.LudwigScreen {
		ShowMessage(MsgScreenModeOnly)
		s.returned = true
		return
	}
	dot := s.currentFrame.Dot
	var copied string
	if s.rept == LeadParamMarker {
		copied = textBetween(dot, s.theMark)
	} else {
		from, length, ok := charRange(dot.Col, s.rept, s.count)
		if !ok {
			return
		}
		copied = lineText(dot.Line, from, length)
	}
	switch {
	case copied == "":
		ShowMessage(MsgNothingToCopy)
		return
	case len(copied) > maxTerminalCopy:
		ShowMessage(MsgTooMuchToCopy)
		return
	}
	terminal.SetClipboard(copied)
	lines := strings.Count(copied, "\n") + 1
	chars := utf8.RuneCountInString(copied) - (lines - 1)
	showMessageText(fmt.Sprintf("Sent %d line%s (%d character%s) to the terminal.",
		lines, plural(lines), chars, plural(chars)))
	s.cmdSuccess = true
}

// lineText returns up to length characters of line from column from,
// stopping at the end of its text. A tab is one only if all of it is copied; of
// one that is not, the columns copied are spaces.
func lineText(line *text.Line, from, length int) string {
	length = min(length, line.Used-from+1)
	if length <= 0 {
		return ""
	}
	return line.TextFrom(from, length).StringWithTabs()
}

// textBetween returns the text from whichever of a and b comes first up
// to, but not including, the other, with a newline between lines.
// Columns past the end of a line's text add nothing.
func textBetween(a, b *text.Mark) string {
	a, b = inOrder(a, b)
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
