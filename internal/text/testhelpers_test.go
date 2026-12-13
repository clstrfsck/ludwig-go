package text

import "unicode/utf8"

// maxTestSpace is the space limit the test frames are given, matching the
// editor's default.
const maxTestSpace = 1000000

// emptyTestFrame creates a frame containing a single empty content line plus
// the trailing NULL/sentinel line.
func emptyTestFrame() (*Frame, *Line) {
	return contentFrame("")
}

// contentFrame creates a frame containing a single content line plus the
// trailing NULL/sentinel line.
func contentFrame(content string) (*Frame, *Line) {
	frame, lines := contentLinesFrame([]string{content})
	return frame, lines[0]
}

// contentLinesFrame creates a frame with a single group whose content
// consists of the provided lines, followed by a trailing NULL/sentinel line.
// The group's NrLines field counts only the real content lines; the extra
// sentinel line (with FLink == nil) is added at the end of the linked list
// to match the editor's internal layout.
func contentLinesFrame(lines []string) (*Frame, []*Line) {
	if len(lines) == 0 {
		panic("Must have at least one line")
	}
	frame := &Frame{
		SpaceLeft:   maxTestSpace,
		SpaceLimit:  maxTestSpace,
		ScrWidth:    80,
		MarginLeft:  1,
		MarginRight: MaxStrLen,
	}

	group := &Group{
		Frame:       frame,
		FirstLineNr: 1,
		NrLines:     len(lines),
	}

	var prevLine, firstLine *Line
	contentLines := make([]*Line, len(lines))

	for i, content := range lines {
		line := &Line{
			Group:    group,
			OffsetNr: i,
			Used:     utf8.RuneCountInString(content),
			Str:      NewBlankStr(MaxStrLen),
			Marks:    make([]*Mark, 0),
		}
		contentLines[i] = line
		line.Str.Assign(content)

		if prevLine != nil {
			prevLine.flink = line
			line.blink = prevLine
		} else {
			firstLine = line
		}
		prevLine = line
	}

	nullLine := &Line{
		Group:    group,
		OffsetNr: len(lines),
		blink:    prevLine,
		Marks:    make([]*Mark, 0),
	}
	if prevLine != nil {
		prevLine.flink = nullLine
	}

	group.FirstLine = firstLine
	group.LastLine = nullLine
	frame.FirstGroup = group
	frame.LastGroup = group
	frame.Dot = MarkCreate(firstLine, 1, frame.Dot)

	return frame, contentLines
}
