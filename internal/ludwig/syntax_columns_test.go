package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/highlight"
)

func TestHighlightColumnsWithNonASCIIText(t *testing.T) {
	if !syntaxEnabled {
		SyntaxInit(map[string]int{})
	}
	h := syntaxDetectFilename("x.go")
	require.NotNil(t, h)
	ascii, asciiLine := contentLineInFrame(`s := "x" // c`)
	syntaxHighlightFrame(ascii, h)

	for _, src := range []string{`s := "ж" // c`, `s := "é" // c`, "s := \"e\u0301\" // c"} {
		frame, line := contentLineInFrame(src)
		syntaxHighlightFrame(frame, h)
		want := positionsOf(asciiLine.HlMatch)
		if src == "s := \"e\u0301\" // c" {
			// The combining accent is a column of its own, so everything
			// after it is one column further on.
			want = []int{0, 2, 4, 5, 6, 8, 9, 10, 12, 14}
		}
		assert.Equal(t, want, positionsOf(line.HlMatch), "%q should be coloured by column", src)
	}
}

func positionsOf(m highlight.MatchEntries) []int {
	positions := make([]int, len(m))
	for i, entry := range m {
		positions[i] = entry.Position
	}
	return positions
}
