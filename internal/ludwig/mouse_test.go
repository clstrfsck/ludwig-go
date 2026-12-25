// Tests for the mouse: clicks and the wheel, which arrive as the MOUSE key.

package ludwig

import (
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

		got := Screen.verify(frameOf(lines[0].Group.Frame), "Sure? ")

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
		row := lines[1].ScrRowNr

		assert.Equal(t, place{1, 2, true}, at(lines, 2, row))
		assert.Equal(t, place{1, 9, true}, at(lines, 9, row), "past the end of the line")
		assert.Equal(t, place{-1, 0, true}, at(lines, 2, row+1), "the null line")
		assert.Equal(t, place{-1, 0, true}, at(lines, 2, row+2), "below the null line")
		assert.Equal(t, place{-1, 0, false}, at(lines, 2, lines[0].ScrRowNr-1), "above the window")
	})

	t.Run("TheGutter", func(t *testing.T) {
		useFakeTerminal(t, 20, 6)
		frame, lines := screenFrame(t, 20, 6, []string{"one", "two"})
		frame.Options.Set(text.OptLineNumbers)
		Screen.Fixup(frame)
		gutter := gutterWidth(frame)
		row := lines[0].ScrRowNr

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

		assert.Equal(t, place{0, frame.ScrOffset + 1, true}, at(lines, 1, lines[0].ScrRowNr))
	})

	t.Run("RightOfANarrowWindow", func(t *testing.T) {
		useFakeTerminal(t, 20, 6)
		frame, lines := screenFrame(t, 10, 6, []string{"one"})
		Screen.Fixup(frame)

		assert.Equal(t, place{-1, 0, false}, at(lines, 15, lines[0].ScrRowNr))
	})

	t.Run("AMessageRow", func(t *testing.T) {
		useFakeTerminal(t, 20, 6)
		frame, lines := screenFrame(t, 20, 6, []string{"one"})
		Screen.Fixup(frame)
		Screen.MsgRow = lines[0].ScrRowNr

		assert.Equal(t, place{-1, 0, false}, at(lines, 1, lines[0].ScrRowNr))
	})
}
