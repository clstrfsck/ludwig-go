// Insert text the user pasted.

package ludwig

import (
	"fmt"
	"unicode/utf8"

	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// insertPaste inserts the text of paste at Dot, as the I command inserts a
// parameter of several lines: in overtype mode too, Dot is left after it, and
// the Equals mark at its start. Its line breaks split the line whatever the N
// option, and neither wrapping nor indenting applies, so the text arrives as it
// was copied, tabs and all. Nothing is inserted if a line would be too long.
// Once inserted, the paste is reported, so that the user knows it was taken as
// a paste, and knows when it stalled, since then what followed it was read as
// keys.
func insertPaste(frame *Frame, paste terminal.Paste) error {
	if err := checkEditable(frame); err != nil {
		return err
	}
	if paste.Text == "" {
		if paste.Stalled {
			reportPaste(paste, 0, 0)
		}
		return nil
	}
	lines := terminal.PastedLines(paste.Text)
	tpar, err := pasteTpar(lines, frame.Dot.Col, frame.FileTabWidth())
	if err != nil {
		return err
	}
	if frame.Dot.Line.Next() == nil {
		frame.Dot.Line.RealizeNull()
	}
	padding := text.PaddingAt(frame.Dot)
	if frame.Marks[text.MarkEquals], err = text.InsertTpar(tpar, frame.Dot, frame.Marks[text.MarkEquals]); err != nil {
		return err
	}
	padding.Indent(frame.Marks[text.MarkEquals].Line)
	frame.TextModified = true
	frame.Marks[text.MarkModified] = text.MarkCreate(frame.Dot.Line, frame.Dot.Col, frame.Marks[text.MarkModified])

	// A paste that ends with a line break has an empty last line, which is
	// no line of what was copied.
	nrLines := len(lines)
	if nrLines > 1 && lines[nrLines-1] == "" {
		nrLines--
	}
	chars := 0
	for _, line := range lines {
		chars += utf8.RuneCountInString(line)
	}
	text.FitTabs()
	// The report waits until the screen shows the paste, since moving the
	// screen while a message is up pauses for RETURN.
	Screen.Fixup(frame)
	reportPaste(paste, nrLines, chars)
	return nil
}

// checkPasteFits returns the error for a paste of pasted in place of the text
// from first to last if it would make a line too long.
func checkPasteFits(pasted string, first, last *text.Mark) error {
	part, err := pasteTpar(terminal.PastedLines(pasted), first.Col, first.Line.Frame().FileTabWidth())
	if err != nil {
		return err
	}
	before := first.Col - 1
	if part.Con != nil {
		// InsertTpar keeps a column free after the first of several lines.
		if first.Col+part.Len > text.MaxStrLen {
			return text.MsgNoRoomOnLine
		}
		// What follows the selection goes after the paste's last line.
		before = 0
	}
	for part.Con != nil {
		part = part.Con
	}
	if after := max(last.Line.Used-last.Col+1, 0); before+part.Len+after > text.MaxStrLen {
		return text.MsgNoRoomOnLine
	}
	return nil
}

func reportPaste(paste terminal.Paste, lines, chars int) {
	format := "Pasted %d line%s (%d character%s)."
	if paste.Stalled {
		format = "Paste stalled after %d line%s (%d character%s)."
	}
	showMessageText(fmt.Sprintf(format, lines, plural(lines), chars, plural(chars)))
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

// pasteTpar returns lines as a trailing parameter of one part a line, with
// their tabs reaching to tab stops tabWidth columns apart, the first line's counted from
// column col, where it is to be inserted.
func pasteTpar(lines []string, col, tabWidth int) (*text.TPar, error) {
	type tab struct{ col, width int }
	var head, tail *text.TPar
	for i, line := range lines {
		start := 1
		if i == 0 {
			start = col
		}
		runes := make([]rune, 0, len(line))
		var tabs []tab
		for _, r := range line {
			if r == '\t' {
				width := tabWidth - (start-1+len(runes))%tabWidth
				tabs = append(tabs, tab{len(runes) + 1, width})
				for range width {
					runes = append(runes, ' ')
				}
				continue
			}
			runes = append(runes, r)
		}
		if start+len(runes)-1 > text.MaxStrLen {
			return nil, text.MsgNoRoomOnLine
		}
		str := text.NewStrFrom(string(runes))
		for _, t := range tabs {
			str.SetTab(t.col, t.width)
		}
		part := &text.TPar{Dlm: text.TpdLit, Len: str.Len(), Str: str}
		if head == nil {
			head = part
		} else {
			tail.Con = part
		}
		tail = part
	}
	return head, nil
}
