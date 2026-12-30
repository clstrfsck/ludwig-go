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
