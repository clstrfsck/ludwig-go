package text

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestColumnsPastTheTextStayOutOfIt makes edits whose marks are past the end of
// a line's text. The columns between are not text, so they must not become
// blanks at the end of a line.
func TestColumnsPastTheTextStayOutOfIt(t *testing.T) {
	move := func(copying bool, count int, one, two, dst *Mark) func(*testing.T) {
		return func(t *testing.T) {
			_, _, err := Move(copying, count, one, two, dst, nil, nil)
			require.NoError(t, err)
		}
	}
	tests := []struct {
		name string
		edit func(at func(line, col int) *Mark) func(*testing.T)
		want []string
	}{
		{"deleting to the start of a line", func(at func(int, int) *Mark) func(*testing.T) {
			return func(t *testing.T) { require.True(t, Remove(at(1, 9), at(2, 9))) }
		}, []string{"ab ", "", "ef"}},
		{"deleting to text", func(at func(int, int) *Mark) func(*testing.T) {
			return func(t *testing.T) { require.True(t, Remove(at(1, 6), at(2, 2))) }
		}, []string{"ab   d", "", "ef"}},
		{"copying within a line to its end", func(at func(int, int) *Mark) func(*testing.T) {
			return move(true, 1, at(1, 2), at(1, 9), at(4, 3))
		}, []string{"ab ", "cd", "", "efb "}},
		{"copying several times", func(at func(int, int) *Mark) func(*testing.T) {
			return move(true, 2, at(2, 2), at(2, 5), at(4, 3))
		}, []string{"ab ", "cd", "", "efd  d"}},
		{"copying only such columns", func(at func(int, int) *Mark) func(*testing.T) {
			return move(true, 1, at(2, 7), at(2, 9), at(4, 3))
		}, []string{"ab ", "cd", "", "ef"}},
		{"copying them before text", func(at func(int, int) *Mark) func(*testing.T) {
			return move(true, 1, at(2, 2), at(2, 5), at(4, 2))
		}, []string{"ab ", "cd", "", "ed  f"}},
		{"moving within a line", func(at func(int, int) *Mark) func(*testing.T) {
			return move(false, 1, at(2, 1), at(2, 9), at(4, 3))
		}, []string{"ab ", "", "", "efcd"}},
		{"copying lines", func(at func(int, int) *Mark) func(*testing.T) {
			return move(true, 2, at(2, 9), at(3, 9), at(4, 3))
		}, []string{"ab ", "cd", "", "ef", "", ""}},
		{"moving lines", func(at func(int, int) *Mark) func(*testing.T) {
			return move(false, 1, at(1, 9), at(2, 9), at(4, 3))
		}, []string{"ab ", "", "ef", "cd"}},
		{"copying lines before text", func(at func(int, int) *Mark) func(*testing.T) {
			return move(true, 1, at(1, 1), at(2, 5), at(4, 2))
		}, []string{"ab ", "cd", "", "eab ", "cd  f"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Cleanup(EndStep)
			frame := loadedFrame("ab ", "cd", "", "ef")
			before := shown(frame)
			BeginStep(frame)
			tt.edit(func(line, col int) *Mark { return MarkCreate(frame.LineFromNumber(line), col, nil) })(t)
			EndStep()
			assert.Equal(t, tt.want, shown(frame))

			BeginStep(frame)
			require.True(t, frame.Undo())
			EndStep()
			assert.Equal(t, before, shown(frame))
		})
	}
}

func TestTrimBlanks(t *testing.T) {
	for _, tt := range []struct {
		text, want string
		any        bool
	}{
		{"ab  ", "ab", true},
		{"ab \t \t", "ab", true},
		{"  ", "", true},
		{" ab", " ab", false},
		{"", "", false},
	} {
		t.Run(tt.text, func(t *testing.T) {
			t.Cleanup(EndStep)
			frame := loadedFrame(tt.text)
			frame.Dot.Col = 9
			assert.Equal(t, tt.any, frame.FirstLine().TrimBlanks())
			assert.Equal(t, []string{tt.want}, shown(frame))
			assert.Equal(t, 9, frame.Dot.Col)
		})
	}
}
