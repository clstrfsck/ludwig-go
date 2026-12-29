package text

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func typeAtDot(frame *Frame, s string) {
	str, _ := tabbedStr(s)
	Insert(true, 1, str, str.Len(), frame.Dot)
}

func TestInsertTabs(t *testing.T) {
	tests := []struct {
		name    string
		text    string
		col     int
		count   int
		want    string
		wantCol int
	}{
		{"before text", "ab", 1, 1, "...>ab", 5},
		{"in text", "abcd", 3, 1, "ab.>cd", 5},
		{"at a stop", "abcdef", 5, 1, "abcd...>ef", 9},
		{"several", "abcd", 3, 3, "ab.>...>...>cd", 13},
		{"none", "ab", 2, 0, "ab", 2},
		{"inside a tab", "\tx", 3, 1, "  .>...>x", 5},
		{"at the end", "ab", 3, 1, "ab", 5},
		{"past the end", "ab", 6, 1, "ab", 9},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Cleanup(EndStep)
			frame := loadedFrame(tt.text)
			frame.Dot.Col = tt.col
			BeginStep(frame)

			require.True(t, InsertTabs(tt.count, frame.Dot))
			EndStep()

			assert.Equal(t, []string{tt.want}, shown(frame))
			assert.Equal(t, tt.wantCol, frame.Dot.Col)
		})
	}

	t.Run("no room", func(t *testing.T) {
		frame := loadedFrame("ab")
		assert.False(t, InsertTabs(MaxStrLen/4+1, frame.Dot))
		assert.False(t, InsertTabs(1<<60, frame.Dot))
		frame.Dot.Col = MaxStrLenP
		assert.False(t, InsertTabs(1, frame.Dot))
		assert.Equal(t, []string{"ab"}, shown(frame))
	})
}

// TestTabsKeptAtTheEndOfALine edits a line with a tab at its end, each edit in
// a step of its own, then types an x at Dot.
func TestTabsKeptAtTheEndOfALine(t *testing.T) {
	tab := func(f *Frame) { InsertTabs(1, f.Dot) }
	typing := func(s string) func(*Frame) { return func(f *Frame) { typeAtDot(f, s) } }
	moveTo := func(col int) func(*Frame) { return func(f *Frame) { f.Dot.Col = col } }
	rubout := func(f *Frame) {
		f.Dot.Col--
		end := &Mark{Line: f.Dot.Line, Col: f.Dot.Col + 1}
		Remove(f.Dot, end)
	}
	overtype := func(s string) func(*Frame) {
		return func(f *Frame) { Overtype(true, 1, NewStrFrom(s), len(s), f.Dot) }
	}
	leave := func(f *Frame) { f.Dot = MarkCreate(f.LineFromNumber(2), 1, f.Dot) }
	comeBack := func(col int) func(*Frame) {
		return func(f *Frame) { f.Dot = MarkCreate(f.FirstLine(), col, f.Dot) }
	}
	undo := func(f *Frame) { f.Undo() }
	redo := func(f *Frame) { f.Redo() }
	tests := []struct {
		name  string
		edits []func(*Frame)
		want  string
	}{
		{"typing after it", []func(*Frame){tab}, "ab.>x"},
		{"two of them", []func(*Frame){tab, tab}, "ab.>...>x"},
		{"a space after it", []func(*Frame){tab, typing(" ")}, "ab.> x"},
		{"overtyping after it", []func(*Frame){tab, overtype("y")}, "ab.>yx"},
		{"moving about on the line", []func(*Frame){tab, moveTo(1), moveTo(5)}, "ab.>x"},
		{"typing in front of it", []func(*Frame){tab, moveTo(1), typing("1"), moveTo(5)}, "1ab>x"},
		{"using it up", []func(*Frame){tab, moveTo(1), typing("12"), moveTo(9)}, "12ab...>x"},
		{"deleting in front of it", []func(*Frame){tab, moveTo(2), rubout, moveTo(5)}, "b..>x"},
		{"taking out part of it", []func(*Frame){tab, rubout}, "ab x"},
		{"taking out part of the second", []func(*Frame){tab, tab, rubout}, "ab.>   x"},
		{"taking out all of it", []func(*Frame){tab, rubout, rubout, moveTo(5)}, "ab  x"},
		{"overtyping part of it", []func(*Frame){tab, moveTo(3), overtype("y"), moveTo(5)}, "aby>x"},
		{"typing and taking that out", []func(*Frame){tab, typing("y"), rubout}, "ab.>x"},
		{"leaving the line", []func(*Frame){tab, leave, comeBack(5)}, "ab  x"},
		{"undoing what followed", []func(*Frame){tab, typing("y"), undo}, "ab.>x"},
		{"undoing it", []func(*Frame){tab, undo, moveTo(5)}, "ab  x"},
		{"undoing and redoing it", []func(*Frame){tab, undo, redo}, "ab.>x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Cleanup(EndStep)
			frame := loadedFrame("ab", "next")
			frame.Dot.Col = 3
			space := spaceInUse(frame)
			for _, edit := range append(tt.edits, typing("x")) {
				BeginStep(frame)
				edit(frame)
				EndStep()
				requireTrimmed(t, frame, space)
				requireTabsFit(t, frame, tt.name)
			}
			assert.Equal(t, tt.want, shown(frame)[0])

			for frame.Undo() {
			}
			assert.Equal(t, []string{"ab", "next"}, shown(frame))
			for frame.Redo() {
			}
			assert.Equal(t, tt.want, shown(frame)[0])
		})
	}
}

func TestATabLeftAtTheEndByADeletionIsKept(t *testing.T) {
	t.Cleanup(EndStep)
	frame := loadedFrame("a\told")
	frame.Dot.Col = 5
	BeginStep(frame)
	Remove(frame.Dot, &Mark{Line: frame.Dot.Line, Col: 8})
	EndStep()
	require.Equal(t, []string{"a"}, shown(frame), "a line's text should not end in a tab")

	BeginStep(frame)
	typeAtDot(frame, "new")
	EndStep()

	assert.Equal(t, []string{"a..>new"}, shown(frame))
}

func TestTabsKeptWithinAStep(t *testing.T) {
	t.Run("moved by the fitting of others", func(t *testing.T) {
		t.Cleanup(EndStep)
		frame := loadedFrame("a\tb")
		BeginStep(frame)
		frame.Dot.Col = 1
		typeAtDot(frame, "X")
		frame.Dot.Col = frame.Dot.Line.Used + 1
		InsertTabs(1, frame.Dot)
		EndStep()
		assert.Equal(t, 9, frame.Dot.Col)
		typeAtDot(frame, "y")
		assert.Equal(t, []string{"Xa.>b..>y"}, shown(frame))
	})

	t.Run("lines put in after it", func(t *testing.T) {
		t.Cleanup(EndStep)
		frame := loadedFrame("ab", "next")
		frame.Dot.Col = 3
		BeginStep(frame)
		InsertTabs(1, frame.Dot)
		_, err := InsertTpar(&TPar{Str: NewStrFrom("one"), Len: 3, Con: &TPar{Str: NewStrFrom("two"), Len: 3}}, frame.Dot, nil)
		require.NoError(t, err)
		EndStep()
		assert.Equal(t, []string{"ab.>one", "two", "next"}, shown(frame))
	})

	t.Run("lines copied to after it", func(t *testing.T) {
		t.Cleanup(EndStep)
		frame := loadedFrame("ab", "one", "two")
		frame.Dot.Col = 3
		BeginStep(frame)
		InsertTabs(1, frame.Dot)
		_, _, err := Move(true, 1, &Mark{Line: frame.LineFromNumber(2), Col: 1}, &Mark{Line: frame.LineFromNumber(3), Col: 3}, frame.Dot, nil, nil)
		require.NoError(t, err)
		EndStep()
		assert.Equal(t, []string{"ab.>one", "tw", "one", "two"}, shown(frame))
	})

	t.Run("on the null line", func(t *testing.T) {
		t.Cleanup(EndStep)
		frame := loadedFrame("ab")
		frame.Dot = MarkCreate(frame.LastLine(), 1, frame.Dot)
		BeginStep(frame)
		InsertTabs(1, frame.Dot)
		EndStep()
		typeAtDot(frame, "x")
		assert.Equal(t, []string{"ab", "...>x"}, shown(frame))
	})
}

func TestTabsPastAFullLineAreTrimmedAgain(t *testing.T) {
	t.Cleanup(EndStep)
	frame := loadedFrame(strings.Repeat("x", MaxStrLen-4))
	line := frame.FirstLine()
	frame.Dot.Col = MaxStrLen - 3
	BeginStep(frame)
	require.True(t, InsertTabs(1, frame.Dot))
	assert.False(t, Insert(true, 1, NewStrFrom("y"), 1, &Mark{Line: line, Col: 1}))
	EndStep()
	assert.Equal(t, MaxStrLen-4, line.Used)
}
