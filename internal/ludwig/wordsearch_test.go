// Tests for wordsearch.go

package ludwig

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"ludwig-go/internal/text"
)

func TestParagraphSearches(t *testing.T) {
	const none = 0
	frame, _ := contentLinesInFrame([]string{"", "one", "  two", "three", " ", "", "four", "five", ""})
	numberOf := func(line *text.Line) int {
		if line == nil {
			return none
		}
		return line.Number()
	}
	for _, tc := range []struct{ line, atOrBefore, after int }{
		{1, none, 2},
		{2, 2, 7},
		{3, 2, 7},
		{4, 2, 7},
		{5, 2, 7},
		{6, 2, 7},
		{7, 7, none},
		{8, 7, none},
		{9, 7, none},
	} {
		t.Run(fmt.Sprint("FromLine", tc.line), func(t *testing.T) {
			line := frame.LineFromNumber(tc.line)

			assert.Equal(t, tc.atOrBefore, numberOf(paragraphAtOrBefore(line)))
			assert.Equal(t, tc.after, numberOf(paragraphAfter(line)))
		})
	}
}
