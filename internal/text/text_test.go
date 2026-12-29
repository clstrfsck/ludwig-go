// Test file for functions in text.go

package text

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Helper functions for text tests

// setupLinkedLines creates a frame of count blank lines, followed by the
// end-of-page line.
func setupLinkedLines(count int) (*Frame, []*Line) {
	lines := make([]*Line, count)
	for i := range lines {
		lines[i] = &Line{Str: *NewBlankStr(MaxStrLen)}
	}
	return newTestFrame(lines), lines
}

// TestReturnCol tests Line.ReturnCol
func TestReturnCol(t *testing.T) {
	t.Run("ColumnBeforeMarginLeft", func(t *testing.T) {
		frame, _ := emptyTestFrame()
		frame.MarginLeft = 10

		newCol := frame.FirstLine().ReturnCol(5, false)
		assert.Equal(t, 1, newCol, "Expected column 1 when curCol < MarginLeft")
	})

	t.Run("ColumnAtOrAfterMarginLeft", func(t *testing.T) {
		frame, _ := emptyTestFrame()
		frame.MarginLeft = 10

		newCol := frame.FirstLine().ReturnCol(15, false)
		assert.Equal(t, 10, newCol, "Expected column to be MarginLeft")
	})

	t.Run("AutoIndentDisabled", func(t *testing.T) {
		frame, lines := contentLinesFrame([]string{"", "    A     "})
		frame.MarginLeft = 5
		frame.Options = 0 // No auto-indent

		newCol := lines[0].ReturnCol(10, false)
		assert.Equal(t, 5, newCol, "Expected MarginLeft without auto-indent")
	})

	t.Run("AutoIndentEnabled", func(t *testing.T) {
		frame, _ := emptyTestFrame()
		frame.MarginLeft = 1
		frame.Options.Set(OptAutoIndent)

		// Put content on the current line with leading spaces
		for i := 1; i <= 4; i++ {
			frame.FirstLine().Str.Set(i, ' ')
		}
		frame.FirstLine().Str.Set(5, 'A')
		frame.FirstLine().Used = 5

		// The function should find the first non-space character
		newCol := frame.FirstLine().ReturnCol(10, false)
		assert.Equal(t, 5, newCol, "Expected auto-indent to column 5")
	})
}

// TestRealizeNull tests Line.RealizeNull
func TestRealizeNull(t *testing.T) {
	t.Run("RealizeNullLine", func(t *testing.T) {
		frame, _ := setupLinkedLines(2)
		nullLine := frame.LastLine()

		// Create a dot mark (required for RealizeNull)
		dot := &Mark{
			Line: nullLine,
			Col:  1,
		}
		frame.Dot = dot

		nullLine.RealizeNull()
		assert.True(t, frame.TextModified, "Frame should be marked as modified")
	})
}

// TestTextInsert tests the TextInsert function
func TestTextInsert(t *testing.T) {
	t.Run("InsertIntoEmptyLine", func(t *testing.T) {
		frame, _ := emptyTestFrame()

		mark := &Mark{
			Line: frame.FirstLine(),
			Col:  1,
		}

		// Create a simple string to insert
		insertStr := NewBlankStr(MaxStrLen)
		insertStr.Set(1, 'H')
		insertStr.Set(2, 'i')

		result := Insert(false, 1, insertStr, 2, mark)
		assert.True(t, result, "TextInsert should succeed")
		assert.Equal(t, rune('H'), frame.FirstLine().Str.Get(1), "First character should be 'H'")
		assert.Equal(t, rune('i'), frame.FirstLine().Str.Get(2), "Second character should be 'i'")
		assert.Equal(t, 2, frame.FirstLine().Used, "Line.Used should be 2")
	})

	t.Run("InsertInMiddleOfLine", func(t *testing.T) {
		frame, _ := contentFrame("Hello")

		mark := &Mark{
			Line: frame.FirstLine(),
			Col:  4, // Insert before 'l'
		}

		insertStr := NewBlankStr(MaxStrLen)
		insertStr.Set(1, 'X')
		insertStr.Set(2, 'Y')

		result := Insert(false, 1, insertStr, 2, mark)
		assert.True(t, result, "TextInsert should succeed")
		assert.Equal(t, rune('H'), frame.FirstLine().Str.Get(1))
		assert.Equal(t, rune('e'), frame.FirstLine().Str.Get(2))
		assert.Equal(t, rune('l'), frame.FirstLine().Str.Get(3))
		assert.Equal(t, rune('X'), frame.FirstLine().Str.Get(4))
		assert.Equal(t, rune('Y'), frame.FirstLine().Str.Get(5))
		assert.Equal(t, rune('l'), frame.FirstLine().Str.Get(6))
		assert.Equal(t, rune('o'), frame.FirstLine().Str.Get(7))
	})

	t.Run("InsertMultipleCopies", func(t *testing.T) {
		frame, _ := emptyTestFrame()

		mark := &Mark{
			Line: frame.FirstLine(),
			Col:  1,
		}

		insertStr := NewBlankStr(MaxStrLen)
		insertStr.Set(1, 'A')

		result := Insert(false, 3, insertStr, 1, mark)
		assert.True(t, result, "TextInsert should succeed")
		assert.Equal(t, rune('A'), frame.FirstLine().Str.Get(1))
		assert.Equal(t, rune('A'), frame.FirstLine().Str.Get(2))
		assert.Equal(t, rune('A'), frame.FirstLine().Str.Get(3))
		assert.Equal(t, 3, frame.FirstLine().Used)
	})

	t.Run("InsertExceedsMaxLength", func(t *testing.T) {
		frame, _ := emptyTestFrame()

		mark := &Mark{
			Line: frame.FirstLine(),
			Col:  1,
		}

		insertStr := NewBlankStr(MaxStrLen)

		// Try to insert too much data
		result := Insert(false, 1, insertStr, MaxStrLen+10, mark)
		assert.False(t, result, "TextInsert should fail when exceeding MaxStrLen")
	})

	t.Run("InsertAtNullLine", func(t *testing.T) {
		frame, lines := setupLinkedLines(2)

		// Get the null line at the end
		nullLine := lines[1].Next()

		mark := &Mark{
			Line: nullLine,
			Col:  1,
		}

		// Create dot for frame (needed for RealizeNull)
		frame.Dot = &Mark{
			Line: nullLine,
			Col:  1,
		}

		insertStr := NewBlankStr(MaxStrLen)
		insertStr.Set(1, 'X')

		result := Insert(false, 1, insertStr, 1, mark)
		// This will realize the null line first
		assert.True(t, result, "TextInsert at null line should succeed")
	})
}

// TestTextOvertype tests the TextOvertype function
func TestTextOvertype(t *testing.T) {
	t.Run("OvertypeEmptyLine", func(t *testing.T) {
		frame, _ := emptyTestFrame()

		mark := &Mark{
			Line: frame.FirstLine(),
			Col:  1,
		}

		overtypeStr := NewBlankStr(MaxStrLen)
		overtypeStr.Set(1, 'A')
		overtypeStr.Set(2, 'B')

		result := Overtype(false, 1, overtypeStr, 2, mark)
		assert.True(t, result, "TextOvertype should succeed")
		assert.Equal(t, rune('A'), frame.FirstLine().Str.Get(1))
		assert.Equal(t, rune('B'), frame.FirstLine().Str.Get(2))
		assert.Equal(t, 2, frame.FirstLine().Used)
		assert.Equal(t, 3, mark.Col, "Mark should advance to column 3")
	})

	t.Run("OvertypeExistingContent", func(t *testing.T) {
		_, line := contentFrame("Hello")

		mark := &Mark{
			Line: line,
			Col:  2,
		}

		overtypeStr := NewBlankStr(MaxStrLen)
		overtypeStr.Set(1, 'X')
		overtypeStr.Set(2, 'Y')

		result := Overtype(false, 1, overtypeStr, 2, mark)
		assert.True(t, result, "TextOvertype should succeed")
		assert.Equal(t, rune('H'), line.Str.Get(1))
		assert.Equal(t, rune('X'), line.Str.Get(2))
		assert.Equal(t, rune('Y'), line.Str.Get(3))
		assert.Equal(t, rune('l'), line.Str.Get(4))
		assert.Equal(t, rune('o'), line.Str.Get(5))
		assert.Equal(t, 4, mark.Col, "Mark should advance")
	})

	t.Run("OvertypeMultipleCopies", func(t *testing.T) {
		frame, _ := emptyTestFrame()
		line := frame.FirstLine()

		mark := &Mark{
			Line: line,
			Col:  1,
		}

		overtypeStr := NewBlankStr(MaxStrLen)
		overtypeStr.Set(1, 'Z')

		result := Overtype(false, 5, overtypeStr, 1, mark)
		assert.True(t, result, "TextOvertype should succeed")
		for i := 1; i <= 5; i++ {
			assert.Equal(t, rune('Z'), line.Str.Get(i), "Character %d should be 'Z'", i)
		}
		assert.Equal(t, 6, mark.Col, "Mark should advance to column 6")
	})

	t.Run("OvertypeExceedsMaxLength", func(t *testing.T) {
		_, line := emptyTestFrame()

		mark := &Mark{
			Line: line,
			Col:  MaxStrLen - 5,
		}

		overtypeStr := NewBlankStr(MaxStrLen)

		result := Overtype(false, 1, overtypeStr, 20, mark)
		assert.False(t, result, "TextOvertype should fail when exceeding MaxStrLen")
	})
}

// TestTextRemove tests the TextRemove function
func TestDeleteChars(t *testing.T) {
	for _, c := range []struct {
		name  string
		col   int
		count int
		want  string
	}{
		{"FromTheMiddle", 3, 2, "abef"},
		{"ToTheEnd", 4, 3, "abc"},
		{"PastTheEnd", 5, 10, "abcd"},
		{"BeyondTheText", 9, 2, "abcdef"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, line := contentFrame("abcdef")
			other := MarkCreate(line, 6, nil)

			DeleteChars(&Mark{Line: line, Col: c.col}, c.count)

			assert.Equal(t, c.want, line.Str.Slice(1, line.Used))
			assert.Equal(t, 6, other.Col, "the line's marks stay where they are")
		})
	}
}

func TestDeletingNothingIsNotAStep(t *testing.T) {
	t.Cleanup(EndStep)
	frame, lines := historyFrame("abcdef")
	BeginStep(frame)
	DeleteChars(&Mark{Line: lines[0], Col: 3}, 0)
	DeleteChars(&Mark{Line: lines[0], Col: 9}, 2)
	EndStep()
	assert.Zero(t, frame.History.Steps())
}

func TestTextRemove(t *testing.T) {
	t.Run("RemoveWithinSingleLine", func(t *testing.T) {
		_, line := contentFrame("Hello World")

		markOne := &Mark{
			Line: line,
			Col:  7, // After "Hello "
		}
		markTwo := &Mark{
			Line: line,
			Col:  12, // After "Hello World"
		}

		result := Remove(markOne, markTwo)
		assert.True(t, result, "TextRemove should succeed")

		// Should have "Hello " left, but trailing spaces are trimmed
		assert.Equal(t, rune('H'), line.Str.Get(1))
		assert.Equal(t, rune('e'), line.Str.Get(2))
		assert.Equal(t, rune('l'), line.Str.Get(3))
		assert.Equal(t, rune('l'), line.Str.Get(4))
		assert.Equal(t, rune('o'), line.Str.Get(5))
		// The Used field gets trimmed to remove trailing spaces
		assert.Equal(t, 5, line.Used)
	})

	t.Run("RemoveFromStartOfLine", func(t *testing.T) {
		_, line := contentFrame("Test")

		markOne := &Mark{
			Line: line,
			Col:  1,
		}
		markTwo := &Mark{
			Line: line,
			Col:  3,
		}

		result := Remove(markOne, markTwo)
		assert.True(t, result, "TextRemove should succeed")

		// Should have "st" left
		assert.Equal(t, rune('s'), line.Str.Get(1))
		assert.Equal(t, rune('t'), line.Str.Get(2))
		assert.Equal(t, 2, line.Used)
	})

	t.Run("RemoveEntireLine", func(t *testing.T) {
		_, line := contentFrame("Test")

		markOne := &Mark{
			Line: line,
			Col:  1,
		}
		markTwo := &Mark{
			Line: line,
			Col:  5,
		}

		result := Remove(markOne, markTwo)
		assert.True(t, result, "TextRemove should succeed")
		assert.Equal(t, 0, line.Used, "Line should be empty")
	})

	t.Run("RemoveAcrossMultipleLines", func(t *testing.T) {
		_, lines := setupLinkedLines(3)

		// Set content on each line
		for i, content := range []string{"First line", "Second line", "Third line"} {
			for j, ch := range content {
				lines[i].Str.Set(j+1, ch)
			}
			lines[i].Used = len(content)
		}

		// Remove from middle of first line to middle of third line
		markOne := &Mark{
			Line: lines[0],
			Col:  7, // After "First "
		}
		markTwo := &Mark{
			Line: lines[2],
			Col:  7, // After "Third "
		}

		result := Remove(markOne, markTwo)
		assert.True(t, result, "TextRemove across lines should succeed")

		// After inter-line remove, the result is in markTwo.Line (lines[2])
		// It should have "First " + "line" (remainder of third line)
		// = "First line"
		resultLine := markTwo.Line
		assert.Equal(t, rune('F'), resultLine.Str.Get(1))
		assert.Equal(t, rune('i'), resultLine.Str.Get(2))
		assert.Equal(t, rune('r'), resultLine.Str.Get(3))
		assert.Equal(t, rune('s'), resultLine.Str.Get(4))
		assert.Equal(t, rune('t'), resultLine.Str.Get(5))
		assert.Equal(t, rune(' '), resultLine.Str.Get(6))
		assert.Equal(t, rune('l'), resultLine.Str.Get(7))
		assert.Equal(t, rune('i'), resultLine.Str.Get(8))
		assert.Equal(t, rune('n'), resultLine.Str.Get(9))
		assert.Equal(t, rune('e'), resultLine.Str.Get(10))
	})

	t.Run("RemoveFromStartOfFirstLineToEndOfSecondLine", func(t *testing.T) {
		_, lines := setupLinkedLines(3)

		// Set content on lines
		line1Content := "First"
		line2Content := "Second"
		for i, ch := range line1Content {
			lines[0].Str.Set(i+1, ch)
		}
		lines[0].Used = len(line1Content)
		for i, ch := range line2Content {
			lines[1].Str.Set(i+1, ch)
		}
		lines[1].Used = len(line2Content)

		// Remove from start of first line to end of second line
		markOne := &Mark{
			Line: lines[0],
			Col:  1,
		}
		markTwo := &Mark{
			Line: lines[1],
			Col:  7, // After "Second"
		}

		result := Remove(markOne, markTwo)
		assert.True(t, result, "TextRemove from start should succeed")

		// Result should be in markTwo.Line (lines[1]) and should be empty
		// because we removed everything from start of line 0 to end of line 1
		resultLine := markTwo.Line
		assert.Equal(t, 0, resultLine.Used, "Result line should be empty")
	})

	t.Run("RemoveEntireMiddleLine", func(t *testing.T) {
		_, lines := setupLinkedLines(3)

		// Set content
		for i, content := range []string{"AAA", "BBB", "CCC"} {
			for j, ch := range content {
				lines[i].Str.Set(j+1, ch)
			}
			lines[i].Used = len(content)
		}

		// Remove from end of first line to start of third line
		markOne := &Mark{
			Line: lines[0],
			Col:  4, // After "AAA"
		}
		markTwo := &Mark{
			Line: lines[2],
			Col:  1, // Before "CCC"
		}

		result := Remove(markOne, markTwo)
		assert.True(t, result, "TextRemove of middle line should succeed")

		// The result is in markTwo.Line (lines[2])
		// Should have "AAA" (from before markOne.Col) + "CCC" (from markTwo.Col onwards)
		resultLine := markTwo.Line
		assert.Equal(t, rune('A'), resultLine.Str.Get(1))
		assert.Equal(t, rune('A'), resultLine.Str.Get(2))
		assert.Equal(t, rune('A'), resultLine.Str.Get(3))
		assert.Equal(t, rune('C'), resultLine.Str.Get(4))
		assert.Equal(t, rune('C'), resultLine.Str.Get(5))
		assert.Equal(t, rune('C'), resultLine.Str.Get(6))
	})
}

// TestTextSplitLine tests the TextSplitLine function
func TestTextSplitLine(t *testing.T) {
	t.Run("SplitEmptyLine", func(t *testing.T) {
		frame, lines := setupLinkedLines(2)
		line := lines[0]

		// Create dot for frame (needed for split)
		frame.Dot = &Mark{
			Line: line,
			Col:  1,
		}

		mark := &Mark{
			Line: line,
			Col:  1,
		}

		var equalsMark *Mark
		equalsMark, result := SplitLine(mark, 1, equalsMark)
		assert.NoError(t, result, "TextSplitLine should succeed")
		assert.NotNil(t, equalsMark, "Equals mark should be created")
		assert.True(t, frame.TextModified, "Frame should be marked as modified")
	})

	t.Run("SplitLineWithContent", func(t *testing.T) {
		frame, lines := setupLinkedLines(2)
		line := lines[0]

		// Set content
		content := "Hello World"
		for i, ch := range content {
			line.Str.Set(i+1, ch)
		}
		line.Used = len(content)

		// Create dot for frame
		frame.Dot = &Mark{
			Line: line,
			Col:  1,
		}

		mark := &Mark{
			Line: line,
			Col:  7, // Split after "Hello "
		}

		var equalsMark *Mark
		equalsMark, result := SplitLine(mark, 1, equalsMark)
		assert.NoError(t, result, "TextSplitLine should succeed")
		assert.NotNil(t, equalsMark, "Equals mark should be created")
	})

	t.Run("CannotSplitNullLine", func(t *testing.T) {
		_, lines := setupLinkedLines(2)
		nullLine := lines[1].Next()

		mark := &Mark{
			Line: nullLine,
			Col:  1,
		}

		var equalsMark *Mark
		_, result := SplitLine(mark, 1, equalsMark)
		assert.Error(t, result, "Should not be able to split null line")
	})
}

// TestTextMove tests the TextMove function
func TestTextMove(t *testing.T) {
	t.Run("CopyALineBreakTwice", func(t *testing.T) {
		// From past the end of one line to the start of the next is only
		// the line break, so each copy is an empty line.
		frame, lines := contentLinesFrame([]string{"ab", "cd", "ef"})
		_, _, err := Move(true, 2, &Mark{Line: lines[0], Col: 5}, &Mark{Line: lines[1], Col: 1},
			&Mark{Line: lines[2], Col: 1}, nil, nil)
		require.NoError(t, err)
		var got []string
		for line := range frame.Lines() {
			got = append(got, line.text())
		}
		assert.Equal(t, []string{"ab", "cd", "", "", "ef", ""}, got)
		assert.NoError(t, frame.Check())
	})

	t.Run("CopySingleLine", func(t *testing.T) {
		frame, line := contentFrame("Hello")

		markOne := &Mark{
			Line: line,
			Col:  1,
		}
		markTwo := &Mark{
			Line: line,
			Col:  6,
		}
		dst := &Mark{
			Line: line,
			Col:  10,
		}

		// Create dot for frame
		frame.Dot = &Mark{
			Line: line,
			Col:  1,
		}

		var newStart, newEnd *Mark
		newStart, newEnd, result := Move(true, 1, markOne, markTwo, dst, newStart, newEnd)
		assert.NoError(t, result, "TextMove (copy) should succeed")
		assert.NotNil(t, newStart, "newStart should be set")
		assert.NotNil(t, newEnd, "newEnd should be set")
	})

	t.Run("MoveWithinSameLine", func(t *testing.T) {
		frame, line := contentFrame("Hello World")

		markOne := &Mark{
			Line: line,
			Col:  1,
		}
		markTwo := &Mark{
			Line: line,
			Col:  6,
		}
		dst := &Mark{
			Line: line,
			Col:  12,
		}

		// Create dot for frame
		frame.Dot = &Mark{
			Line: line,
			Col:  1,
		}

		var newStart, newEnd *Mark
		newStart, newEnd, result := Move(false, 1, markOne, markTwo, dst, newStart, newEnd)
		assert.NoError(t, result, "TextMove should succeed")
		assert.NotNil(t, newStart, "newStart should be set")
		assert.NotNil(t, newEnd, "newEnd should be set")
		assert.True(t, frame.TextModified, "Frame should be marked as modified")
	})

	t.Run("CopyZeroCount", func(t *testing.T) {
		_, line := contentFrame("Test")

		markOne := &Mark{
			Line: line,
			Col:  1,
		}
		markTwo := &Mark{
			Line: line,
			Col:  5,
		}
		dst := &Mark{
			Line: line,
			Col:  6,
		}

		var newStart, newEnd *Mark
		newStart, newEnd, result := Move(true, 0, markOne, markTwo, dst, newStart, newEnd)
		assert.NoError(t, result, "TextMove with count=0 should succeed")
		assert.Nil(t, newStart, "newStart should be unset when count is 0")
		assert.Nil(t, newEnd, "newEnd should be unset when count is 0")
	})

	t.Run("CopyAcrossMultipleLines", func(t *testing.T) {
		_, lines := setupLinkedLines(4)

		// Set content on first two lines
		line1Content := "First"
		line2Content := "Second"
		for i, ch := range line1Content {
			lines[0].Str.Set(i+1, ch)
		}
		lines[0].Used = len(line1Content)
		for i, ch := range line2Content {
			lines[1].Str.Set(i+1, ch)
		}
		lines[1].Used = len(line2Content)

		// Copy from first line to second line, paste at third line
		markOne := &Mark{
			Line: lines[0],
			Col:  1,
		}
		markTwo := &Mark{
			Line: lines[1],
			Col:  7, // After "Second"
		}
		dst := &Mark{
			Line: lines[2],
			Col:  1,
		}

		var newStart, newEnd *Mark
		newStart, newEnd, result := Move(true, 1, markOne, markTwo, dst, newStart, newEnd)
		assert.NoError(t, result, "TextMove (copy) across lines should succeed")
		assert.NotNil(t, newStart, "newStart should be set")
		assert.NotNil(t, newEnd, "newEnd should be set")

		// Original lines should be unchanged (copy, not move)
		assert.Equal(t, rune('F'), lines[0].Str.Get(1))
		assert.Equal(t, rune('i'), lines[0].Str.Get(2))
		assert.Equal(t, 5, lines[0].Used)
		assert.Equal(t, rune('S'), lines[1].Str.Get(1))
		assert.Equal(t, 6, lines[1].Used)
	})

	t.Run("MoveAcrossMultipleLines", func(t *testing.T) {
		frame, lines := setupLinkedLines(4)

		// Set content on first two lines
		line1Content := "AAA"
		line2Content := "BBB"
		for i, ch := range line1Content {
			lines[0].Str.Set(i+1, ch)
		}
		lines[0].Used = len(line1Content)
		for i, ch := range line2Content {
			lines[1].Str.Set(i+1, ch)
		}
		lines[1].Used = len(line2Content)

		// Move from first line to second line, paste at third line
		markOne := &Mark{
			Line: lines[0],
			Col:  2, // After "A"
		}
		markTwo := &Mark{
			Line: lines[1],
			Col:  3, // After "BB"
		}
		dst := &Mark{
			Line: lines[2],
			Col:  1,
		}

		var newStart, newEnd *Mark
		newStart, newEnd, result := Move(false, 1, markOne, markTwo, dst, newStart, newEnd)
		assert.NoError(t, result, "TextMove across lines should succeed")
		assert.NotNil(t, newStart, "newStart should be set")
		assert.NotNil(t, newEnd, "newEnd should be set")
		assert.True(t, frame.TextModified, "Frame should be marked as modified")
	})

	t.Run("MoveMultipleLinesWithCount", func(t *testing.T) {
		_, lines := setupLinkedLines(5)

		// Set content
		line1Content := "First"
		line2Content := "Second"
		for i, ch := range line1Content {
			lines[0].Str.Set(i+1, ch)
		}
		lines[0].Used = len(line1Content)
		for i, ch := range line2Content {
			lines[1].Str.Set(i+1, ch)
		}
		lines[1].Used = len(line2Content)

		// Copy multiple times
		markOne := &Mark{
			Line: lines[0],
			Col:  1,
		}
		markTwo := &Mark{
			Line: lines[1],
			Col:  4, // After "Sec"
		}
		dst := &Mark{
			Line: lines[3],
			Col:  1,
		}

		var newStart, newEnd *Mark
		newStart, newEnd, result := Move(true, 2, markOne, markTwo, dst, newStart, newEnd)
		assert.NoError(t, result, "TextMove with count=2 should succeed")
		assert.NotNil(t, newStart, "newStart should be set")
		assert.NotNil(t, newEnd, "newEnd should be set")
	})
}

// TestTextInsertTpar tests the TextInsertTpar function
func TestTextInsertTpar(t *testing.T) {
	t.Run("InsertSimpleTpar", func(t *testing.T) {
		frame, _ := emptyTestFrame()
		line := frame.FirstLine()

		mark := &Mark{
			Line: line,
			Col:  1,
		}

		// Create a simple TPar
		tpar := &TPar{
			Len: 5,
			Dlm: 0,
			Str: NewBlankStr(5),
			Nxt: nil,
			Con: nil,
		}
		tpar.Str.Set(1, 'H')
		tpar.Str.Set(2, 'e')
		tpar.Str.Set(3, 'l')
		tpar.Str.Set(4, 'l')
		tpar.Str.Set(5, 'o')

		var equalsMark *Mark
		equalsMark, result := InsertTpar(tpar, mark, equalsMark)
		assert.NoError(t, result, "TextInsertTpar should succeed")
		assert.NotNil(t, equalsMark, "Equals mark should be created")

		// Check content was inserted
		assert.Equal(t, rune('H'), line.Str.Get(1))
		assert.Equal(t, rune('e'), line.Str.Get(2))
		assert.Equal(t, rune('l'), line.Str.Get(3))
		assert.Equal(t, rune('l'), line.Str.Get(4))
		assert.Equal(t, rune('o'), line.Str.Get(5))
	})

	t.Run("InsertEmptyTpar", func(t *testing.T) {
		frame, _ := emptyTestFrame()
		line := frame.FirstLine()

		mark := &Mark{
			Line: line,
			Col:  1,
		}

		tpar := &TPar{
			Len: 0,
			Dlm: 0,
			Str: NewBlankStr(0),
			Nxt: nil,
			Con: nil,
		}

		var equalsMark *Mark
		equalsMark, result := InsertTpar(tpar, mark, equalsMark)
		assert.NoError(t, result, "TextInsertTpar with empty tpar should succeed")
		assert.NotNil(t, equalsMark, "Equals mark should be created")
	})

	t.Run("InsertMultiLineTpar", func(t *testing.T) {
		frame, _ := emptyTestFrame()
		line := frame.FirstLine()

		// Set some initial content on the line
		line.Str.Assign("Hello World")
		line.Used = line.Str.TrimmedLen(' ', MaxStrLen)

		var mark *Mark
		mark = MarkCreate(line, 7, mark) // Mark after space

		// Create a multi-line TPar chain
		// First tpar (the head)
		tpar1 := &TPar{
			Len: 6,
			Dlm: 0,
			Str: NewBlankStr(6),
			Nxt: nil,
			Con: nil,
		}
		tpar1.Str.Assign("Line1")
		tpar1.Len = tpar1.Str.TrimmedLen(' ', MaxStrLen)

		// Second tpar - middle line
		tpar2 := &TPar{
			Len: 5,
			Dlm: 0,
			Str: NewBlankStr(5),
			Nxt: nil,
			Con: nil,
		}
		tpar2.Str.Assign("Line2")
		tpar2.Len = tpar2.Str.TrimmedLen(' ', MaxStrLen)

		// Third tpar - last line (the tail)
		tpar3 := &TPar{
			Len: 5,
			Dlm: 0,
			Str: NewBlankStr(5),
			Nxt: nil,
			Con: nil,
		}
		tpar3.Str.Assign("Line3")
		tpar3.Len = tpar3.Str.TrimmedLen(' ', MaxStrLen)

		// Link them: tpar1.Con -> tpar2, tpar2.Con -> tpar3
		tpar1.Con = tpar2
		tpar2.Con = tpar3

		var equalsMark *Mark
		equalsMark, result := InsertTpar(tpar1, mark, equalsMark)
		assert.NoError(t, result, "TextInsertTpar with multi-line tpar should succeed")
		assert.NotNil(t, equalsMark, "Equals mark should be created")
		assert.True(t, frame.TextModified, "Frame should be marked as modified")

		// Verify multi-line insertion succeeded
		firstLine := equalsMark.Line
		assert.NotNil(t, firstLine, "First line should exist")
		assert.NotNil(t, firstLine.Next(), "Should have created new lines")
		assert.Greater(t, firstLine.Used, 0, "First line should have content")

		// Collect all line contents for verification
		currentLine := firstLine
		assert.Equal(t, "Hello Line1", currentLine.Str.Slice(1, firstLine.Used), "First line content should be 'Hello Line1'")
		assert.NotNil(t, currentLine.Next(), "First line should have a next line")
		currentLine = currentLine.Next()
		assert.Equal(t, "Line2", currentLine.Str.Slice(1, currentLine.Used), "Second line content should be 'Line2'")
		assert.NotNil(t, currentLine.Next(), "Second line should have a next line")
		currentLine = currentLine.Next()
		assert.Equal(t, "Line3World", currentLine.Str.Slice(1, currentLine.Used), "Third line content should be 'Line3World'")
	})
}

func TestTextErrors(t *testing.T) {
	// These messages used to be printed inside text.go. They are now
	// returned, so the caller decides when to show them.
	t.Run("SplitNullLineFails", func(t *testing.T) {
		frame, lines := contentLinesFrame([]string{"abc"})
		nullLine := lines[0].Next()
		mark := MarkCreate(nullLine, 1, nil)
		_ = frame

		_, err := SplitLine(mark, 1, nil)

		assert.ErrorIs(t, err, MsgCantSplitNullLine)
	})

	t.Run("SplitBeyondLineLimitFails", func(t *testing.T) {
		frame, lines := contentLinesFrame([]string{"abcdef"})
		_ = frame
		mark := MarkCreate(lines[0], 2, nil)

		// Splitting so the tail starts near the line limit cannot fit.
		_, err := SplitLine(mark, MaxStrLenP-1, nil)

		assert.ErrorIs(t, err, MsgNoRoomOnLine)
	})

	t.Run("MoveTooLongFails", func(t *testing.T) {
		half := MaxStrLen / 2
		frame, lines := contentLinesFrame([]string{strings.Repeat("x", half)})
		_ = frame
		one := MarkCreate(lines[0], 1, nil)
		two := MarkCreate(lines[0], half+1, nil)
		dst := MarkCreate(lines[0], half+1, nil)

		// Copying half a line's worth of characters three times cannot fit on
		// one line.
		_, _, err := Move(true, 3, one, two, dst, nil, nil)

		assert.ErrorIs(t, err, MsgNoRoomOnLine)
	})

	t.Run("InsertTparTooLongFails", func(t *testing.T) {
		frame, lines := contentLinesFrame([]string{"abc"})
		_ = frame
		mark := MarkCreate(lines[0], 1, nil)
		long := strings.Repeat("x", MaxStrLen)
		tpar := &TPar{Dlm: TpdLit, Len: len(long), Str: NewStrFrom(long)}
		tpar.Con = &TPar{Dlm: TpdLit, Len: len(long), Str: NewStrFrom(long)}

		_, err := InsertTpar(tpar, mark, nil)

		assert.ErrorIs(t, err, MsgNoRoomOnLine)
	})
}

// TestEditsWithinALineAgainstAModel makes random inserts and removes in a
// line, some of characters that need runes, checking each against the same
// edit made to a plain list of characters.
func TestEditsWithinALineAgainstAModel(t *testing.T) {
	pieces := []string{"a", "bc", "é", "жук", "x y", "日本", "\t", "a\tb", strings.Repeat("long", 10)}
	trim := func(chars []rune) []rune {
		return []rune(strings.TrimRight(string(chars), " "))
	}
	for seed := range uint64(50) {
		r := rand.New(rand.NewPCG(seed, 11))
		frame := loadedFrame("the first text")
		line := frame.FirstLine()
		want := []rune("the first text")
		for range 100 {
			if r.IntN(2) == 0 {
				piece := pieces[r.IntN(len(pieces))]
				count, at := 1+r.IntN(2), r.IntN(len(want)+4)
				str, spaced := tabbedStr(piece)
				require.True(t, Insert(true, count, str, str.Len(), &Mark{Line: line, Col: at + 1}))
				for len(want) < at {
					want = append(want, ' ')
				}
				want = slices.Insert(want, at, []rune(strings.Repeat(spaced.String(), count))...)
			} else {
				from, size := r.IntN(len(want)+4), r.IntN(30)
				if r.IntN(2) == 0 {
					DeleteChars(&Mark{Line: line, Col: from + 1}, size)
				} else {
					require.True(t, Remove(&Mark{Line: line, Col: from + 1}, &Mark{Line: line, Col: from + 1 + size}))
				}
				if from < len(want) {
					want = slices.Delete(want, from, min(from+size, len(want)))
				}
			}
			want = trim(want)
			require.Equal(t, string(want), line.Str.Slice(1, line.Used), "seed %d", seed)
			requireWholeTabs(t, frame, "seed %d", seed)
			require.Equal(t, line.Used, line.Str.TrimmedLen(' ', line.Len()), "seed %d: nothing but spaces beyond the text", seed)
		}
	}
}
