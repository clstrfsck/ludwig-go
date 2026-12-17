package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/text"
)

func TestHighlightColumnsWithNonASCIIText(t *testing.T) {
	SyntaxInit(textMateTestStyles)
	t.Cleanup(func() { SyntaxInit(map[string]int{}) })
	h := syntaxDetectFilename("x.go")
	require.NotNil(t, h)
	ascii, asciiLine := contentLineInFrame(`s := "x" // c`)
	syntaxHighlightFrame(ascii, h)

	for _, src := range []string{`s := "ж" // c`, `s := "é" // c`, "s := \"e\u0301\" // c"} {
		frame, line := contentLineInFrame(src)
		syntaxHighlightFrame(frame, h)
		want := positionsOf(asciiLine.HlRuns)
		if src == "s := \"e\u0301\" // c" {
			// The combining accent is a column of its own, so everything
			// after it is one column further on.
			for i, pos := range want {
				if pos >= len(`s := "e`) {
					want[i]++
				}
			}
		}
		assert.Equal(t, want, positionsOf(line.HlRuns), "%q should be coloured by column", src)
	}
}

func positionsOf(runs []text.StyleRun) []int {
	positions := make([]int, len(runs))
	for i, run := range runs {
		positions[i] = run.Start
	}
	return positions
}
