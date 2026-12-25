// Insert text the user pasted.

package ludwig

import (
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
// would be too long.
func insertPaste(frame *Frame) error {
	lines := terminal.PastedLines(terminal.Pasted())
	if len(lines) == 1 && lines[0] == "" {
		return nil
	}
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
	return nil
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
