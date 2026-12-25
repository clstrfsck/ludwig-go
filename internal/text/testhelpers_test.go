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

// newTestFrame returns a frame holding lines, linked in order, followed by
// its end-of-page line, built as the editor builds one. It has maxTestSpace
// left once the lines are in.
func newTestFrame(lines []*Line) *Frame {
	frame := &Frame{
		ScrWidth:    80,
		MarginLeft:  1,
		MarginRight: MaxStrLen,
	}
	eop := frame.CreateEOP()
	frame.SpaceLeft = maxTestSpace
	for _, line := range lines {
		frame.SpaceLeft += line.Len()
	}
	frame.SpaceLimit = frame.SpaceLeft
	if len(lines) > 0 {
		var chain LineChain
		for _, line := range lines {
			chain.Append(line)
		}
		LinesInject(chain.First, chain.Last, eop)
	}
	return frame
}

// contentLinesFrame creates a frame whose content consists of the provided
// lines, followed by the end-of-page line.
func contentLinesFrame(lines []string) (*Frame, []*Line) {
	if len(lines) == 0 {
		panic("Must have at least one line")
	}
	contentLines := make([]*Line, len(lines))
	for i, content := range lines {
		line := &Line{
			Used:  utf8.RuneCountInString(content),
			Str:   NewBlankStr(MaxStrLen),
			Marks: make([]*Mark, 0),
		}
		line.Str.Assign(content)
		contentLines[i] = line
	}
	frame := newTestFrame(contentLines)
	frame.Dot = MarkCreate(contentLines[0], 1, frame.Dot)
	return frame, contentLines
}

// groupsFrame builds a frame whose groups hold the given numbers of lines,
// with no text, followed by a group holding only the end-of-page line, for
// tests that need groups laid out other than as LinesInject fills them. It
// returns the groups, the end-of-page group last.
func groupsFrame(sizes ...int) (*Frame, []*lineGroup) {
	frame := &Frame{
		SpaceLeft:   maxTestSpace,
		SpaceLimit:  maxTestSpace,
		ScrWidth:    80,
		MarginLeft:  1,
		MarginRight: MaxStrLen,
	}
	var groups []*lineGroup
	var chain LineChain
	lineNr := 1
	for _, size := range sizes {
		group := &lineGroup{frame: frame, nrLines: size}
		for offset := range size {
			line := &Line{group: group, offsetNr: offset}
			chain.Append(line)
			if offset == 0 {
				group.firstLine = line
			}
			group.lastLine = line
		}
		lineNr += size
		groups = append(groups, group)
	}
	eop := lineEOPCreate(frame)
	chain.Append(eop.firstLine)
	groups = append(groups, eop)
	for i := 1; i < len(groups); i++ {
		linkGroups(groups[i-1], groups[i])
	}
	frame.firstGroup, frame.lastGroup = groups[0], eop
	frame.buildIndex()
	return frame, groups
}

// linkGroups links two groups together
func linkGroups(first, second *lineGroup) {
	if first != nil {
		first.flink = second
	}
	if second != nil {
		second.blink = first
	}
}
