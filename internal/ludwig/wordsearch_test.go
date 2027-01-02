// Tests for wordsearch.go

package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/text"
)

// placeSearch is a search from a place in lines, and the place it should find, or
// none if it should fail.
type placeSearch struct {
	name       string
	lines      []string
	from, want markPlace
}

func (ps placeSearch) run(t *testing.T, search func(line *text.Line, col int) (*text.Line, int)) {
	t.Helper()
	frame, _ := contentLinesInFrame(ps.lines)
	line, col := search(frame.LineFromNumber(ps.from[0]), ps.from[1])
	if ps.want == (markPlace{}) {
		assert.Nil(t, line)
		return
	}
	require.NotNil(t, line)
	assert.Equal(t, ps.want, markPlace{line.Number(), col})
}

func TestParagraphAtOrBefore(t *testing.T) {
	paragraphs := []string{"hello world", "", "foo bar"}
	for _, tc := range []placeSearch{
		{"AtItsStart", paragraphs, markPlace{1, 1}, markPlace{1, 1}},
		{"InTheFirst", paragraphs, markPlace{1, 5}, markPlace{1, 1}},
		{"InTheSecond", paragraphs, markPlace{3, 5}, markPlace{3, 1}},
		{"BlankLineGoesToTheOneBefore", paragraphs, markPlace{2, 1}, markPlace{1, 1}},
		{"BlankLineAtTheTop", []string{"", "hello world"}, markPlace{1, 1}, markPlace{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t, func(line *text.Line, _ int) (*text.Line, int) { return paragraphAtOrBefore(line), 1 })
		})
	}
}
