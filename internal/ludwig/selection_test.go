package ludwig

import (
	"slices"
	"strings"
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

// selectionFrameOf shows lines with the text from one cell to another selected
// by a drag.
func selectionFrameOf(t *testing.T, from, to [2]int, lines ...string) (*Frame, *Editor, *fakeTerminal) {
	t.Helper()
	withoutTheme(t)
	frame, ed, ft := commandFrame(t, lines...)
	Screen.Fixup(frame)
	drag(frame, from[0], from[1], to)
	return frame, ed, ft
}

func TestCopyLeavesTheSelection(t *testing.T) {
	frame, ed, ft := selectionFrameOf(t, [2]int{3, 2}, [2]int{3, 1}, "abcd", "efgh")

	_, ok := selectionCommand(frame, ed, terminal.CopyKey)

	assert.True(t, ok)
	assert.Equal(t, []string{"cd\nef"}, ft.clipboard)
	assert.Equal(t, []string{"abcd", "efgh"}, frameText(frame))
	assert.True(t, Screen.hasSelection(frame))
}

func TestCopyHasNoLimit(t *testing.T) {
	const nrLines = 200
	frame, ed, ft := selectionFrameOf(t, [2]int{1, 1}, [2]int{1, 1}, slices.Repeat([]string{strings.Repeat("x", 390)}, nrLines)...)
	last := frame.LastLine().Prev()
	Screen.extendSelection(frame, last, last.Used+1)

	_, ok := selectionCommand(frame, ed, terminal.CopyKey)

	assert.True(t, ok)
	require.Len(t, ft.clipboard, 1)
	assert.Greater(t, len(ft.clipboard[0]), maxTerminalCopy)
}

func TestCutAndDeleteRemoveTheSelection(t *testing.T) {
	for _, tc := range []struct {
		name      string
		key       int
		clipboard []string
	}{
		{"Cut", terminal.CutKey, []string{"cd\nef"}},
		{"Rubout", terminal.DEL, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, ft := selectionFrameOf(t, [2]int{3, 1}, [2]int{3, 2}, "abcd", "efgh")
			require.True(t, actsOnSelection(frame, tc.key))

			_, ok := selectionCommand(frame, ed, tc.key)

			assert.True(t, ok)
			assert.Equal(t, tc.clipboard, ft.clipboard)
			assert.Equal(t, []string{"abgh"}, frameText(frame))
			assert.Contains(t, strings.Join(frameText(ed.oopsFrame()), "\n"), "cd\nef")
			assert.Nil(t, Screen.selectionFrame)
		})
	}
}

func TestAReadOnlyFrameKeepsItsSelection(t *testing.T) {
	for _, key := range []int{terminal.CutKey, terminal.DEL} {
		frame, ed, ft := selectionFrameOf(t, [2]int{1, 1}, [2]int{3, 1}, "abcd")
		frame.Options.Set(text.OptReadOnly)

		_, ok := selectionCommand(frame, ed, key)

		assert.False(t, ok)
		assert.Empty(t, ft.clipboard)
		assert.Equal(t, []string{"abcd"}, frameText(frame))
		assert.True(t, Screen.hasSelection(frame))
	}
}

func TestNothingSelected(t *testing.T) {
	frame, ed, ft := selectionFrameOf(t, [2]int{2, 1}, [2]int{2, 1}, "abcd")

	assert.False(t, actsOnSelection(frame, terminal.DEL), "it deletes a character, as usual")
	assert.True(t, actsOnSelection(frame, terminal.CopyKey))
	_, ok := selectionCommand(frame, ed, terminal.CutKey)

	assert.False(t, ok)
	assert.Contains(t, ft.Messages(), string(MsgNothingSelected))
	assert.Empty(t, ft.clipboard)
	assert.Equal(t, []string{"abcd"}, frameText(frame))
}

func TestACharacterDoesNotDeleteTheSelection(t *testing.T) {
	frame, _, _ := selectionFrameOf(t, [2]int{1, 1}, [2]int{3, 1}, "abcd")
	require.Equal(t, CmdDeleteChar, CmdTable.binding('D').Command)

	assert.False(t, actsOnSelection(frame, 'D'))
	assert.False(t, actsOnSelection(frame, CommandIntroducer))
}

func TestAPasteReplacesTheSelection(t *testing.T) {
	for _, tc := range []struct{ name, paste, want string }{
		{"Text", "123", "a123d"},
		{"Nothing", "", "abcd"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, ft := selectionFrameOf(t, [2]int{2, 1}, [2]int{4, 1}, "abcd")
			ft.Paste(tc.paste)
			require.Equal(t, terminal.PasteKey, terminal.GetKey())

			_, ok := pasteCommand(frame, ed)

			assert.True(t, ok)
			assert.Equal(t, []string{tc.want}, frameText(frame))
			assert.Nil(t, Screen.selectionFrame)
		})
	}
}

func TestAPasteReplacesTheSelectionOnlyIfItFits(t *testing.T) {
	// The selection is from the last character of the first line to the first
	// of the second, which leaves 9 characters before it and 9 after.
	const room = text.MaxStrLen - 9
	x := func(n int) string { return strings.Repeat("x", n) }
	for _, tc := range []struct {
		name, paste string
		fits        bool
	}{
		{"OneLine", x(room - 9), true},
		{"OneLineTooLong", x(room - 8), false},
		{"LastLine", "a\n" + x(room), true},
		{"LastLineTooLong", "a\n" + x(room+1), false},
		{"FirstLine", x(room-1) + "\na", true},
		{"FirstLineTooLong", x(room) + "\na", false},
		{"MiddleLineTooLong", "a\n" + x(text.MaxStrLen+1) + "\na", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lines := []string{"abcdefghij", "klmnopqrst"}
			frame, ed, ft := selectionFrameOf(t, [2]int{10, 1}, [2]int{2, 2}, lines...)
			ft.Paste(tc.paste)
			require.Equal(t, terminal.PasteKey, terminal.GetKey())

			_, ok := pasteCommand(frame, ed)

			assert.Equal(t, tc.fits, ok)
			if tc.fits {
				assert.Equal(t, "abcdefghi"+tc.paste+"lmnopqrst", strings.Join(frameText(frame), "\n"))
				return
			}
			assert.Contains(t, ft.Messages(), string(text.MsgNoRoomOnLine))
			assert.Equal(t, lines, frameText(frame))
			assert.True(t, Screen.hasSelection(frame), "it is still there to paste over")
		})
	}
}

func hold(frame *Frame, x, y int) {
	mouseCommand(frame, terminal.Mouse{X: x, Y: y, Drag: terminal.DragHold})
	Screen.Fixup(frame)
}

func TestADragDoesNotScroll(t *testing.T) {
	useFakeTerminal(t, 20, 12)
	frame, lines := screenFrame(t, 20, 12, numberedLines(60))
	frame.MarginTop, frame.MarginBottom = 3, 3
	Screen.Fixup(frame)

	drag(frame, 1, 2, [2]int{1, 12})
	Screen.Fixup(frame)

	assert.Equal(t, lines[0], Screen.TopLine)
	assert.Equal(t, lines[11], frame.Dot.Line, "Dot can be in the margin")

	Screen.hideSelection()
	Screen.Fixup(frame)
	assert.Equal(t, 9, frame.Dot.Line.ScrRowNr(), "until the selection is hidden")
}

func TestHoldingADragScrollsALineAtATime(t *testing.T) {
	withoutTheme(t)
	useFakeTerminal(t, 20, 6)
	frame, lines := screenFrame(t, 20, 6, numberedLines(9))
	Screen.Fixup(frame)
	drag(frame, 1, 2, [2]int{1, 3})

	hold(frame, 1, 3)
	assert.Equal(t, lines[0], Screen.TopLine, "not between the top and bottom rows")

	hold(frame, 1, 6)
	assert.Equal(t, lines[1], Screen.TopLine)
	assert.Equal(t, [2]any{lines[6], 1}, markAt(frame.Dot))
	assert.Equal(t, [2]any{lines[1], 1}, markAt(frame.Marks[text.MarkEquals]))

	for range 10 {
		hold(frame, 9, 6)
	}
	assert.Equal(t, [2]any{lines[8], 2}, markAt(frame.Dot), "it stops at the end of the text")

	for range 20 {
		hold(frame, 1, 1)
	}
	assert.Equal(t, lines[0], Screen.TopLine)
	assert.Equal(t, [2]any{lines[0], 1}, markAt(frame.Dot))
}

func TestASecondaryClickCopiesTheSelection(t *testing.T) {
	frame, _, ft := selectionFrameOf(t, [2]int{3, 2}, [2]int{3, 1}, "abcd", "efgh")

	require.NoError(t, mouseCommand(frame, terminal.Mouse{X: 1, Y: 1, Secondary: true}))

	assert.Equal(t, []string{"cd\nef"}, ft.clipboard)
	assert.Equal(t, []string{"abcd", "efgh"}, frameText(frame))
	assert.Nil(t, Screen.selectionFrame)
}

func TestASecondaryClickPastesWhereItIs(t *testing.T) {
	for _, tc := range []struct {
		name       string
		x, y       int
		want       []string
		line, col  int
		equalsLine int
		equalsCol  int
	}{
		{"BeforeDot", 2, 1, []string{"aX", "Ybcd", "efgh"}, 2, 2, 3, 3},
		{"AfterDot", 4, 2, []string{"abcd", "efgX", "Yh"}, 3, 2, 2, 3},
		{"BelowTheText", 5, 5, []string{"abcd", "efgh", "X", "Y"}, 4, 2, 2, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, _, ft := selectionFrameOf(t, [2]int{3, 2}, [2]int{3, 2}, "abcd", "efgh")
			ft.SetClipboard("X\nY")

			require.NoError(t, mouseCommand(frame, terminal.Mouse{X: tc.x, Y: tc.y, Secondary: true}))

			equals := frame.Marks[text.MarkEquals]
			assert.Equal(t, tc.want, frameText(frame))
			assert.Equal(t, [2]int{tc.line, tc.col}, [2]int{frame.Dot.Line.Number(), frame.Dot.Col}, "Dot is after the paste")
			assert.Equal(t, [2]int{tc.equalsLine, tc.equalsCol}, [2]int{equals.Line.Number(), equals.Col}, "Equals is where Dot was")
			assert.Nil(t, Screen.selectionFrame, "what was pasted is not selected")
		})
	}
}

func TestASecondaryClickThatCannotPasteLeavesDotAlone(t *testing.T) {
	for _, tc := range []struct {
		name     string
		copied   string
		readOnly bool
		y        int
		fails    bool
	}{
		{"NothingCopied", "", false, 1, true},
		{"ReadOnly", "X", true, 1, true},
		{"OutsideTheWindow", "X", false, 100, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, _, ft := selectionFrameOf(t, [2]int{3, 1}, [2]int{3, 1}, "abcd")
			if tc.copied != "" {
				ft.SetClipboard(tc.copied)
			}
			if tc.readOnly {
				frame.Options.Set(text.OptReadOnly)
			}

			err := mouseCommand(frame, terminal.Mouse{X: 1, Y: tc.y, Secondary: true})

			assert.Equal(t, tc.fails, err != nil)
			assert.Equal(t, []string{"abcd"}, frameText(frame))
			assert.Equal(t, 3, frame.Dot.Col)
		})
	}
}

func TestASecondaryClickReportsAPasteThatFails(t *testing.T) {
	frame, _, ft := selectionFrameOf(t, [2]int{3, 1}, [2]int{3, 1}, "abcd")
	ft.SetClipboard(strings.Repeat("x", text.MaxStrLen+1))

	assert.Error(t, mouseCommand(frame, terminal.Mouse{X: 1, Y: 1, Secondary: true}))

	assert.Equal(t, []string{"abcd"}, frameText(frame))
}
