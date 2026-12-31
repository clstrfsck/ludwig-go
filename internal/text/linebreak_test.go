package text

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// broken returns the text of a frame's lines, each with "~" after it if it has
// a line break of its own, or "$" if it has none.
func broken(frame *Frame) []string {
	var lines []string
	for line := range frame.Lines() {
		if line != frame.LastLine() {
			lines = append(lines, line.text()+map[LineBreak]string{BreakDefault: "", BreakCR: "~", BreakNone: "$"}[line.Break()])
		}
	}
	return lines
}

// TestLineBreaksStayWithTheirText edits a frame whose first line ends in a line
// break of its own, and whose last ends in none.
func TestLineBreaksStayWithTheirText(t *testing.T) {
	split := func(line, col, newCol int) func(func(int, int) *Mark) error {
		return func(at func(int, int) *Mark) error {
			_, err := SplitLine(at(line, col), newCol, nil)
			return err
		}
	}
	move := func(copying bool, count int, one, two, dst place) func(func(int, int) *Mark) error {
		return func(at func(int, int) *Mark) error {
			_, _, err := Move(copying, count, at(one.line, one.col), at(two.line, two.col), at(dst.line, dst.col), nil, nil)
			return err
		}
	}
	for _, tt := range []struct {
		name string
		edit func(at func(line, col int) *Mark) error
		want []string
	}{
		{"split in the text", split(1, 2, 1), []string{"a", "b~", "~", "cd", "ef$"}},
		{"split at the start", split(1, 1, 1), []string{"", "ab~", "~", "cd", "ef$"}},
		{"split at the start, indented", split(1, 1, 3), []string{"", "  ab~", "~", "cd", "ef$"}},
		{"split at the end", split(1, 3, 1), []string{"ab~", "", "~", "cd", "ef$"}},
		{"split an empty line", split(2, 1, 1), []string{"ab~", "", "~", "cd", "ef$"}},
		{"split an empty line, indented", split(2, 1, 3), []string{"ab~", "~", "", "cd", "ef$"}},
		{"split past the start of an empty line", split(2, 3, 1), []string{"ab~", "~", "", "cd", "ef$"}},
		{"split at the end of the last line", split(4, 3, 1), []string{"ab~", "~", "cd", "ef", "$"}},
		{"move a line down", move(false, 1, place{1, 1}, place{2, 1}, place{4, 1}), []string{"~", "cd", "ab~", "ef$"}},
		{"move a line to the end", move(false, 1, place{1, 1}, place{2, 1}, place{5, 1}), []string{"~", "cd", "ef$", "ab~"}},
		{"move lines to the end", move(false, 1, place{1, 1}, place{4, 1}, place{5, 1}), []string{"ef$", "ab~", "~", "cd"}},
		{"move the last line up", move(false, 1, place{4, 1}, place{5, 1}, place{1, 1}), []string{"ef$", "ab~", "~", "cd"}},
		{"copy a line", move(true, 1, place{1, 1}, place{2, 1}, place{4, 1}), []string{"ab~", "~", "cd", "ab", "ef$"}},
		{"copy a line to the end", move(true, 1, place{1, 1}, place{2, 1}, place{5, 1}), []string{"ab~", "~", "cd", "ef$", "ab"}},
		{"move part of a line", move(false, 1, place{1, 2}, place{2, 1}, place{4, 1}), []string{"a~", "cd", "b", "ef$"}},
		{"move a line into another", move(false, 1, place{1, 1}, place{2, 1}, place{4, 2}), []string{"~", "cd", "eab", "f$"}},
		{"move into the line", move(false, 1, place{3, 1}, place{4, 1}, place{1, 2}), []string{"acd", "b~", "~", "ef$"}},
		{"move to the end of the line", move(false, 1, place{3, 1}, place{4, 1}, place{1, 3}), []string{"abcd~", "", "~", "ef$"}},
		{"move before the line", move(false, 1, place{3, 1}, place{4, 1}, place{1, 1}), []string{"cd", "ab~", "~", "ef$"}},
		{"move before the empty line", move(false, 1, place{3, 1}, place{4, 1}, place{2, 1}), []string{"ab~", "cd", "~", "ef$"}},
		{"move past the start of the empty line", move(false, 1, place{3, 1}, place{4, 1}, place{2, 3}), []string{"ab~", "  cd~", "", "ef$"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Cleanup(EndStep)
			frame := loadedFrame("ab", "", "cd", "ef")
			frame.lineAt(1).SetBreak(BreakCR)
			frame.lineAt(2).SetBreak(BreakCR)
			frame.lineAt(4).SetBreak(BreakNone)
			before := broken(frame)
			BeginStep(frame)
			require.NoError(t, tt.edit(func(line, col int) *Mark { return MarkCreate(frame.lineAt(line), col, nil) }))
			EndStep()
			assert.Equal(t, tt.want, broken(frame))

			BeginStep(frame)
			require.True(t, frame.Undo())
			EndStep()
			assert.Equal(t, before, broken(frame))
		})
	}
}
