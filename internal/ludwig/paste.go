// Insert text the user pasted.

package ludwig

import (
	"fmt"

	"ludwig-go/internal/files"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// insertPaste inserts the text of the paste that GetKey last returned at
// Dot, as the I command inserts a parameter of several lines: in overtype
// mode too, Dot is left after it, and the Equals mark at its start. Its line
// breaks split the line whatever the N option, and neither wrapping nor
// indenting applies, so the text arrives as it was copied. Tabs become
// spaces, as they do when a file is read. Nothing is inserted if a line
// would be too long. Once inserted, the paste is reported, so that the user
// knows it was taken as a paste, and knows when it stalled, since then what
// followed it was read as keys.
func insertPaste(frame *Frame) error {
	return insertPasted(frame, terminal.Pasted())
}

// insertPasted is insertPaste for any paste.
func insertPasted(frame *Frame, paste terminal.Paste) error {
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
	tpar, err := pasteTpar(lines, frame.Dot.Col)
	if err != nil {
		return err
	}
	if frame.Dot.Line.Next() == nil {
		frame.Dot.Line.RealizeNull()
	}
	if frame.Marks[text.MarkEquals], err = text.InsertTpar(tpar, frame.Dot, frame.Marks[text.MarkEquals]); err != nil {
		return err
	}
	frame.TextModified = true
	frame.Marks[text.MarkModified] = text.MarkCreate(frame.Dot.Line, frame.Dot.Col, frame.Marks[text.MarkModified])

	// A paste that ends with a line break has an empty last line, which is
	// no line of what was copied.
	nrLines := len(lines)
	if nrLines > 1 && lines[nrLines-1] == "" {
		nrLines--
	}
	chars := 0
	for part := tpar; part != nil; part = part.Con {
		chars += part.Len
	}
	// The report waits until the screen shows the paste, since moving the
	// screen while a message is up pauses for RETURN.
	Screen.Fixup(frame)
	reportPaste(paste, nrLines, chars)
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
// their tabs expanded to the tab stops of a file, the first line's counted
// from column col, where it is to be inserted.
func pasteTpar(lines []string, col int) (*text.TPar, error) {
	tabWidth := min(8, max(2, files.TabWidth()))
	var head, tail *text.TPar
	for i, line := range lines {
		start := 1
		if i == 0 {
			start = col
		}
		runes := make([]rune, 0, len(line))
		for _, r := range line {
			if r == '\t' {
				at := start - 1 + len(runes)
				for range tabWidth - at%tabWidth {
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
