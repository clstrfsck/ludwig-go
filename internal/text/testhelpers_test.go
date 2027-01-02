package text

import (
	"slices"
	"testing"
	"unicode/utf8"
)

// maxTestSpace is the space limit the test frames are given, matching the
// editor's default.
const maxTestSpace = 1000000

// testTabWidth is how far apart the tab stops of the files of new test frames
// are, by default as far as tabbedStr expands tabs to.
var testTabWidth = 4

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
		TabWidth:    testTabWidth,
	}
	eop := frame.CreateEOP()
	frame.SpaceLeft = maxTestSpace
	for _, line := range lines {
		frame.SpaceLeft += line.Len()
	}
	frame.SpaceLimit = frame.SpaceLeft
	LinesInject(lines, eop)
	return frame
}

// marksOn returns a function that puts a new mark on a line of frame.
func marksOn(frame *Frame) func(line, col int) *Mark {
	return func(line, col int) *Mark { return MarkCreate(frame.LineFromNumber(line), col, nil) }
}

// tparOf returns a trailing parameter of lines.
func tparOf(lines ...string) *TPar {
	var tpar *TPar
	for _, line := range slices.Backward(lines) {
		str := NewStrFrom(line)
		tpar = &TPar{Dlm: TpdLit, Str: str, Len: str.Len(), Con: tpar}
	}
	return tpar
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
			Used: utf8.RuneCountInString(content),
			Str:  *NewBlankStr(MaxStrLen),
		}
		line.Str.Assign(content)
		contentLines[i] = line
	}
	frame := newTestFrame(contentLines)
	frame.Dot = MarkCreate(contentLines[0], 1, frame.Dot)
	return frame, contentLines
}

// interruptAll makes the text operations find that the user has interrupted them
// whenever they look.
func interruptAll(t *testing.T) {
	t.Helper()
	interrupted := Interrupted
	t.Cleanup(func() { Interrupted = interrupted })
	Interrupted = func() bool { return true }
}
