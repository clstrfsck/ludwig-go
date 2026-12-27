package ludwig

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

func TestCellHelpers(t *testing.T) {
	_, lines := contentLinesInFrame([]string{"a字e\u0301b字"})
	line := lines[0]

	assert.Equal(t, []int{1, 2, 4, 5, 5, 6, 8, 9}, []int{
		cellOf(line, 0, 1), cellOf(line, 0, 2), cellOf(line, 0, 3), cellOf(line, 0, 4),
		cellOf(line, 0, 5), cellOf(line, 0, 6), cellOf(line, 0, 7), cellOf(line, 0, 8),
	}, "a wide character takes two cells, a combining mark none, and past the text one each")
	assert.Equal(t, 1, cellOf(line, 1, 2))
	assert.Equal(t, 0, cellOf(line, 2, 2), "a column at the offset is off the left")

	assert.True(t, onScreen(line, 0, 3, 2), "字 fits in cells 2 and 3")
	assert.False(t, onScreen(line, 0, 2, 2), "字 does not fit in cell 2 alone")
	assert.True(t, onScreen(line, 1, 1, 2), "the first column of the window always counts")
	assert.Equal(t, 3, lastOnScreen(line, 0, 4), "e is in cell 4; the combining mark after it would start cell 5")
	assert.Equal(t, 2, offsetToShow(line, 0, 4, 6), "the smallest offset that shows the second 字")
	assert.Equal(t, 1, fittingChars(line, 1, 2, 2), "字 would only half fit after a")
}

// rowCells returns the first n cells of row y (1-based) as drawn, with an
// empty string for the cell a wide character spills into. Unlike Row, which
// joins the cells, it shows a cell left empty or a character a cell out of
// place.
func rowCells(ft *fakeTerminal, y, n int) []string {
	return append([]string(nil), ft.cells[y-1][:n]...)
}

func wideFrame(t *testing.T, width int, lines []string) (*Frame, []*text.Line, *fakeTerminal) {
	t.Helper()
	ft := useFakeTerminal(t, width, 6)
	frame, textLines := screenFrame(t, width, 6, lines)
	Screen.load(textLines[0])
	return frame, textLines, ft
}

func TestDrawingWideCharacters(t *testing.T) {
	t.Run("TwoCellsEach", func(t *testing.T) {
		_, _, ft := wideFrame(t, 20, []string{"a字b🙂c"})
		assert.Equal(t, "a字b🙂c", ft.Row(1))
		assert.Equal(t, "", ft.cells[0][2], "the second cell of 字 is taken by it")
	})

	t.Run("NotHalfDrawnAtTheEdge", func(t *testing.T) {
		_, _, ft := wideFrame(t, 5, []string{"ab字字"})
		assert.Equal(t, []string{"a", "b", "字", "", " "}, rowCells(ft, 1, 5),
			"a wide character that would only half fit is left out")
	})

	t.Run("CombiningMarkJoinsItsLetter", func(t *testing.T) {
		_, _, ft := wideFrame(t, 20, []string{"e\u0301x"})
		assert.Equal(t, "e\u0301", ft.cells[0][0])
		assert.Equal(t, "x", ft.cells[0][1])
	})
}

func TestCursorAndScrollingWithWideCharacters(t *testing.T) {
	frame, lines, ft := wideFrame(t, 10, []string{strings.Repeat("字", 8), "next"})
	frame.Dot = text.MarkCreate(lines[0], 6, frame.Dot)

	Screen.Fixup(frame)

	require.True(t, onScreen(lines[0], frame.ScrOffset, frame.ScrWidth, 6), "Fixup should scroll Dot into view")
	x, _ := ft.CursorPos()
	assert.Equal(t, dotCell(frame), x)
	assert.LessOrEqual(t, x+1, 10, "the whole of the character under Dot is on screen")
	assert.Equal(t, strings.Repeat("字", 8-frame.ScrOffset), ft.Row(1),
		"the line is drawn from the first column in the window")
}

func TestEditingBesideWideCharacters(t *testing.T) {
	t.Run("Insert", func(t *testing.T) {
		frame, lines, ft := wideFrame(t, 20, []string{"字b"})
		frame.Dot = text.MarkCreate(lines[0], 2, frame.Dot)
		require.True(t, text.Insert(true, 1, text.NewStrFrom("x"), 1, frame.Dot))
		assert.Equal(t, []string{"字", "", "x", "b", " "}, rowCells(ft, 1, 5))
	})

	t.Run("InsertAWideCharacter", func(t *testing.T) {
		frame, lines, ft := wideFrame(t, 20, []string{"ab"})
		frame.Dot = text.MarkCreate(lines[0], 2, frame.Dot)
		require.True(t, text.Insert(true, 1, text.NewStrFrom("字"), 1, frame.Dot))
		assert.Equal(t, []string{"a", "字", "", "b", " "}, rowCells(ft, 1, 5))
	})

	t.Run("DeleteAWideCharacter", func(t *testing.T) {
		frame, lines, ft := wideFrame(t, 20, []string{"a字b"})
		frame.Dot = text.MarkCreate(lines[0], 2, frame.Dot)
		require.True(t, charcmdDelete(frame, LeadParamNone, 1, true))
		assert.Equal(t, []string{"a", "b", " ", " "}, rowCells(ft, 1, 4))
	})

	t.Run("Overtype", func(t *testing.T) {
		frame, lines, ft := wideFrame(t, 20, []string{"a字b"})
		frame.Dot = text.MarkCreate(lines[0], 2, frame.Dot)
		require.True(t, text.Overtype(true, 1, text.NewStrFrom("x"), 1, frame.Dot))
		assert.Equal(t, []string{"a", "x", "b", " "}, rowCells(ft, 1, 4),
			"no hole where the second cell of 字 was")
	})

	t.Run("OvertypeWithAWideCharacter", func(t *testing.T) {
		frame, lines, ft := wideFrame(t, 20, []string{"axyb"})
		frame.Dot = text.MarkCreate(lines[0], 2, frame.Dot)
		require.True(t, text.Overtype(true, 1, text.NewStrFrom("字"), 1, frame.Dot))
		assert.Equal(t, []string{"a", "字", "", "y", "b", " "}, rowCells(ft, 1, 6))
	})
}

func TestTypingAWideCharacter(t *testing.T) {
	const ctrlR = 18
	frame, lines, ft := wideFrame(t, 20, []string{"xyz"})
	terminal.NewIntroducer(CommandIntroducer)
	oldMode := editMode
	editMode = modeInsert
	t.Cleanup(func() { editMode = oldMode })
	ft.Type('a', '字', 'b', ctrlR)

	n, ok := typeTextEchoed(frame, 10)
	require.True(t, ok)
	assert.Equal(t, 2, n, "the wide character ends the run, since the echo cannot draw it")
	assert.Equal(t, []string{"a", "字", "", "x", "y", "z"}, rowCells(ft, 1, 6), "the line should be redrawn with it")

	Screen.Fixup(frame)
	n, ok = typeTextEchoed(frame, 10)
	require.True(t, ok)
	assert.Equal(t, 1, n)
	assert.Equal(t, "a字bxyz", lines[0].Str.Slice(1, lines[0].Used))
	assert.Equal(t, []string{"a", "字", "", "b", "x", "y", "z"}, rowCells(ft, 1, 7),
		"the echo after a wide character should land after it")
}

func TestHighlightedLineWithWideCharacters(t *testing.T) {
	if !syntaxEnabled {
		syntaxInitPlain()
	}
	h := syntaxDetectFilename("x.go")
	require.NotNil(t, h)
	ft := useFakeTerminal(t, 11, 6)
	frame, lines := screenFrame(t, 11, 6, []string{`s := "字字字字"`})
	frame.Highlighter = h
	syntaxHighlightFrame(frame, h)

	Screen.load(lines[0])

	assert.Equal(t, []string{"\"", "字", "", "字", "", " "}, rowCells(ft, 1, 11)[5:],
		"a third 字 would only half fit in eleven cells")
}

// rowStyles returns the syntax styles of the first n cells of row y, 0 for
// a cell written in none.
func rowStyles(ft *fakeTerminal, y, n int) []int {
	styles := make([]int, n)
	for x := range styles {
		styles[x] = ft.styled[[2]int{x + 1, y}]
	}
	return styles
}

// Runs start at columns, and a wide character takes two cells, so each run
// after one must be drawn a cell further on, whether or not the line is
// scrolled sideways.
func TestHighlightedRunsFollowWideCharacters(t *testing.T) {
	initTextMateTestTheme(t)
	h := syntaxDetectFilename("x.go")
	require.NotNil(t, h)
	plain := 0
	str, constant, operator := textMateTestStyle("string"), textMateTestStyle("constant"), textMateTestStyle("operator")
	tests := []struct {
		offset int
		cells  []string
		styles []int
	}{
		{0,
			[]string{"x", " ", ":", "=", " ", "\"", "字", "", "字", "", "\"", " ", "+", " ", "1"},
			[]int{plain, plain, operator, operator, plain, str, str, str, str, str, str, plain, operator, plain, constant}},
		{6,
			[]string{"字", "", "字", "", "\"", " ", "+", " ", "1"},
			[]int{str, str, str, str, str, plain, operator, plain, constant}},
	}
	for _, tc := range tests {
		ft := useFakeTerminal(t, 20, 6)
		frame, lines := screenFrame(t, 20, 6, []string{`x := "字字" + 1`})
		frame.ScrOffset = tc.offset
		frame.Dot = text.MarkCreate(lines[0], tc.offset+1, frame.Dot)
		syntaxHighlightFrame(frame, h)

		Screen.load(lines[0])

		assert.Equal(t, tc.cells, rowCells(ft, 1, len(tc.cells)), "offset %d", tc.offset)
		assert.Equal(t, tc.styles, rowStyles(ft, 1, len(tc.styles)), "offset %d", tc.offset)
	}
}

func TestWindowLeftKeepsDotOnScreen(t *testing.T) {
	frame, lines, _ := wideFrame(t, 10, []string{strings.Repeat("字", 12)})
	frame.Dot = text.MarkCreate(lines[0], 9, frame.Dot)
	Screen.Fixup(frame)
	require.Positive(t, frame.ScrOffset)

	require.True(t, windowCommand(frame, CmdWindowLeft, LeadParamNone, 0, true))

	assert.True(t, onScreen(lines[0], frame.ScrOffset, frame.ScrWidth, frame.Dot.Col),
		"Dot should be moved back onto the screen, by cells not columns")
}

func TestTypingBesideWideCharactersAndMarks(t *testing.T) {
	const ctrlR = 18
	for _, tc := range []struct {
		name   string
		mode   keyboardMode
		line   string
		col    int
		stored string
		cells  []string
	}{
		{"OvertypeAWideCharacter", modeOvertype, "a字b", 2, "axb", []string{"a", "x", "b"}},
		{"InsertBeforeACombiningMark", modeInsert, "e\u0301x", 2, "ea\u0301x", []string{"e", "a\u0301", "x"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, lines, ft := wideFrame(t, 20, []string{tc.line})
			terminal.NewIntroducer(CommandIntroducer)
			oldMode := editMode
			editMode = tc.mode
			t.Cleanup(func() { editMode = oldMode })
			frame.Dot = text.MarkCreate(lines[0], tc.col, frame.Dot)
			ft.Type(int(tc.stored[tc.col-1]), ctrlR)

			_, ok := typeText(frame, 10)

			require.True(t, ok)
			assert.Equal(t, tc.stored, lines[0].Str.Slice(1, lines[0].Used))
			assert.Equal(t, tc.cells, ft.cells[0][:len(tc.cells)], "the screen should match the line")
			// While a key is waiting, typing leaves the cursor to the main
			// loop, which fixes the screen up before the next command.
			Screen.Fixup(frame)
			x, _ := ft.CursorPos()
			assert.Equal(t, dotCell(frame), x, "the cursor should be after the typed character")
		})
	}
}

func TestWindowRightOnALongWideLine(t *testing.T) {
	frame, lines, _ := wideFrame(t, 10, []string{strings.Repeat("字", text.MaxStrLen)})
	frame.Dot = text.MarkCreate(lines[0], text.MaxStrLen, frame.Dot)
	Screen.Fixup(frame)
	require.True(t, onScreen(lines[0], frame.ScrOffset, frame.ScrWidth, text.MaxStrLen))
	before := frame.ScrOffset

	require.True(t, windowCommand(frame, CmdWindowRight, LeadParamNone, 0, true))

	assert.GreaterOrEqual(t, frame.ScrOffset, before, "window-right must never move the window left")
	assert.True(t, onScreen(lines[0], frame.ScrOffset, frame.ScrWidth, frame.Dot.Col))
}

func TestCombiningMarkAtTheLeftEdge(t *testing.T) {
	frame, lines, ft := wideFrame(t, 20, []string{"e\u0301xy"})
	frame.ScrOffset = 1
	Screen.drawLine(lines[0])

	assert.Equal(t, " \u0301", ft.cells[0][0], "the mark is drawn over a space, as its base is off the left")
	assert.Equal(t, "x", ft.cells[0][1])
	assert.Equal(t, 2, cellOf(lines[0], 1, 3), "and so takes a cell")
	assert.Equal(t, cellOf(lines[0], 0, 2), cellOf(lines[0], 0, 3),
		"with its base on screen it takes no cell of its own")
}

func TestPromptWithWideCharacters(t *testing.T) {
	const del = 127
	for _, tc := range []struct {
		name  string
		width int
		keys  []int
		reply string
		cells []string
	}{
		{"RuboutErasesBothCells", 20, []int{'字', del, 'a', 13}, "a", []string{"P", ":", " ", "a", " ", " "}},
		{"RuboutThenAWideCharacter", 20, []int{'a', del, '字', 13}, "字", []string{"P", ":", " ", "字", "", " "}},
		{"RuboutKeepsTheBaseOfAMark", 20, []int{'e', '\u0301', del, 13}, "e", []string{"P", ":", " ", "e", " ", " "}},
		{"ScrollsByWholeCharacters", 8, []int{'字', '字', 'b', 13}, "字字b", []string{"P", ":", " ", "字", "", "b", " ", " "}},
		{"ScrollsAMarkOffWithItsBase", 7, []int{'e', '\u0301', 'a', 'b', 'c', 13}, "e\u0301abc", []string{"P", ":", " ", "a", "b", "c", " "}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ft := useFakeTerminal(t, tc.width, 5)
			ft.Type(tc.keys...)
			terminal.MoveCurs(1, 5)

			reply, n := terminal.GetInput("P: ", 10)

			assert.Equal(t, tc.reply, reply.Slice(1, n))
			assert.Equal(t, tc.cells, rowCells(ft, 5, len(tc.cells)))
		})
	}
}

func TestDisplayStrClearsAHalfFittingCell(t *testing.T) {
	ft := useFakeTerminal(t, 3, 5)
	terminal.MoveCurs(1, 1)
	terminal.DisplayStr("XXX", false)
	terminal.MoveCurs(1, 1)

	terminal.DisplayStr("ab字", true)

	assert.Equal(t, []string{"a", "b", " "}, rowCells(ft, 1, 3),
		"字 does not fit, and the cell it would start in must not keep its old X")
}

// TestOffsetSearchesMatchSteppingOneColumnAtATime checks offsetToShow and
// offsetInStepsToShow, which skip ahead, against moving the window right a
// column or a step at a time, over lines mixing one-cell and wide characters
// and combining marks.
func TestOffsetSearchesMatchSteppingOneColumnAtATime(t *testing.T) {
	stepToShow := func(line *text.Line, offset, width, col int) int {
		for !onScreen(line, offset, width, col) {
			offset++
		}
		return offset
	}
	stepInChunksToShow := func(line *text.Line, offset, width, step, limit, col int) int {
		for !onScreen(line, offset, width, col) {
			offset = min(max(min(offset+step, limit), offset+1), col-1)
		}
		return offset
	}

	pieces := []string{"a", "字", "́", "b", "🙂"}
	seed := uint32(1)
	next := func(n int) int {
		seed = seed*1664525 + 1013904223
		return int(seed>>16) % n
	}
	for range 2000 {
		var b strings.Builder
		b.WriteString("x")
		for range 1 + next(60) {
			b.WriteString(pieces[next(len(pieces))])
		}
		_, lines := contentLinesInFrame([]string{b.String()})
		line := lines[0]
		width := 1 + next(12)
		step := 1 + next(width+3)
		limit := next(line.Used + 5)
		col := 1 + next(line.Used+3)
		// Half the windows start within a few columns of col, where a step
		// can overshoot it.
		offset := next(col)
		if next(2) == 0 {
			offset = max(col-1-next(4), 0)
		}

		assert.Equal(t, stepToShow(line, offset, width, col), offsetToShow(line, offset, width, col),
			"offsetToShow(%q, %d, %d, %d)", b.String(), offset, width, col)
		assert.Equal(t, stepInChunksToShow(line, offset, width, step, limit, col),
			offsetInStepsToShow(line, offset, width, step, limit, col),
			"offsetInStepsToShow(%q, %d, %d, %d, %d, %d)", b.String(), offset, width, step, limit, col)
	}
}

func TestShowingTheEndOfALongLineIsQuick(t *testing.T) {
	for _, s := range []string{"x", "字"} {
		frame, lines, _ := wideFrame(t, 80, []string{strings.Repeat(s, text.MaxStrLen)})
		frame.Dot = text.MarkCreate(lines[0], text.MaxStrLen, frame.Dot)

		done := make(chan struct{})
		go func() {
			Screen.Fixup(frame)
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatalf("showing the end of a line of %d %q took over 2s", text.MaxStrLen, s)
		}
		assert.True(t, onScreen(lines[0], frame.ScrOffset, frame.ScrWidth, text.MaxStrLen))
	}
}
