package ludwig

import (
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/highlight"
	"ludwig-go/internal/text"
)

// searchScreen shows lines on a fake terminal 20 by 6, with target as the
// frame's last G target, a plain one.
func searchScreen(t *testing.T, lines []string, target string) (*Frame, []*text.Line, *fakeTerminal) {
	t.Helper()
	ft := useFakeTerminal(t, 20, 6)
	frame, textLines := screenFrame(t, 20, 6, lines)
	frame.GetTpar = text.TPar{Dlm: '/', Len: utf8.RuneCountInString(target), Str: text.NewStrFrom(target)}
	Screen.Fixup(frame)
	return frame, textLines, ft
}

func TestShownMatchesAreMarked(t *testing.T) {
	withoutTheme(t)
	frame, _, ft := searchScreen(t, []string{"ab x ab", "cab", "none"}, "ab")
	require.Empty(t, markedCells(ft))

	Screen.showSearch(frame, lastTarget(frame))

	assert.ElementsMatch(t, [][2]int{{1, 1}, {2, 1}, {6, 1}, {7, 1}, {2, 2}, {3, 2}}, markedCells(ft))
	assert.Equal(t, []string{"ab x ab", "cab", "none"}, ft.Rows()[:3], "the text is drawn as it was")
}

func TestHiddenMatchesAreUnmarked(t *testing.T) {
	withoutTheme(t)
	frame, _, ft := searchScreen(t, []string{"ab", "x", "ab"}, "ab")
	Screen.showSearch(frame, lastTarget(frame))
	require.NotEmpty(t, markedCells(ft))

	Screen.hideSearch()

	assert.Empty(t, markedCells(ft))
	assert.Nil(t, Screen.searchFrame)
}

func TestMatchesSurviveARedraw(t *testing.T) {
	withoutTheme(t)
	frame, lines, ft := searchScreen(t, []string{"x", "ab"}, "ab")
	Screen.showSearch(frame, lastTarget(frame))

	ft.marked = nil
	Screen.drawLine(lines[1])

	assert.ElementsMatch(t, [][2]int{{1, 2}, {2, 2}}, markedCells(ft))
}

func TestANewTargetReplacesTheShownOne(t *testing.T) {
	withoutTheme(t)
	frame, _, ft := searchScreen(t, []string{"ab cd"}, "ab")
	Screen.showSearch(frame, lastTarget(frame))

	frame.GetTpar = text.TPar{Dlm: '/', Len: 2, Str: text.NewStrFrom("cd")}
	Screen.showSearch(frame, lastTarget(frame))

	assert.ElementsMatch(t, [][2]int{{4, 1}, {5, 1}}, markedCells(ft))
}

func TestLinesDrawnLaterAreMarkedAndUnmarked(t *testing.T) {
	withoutTheme(t)
	frame, lines, ft := searchScreen(t, []string{"x", "x", "x", "x", "x", "x", "x", "x", "ab"}, "ab")
	Screen.showSearch(frame, lastTarget(frame))
	require.Empty(t, markedCells(ft), "the match is off the screen")

	frame.Dot = text.MarkCreate(lines[8], 1, frame.Dot)
	Screen.Fixup(frame)
	row := lines[8].ScrRowNr()
	require.NotZero(t, row)
	assert.ElementsMatch(t, [][2]int{{1, row}, {2, row}}, markedCells(ft), "drawn when it comes into view")

	Screen.hideSearch()
	assert.Empty(t, markedCells(ft))
}

func TestScrollingThroughMatchesLeavesNoneMarked(t *testing.T) {
	withoutTheme(t)
	lines := make([]string, 100)
	for i := range lines {
		lines[i] = "x ab"
	}
	frame, textLines, ft := searchScreen(t, lines, "ab")
	Screen.showSearch(frame, lastTarget(frame))
	for _, nr := range []int{30, 60, 99, 10} {
		frame.Dot = text.MarkCreate(textLines[nr], 1, frame.Dot)
		Screen.Fixup(frame)
		require.NotEmpty(t, markedCells(ft), "the lines in view at line %d are marked", nr)
	}

	Screen.hideSearch()

	assert.Empty(t, markedCells(ft))
}

func TestOnlyTheColumnsInViewAreMarked(t *testing.T) {
	withoutTheme(t)
	frame, lines, ft := searchScreen(t, []string{"abcdefghijklmnopqrstuvwxyz"}, "cdef")
	frame.Dot = text.MarkCreate(lines[0], 10, frame.Dot)
	Screen.Fixup(frame)
	frame.ScrOffset = 3
	Screen.redraw()
	Screen.showSearch(frame, lastTarget(frame))

	assert.ElementsMatch(t, [][2]int{{1, 1}, {2, 1}, {3, 1}}, markedCells(ft), "d to f, as c is off the left")

	frame.GetTpar = text.TPar{Dlm: '/', Len: 4, Str: text.NewStrFrom("vwxy")}
	Screen.showSearch(frame, lastTarget(frame))
	assert.ElementsMatch(t, [][2]int{{19, 1}, {20, 1}}, markedCells(ft), "v and w, as x is off the right")
}

func TestMatchesAreMarkedRightOfTheGutter(t *testing.T) {
	withoutTheme(t)
	ft := useFakeTerminal(t, 20, 6)
	frame, _ := screenFrame(t, 20, 6, []string{"x ab"})
	frame.Options.Set(text.OptLineNumbers)
	frame.GetTpar = text.TPar{Dlm: '/', Len: 2, Str: text.NewStrFrom("ab")}
	Screen.Fixup(frame)
	Screen.showSearch(frame, lastTarget(frame))

	gutter := gutterWidth(frame)
	assert.ElementsMatch(t, [][2]int{{gutter + 3, 1}, {gutter + 4, 1}}, markedCellsRightOf(ft, gutter))
}

func TestAMatchKeepsTheMarksOnItsLastCharacter(t *testing.T) {
	withoutTheme(t)
	frame, _, ft := searchScreen(t, []string{"xe\u0301y"}, "xe")
	Screen.showSearch(frame, lastTarget(frame))

	assert.Equal(t, "xe\u0301y", ft.Row(1))
	assert.ElementsMatch(t, [][2]int{{1, 1}, {2, 1}}, markedCells(ft))
}

func TestAnotherFramesSearchIsNotShown(t *testing.T) {
	withoutTheme(t)
	frame, _, ft := searchScreen(t, []string{"ab"}, "ab")
	other, _ := contentLinesInFrame([]string{"ab"})
	other.GetTpar = frame.GetTpar

	Screen.showSearch(other, lastTarget(other))

	assert.Empty(t, markedCells(ft))
}

func TestBracketMatchesAreDrawnOverSearchMatches(t *testing.T) {
	withoutTheme(t)
	frame, _, ft := searchScreen(t, []string{"(ab)"}, "ab)")
	frame.Options.Set(text.OptBracketMatch)
	Screen.Fixup(frame)
	Screen.showSearch(frame, lastTarget(frame))

	assert.ElementsMatch(t, [][2]int{{2, 1}, {3, 1}, {4, 1}}, markedCells(ft))
	assert.Equal(t, "(ab)", ft.Row(1))
}

func TestWithAThemeMatchesAreOnATintedBackground(t *testing.T) {
	styles := numberedStyles(t)
	frame, _, ft := searchScreen(t, []string{"ab"}, "ab")
	Screen.showSearch(frame, lastTarget(frame))

	style := styles[ft.styled[[2]int{1, 1}]]
	white := highlight.Color{Index: -1, RGB: true, R: 255, G: 255, B: 255}
	assert.Equal(t, white, style.FG, "the text keeps its colour")
	assert.Equal(t, highlight.Color{Index: -1, RGB: true, R: 102, G: 102, B: 102}, style.BG)
	assert.Empty(t, markedCells(ft), "nothing is in reverse video")
}

func TestMatchesStopAtTheWindowsRightEdge(t *testing.T) {
	withoutTheme(t)
	ft := useFakeTerminal(t, 30, 6)
	frame, _ := screenFrame(t, 20, 6, []string{"abcdefghijklmnopqrstuvwxyz"})
	frame.GetTpar = text.TPar{Dlm: '/', Len: 6, Str: text.NewStrFrom("rstuvw")}
	Screen.Fixup(frame)
	Screen.showSearch(frame, lastTarget(frame))

	assert.ElementsMatch(t, [][2]int{{18, 1}, {19, 1}, {20, 1}}, markedCells(ft), "r to t, in a window 20 wide")
	assert.Equal(t, "abcdefghijklmnopqrst", ft.Row(1), "nothing is drawn right of the window")
}
