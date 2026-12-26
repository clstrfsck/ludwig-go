package text

import (
	"strings"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func loaded(t *testing.T, blocks *Blocks, text string) *Line {
	t.Helper()
	line, _ := LinesCreate(1)
	src := NewStrFrom(text)
	line.LoadText(src, src.Len(), blocks)
	return line
}

func TestLoadText(t *testing.T) {
	t.Run("ExactLength", func(t *testing.T) {
		var blocks Blocks
		line := loaded(t, &blocks, "hello")
		assert.Equal(t, 5, line.Len(), "a loaded line has no slack")
		assert.Equal(t, 5, line.Used)
		assert.Equal(t, "hello", line.Str.String())
	})

	t.Run("NeighboursShareABlock", func(t *testing.T) {
		var blocks Blocks
		one, two := loaded(t, &blocks, "one"), loaded(t, &blocks, "two")
		assert.Equal(t, unsafe.Add(one.Str.chars, 3), two.Str.chars,
			"the second line's text should follow the first's")
	})

	t.Run("AnEditInPlaceLeavesItsNeighbours", func(t *testing.T) {
		var blocks Blocks
		one, two, three := loaded(t, &blocks, "aaa"), loaded(t, &blocks, "bbb"), loaded(t, &blocks, "ccc")
		two.Str.Fill('x', 1, 3)
		two.Str.Insert(1, 1)
		two.Str.Erase(1, 2)
		assert.Equal(t, "aaa", one.Str.String())
		assert.Equal(t, "ccc", three.Str.String())
	})

	t.Run("AWideCharacterLeavesTheBlock", func(t *testing.T) {
		var blocks Blocks
		one, two := loaded(t, &blocks, "abc"), loaded(t, &blocks, "def")
		one.Str.Set(2, 'ж')
		assert.Equal(t, "aжc", one.Str.String())
		assert.Equal(t, "def", two.Str.String())
	})

	t.Run("WideTextHasItsOwnBuffer", func(t *testing.T) {
		var blocks Blocks
		line := loaded(t, &blocks, "жук")
		assert.Equal(t, "жук", line.Str.String())
		assert.Equal(t, 3, line.Len())
		assert.Empty(t, blocks.free, "wide text takes nothing from the blocks")
	})

	t.Run("ALongLineHasItsOwnBuffer", func(t *testing.T) {
		var blocks Blocks
		line := loaded(t, &blocks, strings.Repeat("x", textBlockMaxPiece))
		assert.Equal(t, textBlockMaxPiece, line.Len())
		assert.Empty(t, blocks.free, "a long line takes nothing from the blocks")
	})

	t.Run("ABlockThatIsFullIsReplaced", func(t *testing.T) {
		var blocks Blocks
		text := strings.Repeat("x", textBlockMaxPiece-1)
		var lines []*Line
		for range textBlockSize/len(text) + 1 {
			lines = append(lines, loaded(t, &blocks, text))
		}
		for _, line := range lines {
			require.Equal(t, text, line.Str.String())
		}
	})

	t.Run("AnEmptyLineHasNoBuffer", func(t *testing.T) {
		var blocks Blocks
		line := loaded(t, &blocks, "")
		assert.Zero(t, line.Len())
		assert.Zero(t, line.Used)
		assert.Empty(t, blocks.free)
	})

	t.Run("ALineWithTextPanics", func(t *testing.T) {
		var blocks Blocks
		line := loaded(t, &blocks, "abc")
		assert.Panics(t, func() { line.LoadText(NewStrFrom("def"), 3, &blocks) })
	})

	t.Run("AFramesSpaceIsCharged", func(t *testing.T) {
		var blocks Blocks
		frame, lines := contentLinesFrame([]string{"x"})
		line := lines[0]
		line.ChangeLength(0)
		space := frame.SpaceLeft
		line.LoadText(NewStrFrom("abcd"), 4, &blocks)
		assert.Equal(t, space-4, frame.SpaceLeft)
	})
}
