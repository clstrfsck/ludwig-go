// Tests for the mouse: clicks and the wheel, which arrive as the MOUSE key.

package ludwig

import (
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

func TestTheMouseIsIgnoredWhereNothingUsesIt(t *testing.T) {
	t.Run("AtAYesOrNoQuestion", func(t *testing.T) {
		ft := useFakeTerminal(t, 20, 6)
		_, lines := screenFrame(t, 20, 6, []string{"text"})
		Screen.load(lines[0])
		ft.Click(2, 1)
		ft.Type('Y')

		got := Screen.verify(frameOf(lines[0].Frame()), "Sure? ")

		require.False(t, terminal.Interrupted(), "the test ran out of keys")
		assert.Equal(t, verifyReplyYes, got)
	})

	t.Run("AtAPrompt", func(t *testing.T) {
		ft := useFakeTerminal(t, 20, 6)
		ft.Click(2, 1)
		ft.TypeString("ab")
		ft.Wheel(1, 2, 1)
		ft.Type(13)

		got, n := terminal.GetInput("P: ", 10)

		assert.Equal(t, "ab", got.Slice(1, n))
	})

	t.Run("InACommandBeingTyped", func(t *testing.T) {
		ft := useFakeTerminal(t, 20, 6)
		ft.Click(2, 1)
		ft.Type('J')
		ps := &parseState{}

		require.True(t, nextKey(ps))

		assert.Equal(t, int('J'), ps.key)
	})
}

func TestColAtCell(t *testing.T) {
	tests := []struct {
		name   string
		text   string
		offset int
		cells  []int // the column at each cell from 1
	}{
		{"OneCellEach", "abc", 0, []int{1, 2, 3, 4, 5}},
		{"BothCellsOfAWideCharacter", "a字b", 0, []int{1, 2, 2, 3, 4}},
		{"ACombiningMarkIsNotAColumn", "e\u0301x", 0, []int{1, 3, 4}},
		{"FromAnOffset", "ab字c", 2, []int{3, 3, 4, 5}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, lines := contentLinesInFrame([]string{tc.text})
			var got []int
			for cell := 1; cell <= len(tc.cells); cell++ {
				got = append(got, colAtCell(lines[0], tc.offset, cell))
			}
			assert.Equal(t, tc.cells, got)
		})
	}
}

func TestColAtCellUndoesCellOf(t *testing.T) {
	_, lines := contentLinesInFrame([]string{"a字e\u0301\tz"})
	for col := 1; col <= 8; col++ {
		if charCells(lines[0], col) == 0 {
			continue
		}
		assert.Equal(t, col, colAtCell(lines[0], 0, cellOf(lines[0], 0, col)), "column %d", col)
	}
}

func TestTextAt(t *testing.T) {
	type place struct {
		line     int // index into the lines, or -1 for none
		col      int
		inWindow bool
	}
	at := func(lines []*text.Line, x, y int) place {
		line, col, in := Screen.textAt(x, y)
		for i, l := range lines {
			if l == line {
				return place{i, col, in}
			}
		}
		return place{-1, col, in}
	}

	t.Run("ALineAndColumn", func(t *testing.T) {
		useFakeTerminal(t, 20, 6)
		frame, lines := screenFrame(t, 20, 6, []string{"one", "two"})
		Screen.Fixup(frame)
		row := lines[1].ScrRowNr()

		assert.Equal(t, place{1, 2, true}, at(lines, 2, row))
		assert.Equal(t, place{1, 9, true}, at(lines, 9, row), "past the end of the line")
		assert.Equal(t, place{-1, 0, true}, at(lines, 2, row+1), "the null line")
		assert.Equal(t, place{-1, 0, true}, at(lines, 2, row+2), "below the null line")
		assert.Equal(t, place{-1, 0, false}, at(lines, 2, lines[0].ScrRowNr()-1), "above the window")
	})

	t.Run("TheGutter", func(t *testing.T) {
		useFakeTerminal(t, 20, 6)
		frame, lines := screenFrame(t, 20, 6, []string{"one", "two"})
		frame.Options.Set(text.OptLineNumbers)
		Screen.Fixup(frame)
		gutter := gutterWidth(frame)
		row := lines[0].ScrRowNr()

		assert.Equal(t, place{0, 1, true}, at(lines, 1, row))
		assert.Equal(t, place{0, 1, true}, at(lines, gutter, row))
		assert.Equal(t, place{0, 3, true}, at(lines, gutter+3, row))
	})

	t.Run("AWindowScrolledRight", func(t *testing.T) {
		useFakeTerminal(t, 20, 6)
		frame, lines := screenFrame(t, 20, 6, []string{strings.Repeat("x", 40)})
		frame.Dot = text.MarkCreate(lines[0], 35, frame.Dot)
		Screen.Fixup(frame)
		require.Positive(t, frame.ScrOffset)

		assert.Equal(t, place{0, frame.ScrOffset + 1, true}, at(lines, 1, lines[0].ScrRowNr()))
	})

	t.Run("TheGutterOfAWindowScrolledRight", func(t *testing.T) {
		useFakeTerminal(t, 20, 6)
		frame, lines := screenFrame(t, 20, 6, []string{strings.Repeat("x", 40)})
		frame.Options.Set(text.OptLineNumbers)
		frame.Dot = text.MarkCreate(lines[0], 35, frame.Dot)
		Screen.Fixup(frame)
		require.Positive(t, frame.ScrOffset)

		assert.Equal(t, place{0, 1, true}, at(lines, gutterWidth(frame), lines[0].ScrRowNr()))
	})

	t.Run("RightOfANarrowWindow", func(t *testing.T) {
		useFakeTerminal(t, 20, 6)
		frame, lines := screenFrame(t, 10, 6, []string{"one"})
		Screen.Fixup(frame)

		assert.Equal(t, place{0, 10, true}, at(lines, 10, lines[0].ScrRowNr()))
		assert.Equal(t, place{-1, 0, false}, at(lines, 11, lines[0].ScrRowNr()))
	})

	t.Run("AMessageRow", func(t *testing.T) {
		useFakeTerminal(t, 20, 6)
		frame, lines := screenFrame(t, 20, 6, []string{"one"})
		Screen.Fixup(frame)
		Screen.MsgRow = lines[0].ScrRowNr()

		assert.Equal(t, place{-1, 0, false}, at(lines, 1, lines[0].ScrRowNr()))
	})
}

// mouseScreen shows lines on a fake terminal 20 by 6, in screen mode, with
// Dot at the start of the line lineIdx.
func mouseScreen(t *testing.T, lines []string, lineIdx int) (*Frame, []*text.Line, *fakeTerminal) {
	t.Helper()
	ft := useFakeTerminal(t, 20, 6)
	frame, textLines := screenFrame(t, 20, 6, lines)
	frame.Dot = text.MarkCreate(textLines[lineIdx], 1, frame.Dot)
	Screen.Fixup(frame)
	return frame, textLines, ft
}

func numberedLines(n int) []string {
	var lines []string
	for i := range n {
		lines = append(lines, strconv.Itoa(i+1))
	}
	return lines
}

func TestAClickMovesDot(t *testing.T) {
	frame, lines, ft := mouseScreen(t, []string{"one", "two"}, 0)
	frame.Dot.Col = 2

	mouseCommand(frame, terminal.Mouse{X: 3, Y: lines[1].ScrRowNr()})

	assert.Equal(t, lines[1], frame.Dot.Line)
	assert.Equal(t, 3, frame.Dot.Col)
	equals := frame.Marks[text.MarkEquals]
	require.NotNil(t, equals)
	assert.Equal(t, [2]any{lines[0], 2}, [2]any{equals.Line, equals.Col}, "Equals is where Dot was")
	assert.Zero(t, ft.beeps)
}

func TestAClickOnTheNullLineBeeps(t *testing.T) {
	frame, lines, ft := mouseScreen(t, []string{"one"}, 0)
	nullRow := lines[0].ScrRowNr() + 1

	mouseCommand(frame, terminal.Mouse{X: 3, Y: nullRow})
	mouseCommand(frame, terminal.Mouse{X: 3, Y: nullRow + 1})

	assert.Equal(t, 2, ft.beeps)
	assert.Equal(t, lines[0], frame.Dot.Line, "Dot is left alone")
	assert.Nil(t, frame.Marks[text.MarkEquals])
}

func TestAClickOutsideTheWindowDoesNothing(t *testing.T) {
	ft := useFakeTerminal(t, 20, 6)
	frame, lines := screenFrame(t, 10, 6, []string{"one"})
	Screen.Fixup(frame)

	mouseCommand(frame, terminal.Mouse{X: 15, Y: lines[0].ScrRowNr()})

	assert.Equal(t, 1, frame.Dot.Col)
	assert.Zero(t, ft.beeps)
}

func TestTheWheel(t *testing.T) {
	t.Run("ScrollsDown", func(t *testing.T) {
		frame, lines, _ := mouseScreen(t, numberedLines(30), 0)
		top := lines[0].Number()

		mouseCommand(frame, terminal.Mouse{X: 1, Y: 1, Wheel: 1})
		Screen.Fixup(frame)

		assert.Equal(t, top+wheelLines, Screen.TopLine.Number(), "the window moves down a step")
		assert.Equal(t, Screen.TopLine, frame.Dot.Line, "Dot, scrolled off the top, moves to it")
	})

	t.Run("KeepsDotOutOfTheMargins", func(t *testing.T) {
		useFakeTerminal(t, 20, 12)
		frame, lines := screenFrame(t, 20, 12, numberedLines(60))
		frame.MarginTop, frame.MarginBottom = 2, 2
		Screen.Fixup(frame)

		mouseCommand(frame, terminal.Mouse{X: 1, Y: 1, Wheel: 1})
		top := Screen.TopLine
		Screen.Fixup(frame)

		assert.Equal(t, lines[wheelLines], top, "the window moves down a step")
		assert.Equal(t, top, Screen.TopLine, "and stays there")
		assert.Equal(t, 2, frame.Dot.Line.ScrRowNr()-Screen.TopLine.ScrRowNr(), "Dot is just below the top margin")
	})

	t.Run("LeavesAVisibleDotAlone", func(t *testing.T) {
		frame, lines, _ := mouseScreen(t, numberedLines(30), 0)
		down := terminal.Mouse{X: 1, Y: 1, Wheel: 1}
		mouseCommand(frame, down)
		frame.Dot = text.MarkCreate(lines[4], 1, frame.Dot)
		Screen.Fixup(frame)
		dotRow := frame.Dot.Line.ScrRowNr()

		mouseCommand(frame, terminal.Mouse{X: 1, Y: 1, Wheel: -1})
		Screen.Fixup(frame)

		assert.Equal(t, lines[4], frame.Dot.Line)
		assert.Equal(t, dotRow+wheelLines, frame.Dot.Line.ScrRowNr(), "the text moves down under Dot")
	})

	t.Run("ScrollsUpAndKeepsDotsColumn", func(t *testing.T) {
		frame, lines, _ := mouseScreen(t, numberedLines(30), 0)
		down := terminal.Mouse{X: 1, Y: 1, Wheel: 1}
		for range len(lines) {
			if Screen.BotLine == lines[11] {
				break
			}
			mouseCommand(frame, down)
		}
		frame.Dot = text.MarkCreate(lines[11], 2, frame.Dot)
		Screen.Fixup(frame)
		require.Equal(t, Screen.BotLine, lines[11], "Dot must be on the bottom row")

		mouseCommand(frame, terminal.Mouse{X: 1, Y: 1, Wheel: -1})
		Screen.Fixup(frame)

		assert.Equal(t, Screen.BotLine, frame.Dot.Line, "Dot, scrolled off the bottom, moves to it")
		assert.Equal(t, lines[11-wheelLines], frame.Dot.Line)
		assert.Equal(t, 2, frame.Dot.Col)
	})
}

func TestTheMouseKeyRunsTheMouseCommand(t *testing.T) {
	commandFrame(t)
	UserKeyInitialize()

	assert.Equal(t, CmdMouse, CmdTable.binding(terminal.MouseKey).Command)
}

func TestTheMouseCommandActsOnTheLastEvent(t *testing.T) {
	frame, ed, ft := commandFrame(t, "one", "two")
	Screen.Fixup(frame)
	ft.Click(3, frame.LineFromNumber(2).ScrRowNr())
	require.Equal(t, terminal.MouseKey, terminal.GetKey())

	_, ok := ed.Execute(frame, CmdMouse, LeadParamNone, 1, nil, false)

	assert.True(t, ok)
	assert.Equal(t, [2]int{2, 3}, [2]int{frame.Dot.Line.Number(), frame.Dot.Col})
	assert.Empty(t, ft.Shown())
}

func TestTheMouseCommandReportsAFailure(t *testing.T) {
	frame, ed, ft := commandFrame(t, "one", "two")
	Screen.Fixup(frame)
	ft.keys = append(ft.keys, terminal.MouseKey)
	ft.mice = append(ft.mice, terminal.Mouse{X: 1, Y: 1, Secondary: true})
	require.Equal(t, terminal.MouseKey, terminal.GetKey())

	_, ok := ed.Execute(frame, CmdMouse, LeadParamNone, 1, nil, false)

	assert.False(t, ok)
	assert.Equal(t, MsgNothingToPaste, ft.Shown())
}

func TestAClickIsOnlyForTheFrameOnTheScreen(t *testing.T) {
	t.Run("AnotherFrame", func(t *testing.T) {
		_, lines, _ := mouseScreen(t, []string{"one", "two"}, 0)
		other, otherLines := contentLinesInFrame([]string{"other"})

		require.NoError(t, mouseCommand(other, terminal.Mouse{X: 2, Y: lines[1].ScrRowNr()}))

		assert.Equal(t, [2]any{otherLines[0], 1}, markAt(other.Dot))
	})

	t.Run("NotInScreenMode", func(t *testing.T) {
		frame, lines, _ := mouseScreen(t, []string{"one", "two"}, 0)
		terminal.LudwigMode = terminal.LudwigBatch

		require.NoError(t, mouseCommand(frame, terminal.Mouse{X: 2, Y: lines[1].ScrRowNr()}))

		assert.Equal(t, [2]any{lines[0], 1}, markAt(frame.Dot))
	})
}

func TestMouseParameter(t *testing.T) {
	old := mouseReporting
	t.Cleanup(func() { mouseReporting = old })
	ft := useFakeTerminal(t, 20, 6)
	frame, _ := screenFrame(t, 20, 6, []string{"one"})

	require.NoError(t, setParams(frame, "P=OFF"))
	assert.False(t, mouseReporting)
	assert.False(t, ft.mouseOn, "the terminal is told at once")

	require.NoError(t, setParams(frame, "P=on,K=I"))
	assert.True(t, mouseReporting, "the value may be in either case and followed by more")
	assert.True(t, ft.mouseOn)

	assert.Equal(t, MsgMouseError, setParams(frame, "P=MAYBE"))
	assert.True(t, mouseReporting, "a bad value changes nothing")
}

func TestMouseParameterOutsideScreenMode(t *testing.T) {
	old := mouseReporting
	t.Cleanup(func() { mouseReporting = old })
	ft := useFakeTerminal(t, 20, 6)
	terminal.LudwigMode = terminal.LudwigBatch
	frame, _ := screenFrame(t, 20, 6, []string{"one"})

	require.NoError(t, setParams(frame, "P=ON"))

	assert.True(t, mouseReporting)
	assert.False(t, ft.mouseOn, "only screen mode has a mouse")
}
