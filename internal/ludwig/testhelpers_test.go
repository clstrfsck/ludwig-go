package ludwig

import (
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ludwig-go/internal/text"
)

// contentLineInFrame creates a frame containing a single content line plus the
// trailing NULL/sentinel line
func contentLineInFrame(content string) (*Frame, *text.Line) {
	frame, lines := contentLinesInFrame([]string{content})
	return frame, lines[0]
}

// syntaxDetectFilename returns a highlighter for a file of the given name
// whose contents are not known.
func syntaxDetectFilename(filename string) *textMateEngine {
	return syntaxDetect(filename, nil)
}

func (e *textMateEngine) language() string {
	return e.fileType
}

// syntaxHighlightFrame highlights every line of frame with h, as drawing
// the whole frame would.
func syntaxHighlightFrame(frame *Frame, h *textMateEngine) {
	frame.Highlighter = h
	frame.highlighted = highlightProgress{}
	syntaxHighlightThrough(frame, frame.LastLine())
}

// newTestFrame returns a frame holding lines, linked in order, followed by
// its end-of-page line, built as the editor builds one.
func newTestFrame(lines []*text.Line) *Frame {
	frame := ownFrame(&Frame{
		Frame: &text.Frame{
			SpaceLeft:   MaxSpace,
			SpaceLimit:  MaxSpace,
			ScrWidth:    80,
			MarginLeft:  1,
			MarginRight: text.MaxStrLen,
		},
	})
	eop := frame.CreateEOP()
	text.LinesInject(lines, eop)
	return frame
}

// contentLinesInFrame creates a frame whose content consists of the
// provided lines, followed by the end-of-file line.
func contentLinesInFrame(lines []string) (*Frame, []*text.Line) {
	if len(lines) == 0 {
		panic("Must have at least one line")
	}
	textLines := make([]*text.Line, len(lines))
	for i, content := range lines {
		line := &text.Line{
			Used: utf8.RuneCountInString(content),
			Str:  *text.NewBlankStr(text.MaxStrLen),
		}
		line.Str.Assign(content)
		textLines[i] = line
	}
	frame := newTestFrame(textLines)
	frame.Dot = text.MarkCreate(textLines[0], 1, frame.Dot)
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

// insertWithTabs inserts str at dot, with a tab for each ^ in it.
func insertWithTabs(t *testing.T, dot *text.Mark, str string) {
	t.Helper()
	for _, ch := range str {
		if ch == '^' {
			require.True(t, text.InsertTabs(1, dot))
		} else {
			require.True(t, text.Insert(true, 1, text.NewStrFrom(string(ch)), 1, dot))
		}
	}
}

// fillLinesWithTabs puts lines into the empty lines of frame, with a tab for each ^.
func fillLinesWithTabs(t *testing.T, frame *Frame, lines []string) {
	t.Helper()
	for i, line := range lines {
		mark := text.MarkCreate(frame.LineFromNumber(i+1), 1, nil)
		insertWithTabs(t, mark, line)
		text.MarkDestroy(mark)
	}
}

// setupTestFrame creates a frame of lineCount empty lines, with Dot at the start
// of the first.
func setupTestFrame(lineCount int) (*Frame, []*text.Line) {
	return contentLinesInFrame(make([]string, lineCount))
}

func setLineContent(line *text.Line, content string) {
	line.Str.Assign(content)
	line.Used = utf8.RuneCountInString(content)
	line.Str.FillN(' ', line.Len()-line.Used, line.Used+1)
}

func getLineContent(line *text.Line) string {
	if line == nil {
		return ""
	}
	return line.Str.Slice(1, line.Used)
}

func keepKeyboardMode(t testing.TB) {
	t.Helper()
	oldEditMode, oldPreviousMode := editMode, previousMode
	t.Cleanup(func() { editMode, previousMode = oldEditMode, oldPreviousMode })
}

func assertMarkAt(t *testing.T, mark *text.Mark, line *text.Line, col int) {
	t.Helper()
	require.NotNil(t, mark)
	assert.Same(t, line, mark.Line)
	assert.Equal(t, col, mark.Col)
}
