package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

func drag(frame *Frame, x, y int, to ...[2]int) {
	mouseCommand(frame, terminal.Mouse{X: x, Y: y, Drag: terminal.DragStart})
	for _, cell := range to {
		mouseCommand(frame, terminal.Mouse{X: cell[0], Y: cell[1], Drag: terminal.DragTo})
	}
}

func markAt(m *text.Mark) [2]any { return [2]any{m.Line, m.Col} }

func TestADragSelectsFromTheEqualsMarkToDot(t *testing.T) {
	withoutTheme(t)
	frame, lines, ft := mouseScreen(t, []string{"abcd", "", "efgh"}, 0)

	drag(frame, 3, 1, [2]int{4, 1}, [2]int{3, 3})

	assert.Equal(t, [2]any{lines[0], 3}, markAt(frame.Marks[text.MarkEquals]))
	assert.Equal(t, [2]any{lines[2], 3}, markAt(frame.Dot))
	assert.ElementsMatch(t, [][2]int{{3, 1}, {4, 1}, {5, 1}, {1, 2}, {1, 3}, {2, 3}}, markedCells(ft),
		"the ends of lines are marked with a blank")
	assert.Equal(t, []string{"abcd", "", "efgh"}, ft.Rows()[:3], "the text is drawn as it was")
}

func TestADragBackShrinksAndTurnsTheSelection(t *testing.T) {
	withoutTheme(t)
	frame, lines, ft := mouseScreen(t, []string{"abcd", "efgh", "ijkl"}, 0)

	drag(frame, 2, 2, [2]int{4, 3})
	mouseCommand(frame, terminal.Mouse{X: 4, Y: 2, Drag: terminal.DragTo})
	assert.ElementsMatch(t, [][2]int{{2, 2}, {3, 2}}, markedCells(ft))

	mouseCommand(frame, terminal.Mouse{X: 4, Y: 1, Drag: terminal.DragTo})
	assert.ElementsMatch(t, [][2]int{{4, 1}, {5, 1}, {1, 2}}, markedCells(ft))
	assert.Equal(t, [2]any{lines[0], 4}, markAt(frame.Dot))

	mouseCommand(frame, terminal.Mouse{X: 2, Y: 2, Drag: terminal.DragTo})
	assert.Empty(t, markedCells(ft))
}

func TestADragStaysInTheText(t *testing.T) {
	frame, lines, ft := mouseScreen(t, []string{"abcd", "ef"}, 0)

	drag(frame, 15, 2, [2]int{15, 1})
	assert.Equal(t, [2]any{lines[1], 3}, markAt(frame.Marks[text.MarkEquals]))
	assert.Equal(t, [2]any{lines[0], 5}, markAt(frame.Dot))

	drag(frame, 1, 1, [2]int{1, 6})
	assert.Equal(t, [2]any{lines[1], 3}, markAt(frame.Dot), "below the text is the end of it")

	drag(frame, 1, 6, [2]int{2, 2})
	assert.Equal(t, [2]any{lines[1], 3}, markAt(frame.Marks[text.MarkEquals]))
	assert.Zero(t, ft.beeps)
}

func TestADragInAnEmptyFrame(t *testing.T) {
	frame, _, _ := mouseScreen(t, []string{""}, 0)
	drag(frame, 1, 1, [2]int{5, 5})
	assert.Equal(t, 1, frame.Dot.Col)
}

func TestADragFromOutsideTheWindowSelectsNothing(t *testing.T) {
	useFakeTerminal(t, 20, 6)
	frame, lines := screenFrame(t, 10, 6, []string{"abcd"})
	Screen.Fixup(frame)

	drag(frame, 15, 1, [2]int{3, 1})

	assert.Equal(t, [2]any{lines[0], 1}, markAt(frame.Dot))
	assert.Nil(t, frame.Marks[text.MarkEquals])
}

func TestWhatHidesTheSelection(t *testing.T) {
	click := terminal.Mouse{X: 1, Y: 1}
	for _, tc := range []struct {
		name string
		act  func(*Frame)
		kept bool
	}{
		{"AClick", func(frame *Frame) { mouseCommand(frame, click) }, false},
		{"TheWheelMovingDot", func(frame *Frame) {
			mouseCommand(frame, terminal.Mouse{X: 1, Y: 1, Wheel: 1})
			mouseCommand(frame, terminal.Mouse{X: 1, Y: 1, Wheel: 1})
		}, false},
		{"TheWheelLeavingDot", func(frame *Frame) { mouseCommand(frame, terminal.Mouse{X: 1, Y: 1, Wheel: 1}) }, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			withoutTheme(t)
			frame, _, ft := mouseScreen(t, numberedLines(30), 0)
			drag(frame, 1, 1, [2]int{2, 2})
			require.NotEmpty(t, markedCells(ft))

			tc.act(frame)

			assert.Equal(t, tc.kept, Screen.selectionFrame != nil)
			assert.Equal(t, tc.kept, len(markedCells(ft)) > 0)
		})
	}
}

func TestADragAfterTheSelectionIsHiddenIsIgnored(t *testing.T) {
	frame, _, _ := mouseScreen(t, []string{"abcd", "efgh"}, 0)
	drag(frame, 1, 1, [2]int{3, 1})
	Screen.hideSelection()

	mouseCommand(frame, terminal.Mouse{X: 4, Y: 2, Drag: terminal.DragTo})

	assert.Equal(t, 3, frame.Dot.Col)
}

func TestTheSelectionIsDrawnWhereTheWindowShowsIt(t *testing.T) {
	withoutTheme(t)
	frame, _, ft := mouseScreen(t, []string{"abcdefgh", "ij"}, 0)
	frame.Options.Set(text.OptLineNumbers)
	Screen.Fixup(frame)
	gutter := gutterWidth(frame)

	drag(frame, gutter+2, 1, [2]int{gutter + 4, 1})

	assert.ElementsMatch(t, [][2]int{{gutter + 2, 1}, {gutter + 3, 1}}, markedCellsRightOf(ft, gutter))
}

func TestACommandActsOnTheSelectionAndHidesIt(t *testing.T) {
	withoutTheme(t)
	frame, ed, ft := commandFrame(t, "abcd", "efgh")
	Screen.Fixup(frame)
	drag(frame, 3, 1, [2]int{2, 2})
	require.NotEmpty(t, markedText(ft, frame))

	run(t, frame, ed, ft, "=D")

	assert.Equal(t, "abfgh", frame.FirstLine().Str.Slice(1, frame.FirstLine().Used))
	assert.Nil(t, Screen.selectionFrame)
	assert.Empty(t, markedText(ft, frame))
}
