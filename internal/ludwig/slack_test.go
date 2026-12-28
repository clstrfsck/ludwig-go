package ludwig

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ludwig-go/internal/text"
)

func TestCommandsGiveBackSlack(t *testing.T) {
	spaceHeld := func(frame *Frame) int {
		held := 0
		for line := range frame.Lines() {
			held += line.Len()
		}
		return held
	}

	t.Run("ReplaceOnManyLines", func(t *testing.T) {
		t.Cleanup(text.EndStep)
		row := strings.Repeat("ab ", 200)
		frame, ed, _ := commandFrame(t, row, row, row)
		total := frame.SpaceLeft + spaceHeld(frame)

		frame, ok := runStep(t, frame, ed, ">R/a/aaaa/")
		require.True(t, ok)

		want := strings.TrimRight(strings.Repeat("aaaab ", 200), " ")
		assert.Equal(t, []string{want, want, want}, frameText(frame))
		for line := range frame.Lines() {
			if line.Next() != nil && line != frame.Dot.Line {
				assert.Equal(t, line.Used, line.Len(), "line %d", line.Number())
			}
		}
		assert.Equal(t, total, frame.SpaceLeft+spaceHeld(frame))
	})

	t.Run("TheTabRuler", func(t *testing.T) {
		t.Cleanup(text.EndStep)
		frame, ed, _ := commandFrame(t, "one")

		frame, ok := runStep(t, frame, ed, "EP'T=I'")
		require.True(t, ok)
		ruler := frame.FirstLine()
		require.Equal(t, text.MaxStrLen, ruler.Len(), "Dot is on it")

		frame, ok = runStep(t, frame, ed, "A")
		require.True(t, ok)
		require.NotEqual(t, ruler, frame.Dot.Line)
		assert.Equal(t, ruler.Used, ruler.Len())
	})
}
