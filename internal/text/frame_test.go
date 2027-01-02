package text

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestModifiedAt(t *testing.T) {
	frame := loadedFrame("one", "two")
	first := frame.FirstLine()
	second := first.Next()
	frame.TextModified = false
	frame.Marks[MarkModified] = MarkDestroy(frame.Marks[MarkModified])
	frame.Dot = MarkCreate(first, 2, frame.Dot)

	frame.ModifiedAt(second, 3)

	assert.True(t, frame.TextModified)
	mark := frame.Marks[MarkModified]
	require.NotNil(t, mark)
	assert.Same(t, second, mark.Line)
	assert.Equal(t, 3, mark.Col)
	assert.Same(t, first, frame.Dot.Line)
	assert.Equal(t, 2, frame.Dot.Col)

	frame.TextModified = false
	frame.ModifiedAtDot()

	assert.True(t, frame.TextModified)
	assert.Same(t, mark, frame.Marks[MarkModified], "the mark is moved, not replaced")
	assert.Same(t, first, mark.Line)
	assert.Equal(t, 2, mark.Col)
	assert.NotContains(t, second.Marks(), mark)
}

func TestEdits(t *testing.T) {
	for _, tc := range []struct {
		name  string
		edit  func(frame *Frame, at func(line, col int) *Mark)
		edits bool
	}{
		{"inserting", func(_ *Frame, at func(int, int) *Mark) { InsertSpaces(1, at(1, 2)) }, true},
		{"inserting nothing", func(_ *Frame, at func(int, int) *Mark) { InsertSpaces(0, at(1, 2)) }, false},
		{"overtyping the same text", func(_ *Frame, at func(int, int) *Mark) {
			Overtype(true, 1, NewStrFrom("ab"), 2, at(1, 1))
		}, true},
		{"deleting", func(_ *Frame, at func(int, int) *Mark) { DeleteChars(at(1, 2), 1) }, true},
		{"deleting past the end", func(_ *Frame, at func(int, int) *Mark) { DeleteChars(at(1, 5), 1) }, false},
		{"putting in a line", func(frame *Frame, _ func(int, int) *Mark) {
			LinesInject(LinesCreate(1), frame.FirstLine())
		}, true},
		{"taking out a line", func(frame *Frame, _ func(int, int) *Mark) {
			LinesExtract(frame.FirstLine(), frame.FirstLine())
		}, true},
		{"moving a mark", func(_ *Frame, at func(int, int) *Mark) { MarkDestroy(at(1, 2)) }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame := loadedFrame("abcd", "efgh")
			frame.Dot = MarkCreate(frame.FirstLine(), 1, frame.Dot)
			at := marksOn(frame)
			before := frame.Edits()

			tc.edit(frame, at)
			frame.ModifiedAtDotSince(before)

			assert.Equal(t, tc.edits, frame.Edits() != before)
			assert.Equal(t, tc.edits, frame.TextModified)
		})
	}
}
