// Tests for showing the brackets that match those by Dot, option B.

package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/highlight"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// matchesFrom returns where findBracketMatches finds matches for Dot at
// column col of line lineIdx of lines, searching them all, as line index
// and column pairs.
func matchesFrom(t *testing.T, lines []string, lineIdx, col int) [][2]int {
	t.Helper()
	frame, textLines := contentLinesInFrame(lines)
	frame.Dot = text.MarkCreate(textLines[lineIdx], col, frame.Dot)
	var found [][2]int
	for _, m := range findBracketMatches(frame.Dot, textLines[0], textLines[len(textLines)-1]) {
		idx := -1
		for i, l := range textLines {
			if l == m.line {
				idx = i
			}
		}
		require.NotEqual(t, -1, idx, "the match is not one of the lines")
		found = append(found, [2]int{idx, m.col})
	}
	return found
}

func TestFindBracketMatches(t *testing.T) {
	tests := []struct {
		name      string
		lines     []string
		line, col int
		want      [][2]int
	}{
		{"OnAnOpenerMarksItsCloser", []string{"f(a, b)"}, 0, 2, [][2]int{{0, 7}}},
		{"AfterACloserMarksItsOpener", []string{"f(a, b)"}, 0, 8, [][2]int{{0, 2}}},
		{"OnACloserMarksNothing", []string{"f(a, b)"}, 0, 7, nil},
		{"AfterAnOpenerMarksNothing", []string{"f(a, b)"}, 0, 3, nil},
		{"BetweenACloserAndAnOpenerMarksBoth", []string{"(a)(b)"}, 0, 4, [][2]int{{0, 1}, {0, 6}}},
		{"NestedBracketsAreSkipped", []string{"((x) (y))"}, 0, 1, [][2]int{{0, 9}}},
		{"OtherKindsAreIgnored", []string{"[(])"}, 0, 1, [][2]int{{0, 3}}},
		{"ForwardAcrossLines", []string{"if x {", "  y", "}"}, 0, 6, [][2]int{{2, 1}}},
		{"BackAcrossLines", []string{"{", "  [y]", "}"}, 2, 2, [][2]int{{0, 1}}},
		{"Braces", []string{"{a}"}, 0, 4, [][2]int{{0, 1}}},
		{"NoBracket", []string{"abc"}, 0, 2, nil},
		{"Unmatched", []string{"(a", "b"}, 0, 1, nil},
		{"PastTheEndOfTheLine", []string{"(a)"}, 0, 9, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, matchesFrom(t, tc.lines, tc.line, tc.col))
		})
	}
}

func TestFindBracketMatchesStopsAtTheLimits(t *testing.T) {
	frame, lines := contentLinesInFrame([]string{"(", "a", ")"})
	frame.Dot = text.MarkCreate(lines[0], 1, frame.Dot)
	assert.Empty(t, findBracketMatches(frame.Dot, lines[0], lines[1]), "the match is past the last line searched")

	frame.Dot = text.MarkCreate(lines[2], 2, frame.Dot)
	assert.Empty(t, findBracketMatches(frame.Dot, lines[1], lines[2]), "the match is before the first line searched")
}

func TestBracketMatchOption(t *testing.T) {
	frame, _ := paramTest(t)
	frame.Options = 0

	require.NoError(t, setParams(frame, "O=B"))
	assert.True(t, frame.Options.Has(text.OptBracketMatch))

	require.NoError(t, setParams(frame, "O=(-B)"))
	assert.False(t, frame.Options.Has(text.OptBracketMatch))
}

// withoutTheme has the screen drawn with no theme for the test, as with -H,
// so a matching bracket is marked in reverse video.
func withoutTheme(t *testing.T) {
	t.Helper()
	old := syntaxTheme
	t.Cleanup(func() { syntaxTheme = old })
	syntaxTheme = nil
}

// bracketScreen shows lines on a fake terminal 40 by 6 with option B on and
// Dot at column col of line lineIdx. The test has the theme it already has,
// or none if it has none.
func bracketScreen(t *testing.T, lines []string, lineIdx, col int) (*Frame, []*text.Line, *fakeTerminal) {
	t.Helper()
	ft := useFakeTerminal(t, 40, 6)
	frame, textLines := screenFrame(t, 40, 6, lines)
	frame.Options.Set(text.OptBracketMatch)
	frame.Dot = text.MarkCreate(textLines[lineIdx], col, frame.Dot)
	Screen.Fixup(frame)
	return frame, textLines, ft
}

// markedCellsRightOf returns the cells right of the first left columns
// drawn in an attribute other than normal.
func markedCellsRightOf(ft *fakeTerminal, left int) [][2]int {
	var cells [][2]int
	for cell, attr := range ft.marked {
		if attr != terminal.AttrNormal && cell[0] > left {
			cells = append(cells, cell)
		}
	}
	return cells
}

func markedCells(ft *fakeTerminal) [][2]int {
	return markedCellsRightOf(ft, 0)
}

func TestTheMatchingBracketIsMarked(t *testing.T) {
	withoutTheme(t)
	_, _, ft := bracketScreen(t, []string{"f(a, b)", "next"}, 0, 2)

	assert.Equal(t, [][2]int{{7, 1}}, markedCells(ft), "only the closing bracket is marked")
	assert.Equal(t, "f(a, b)", ft.Row(1), "the text is drawn as it was")
}

func TestBothMatchesAreMarked(t *testing.T) {
	withoutTheme(t)
	_, _, ft := bracketScreen(t, []string{"(a)(b)"}, 0, 4)

	assert.ElementsMatch(t, [][2]int{{1, 1}, {6, 1}}, markedCells(ft))
}

func TestTheMarksMoveWithDot(t *testing.T) {
	withoutTheme(t)
	frame, lines, ft := bracketScreen(t, []string{"(a) x [b]"}, 0, 1)
	require.Equal(t, [][2]int{{3, 1}}, markedCells(ft))

	frame.Dot = text.MarkCreate(lines[0], 10, frame.Dot)
	Screen.Fixup(frame)
	assert.Equal(t, [][2]int{{7, 1}}, markedCells(ft), "the old mark is gone and the new one shown")

	frame.Dot = text.MarkCreate(lines[0], 5, frame.Dot)
	Screen.Fixup(frame)
	assert.Empty(t, markedCells(ft), "nothing is marked when Dot is by no bracket")
}

func TestTheMarkSurvivesARedraw(t *testing.T) {
	withoutTheme(t)
	_, lines, ft := bracketScreen(t, []string{"x", "(a)"}, 1, 1)
	require.Equal(t, [][2]int{{3, 2}}, markedCells(ft))

	ft.marked = nil
	Screen.drawLine(lines[1])
	assert.Equal(t, [][2]int{{3, 2}}, markedCells(ft))
}

func TestTheMatchOnAnotherLineIsMarked(t *testing.T) {
	withoutTheme(t)
	_, _, ft := bracketScreen(t, []string{"{", "  a", "}"}, 0, 1)

	assert.Equal(t, [][2]int{{1, 3}}, markedCells(ft))
}

func TestNothingIsMarkedWithoutTheOption(t *testing.T) {
	withoutTheme(t)
	frame, _, ft := bracketScreen(t, []string{"(a)"}, 0, 1)
	require.NotEmpty(t, markedCells(ft))

	frame.Options.Clear(text.OptBracketMatch)
	Screen.Fixup(frame)

	assert.Empty(t, markedCells(ft))
}

func TestTheMatchIsMarkedInTheGutteredWindow(t *testing.T) {
	withoutTheme(t)
	ft := useFakeTerminal(t, 40, 6)
	frame, lines := screenFrame(t, 40, 6, []string{"(a)"})
	frame.Options.Set(text.OptBracketMatch)
	frame.Options.Set(text.OptLineNumbers)
	frame.Dot = text.MarkCreate(lines[0], 1, frame.Dot)
	Screen.Fixup(frame)

	gutter := gutterWidth(frame)
	assert.Equal(t, [][2]int{{gutter + 3, 1}}, markedCellsRightOf(ft, gutter), "the gutter's numbers are dim")
}

// numberedStyles has highlighting draw with a theme of white on black, and
// numbers each style as it is first asked for, from 1, recording them.
func numberedStyles(t *testing.T) map[int]highlight.Style {
	t.Helper()
	theme, err := highlight.ParseTheme([]byte(`{"colors": {"editor.foreground": "#ffffff", "editor.background": "#000000"}}`))
	require.NoError(t, err)
	return numberStylesOf(t, theme)
}

// numberStylesOf has highlighting draw with theme, and numbers each style as
// numberedStyles does.
func numberStylesOf(t *testing.T, theme *highlight.Theme) map[int]highlight.Style {
	t.Helper()
	styles := map[int]highlight.Style{}
	numbers := map[highlight.Style]int{}
	SyntaxInit(theme, func(s highlight.Style) int {
		if nr, ok := numbers[s]; ok {
			return nr
		}
		nr := len(numbers) + 1
		numbers[s], styles[nr] = nr, s
		return nr
	})
	t.Cleanup(syntaxInitPlain)
	return styles
}

func TestWithAThemeTheMatchIsOnATintedBackground(t *testing.T) {
	styles := numberedStyles(t)
	_, _, ft := bracketScreen(t, []string{"(a)"}, 0, 1)

	assert.Equal(t, terminal.AttrNormal, ft.marked[[2]int{3, 1}], "the match is not in reverse video")
	style := styles[ft.styled[[2]int{3, 1}]]
	white := highlight.Color{Index: -1, RGB: true, R: 255, G: 255, B: 255}
	assert.Equal(t, white, style.FG, "the bracket keeps its colour")
	assert.Equal(t, highlight.Color{Index: -1, RGB: true, R: 102, G: 102, B: 102}, style.BG,
		"on four parts in ten of its colour to six of the background")
}
