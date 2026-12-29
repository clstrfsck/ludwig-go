package text

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFitTabs(t *testing.T) {
	insert := func(s string, col int) func(*Line) {
		return func(line *Line) { Insert(true, 1, NewStrFrom(s), len(s), &Mark{Line: line, Col: col}) }
	}
	remove := func(col, count int) func(*Line) {
		return func(line *Line) { Remove(&Mark{Line: line, Col: col}, &Mark{Line: line, Col: col + count}) }
	}
	tests := []struct {
		name string
		text string
		edit func(*Line)
		want string
		// marks are the columns of marks before the edit, and wantMarks after
		// its tabs are fitted.
		marks, wantMarks []int
	}{
		{"typing before a tab narrows it", "a\tb", insert("X", 2), "aX.>b", []int{1, 2, 5, 6}, []int{1, 3, 5, 6}},
		{"until it is used up, when it jumps", "abc\td", insert("X", 4), "abcX...>d", []int{4, 5}, []int{5, 9}},
		{"deleting before a tab widens it", "abc\td", remove(2, 1), "ac.>d", []int{4, 5}, []int{3, 5}},
		{"deleting back over a stop", "abcd\te", remove(4, 1), "abc>e", []int{5, 9, 10}, []int{4, 5, 6}},
		{"the tabs after it stay", "a\tb\tc", insert("X", 1), "Xa.>b..>c", []int{9, 10}, []int{9, 10}},
		{"or move by a stop", "abc\tb\tc", insert("X", 1), "Xabc...>b..>c", []int{5, 9}, []int{9, 13}},
		{"a mark in a tab keeps its place in it", "\tb", insert("XX", 1), "XX.>b", []int{1, 2, 3, 4, 5}, []int{3, 4, 5, 5, 5}},
		{"tabs together", "\t\tb", insert("X", 1), "X..>...>b", []int{5, 9}, []int{5, 9}},
		{"text between tabs that must both change", "a\tbc\td", remove(2, 3), "abc>d", []int{5, 9}, []int{2, 5}},
		{"beyond Latin-1", "\u0436\t\u4e2d\td", insert("X", 1), "X\u0436.>\u4e2d..>d", []int{9}, []int{9}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Cleanup(EndStep)
			frame := loadedFrame(tt.text)
			line := frame.FirstLine()
			space := spaceInUse(frame)
			before := shown(frame)
			var marks []*Mark
			for _, col := range tt.marks {
				marks = append(marks, MarkCreate(line, col, nil))
			}

			BeginStep(frame)
			tt.edit(line)
			EndStep()

			assert.Equal(t, []string{tt.want}, shown(frame))
			var cols []int
			for _, mark := range marks {
				cols = append(cols, mark.Col)
			}
			assert.Equal(t, tt.wantMarks, cols)
			assert.Equal(t, space, spaceInUse(frame))
			require.True(t, frame.Undo())
			assert.Equal(t, before, shown(frame))
			require.True(t, frame.Redo())
			assert.Equal(t, []string{tt.want}, shown(frame))
			assert.False(t, frame.Redo(), "the fitting should be part of the step")
		})
	}
}

func TestTabsAreFittedOnlyAtTheEndOfAStep(t *testing.T) {
	t.Cleanup(EndStep)
	frame := loadedFrame("a\tb\tc")
	mark := MarkCreate(frame.FirstLine(), 9, nil)

	BeginStep(frame)
	Insert(true, 1, NewStrFrom("X"), 1, &Mark{Line: frame.FirstLine(), Col: 1})
	assert.Equal(t, []string{"Xa..>b..>c"}, shown(frame))
	assert.Equal(t, 10, mark.Col)
	EndStep()

	assert.Equal(t, []string{"Xa.>b..>c"}, shown(frame))
	assert.Equal(t, 9, mark.Col)
}

func TestUndoInsideAStepFitsTabsFirst(t *testing.T) {
	t.Cleanup(EndStep)
	frame := loadedFrame("a\tb")
	BeginStep(frame)
	Insert(true, 1, NewStrFrom("X"), 1, &Mark{Line: frame.FirstLine(), Col: 1})
	require.True(t, frame.Undo())
	EndStep()
	require.Equal(t, []string{"a..>b"}, shown(frame))

	require.True(t, frame.Redo())

	assert.Equal(t, []string{"Xa.>b"}, shown(frame))
}

func TestTabsThatWouldNotFitTheLineAreLeft(t *testing.T) {
	t.Cleanup(EndStep)
	frame := loadedFrame("abc\t" + strings.Repeat("x", MaxStrLen-6))
	line := frame.FirstLine()

	BeginStep(frame)
	require.True(t, Insert(true, 1, NewStrFrom("X"), 1, &Mark{Line: line, Col: 1}))
	EndStep()

	assert.Equal(t, MaxStrLen-1, line.Used)
	assert.Equal(t, "Xabc>xxx", shown(frame)[0][:8])
}

func TestWithTabsFitted(t *testing.T) {
	str, _ := tabbedStr("a\tb\tc")
	same, used := str.WithTabsFitted(str.Len(), 4)
	assert.Same(t, str, same)
	assert.Equal(t, str.Len(), used)

	fitted, used := str.WithTabsFitted(8, 6)

	want := slices.Concat([]rune("a"), []rune("\n\n\n\n\t"), []rune("b"), []rune("\n\n\n\n\t"))
	assert.Equal(t, string(want), fitted.encodeRaw(0, used))
}
