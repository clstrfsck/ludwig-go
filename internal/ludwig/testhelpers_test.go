package ludwig

import "ludwig-go/internal/text"

// emptyTestLineInFrame creates a test line within a frame with a group
func emptyTestLineInFrame() (*Frame, *Line) {
	return contentLineInFrame("")
}

// contentLineInFrame creates a frame containing a single content line plus the
// trailing NULL/sentinel line
func contentLineInFrame(content string) (*Frame, *Line) {
	frame, lines := contentLinesInFrame([]string{content})
	return frame, lines[0]
}

// contentLinesInFrame creates a frame with a single group whose content
// consists of the provided lines, followed by a trailing NULL/sentinel
// line. The group's NrLines field counts only the real content lines
// (len(lines)); the extra sentinel line (with FLink == nil) is added at
// the end of the linked list to match the editor's internal layout.
func contentLinesInFrame(lines []string) (*Frame, []*Line) {
	if len(lines) == 0 {
		panic("Must have at least one line")
	}
	frame := ownFrame(&Frame{
		TextFrame: &TextFrame{
			SpaceLeft:   MaxSpace,
			SpaceLimit:  MaxSpace,
			ScrWidth:    80,
			MarginLeft:  1,
			MarginRight: text.MaxStrLen,
		},
	})

	group := &Group{
		Frame:       frame.TextFrame,
		FirstLineNr: 1,
		NrLines:     len(lines),
	}

	var prevLine *Line
	var firstLine *Line
	var textLines []*Line = make([]*Line, len(lines))

	for i, content := range lines {
		line := &Line{
			Group:    group,
			OffsetNr: i,
			Used:     len(content),
			Str:      text.NewBlankStr(text.MaxStrLen),
			Marks:    make([]*Mark, 0), // Initialize marks slice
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
	nullLine := &Line{
		Group:    group,
		OffsetNr: len(lines),
		BLink:    prevLine,
		Marks:    make([]*Mark, 0),
	}
	if prevLine != nil {
		prevLine.FLink = nullLine
	}

	group.FirstLine = firstLine
	group.LastLine = nullLine
	frame.FirstGroup = group
	frame.LastGroup = group

	// Create dot mark using MarkCreate
	frame.Dot = MarkCreate(firstLine, 1, frame.Dot)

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
