package ludwig

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

const commentStyle = 1

// commentStyled sets up highlighting with comments, and nothing else, in a
// style of their own.
func commentStyled(t *testing.T) {
	t.Helper()
	initTestRules(t, []testRule{{"comment", "comment"}})
}

func isComment(line *text.Line) bool {
	if len(line.HlRuns) == 0 {
		return false
	}
	for _, run := range line.HlRuns {
		if run.Style != commentStyle {
			return false
		}
	}
	return true
}

func goLines(n int) []string {
	lines := make([]string, n)
	for i := range lines {
		lines[i] = fmt.Sprintf("x%d := %d", i, i)
	}
	return lines
}

// goScreen shows lines of Go on a fake terminal six rows high, from top.
func goScreen(t *testing.T, lines []string, top int) (*Frame, []*text.Line) {
	t.Helper()
	useFakeTerminal(t, 40, 6)
	frame, textLines := screenFrame(t, 40, 6, lines)
	frame.Highlighter = syntaxDetectFilename("x.go")
	require.NotNil(t, frame.Highlighter)
	frame.Dot = text.MarkCreate(textLines[top], 1, frame.Dot)
	Screen.load(textLines[top])
	return frame, textLines
}

func TestReadingAFileHighlightsNothingUntilItIsShown(t *testing.T) {
	frame := openHighlighted(t, "big.go", goLines(10000))
	assert.Zero(t, frame.highlighted.known, "reading the file should highlight none of it")
	assert.Nil(t, frame.FirstGroup.FirstLine.HlRuns)

	Screen.Fixup(frame)

	assert.NotNil(t, frame.Dot.Line.HlRuns, "the line at Dot should be highlighted")
	assert.LessOrEqual(t, frame.highlighted.known, 2*frame.ScrHeight,
		"no more than the screen and a screenful after it should be highlighted")
}

func TestDrawingHighlightsAScreenfulAhead(t *testing.T) {
	syntaxInitPlain()
	frame, lines := goScreen(t, goLines(100), 0)
	known := frame.highlighted.known
	require.Positive(t, known)
	assert.NotNil(t, lines[known-1].HlRuns)
	assert.Nil(t, lines[known].HlRuns)

	Screen.load(lines[50])

	assert.GreaterOrEqual(t, frame.highlighted.known, 51+frame.ScrHeight)
	for _, line := range lines[:frame.highlighted.known] {
		assert.NotNil(t, line.HlRuns, "the lines above the screen are highlighted first")
	}
}

func TestEditAboveTheScreenRecoloursLinesOnIt(t *testing.T) {
	commentStyled(t)
	frame, lines := goScreen(t, goLines(60), 40)
	known := frame.highlighted.known
	require.False(t, isComment(lines[42]))

	at := text.MarkCreate(lines[10], 1, nil)
	require.True(t, text.Insert(false, 1, text.NewStrFrom("/*"), 2, at))
	syntaxApplyDirty(frame)

	assert.True(t, isComment(lines[42]), "a line on screen should now be in the comment")
	assert.Equal(t, known, frame.highlighted.known, "highlighting should stop at the lines already known")
	assert.Nil(t, lines[known].HlRuns, "lines past those known should be left until they are drawn")
}

func TestInsertedLinesAreAllHighlighted(t *testing.T) {
	syntaxInitPlain()
	frame, lines := contentLinesInFrame([]string{"x := 1", "y := 2", "z := 3"})
	syntaxHighlightFrame(frame, syntaxDetectFilename("x.go"))

	at := text.MarkCreate(lines[1], 1, nil)
	_, err := text.InsertTpar(linesTpar([]string{"a := 3", "b := 4", "c := 5", ""}), at, nil)
	require.NoError(t, err)
	syntaxApplyDirty(frame)

	assert.Equal(t, 6, frame.highlighted.known)
	for line := range text.LinesBetween(frame.FirstGroup.FirstLine, frame.LastGroup.LastLine.Prev()) {
		assert.NotNil(t, line.HlRuns, "%q should be highlighted", line.Str.Slice(1, line.Used))
	}
}

func TestRemovingACommentStartRecoloursTheLinesAfter(t *testing.T) {
	commentStyled(t)
	frame, lines := contentLinesInFrame([]string{"/*", "x := 1", "*/", "y := 2"})
	syntaxHighlightFrame(frame, syntaxDetectFilename("x.go"))
	require.True(t, isComment(lines[1]))

	require.True(t, text.Remove(text.MarkCreate(lines[0], 1, nil), text.MarkCreate(lines[1], 1, nil)))
	syntaxApplyDirty(frame)

	assert.Equal(t, 3, frame.highlighted.known)
	assert.False(t, isComment(frame.FirstGroup.FirstLine), "x := 1 is no longer in a comment")
}

func TestLinesMovedToAFrameWithoutHighlightingLoseTheirColours(t *testing.T) {
	syntaxInitPlain()
	src, srcLines := contentLinesInFrame([]string{"x := 1", "y := 2"})
	syntaxHighlightFrame(src, syntaxDetectFilename("x.go"))
	require.NotNil(t, srcLines[0].HlRuns)
	dst, dstLines := contentLinesInFrame([]string{"plain"})

	text.LinesExtract(srcLines[0], srcLines[0])
	text.LinesInject(srcLines[0], srcLines[0], dstLines[0])

	assert.Same(t, dst.FirstGroup.FirstLine, srcLines[0])
	assert.Nil(t, srcLines[0].HlRuns)
	assert.Nil(t, srcLines[0].HlState)
}

func TestHighlightProgressFollowsLineNumbers(t *testing.T) {
	tests := []struct {
		name   string
		before highlightProgress
		change func(p *highlightProgress)
		want   highlightProgress
	}{
		{
			"lines inserted among the known ones are dirty",
			highlightProgress{known: 20},
			func(p *highlightProgress) { p.inserted(5, 3) },
			highlightProgress{known: 23, dirtyFrom: 5, dirtyThrough: 7, redrawFrom: 5},
		},
		{
			"lines inserted after the known ones are not",
			highlightProgress{known: 20},
			func(p *highlightProgress) { p.inserted(21, 3) },
			highlightProgress{known: 20},
		},
		{
			"insertion moves dirty lines after it on",
			highlightProgress{known: 20, dirtyFrom: 10, dirtyThrough: 12, redrawFrom: 10},
			func(p *highlightProgress) { p.inserted(5, 3) },
			highlightProgress{known: 23, dirtyFrom: 5, dirtyThrough: 15, redrawFrom: 5},
		},
		{
			"removal moves the lines after it back and dirties the next",
			highlightProgress{known: 20},
			func(p *highlightProgress) { p.removed(5, 9) },
			highlightProgress{known: 15, dirtyFrom: 5, dirtyThrough: 5, redrawFrom: 5},
		},
		{
			"removal past the known lines ends them",
			highlightProgress{known: 20},
			func(p *highlightProgress) { p.removed(15, 30) },
			highlightProgress{known: 14},
		},
		{
			"removal past the known lines ends their dirty lines too",
			highlightProgress{known: 20, dirtyFrom: 18, dirtyThrough: 19, redrawFrom: 18},
			func(p *highlightProgress) { p.removed(15, 30) },
			highlightProgress{known: 14},
		},
		{
			"removal of dirty lines leaves the line after them dirty",
			highlightProgress{known: 20, dirtyFrom: 6, dirtyThrough: 8, redrawFrom: 6},
			func(p *highlightProgress) { p.removed(5, 9) },
			highlightProgress{known: 15, dirtyFrom: 5, dirtyThrough: 5, redrawFrom: 5},
		},
		{
			"a dirty line past the known ones is left until it is drawn",
			highlightProgress{known: 20},
			func(p *highlightProgress) { p.markDirty(21, 21) },
			highlightProgress{known: 20},
		},
	}
	for _, tc := range tests {
		p := tc.before
		tc.change(&p)
		assert.Equal(t, tc.want, p, tc.name)
	}
}

// openLargeGo reads a Go file of more than syntaxMaxChars characters into a
// frame big enough to hold it all, with options for FI before its name.
func openLargeGo(t *testing.T, options string) (*Frame, *FileState) {
	t.Helper()
	syntaxInitPlain()
	frame, fs, dir, _ := fileTest(t)
	FileData.Space = 4 * syntaxMaxChars
	frame.SpaceLimit, frame.SpaceLeft = FileData.Space, FileData.Space
	path := filepath.Join(dir, "large.go")
	lines := goLines(syntaxMaxChars / 8)
	writeFile(t, path, strings.Join(lines, "\n")+"\n")
	require.True(t, fs.command(frame, CmdFileInput, LeadParamNone, 0, nil, literalTpar(options+path), true))
	require.Equal(t, len(lines)+1, frame.LastLine().Number(), "the whole file should be read")
	return frame, fs
}

// shownMessages collects the messages shown from now on.
func shownMessages(t *testing.T) *[]string {
	t.Helper()
	var shown []string
	old := showMessageText
	t.Cleanup(func() { showMessageText = old })
	showMessageText = func(m string) { shown = append(shown, m) }
	return &shown
}

func TestAFrameTooLargeIsNotHighlighted(t *testing.T) {
	frame, fs := openLargeGo(t, "")
	shown := shownMessages(t)

	fs.warnOfUnhighlightedFrames()
	fs.warnOfUnhighlightedFrames()

	assert.Nil(t, frame.Highlighter)
	assert.Equal(t, []string{string(MsgTooLargeToHighlight)}, *shown, "the user is told once")
}

func TestALargeFrameIsHighlightedWhenItsLanguageIsGiven(t *testing.T) {
	frame, fs := openLargeGo(t, "-L go ")
	shown := shownMessages(t)

	fs.warnOfUnhighlightedFrames()

	require.NotNil(t, frame.Highlighter)
	assert.Equal(t, "go", frame.Highlighter.language())
	assert.Empty(t, *shown)
}

func TestAnInterruptStopsHighlightingTheFrame(t *testing.T) {
	frame := openHighlighted(t, "big.go", goLines(1000))
	terminal.Interrupt()
	t.Cleanup(terminal.ClearInterrupt)

	syntaxHighlightThrough(frame, frame.LastLine().Prev())

	assert.Nil(t, frame.Highlighter, "the frame should no longer be highlighted")
	assert.Zero(t, frame.highlighted.known)
	assert.Nil(t, frame.FirstLine().HlRuns)
}
