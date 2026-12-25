// Tests for the line-number gutter, using the fake terminal.

package ludwig

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// numberedFrame is screenFrame with line numbers turned on.
func numberedFrame(t *testing.T, width, height int, lines []string) (*Frame, []*text.Line, *fakeTerminal) {
	t.Helper()
	ft := useFakeTerminal(t, width, height)
	frame, textLines := screenFrame(t, width, height, lines)
	frame.Options.Set(text.OptLineNumbers)
	return frame, textLines, ft
}

// countedLines returns n lines reading "line 1", "line 2", ...
func countedLines(n int) []string {
	lines := make([]string, n)
	for i := range lines {
		lines[i] = fmt.Sprintf("line %d", i+1)
	}
	return lines
}

func TestLineNumbersOption(t *testing.T) {
	t.Run("SetAndCleared", func(t *testing.T) {
		frame, _ := paramTest(t)
		frame.Options = 0

		require.NoError(t, setParams(frame, "O=L"))
		assert.True(t, frame.Options.Has(text.OptLineNumbers))

		require.NoError(t, setParams(frame, "O=(-L)"))
		assert.False(t, frame.Options.Has(text.OptLineNumbers))
	})
}

func TestGutterWidth(t *testing.T) {
	t.Run("NoneWhenOff", func(t *testing.T) {
		useFakeTerminal(t, 40, 5)
		frame, _ := screenFrame(t, 40, 5, []string{"one"})

		assert.Equal(t, 0, gutterWidth(frame))
		assert.Equal(t, 40, textWidth(frame))
	})

	t.Run("AtLeastFourDigitsAndTheRule", func(t *testing.T) {
		frame, _, _ := numberedFrame(t, 40, 5, []string{"one"})

		assert.Equal(t, 6, gutterWidth(frame))
		assert.Equal(t, 34, textWidth(frame))
	})

	t.Run("WideEnoughForTheLastLine", func(t *testing.T) {
		frame, _, _ := numberedFrame(t, 40, 5, countedLines(10000))

		assert.Equal(t, 7, gutterWidth(frame))
	})

	t.Run("NoneWhenTheWindowIsTooNarrow", func(t *testing.T) {
		frame, _, _ := numberedFrame(t, 15, 5, []string{"one"})

		assert.Equal(t, 0, gutterWidth(frame), "a 15-cell window would keep only 9 cells for text")
	})
}

func TestGutterDrawing(t *testing.T) {
	t.Run("NumbersEachLine", func(t *testing.T) {
		_, lines, ft := numberedFrame(t, 20, 5, []string{"one", "two", "three"})

		Screen.load(lines[0])

		assert.Equal(t, []string{"   1│ one", "   2│ two", "   3│ three"}, ft.Rows()[:3])
	})

	t.Run("RuleButNoNumberOnTheNullLine", func(t *testing.T) {
		frame, lines, ft := numberedFrame(t, 30, 5, []string{"one"})

		Screen.load(lines[0])

		require.Equal(t, 2, frame.LastGroup.LastLine.ScrRowNr)
		assert.Equal(t, "    │", ft.Row(2))
	})

	t.Run("NumbersAreDim", func(t *testing.T) {
		_, lines, ft := numberedFrame(t, 20, 5, []string{"one"})

		terminal.Dim()
		dim := ft.attr
		terminal.Normal()

		Screen.load(lines[0])

		assert.Equal(t, dim, ft.marked[[2]int{4, 1}], "the number should be dim")
		assert.Equal(t, dim, ft.marked[[2]int{5, 1}], "and so should the rule")
		assert.NotContains(t, ft.marked, [2]int{7, 1}, "the text should not be")
		assert.Equal(t, terminal.AttrNormal, ft.attr, "attribute should be restored")
	})

	t.Run("NumbersTakeTheThemeStyle", func(t *testing.T) {
		_, lines, ft := numberedFrame(t, 20, 5, []string{"one"})
		oldStyle := lineNumberStyle
		lineNumberStyle = 7
		t.Cleanup(func() { lineNumberStyle = oldStyle })

		Screen.load(lines[0])

		assert.Equal(t, 7, ft.styled[[2]int{4, 1}], "the number should be in the theme's style")
		assert.Equal(t, 7, ft.styled[[2]int{5, 1}], "and so should the rule")
		assert.NotContains(t, ft.marked, [2]int{4, 1}, "and not dim")
		assert.NotContains(t, ft.styled, [2]int{7, 1}, "the text should not take the style")
		assert.Zero(t, ft.style, "style should be restored")
	})

	t.Run("TextFitsBesideTheGutter", func(t *testing.T) {
		_, lines, ft := numberedFrame(t, 20, 5, []string{strings.Repeat("abcdefghij", 3)})

		Screen.load(lines[0])

		assert.Equal(t, "   1│ abcdefghijabcd", ft.Row(1), "14 cells are left for text")
	})
}

func TestGutterCursor(t *testing.T) {
	t.Run("CursorIsRightOfTheGutter", func(t *testing.T) {
		frame, lines, ft := numberedFrame(t, 20, 5, []string{"one", "two"})
		frame.Dot = text.MarkCreate(lines[1], 3, frame.Dot)

		Screen.Fixup(frame)

		x, y := ft.CursorPos()
		assert.Equal(t, []int{9, 2}, []int{x, y})
	})

	t.Run("WindowSlidesToKeepDotInTheTextArea", func(t *testing.T) {
		frame, lines, ft := numberedFrame(t, 20, 5, []string{strings.Repeat("abcdefghij", 3)})
		frame.Dot = text.MarkCreate(lines[0], 15, frame.Dot)

		Screen.Fixup(frame)

		require.Positive(t, frame.ScrOffset, "column 15 is past the 14 cells of text")
		x, _ := ft.CursorPos()
		assert.Equal(t, 6+15-frame.ScrOffset, x)
		assert.True(t, strings.HasPrefix(ft.Row(1), "   1│ "), "the gutter stays put")
	})

	t.Run("TypedTextEchoesRightOfTheGutter", func(t *testing.T) {
		const ctrlR = 18
		frame, lines, ft := numberedFrame(t, 20, 5, []string{"xyz"})
		terminal.NewIntroducer(CommandIntroducer)
		oldMode := editMode
		editMode = modeInsert
		t.Cleanup(func() { editMode = oldMode })
		Screen.Fixup(frame)
		ft.Type('a', 'b', ctrlR)

		n, ok := typeTextEchoed(frame, 10)

		require.True(t, ok)
		assert.Equal(t, 2, n)
		assert.Equal(t, "abxyz", lines[0].Str.Slice(1, lines[0].Used))
		assert.Equal(t, "   1│ abxyz", ft.Row(1))
	})
}

// removeLines takes lines first to last out of their frame, as deleting them
// does.
func removeLines(first, last *text.Line) {
	text.MarksSqueeze(first, 1, last.Next(), 1)
	text.LinesExtract(first, last)
}

// rowOf returns the screen row showing line.
func rowOf(ft *fakeTerminal, line *text.Line) string {
	return ft.Row(line.ScrRowNr)
}

func TestGutterAfterLinesChange(t *testing.T) {
	t.Run("RenumbersLinesBelowAnInsertion", func(t *testing.T) {
		frame, lines, ft := numberedFrame(t, 20, 6, []string{"a", "b", "c"})
		Screen.Fixup(frame)

		frame.Dot = text.MarkCreate(lines[1], 1, frame.Dot)
		_, err := text.SplitLine(frame.Dot, 1, nil)
		require.NoError(t, err)
		Screen.Fixup(frame)

		assert.Equal(t, []string{"   1│ a", "   2│", "   3│ b", "   4│ c"}, ft.Rows()[:4])
	})

	t.Run("RenumbersLinesBelowARemoval", func(t *testing.T) {
		frame, lines, ft := numberedFrame(t, 20, 6, []string{"a", "b", "c", "d"})
		Screen.Fixup(frame)

		removeLines(lines[1], lines[1])
		Screen.Fixup(frame)

		assert.Equal(t, []string{"   1│ a", "   2│ c", "   3│ d"}, ft.Rows()[:3])
	})

	t.Run("RenumbersTheScreenAfterAnEditAboveIt", func(t *testing.T) {
		frame, lines, ft := numberedFrame(t, 20, 5, countedLines(30))
		frame.Dot = text.MarkCreate(lines[19], 1, frame.Dot)
		Screen.Fixup(frame)
		require.Equal(t, "  20│ line 20", rowOf(ft, lines[19]))
		require.Zero(t, lines[0].ScrRowNr, "line 1 should be off the screen")

		removeLines(lines[0], lines[1])
		Screen.Fixup(frame)

		for line := range text.LinesBetween(Screen.TopLine, Screen.BotLine) {
			if line.Next() != nil {
				want := fmt.Sprintf("%4d│ %s", line.Number(), line.Str.Slice(1, line.Used))
				assert.Equal(t, want, rowOf(ft, line))
			}
		}
		assert.Equal(t, "  18│ line 20", rowOf(ft, lines[19]))
	})
}

func TestGutterWidthChange(t *testing.T) {
	t.Run("TurningNumbersOnRedrawsTheScreen", func(t *testing.T) {
		frame, _, ft := numberedFrame(t, 20, 5, []string{"a", "b"})
		frame.Options.Clear(text.OptLineNumbers)
		Screen.Fixup(frame)
		require.Equal(t, "a", ft.Row(1))

		require.NoError(t, setParams(frame, "O=L"))
		Screen.Fixup(frame)

		assert.Equal(t, []string{"   1│ a", "   2│ b"}, ft.Rows()[:2])
		x, _ := ft.CursorPos()
		assert.Equal(t, 7, x)
	})

	t.Run("TurningNumbersOffRedrawsTheScreen", func(t *testing.T) {
		frame, _, ft := numberedFrame(t, 20, 5, []string{"a", "b"})
		Screen.Fixup(frame)

		require.NoError(t, setParams(frame, "O=(-L)"))
		Screen.Fixup(frame)

		assert.Equal(t, []string{"a", "b"}, ft.Rows()[:2])
	})

	t.Run("WidensForTheTenThousandthLine", func(t *testing.T) {
		frame, lines, ft := numberedFrame(t, 20, 5, countedLines(9999))
		frame.Dot = text.MarkCreate(lines[9997], 1, frame.Dot)
		Screen.Fixup(frame)
		require.Equal(t, "9998│ line 9998", rowOf(ft, lines[9997]))

		_, err := text.SplitLine(frame.Dot, 1, nil)
		require.NoError(t, err)
		Screen.Fixup(frame)

		for line := range text.LinesBetween(Screen.TopLine, Screen.BotLine) {
			if line.Next() != nil {
				want := fmt.Sprintf("%5d│ %s", line.Number(), line.Str.Slice(1, line.Used))
				assert.Equal(t, strings.TrimRight(want, " "), rowOf(ft, line))
			}
		}
	})

	t.Run("KeepsDotInTheNarrowerTextArea", func(t *testing.T) {
		content := countedLines(9999)
		content[0] = strings.Repeat("abcdefghij", 3)
		frame, lines, ft := numberedFrame(t, 20, 5, content)
		frame.Dot = text.MarkCreate(lines[0], 14, frame.Dot)
		Screen.Fixup(frame)
		require.Zero(t, frame.ScrOffset, "column 14 fits in the 14 cells of text")

		_, err := text.SplitLine(text.MarkCreate(lines[9990], 1, nil), 1, nil)
		require.NoError(t, err)
		require.Equal(t, 7, gutterWidth(frame))
		Screen.Fixup(frame)

		assert.Positive(t, frame.ScrOffset, "column 14 is past the 13 cells now left for text")
		assert.True(t, onScreen(lines[0], frame.ScrOffset, textWidth(frame), 14), "Dot should still be on screen")
		x, _ := ft.CursorPos()
		assert.Equal(t, dotScreenCol(frame), x)
		assert.LessOrEqual(t, x, 20)
	})
}
