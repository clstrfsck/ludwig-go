// Tests for showing the bracket that matches the one at Dot, option B.

package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// matchFrom returns where findBracketMatch finds the match for Dot at
// column col of line lineIdx of lines, searching them all, as line index
// and column, or -1 and 0 if it finds none.
func matchFrom(t *testing.T, lines []string, lineIdx, col int) (int, int) {
	t.Helper()
	frame, textLines := contentLinesInFrame(lines)
	frame.Dot = text.MarkCreate(textLines[lineIdx], col, frame.Dot)
	line, matchCol, ok := findBracketMatch(frame.Dot, textLines[0], textLines[len(textLines)-1])
	if !ok {
		return -1, 0
	}
	for i, l := range textLines {
		if l == line {
			return i, matchCol
		}
	}
	t.Fatalf("the match is not one of the lines")
	return -1, 0
}

func TestFindBracketMatch(t *testing.T) {
	tests := []struct {
		name      string
		lines     []string
		line, col int
		wantLine  int
		wantCol   int
	}{
		{"OpeningMatchesForward", []string{"f(a, b)"}, 0, 2, 0, 7},
		{"ClosingMatchesBackward", []string{"f(a, b)"}, 0, 7, 0, 2},
		{"NestedBracketsAreSkipped", []string{"((x) (y))"}, 0, 1, 0, 9},
		{"OtherKindsAreIgnored", []string{"[(])"}, 0, 1, 0, 3},
		{"BracketBeforeDot", []string{"f(a)x"}, 0, 5, 0, 2},
		{"BracketAtDotComesFirst", []string{"(a)(b)"}, 0, 4, 0, 6},
		{"AcrossLines", []string{"if x {", "  y", "}"}, 0, 6, 2, 1},
		{"BackAcrossLines", []string{"{", "  [y]", "}"}, 2, 1, 0, 1},
		{"Braces", []string{"{a}"}, 0, 3, 0, 1},
		{"NoBracket", []string{"abc"}, 0, 2, -1, 0},
		{"Unmatched", []string{"(a", "b"}, 0, 1, -1, 0},
		{"PastTheEndOfTheLine", []string{"(a)"}, 0, 9, -1, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotLine, gotCol := matchFrom(t, tc.lines, tc.line, tc.col)
			assert.Equal(t, tc.wantLine, gotLine, "line")
			assert.Equal(t, tc.wantCol, gotCol, "column")
		})
	}
}

func TestFindBracketMatchStopsAtTheLimits(t *testing.T) {
	frame, lines := contentLinesInFrame([]string{"(", "a", ")"})
	frame.Dot = text.MarkCreate(lines[0], 1, frame.Dot)

	_, _, ok := findBracketMatch(frame.Dot, lines[0], lines[1])
	assert.False(t, ok, "the match is past the last line searched")

	frame.Dot = text.MarkCreate(lines[2], 1, frame.Dot)
	_, _, ok = findBracketMatch(frame.Dot, lines[1], lines[2])
	assert.False(t, ok, "the match is before the first line searched")
}

func TestBracketMatchOption(t *testing.T) {
	frame, _ := paramTest(t)
	frame.Options = 0

	require.NoError(t, setParams(frame, "O=B"))
	assert.True(t, frame.Options.Has(text.OptBracketMatch))

	require.NoError(t, setParams(frame, "O=(-B)"))
	assert.False(t, frame.Options.Has(text.OptBracketMatch))
}

// bracketScreen shows lines on a fake terminal 40 by 6 with option B on and
// Dot at column col of the first line.
func bracketScreen(t *testing.T, lines []string, col int) (*Frame, []*text.Line, *fakeTerminal) {
	t.Helper()
	ft := useFakeTerminal(t, 40, 6)
	frame, textLines := screenFrame(t, 40, 6, lines)
	frame.Options.Set(text.OptBracketMatch)
	frame.Dot = text.MarkCreate(textLines[0], col, frame.Dot)
	Screen.Fixup(frame)
	return frame, textLines, ft
}

// markedCellsRightOf returns the cells right of the first left columns drawn in an
// attribute other than normal.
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
	_, _, ft := bracketScreen(t, []string{"f(a, b)", "next"}, 2)

	assert.Equal(t, [][2]int{{7, 1}}, markedCells(ft), "only the closing bracket is marked")
	assert.Equal(t, "f(a, b)", ft.Row(1), "the text is drawn as it was")
}

func TestTheMarkMovesWithDot(t *testing.T) {
	frame, lines, ft := bracketScreen(t, []string{"(a) x [b]"}, 1)
	require.Equal(t, [][2]int{{3, 1}}, markedCells(ft))

	frame.Dot = text.MarkCreate(lines[0], 9, frame.Dot)
	Screen.Fixup(frame)
	assert.Equal(t, [][2]int{{7, 1}}, markedCells(ft), "the old mark is gone and the new one shown")

	frame.Dot = text.MarkCreate(lines[0], 5, frame.Dot)
	Screen.Fixup(frame)
	assert.Empty(t, markedCells(ft), "nothing is marked when Dot is by no bracket")
}

func TestTheMarkSurvivesARedraw(t *testing.T) {
	_, lines, ft := bracketScreen(t, []string{"x", "(a)"}, 1)
	frame := Screen.Frame
	frame.Dot = text.MarkCreate(lines[1], 1, frame.Dot)
	Screen.Fixup(frame)
	require.Equal(t, [][2]int{{3, 2}}, markedCells(ft))

	ft.marked = nil
	Screen.drawLine(lines[1])
	assert.Equal(t, [][2]int{{3, 2}}, markedCells(ft))
}

func TestTheMatchOnAnotherLineIsMarked(t *testing.T) {
	_, _, ft := bracketScreen(t, []string{"{", "  a", "}"}, 1)

	assert.Equal(t, [][2]int{{1, 3}}, markedCells(ft))
}

func TestNothingIsMarkedWithoutTheOption(t *testing.T) {
	frame, _, ft := bracketScreen(t, []string{"(a)"}, 1)
	require.NotEmpty(t, markedCells(ft))

	frame.Options.Clear(text.OptBracketMatch)
	Screen.Fixup(frame)

	assert.Empty(t, markedCells(ft))
}

func TestTheMatchIsMarkedInTheGutteredWindow(t *testing.T) {
	ft := useFakeTerminal(t, 40, 6)
	frame, lines := screenFrame(t, 40, 6, []string{"(a)"})
	frame.Options.Set(text.OptBracketMatch)
	frame.Options.Set(text.OptLineNumbers)
	frame.Dot = text.MarkCreate(lines[0], 1, frame.Dot)
	Screen.Fixup(frame)

	gutter := gutterWidth(frame)
	assert.Equal(t, [][2]int{{gutter + 3, 1}}, markedCellsRightOf(ft, gutter), "the gutter's numbers are dim")
}
