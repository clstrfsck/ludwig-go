package ludwig

import "ludwig-go/internal/text"

// contentLineInFrame creates a frame containing a single content line plus the
// trailing NULL/sentinel line
func contentLineInFrame(content string) (*Frame, *text.Line) {
	frame, lines := contentLinesInFrame([]string{content})
	return frame, lines[0]
}

// contentLinesInFrame creates a frame with a single group whose content
// consists of the provided lines, followed by a trailing NULL/sentinel
// line. The group's NrLines field counts only the real content lines
// (len(lines)); the extra sentinel line (with FLink == nil) is added at
// the end of the linked list to match the editor's internal layout.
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
		NrLines:     len(lines),
	}

	var prevLine *text.Line
	var firstLine *text.Line
	var textLines []*text.Line = make([]*text.Line, len(lines))

	for i, content := range lines {
		line := &text.Line{
			Group:    group,
			OffsetNr: i,
			Used:     len(content),
			Str:      text.NewBlankStr(text.MaxStrLen),
			Marks:    make([]*text.Mark, 0), // Initialize marks slice
		}

		textLines[i] = line

		// Copy content
		line.Str.Assign(content)

		if prevLine != nil {
			prevLine.FLink = line
			line.BLink = prevLine
		} else {
			firstLine = line
		}
		prevLine = line
	}

	// Add NULL line at the end
	nullLine := &text.Line{
		Group:    group,
		OffsetNr: len(lines),
		BLink:    prevLine,
		Marks:    make([]*text.Mark, 0),
	}
	if prevLine != nil {
		prevLine.FLink = nullLine
	}

	group.FirstLine = firstLine
	group.LastLine = nullLine
	frame.FirstGroup = group
	frame.LastGroup = group

	// Create dot mark using MarkCreate
	frame.Dot = text.MarkCreate(firstLine, 1, frame.Dot)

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
