package text

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// requireWholeTabs checks that every tab in frame reaches its last column, and
// that none is beyond the text.
func requireWholeTabs(t *testing.T, frame *Frame, format string, args ...any) {
	t.Helper()
	for line := range frame.Lines() {
		raw := decodeRaw(line.Str.encodeRaw(0, line.Len()))
		for i, r := range raw {
			if r == tabFill {
				require.Less(t, i+1, len(raw), append([]any{format}, args...)...)
				require.True(t, isTabMarker(raw[i+1]), append([]any{format}, args...)...)
			}
			if i >= line.Used {
				require.False(t, isTabMarker(r), append([]any{format}, args...)...)
			}
		}
	}
}

// requireTabsFit checks that every tab in frame ends at the tab stop after it.
func requireTabsFit(t *testing.T, frame *Frame, format string, args ...any) {
	t.Helper()
	for line := range frame.Lines() {
		fits, _ := line.Str.tabFits(line.Used, frame.FileTabWidth())
		require.Empty(t, fits, append([]any{format}, args...)...)
	}
}

// shown returns the texts of frame's lines with a dot for each column of a tab
// but its last, and a > for that.
func shown(frame *Frame) []string {
	var lines []string
	for line := range frame.Lines() {
		if line != frame.LastLine() {
			lines = append(lines, strings.NewReplacer("\n", ".", "\t", ">").Replace(line.text()))
		}
	}
	return lines
}

func TestEditsToTabs(t *testing.T) {
	x := NewStrFrom("X")
	tests := []struct {
		name  string
		lines []string
		edit  func(frame *Frame, at func(line, col int) *Mark)
		want  []string
	}{
		{"insert before", []string{"\tb"}, func(_ *Frame, at func(int, int) *Mark) {
			Insert(true, 1, x, 1, at(1, 1))
		}, []string{"X...>b"}},
		{"insert inside", []string{"\tb"}, func(_ *Frame, at func(int, int) *Mark) {
			Insert(true, 2, x, 1, at(1, 3))
		}, []string{"  XX.>b"}},
		{"insert at the last column", []string{"\tb"}, func(_ *Frame, at func(int, int) *Mark) {
			Insert(true, 1, x, 1, at(1, 4))
		}, []string{"   X>b"}},
		{"overtype the start", []string{"\tb"}, func(_ *Frame, at func(int, int) *Mark) {
			Overtype(true, 1, x, 1, at(1, 1))
		}, []string{"X..>b"}},
		{"overtype the middle", []string{"\tb"}, func(_ *Frame, at func(int, int) *Mark) {
			Overtype(true, 1, x, 1, at(1, 2))
		}, []string{" X.>b"}},
		{"overtype with a space", []string{"\tb"}, func(_ *Frame, at func(int, int) *Mark) {
			Overtype(true, 1, NewBlankStr(1), 1, at(1, 2))
		}, []string{"  .>b"}},
		{"overtype the end", []string{"\t\tb"}, func(_ *Frame, at func(int, int) *Mark) {
			Overtype(true, 1, x, 1, at(1, 4))
		}, []string{"   X...>b"}},
		{"overtype over two", []string{"\t\tb"}, func(_ *Frame, at func(int, int) *Mark) {
			Overtype(true, 3, x, 1, at(1, 3))
		}, []string{"  XXX..>b"}},
		{"delete all of it", []string{"a\tb"}, func(_ *Frame, at func(int, int) *Mark) {
			Remove(at(1, 2), at(1, 5))
		}, []string{"ab"}},
		{"delete the start", []string{"\tb"}, func(_ *Frame, at func(int, int) *Mark) {
			DeleteChars(at(1, 1), 1)
		}, []string{"   b"}},
		{"delete the middle", []string{"\tb"}, func(_ *Frame, at func(int, int) *Mark) {
			DeleteChars(at(1, 2), 1)
		}, []string{"   b"}},
		{"delete the end", []string{"\tb"}, func(_ *Frame, at func(int, int) *Mark) {
			DeleteChars(at(1, 4), 1)
		}, []string{"   b"}},
		{"delete from one to another", []string{"\t\t\tb"}, func(_ *Frame, at func(int, int) *Mark) {
			Remove(at(1, 3), at(1, 6))
		}, []string{"     ...>b"}},
		{"delete the text after", []string{"a\tb"}, func(_ *Frame, at func(int, int) *Mark) {
			DeleteChars(at(1, 5), 1)
		}, []string{"a..>"}},
		{"delete across lines", []string{"a\tb", "\tc\td"}, func(_ *Frame, at func(int, int) *Mark) {
			Remove(at(1, 3), at(2, 3))
		}, []string{"a   c..>d"}},
		{"join lines", []string{"a\tb", "\tc"}, func(_ *Frame, at func(int, int) *Mark) {
			Remove(at(1, 6), at(2, 1))
		}, []string{"a..>b...>c"}},
		{"split inside", []string{"\tb\tc"}, func(_ *Frame, at func(int, int) *Mark) {
			_, err := SplitLine(at(1, 3), 1, nil)
			require.NoError(t, err)
		}, []string{"  ", "  b..>c"}},
		{"split near the start of a long line", []string{"\tb\t" + strings.Repeat("c", 40)},
			func(frame *Frame, at func(int, int) *Mark) {
				frame.FirstLine().SetScrRowNr(1)
				_, err := SplitLine(at(1, 3), 1, nil)
				require.NoError(t, err)
				for line := range frame.Lines() {
					line.SetScrRowNr(0)
				}
			}, []string{"  ", "  b..>" + strings.Repeat("c", 40)}},
		{"copy within a line", []string{"a\tb"}, func(_ *Frame, at func(int, int) *Mark) {
			_, _, err := Move(true, 2, at(1, 1), at(1, 5), at(1, 6), nil, nil)
			require.NoError(t, err)
		}, []string{"a..>ba..>a..>"}},
		{"copy part of one", []string{"a\tb", "cd"}, func(_ *Frame, at func(int, int) *Mark) {
			_, _, err := Move(true, 1, at(1, 3), at(1, 6), at(2, 2), nil, nil)
			require.NoError(t, err)
		}, []string{"a..>b", "c  bd"}},
		{"copy lines", []string{"a\tb", "\tc", "\td", "ef"}, func(_ *Frame, at func(int, int) *Mark) {
			_, _, err := Move(true, 1, at(1, 2), at(3, 3), at(4, 2), nil, nil)
			require.NoError(t, err)
		}, []string{"a..>b", "...>c", "...>d", "e..>b", "...>c", "  f"}},
		{"move lines", []string{"a\tb", "\tc", "\td", "e\tf"}, func(_ *Frame, at func(int, int) *Mark) {
			_, _, err := Move(false, 1, at(1, 3), at(3, 3), at(4, 3), nil, nil)
			require.NoError(t, err)
		}, []string{"a   d", "e   b", "...>c", "    f"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Cleanup(EndStep)
			frame := loadedFrame(tt.lines...)
			before := shown(frame)

			BeginStep(frame)
			tt.edit(frame, func(line, col int) *Mark {
				return MarkCreate(frame.LineFromNumber(line), col, nil)
			})
			assert.Equal(t, tt.want, shown(frame))
			requireWholeTabs(t, frame, "after the edit")
			EndStep()

			requireTabsFit(t, frame, "at the end of the step")
			after := shown(frame)
			require.True(t, frame.Undo())
			assert.Equal(t, before, shown(frame), "undone")
			require.True(t, frame.Redo())
			assert.Equal(t, after, shown(frame), "redone")
		})
	}
}

func TestTextFromGivesWholeTabs(t *testing.T) {
	frame := loadedFrame("a\tb\t\tc")
	line := frame.FirstLine()
	tests := []struct {
		col, length int
		want        string
	}{
		{1, 13, "a\n\n\tb\n\n\t\n\n\n\tc"},
		{3, 8, "  b\n\n\t  "},
		{2, 2, "  "},
		{3, 1, " "},
		{12, 4, " c  "},
	}
	for _, tt := range tests {
		str := line.TextFrom(tt.col, tt.length)
		assert.Equal(t, tt.want, str.encodeRaw(0, str.Len()), "%d from %d", tt.length, tt.col)
	}
}

func TestEachFrameHasItsOwnTabStops(t *testing.T) {
	var frames []*Frame
	for _, width := range []int{4, 8} {
		frame := loadedFrame("x")
		frame.TabWidth = width
		frame.Indent = IndentTabs
		frames = append(frames, frame)
	}
	for _, frame := range frames {
		require.True(t, InsertTabs(1, &Mark{Line: frame.FirstLine(), Col: 2}))
		require.True(t, InsertBlanksTo(9, &Mark{Line: frame.LastLine().Prev(), Col: 1}))
	}
	FitTabs()
	assert.Equal(t, 13, frames[0].FirstLine().Used+1)
	assert.Equal(t, 17, frames[1].FirstLine().Used+1)
}
