package ludwig

import (
	"unicode/utf8"

	"ludwig-go/internal/text"
)

// contentLineInFrame creates a frame containing a single content line plus the
// trailing NULL/sentinel line
func contentLineInFrame(content string) (*Frame, *text.Line) {
	frame, lines := contentLinesInFrame([]string{content})
	return frame, lines[0]
}

// syntaxHighlightFrame highlights every line of frame with h, as drawing
// the whole frame would.
func syntaxHighlightFrame(frame *Frame, h *textMateEngine) {
	frame.Highlighter = h
	frame.highlighted = highlightProgress{}
	syntaxHighlightThrough(frame, frame.LastGroup.LastLine)
}

// contentLinesInFrame creates a frame with a single group whose content
// consists of the provided lines, followed by the end-of-file line (the one
// with no successor). As in a real frame, the group's NrLines counts the
// end-of-file line too.
func contentLinesInFrame(lines []string) (*Frame, []*text.Line) {
	if len(lines) == 0 {
		panic("Must have at least one line")
	}
	frame := ownFrame(&Frame{
		Frame: &text.Frame{
			SpaceLeft:   MaxSpace,
			SpaceLimit:  MaxSpace,
			ScrWidth:    80,
			MarginLeft:  1,
			MarginRight: text.MaxStrLen,
		},
	})

	group := &text.Group{
		Frame:       frame.Frame,
		FirstLineNr: 1,
		NrLines:     len(lines) + 1,
	}

	var chain text.LineChain
	var textLines []*text.Line = make([]*text.Line, len(lines))

	for i, content := range lines {
		line := &text.Line{
			Group:    group,
			OffsetNr: i,
			Used:     utf8.RuneCountInString(content),
			Str:      text.NewBlankStr(text.MaxStrLen),
			Marks:    make([]*text.Mark, 0), // Initialize marks slice
		}

		textLines[i] = line

		// Copy content
		line.Str.Assign(content)

		chain.Append(line)
	}

	// Add NULL line at the end
	nullLine := &text.Line{
		Group:    group,
		OffsetNr: len(lines),
		Marks:    make([]*text.Mark, 0),
	}
	chain.Append(nullLine)

	group.FirstLine = chain.First
	group.LastLine = nullLine
	frame.FirstGroup = group
	frame.LastGroup = group

	// Create dot mark using MarkCreate
	frame.Dot = text.MarkCreate(chain.First, 1, frame.Dot)

	return frame, textLines
}

// createTestTpar returns a trailing parameter holding content.
func createTestTpar(content string) *text.TPar {
	return &text.TPar{
		Str: text.NewStrFrom(content),
		Len: len(content),
		Dlm: text.TpdSmart,
	}
}

// ownFrame points the frame's text part back at the frame, as NewFrame does.
func ownFrame(f *Frame) *Frame {
	f.Owner = f
	return f
}
