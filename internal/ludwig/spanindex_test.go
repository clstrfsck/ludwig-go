package ludwig

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/text"
)

// spanIndexRow runs the span index for a single span named "s" that runs
// from (oneLine, oneCol) to (twoLine, twoCol), and returns the row that
// lists it, with the name column removed.
func spanIndexRow(t *testing.T, lines []*text.Line, oneLine, oneCol, twoLine, twoCol int) string {
	t.Helper()
	ft := useFakeTerminal(t, 80, 10)
	l, spans := spanListOf("s")
	spans[0].MarkOne = text.MarkCreate(lines[oneLine], oneCol, nil)
	spans[0].MarkTwo = text.MarkCreate(lines[twoLine], twoCol, nil)

	require.NotPanics(t, func() { spanIndex(l) })

	row := ft.Row(4)
	prefix := "s" + strings.Repeat(" ", nameLen-1) + " : "
	require.True(t, strings.HasPrefix(row, prefix), "row %q should list span s", row)
	return strings.TrimPrefix(row, prefix)
}

func TestSpanIndexShowsTheSpansText(t *testing.T) {
	t.Run("ShowsOnlyTheSpan", func(t *testing.T) {
		_, lines := contentLinesInFrame([]string{"abcdef"})
		assert.Equal(t, "bc", spanIndexRow(t, lines, 0, 2, 0, 4),
			"a span of two characters should show two, not run into the text after it")
	})

	t.Run("StartingFarAlongALongLine", func(t *testing.T) {
		long := strings.Repeat("x", 299) + strings.Repeat("y", 30)
		_, lines := contentLinesInFrame([]string{long})
		assert.Equal(t, strings.Repeat("y", 20), spanIndexRow(t, lines, 0, 300, 0, 320))
	})

	t.Run("EndingPastTheLinesText", func(t *testing.T) {
		_, lines := contentLinesInFrame([]string{"abc"})
		lines[0].ChangeLength(lines[0].Used)
		require.Less(t, lines[0].Len(), 30, "the line's buffer should end before the span does")
		assert.Equal(t, "abc", spanIndexRow(t, lines, 0, 1, 0, 30))
	})

	t.Run("LongerThanTheNameColumn", func(t *testing.T) {
		_, lines := contentLinesInFrame([]string{strings.Repeat("z", 40)})
		assert.Equal(t, strings.Repeat("z", nameLen)+" ...", spanIndexRow(t, lines, 0, 1, 0, 41))
	})

	t.Run("OverSeveralLines", func(t *testing.T) {
		_, lines := contentLinesInFrame([]string{"first", "second"})
		assert.Equal(t, "rst"+strings.Repeat(" ", nameLen-3)+" ...", spanIndexRow(t, lines, 0, 3, 1, 4))
	})

	t.Run("CountsCharactersNotBytes", func(t *testing.T) {
		_, lines := contentLinesInFrame([]string{strings.Repeat("ж", 40)})
		assert.Equal(t, strings.Repeat("ж", nameLen)+" ...", spanIndexRow(t, lines, 0, 1, 0, 41),
			"the name column should hold the same number of characters whatever they are")
	})
}
