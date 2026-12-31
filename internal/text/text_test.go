package text

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestReturnCol starts each line at the left margin, or below or above the text
// that indents it. The column is that of Dot on the first line.
func TestReturnCol(t *testing.T) {
	for _, tt := range []struct {
		name      string
		line      string
		next      string
		col       int
		margin    int
		indented  bool
		splitting bool
		want      int
	}{
		{name: "before the margin", line: "abc", col: 9, margin: 10, want: 1},
		{name: "at the margin", line: "abc", col: 10, margin: 10, want: 10},
		{name: "after the margin", line: "abc", col: 15, margin: 10, want: 10},
		{name: "not indented", line: "    a", next: "  b", col: 5, margin: 1, want: 1},
		{name: "below this line", line: "    a", col: 5, margin: 1, indented: true, want: 5},
		{name: "above the next line", line: "    a", next: "  b", col: 5, margin: 1, indented: true, want: 3},
		{name: "this line starts first", line: "  a", next: "    b", col: 5, margin: 1, indented: true, want: 3},
		{name: "splitting ignores the next line", line: "    a", next: "  b", col: 5, margin: 1, indented: true, splitting: true, want: 5},
		{name: "splitting a line that starts later", line: "  a", next: "    b", col: 5, margin: 1, indented: true, splitting: true, want: 3},
		{name: "this line is empty", next: "    b", col: 1, margin: 1, indented: true, want: 5},
		{name: "this line is blank", line: "   ", next: "  b", col: 1, margin: 1, indented: true, want: 3},
		{name: "both are empty", col: 1, margin: 1, indented: true, want: 1},
		{name: "text from the margin", line: "a b", col: 3, margin: 2, indented: true, splitting: true, want: 3},
		{name: "one letter", line: "a", col: 2, margin: 1, indented: true, want: 1},
		{name: "one letter on the next line", line: "", next: "b", col: 1, margin: 1, indented: true, want: 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			frame := loadedFrame(tt.line, tt.next)
			frame.MarginLeft = tt.margin
			if tt.indented {
				frame.Options.Set(OptAutoIndent)
			}
			assert.Equal(t, tt.want, frame.FirstLine().ReturnCol(tt.col, tt.splitting))
		})
	}

	t.Run("the end of the frame does not count as a line", func(t *testing.T) {
		frame := loadedFrame("  a")
		frame.Options.Set(OptAutoIndent)
		// As the end-of-file message is drawn on it.
		frame.LastLine().Str = *NewStrFrom("x")
		assert.Equal(t, 3, frame.FirstLine().ReturnCol(4, false))
		assert.Equal(t, 1, frame.LastLine().ReturnCol(4, false))
	})
}

func TestRealizeNull(t *testing.T) {
	frame := loadedFrame("a")
	null := frame.LastLine()
	other := MarkCreate(null, 4, nil)
	frame.Dot = MarkCreate(null, 2, frame.Dot)

	null.RealizeNull()

	assert.Equal(t, []string{"a", "", ""}, lineTexts(frame))
	assert.Same(t, null, frame.LastLine())
	assert.Equal(t, Mark{Line: null.Prev(), Col: 4}, *other)
	assert.Equal(t, Mark{Line: null.Prev(), Col: 2}, *frame.Dot)
	assert.True(t, frame.TextModified)
	assert.Equal(t, *frame.Dot, *frame.Marks[MarkModified])
}

func TestInsertText(t *testing.T) {
	for _, tt := range []struct {
		name  string
		line  int
		col   int
		count int
		text  string
		want  []string
	}{
		{"in a line", 1, 4, 1, "XY", []string{"HelXYlo", ""}},
		{"several times", 1, 1, 3, "XY", []string{"XYXYXYHello", ""}},
		{"at the end", 1, 6, 1, "X", []string{"HelloX", ""}},
		{"past the end", 1, 8, 1, "X", []string{"Hello  X", ""}},
		{"nothing", 2, 1, 5, "", []string{"Hello", ""}},
		{"no times", 2, 1, 0, "X", []string{"Hello", ""}},
		{"on the null line", 2, 3, 1, "X", []string{"Hello", "  X", ""}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			frame := loadedFrame("Hello")
			dst := MarkCreate(frame.LineFromNumber(tt.line), tt.col, nil)
			require.True(t, Insert(true, tt.count, NewStrFrom(tt.text), len(tt.text), dst))
			assert.Equal(t, tt.want, lineTexts(frame))
			assert.Equal(t, place{tt.line, tt.col + tt.count*len(tt.text)}, placeOf(dst))
		})
	}
}

func TestOvertypeText(t *testing.T) {
	for _, tt := range []struct {
		name  string
		line  int
		col   int
		count int
		text  string
		want  []string
	}{
		{"in a line", 1, 2, 1, "XY", []string{"HXYlo", ""}},
		{"several times", 1, 1, 2, "XY", []string{"XYXYo", ""}},
		{"over the end", 1, 5, 1, "XY", []string{"HellXY", ""}},
		{"past the end", 1, 8, 1, "X", []string{"Hello  X", ""}},
		{"nothing", 2, 1, 5, "", []string{"Hello", ""}},
		{"no times", 2, 1, 0, "X", []string{"Hello", ""}},
		{"on the null line", 2, 3, 1, "X", []string{"Hello", "  X", ""}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			frame := loadedFrame("Hello")
			dst := MarkCreate(frame.LineFromNumber(tt.line), tt.col, nil)
			other := MarkCreate(frame.FirstLine(), 4, nil)
			require.True(t, Overtype(true, tt.count, NewStrFrom(tt.text), len(tt.text), dst))
			assert.Equal(t, tt.want, lineTexts(frame))
			assert.Equal(t, place{tt.line, tt.col + tt.count*len(tt.text)}, placeOf(dst))
			assert.Equal(t, place{1, 4}, placeOf(other), "other marks stay where they are")
		})
	}
}

func TestEditsNotDrawn(t *testing.T) {
	d := &mirror{t: t, shown: map[*Line]string{}}
	SetDisplay(d)
	t.Cleanup(func() { SetDisplay(noDisplay{}) })
	frame := loadedFrame("Hello")
	line := frame.FirstLine()
	d.show(line)

	require.True(t, Insert(false, 1, NewStrFrom("X"), 1, MarkCreate(line, 1, nil)))
	require.True(t, Overtype(false, 1, NewStrFrom("Y"), 1, MarkCreate(line, 2, nil)))

	assert.Equal(t, "XYello", line.text())
	assert.Equal(t, "Hello", d.shown[line])
}

func TestDeleteChars(t *testing.T) {
	for _, c := range []struct {
		name  string
		col   int
		count int
		want  string
	}{
		{"FromTheMiddle", 3, 2, "abef"},
		{"ToTheEnd", 4, 3, "abc"},
		{"PastTheEnd", 5, 10, "abcd"},
		{"BeyondTheText", 9, 2, "abcdef"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, line := contentFrame("abcdef")
			other := MarkCreate(line, 6, nil)

			DeleteChars(&Mark{Line: line, Col: c.col}, c.count)

			assert.Equal(t, c.want, line.Str.Slice(1, line.Used))
			assert.Equal(t, 6, other.Col, "the line's marks stay where they are")
		})
	}
}

func TestDeletingNothingIsNotAStep(t *testing.T) {
	t.Cleanup(EndStep)
	frame, lines := historyFrame("abcdef")
	BeginStep(frame)
	DeleteChars(&Mark{Line: lines[0], Col: 3}, 0)
	DeleteChars(&Mark{Line: lines[0], Col: 9}, 2)
	EndStep()
	assert.Zero(t, frame.History.Steps())
}

func TestRemoveText(t *testing.T) {
	for _, tt := range []struct {
		name     string
		one, two place
		want     []string
	}{
		{"from the start of a line", place{1, 1}, place{1, 3}, []string{"rst line", "Second line", "Third line", ""}},
		{"to the end of a line", place{1, 6}, place{1, 11}, []string{"First", "Second line", "Third line", ""}},
		{"a whole line", place{1, 1}, place{1, 11}, []string{"", "Second line", "Third line", ""}},
		{"a line break", place{1, 11}, place{2, 1}, []string{"First lineSecond line", "Third line", ""}},
		{"to a shorter start", place{1, 7}, place{2, 3}, []string{"First cond line", "Third line", ""}},
		{"to a longer start", place{1, 3}, place{2, 8}, []string{"Filine", "Third line", ""}},
		{"a line between", place{1, 7}, place{3, 7}, []string{"First line", ""}},
		{"whole lines", place{1, 1}, place{3, 1}, []string{"Third line", ""}},
		{"to the null line", place{2, 1}, place{4, 1}, []string{"First line", ""}},
		{"from in a line to the null line", place{2, 7}, place{4, 1}, []string{"First line", "Second", ""}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			frame := loadedFrame("First line", "Second line", "Third line")
			one := MarkCreate(frame.lineAt(tt.one.line), tt.one.col, nil)
			two := MarkCreate(frame.lineAt(tt.two.line), tt.two.col, nil)
			require.True(t, Remove(one, two))
			assert.Equal(t, tt.want, lineTexts(frame))
			assert.Equal(t, tt.one, placeOf(two))
		})
	}
}

func TestSplitLine(t *testing.T) {
	for _, tt := range []struct {
		name   string
		col    int
		newCol int
		want   []string
	}{
		{"at the start", 1, 1, []string{"", "Hello World", ""}},
		{"in the middle", 7, 1, []string{"Hello ", "World", ""}},
		{"at the end", 12, 1, []string{"Hello World", "", ""}},
		{"past the end", 14, 1, []string{"Hello World", "", ""}},
		{"moving text left", 7, 3, []string{"Hello ", "  World", ""}},
		{"moving text right", 3, 5, []string{"He", "    llo World", ""}},
		{"to where RETURN puts it", 7, 0, []string{"Hello ", "   World", ""}},
	} {
		for _, shown := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s shown=%t", tt.name, shown), func(t *testing.T) {
				frame := loadedFrame("Hello World")
				frame.MarginLeft = 4
				if shown {
					frame.FirstLine().SetScrRowNr(1)
				}
				before := MarkCreate(frame.FirstLine(), tt.col, nil)
				equals, err := SplitLine(before, tt.newCol, nil)
				require.NoError(t, err)
				assert.Equal(t, tt.want, lineTexts(frame))
				assert.Equal(t, place{1, tt.col}, placeOf(equals))
				if tt.newCol != 0 {
					assert.Equal(t, place{2, tt.newCol}, placeOf(before))
				}
				assert.Equal(t, *before, *frame.Marks[MarkModified])
			})
		}
	}
}

func TestMoveText(t *testing.T) {
	for _, tt := range []struct {
		name          string
		copying       bool
		count         int
		one, two, dst place
		want          []string
	}{
		{"copy in a line", true, 1, place{1, 1}, place{1, 3}, place{1, 4}, []string{"abcabd", "efgh", "ijkl", ""}},
		{"copy twice", true, 2, place{1, 1}, place{1, 3}, place{2, 1}, []string{"abcd", "ababefgh", "ijkl", ""}},
		{"move right in a line", false, 1, place{1, 1}, place{1, 3}, place{1, 4}, []string{"cabd", "efgh", "ijkl", ""}},
		{"move left in a line", false, 1, place{1, 3}, place{1, 5}, place{1, 2}, []string{"acdb", "efgh", "ijkl", ""}},
		{"copy no times", true, 0, place{1, 1}, place{1, 3}, place{2, 1}, []string{"abcd", "efgh", "ijkl", ""}},
		{"copy a line break twice", true, 2, place{1, 7}, place{2, 1}, place{3, 1}, []string{"abcd", "efgh", "", "", "ijkl", ""}},
		{"copy over a line break", true, 1, place{1, 3}, place{2, 3}, place{3, 3}, []string{"abcd", "efgh", "ijcd", "efkl", ""}},
		{"copy over a line break twice", true, 2, place{1, 3}, place{2, 3}, place{3, 3}, []string{"abcd", "efgh", "ijcd", "efcd", "efkl", ""}},
		{"move over a line break", false, 1, place{1, 3}, place{2, 3}, place{3, 3}, []string{"abgh", "ijcd", "efkl", ""}},
		{"move a line down", false, 1, place{1, 1}, place{2, 1}, place{3, 1}, []string{"efgh", "abcd", "ijkl", ""}},
		{"move lines up", false, 1, place{2, 1}, place{4, 1}, place{1, 1}, []string{"efgh", "ijkl", "abcd", ""}},
		{"move lines to the end", false, 1, place{1, 1}, place{3, 1}, place{4, 1}, []string{"ijkl", "abcd", "efgh", ""}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			frame := loadedFrame("abcd", "efgh", "ijkl")
			at := func(p place) *Mark { return MarkCreate(frame.lineAt(p.line), p.col, nil) }
			_, _, err := Move(tt.copying, tt.count, at(tt.one), at(tt.two), at(tt.dst), nil, nil)
			require.NoError(t, err)
			assert.Equal(t, tt.want, lineTexts(frame))
		})
	}

	t.Run("copying stops when interrupted", func(t *testing.T) {
		interrupted := Interrupted
		Interrupted = func() bool { return true }
		t.Cleanup(func() { Interrupted = interrupted })
		frame := loadedFrame("abcd", "efgh")
		at := func(line, col int) *Mark { return MarkCreate(frame.lineAt(line), col, nil) }
		_, _, err := Move(true, 3, at(1, 1), at(2, 2), at(2, 5), nil, nil)
		assert.ErrorIs(t, err, ErrQuiet)
		assert.Equal(t, []string{"abcd", "efgh", ""}, lineTexts(frame))
		assert.False(t, frame.TextModified)
	})
}

// tparOf returns a trailing parameter of lines.
func tparOf(lines ...string) *TPar {
	var tpar *TPar
	for _, line := range slices.Backward(lines) {
		tpar = &TPar{Dlm: TpdLit, Str: NewStrFrom(line), Len: len(line), Con: tpar}
	}
	return tpar
}

func TestInsertTpar(t *testing.T) {
	for _, tt := range []struct {
		name  string
		at    place
		lines []string
		want  []string
		end   place
	}{
		{"one line", place{1, 7}, []string{"X"}, []string{"Hello XWorld", ""}, place{1, 8}},
		{"nothing", place{1, 7}, []string{""}, []string{"Hello World", ""}, place{1, 7}},
		{"two lines", place{1, 7}, []string{"X", "YZ"}, []string{"Hello X", "YZWorld", ""}, place{2, 3}},
		{"three lines", place{1, 7}, []string{"X", "Y", "Z"}, []string{"Hello X", "Y", "ZWorld", ""}, place{3, 2}},
		{"on the null line", place{2, 1}, []string{"X", "Y"}, []string{"Hello World", "X", "Y", ""}, place{3, 2}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			frame := loadedFrame("Hello World")
			before := MarkCreate(frame.lineAt(tt.at.line), tt.at.col, nil)
			equals, err := InsertTpar(tparOf(tt.lines...), before, nil)
			require.NoError(t, err)
			assert.Equal(t, tt.want, lineTexts(frame))
			assert.Equal(t, tt.at, placeOf(equals))
			assert.Equal(t, tt.end, placeOf(before))
		})
	}
}

func TestTheNullLineCannotBeSplit(t *testing.T) {
	frame := loadedFrame("abc")
	_, err := SplitLine(MarkCreate(frame.LastLine(), 1, nil), 1, nil)
	assert.ErrorIs(t, err, MsgCantSplitNullLine)
	assert.Equal(t, []string{"abc", ""}, lineTexts(frame))
}

// TestTheLongestLine makes edits that leave a line as long as one can be, and
// then the same ones with a character more, which must change nothing.
func TestTheLongestLine(t *testing.T) {
	x := func(count int) string { return strings.Repeat("x", count) }
	const most = MaxStrLen
	inserted := func(ok bool) error {
		if !ok {
			return MsgNoRoomOnLine
		}
		return nil
	}
	for _, tt := range []struct {
		name string
		// lines are those of the frame, with extra more characters than fit.
		lines   func(extra int) []string
		edit    func(at func(line, col int) *Mark, extra int) error
		longest int
	}{
		{"insert", func(extra int) []string { return []string{x(most - 6 + extra)} }, func(at func(int, int) *Mark, _ int) error {
			return inserted(Insert(true, 2, NewStrFrom("abc"), 3, at(1, 5)))
		}, 1},
		{"insert past the end", func(int) []string { return []string{"a"} }, func(at func(int, int) *Mark, extra int) error {
			return inserted(Insert(true, 1, NewStrFrom("abc"), 3, at(1, most-2+extra)))
		}, 1},
		{"overtype", func(int) []string { return []string{"a"} }, func(at func(int, int) *Mark, extra int) error {
			return inserted(Overtype(true, 2, NewStrFrom("abc"), 3, at(1, most-5+extra)))
		}, 1},
		{"split", func(int) []string { return []string{"abcdef"} }, func(at func(int, int) *Mark, extra int) error {
			_, err := SplitLine(at(1, 3), most-3+extra, nil)
			return err
		}, 2},
		{"remove a line break", func(extra int) []string { return []string{"abcde", x(most - 5 + extra)} }, func(at func(int, int) *Mark, _ int) error {
			return inserted(Remove(at(1, 6), at(2, 1)))
		}, 1},
		{"copy in a line", func(extra int) []string { return []string{x(most - 6 + extra)} }, func(at func(int, int) *Mark, _ int) error {
			_, _, err := Move(true, 3, at(1, 1), at(1, 3), at(1, 9), nil, nil)
			return err
		}, 1},
		{"move to another line", func(extra int) []string { return []string{"abcdef", x(most - 2 + extra)} }, func(at func(int, int) *Mark, _ int) error {
			_, _, err := Move(false, 1, at(1, 1), at(1, 3), at(2, 9), nil, nil)
			return err
		}, 2},
		{"move past the end of another line", func(int) []string { return []string{"abcdef", "x"} }, func(at func(int, int) *Mark, extra int) error {
			_, _, err := Move(false, 1, at(1, 1), at(1, 3), at(2, most-1+extra), nil, nil)
			return err
		}, 2},
		{"copy lines before text", func(extra int) []string { return []string{"ab", "cdef", x(most - 3 + extra)} }, func(at func(int, int) *Mark, _ int) error {
			_, _, err := Move(true, 1, at(1, 1), at(2, 4), at(3, 1), nil, nil)
			return err
		}, 4},
		{"copy lines twice", func(extra int) []string { return []string{x(most - 3 + extra), "cdef", "g"} }, func(at func(int, int) *Mark, _ int) error {
			_, _, err := Move(true, 2, at(1, 1), at(2, 4), at(3, 1), nil, nil)
			return err
		}, 4},
		{"insert a line", func(extra int) []string { return []string{x(most - 3 + extra)} }, func(at func(int, int) *Mark, _ int) error {
			_, err := InsertTpar(tparOf("abc"), at(1, 5), nil)
			return err
		}, 1},
		{"insert lines, the first being longest", func(int) []string { return []string{"abcdef"} }, func(at func(int, int) *Mark, extra int) error {
			_, err := InsertTpar(tparOf(x(most-4+extra), "gh"), at(1, 5), nil)
			return err
		}, 1},
		{"insert lines, the last being longest", func(int) []string { return []string{"abcdef"} }, func(at func(int, int) *Mark, extra int) error {
			_, err := InsertTpar(tparOf("gh", x(most-2+extra)), at(1, 5), nil)
			return err
		}, 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			for extra := range 3 {
				frame := loadedFrame(tt.lines(extra)...)
				before := lineTexts(frame)
				at := func(line, col int) *Mark { return MarkCreate(frame.lineAt(line), col, nil) }
				err := tt.edit(at, extra)
				if extra == 0 {
					require.NoError(t, err)
					require.Equal(t, most, frame.lineAt(tt.longest).Used)
				} else {
					require.ErrorIs(t, err, MsgNoRoomOnLine)
					require.True(t, slices.Equal(before, lineTexts(frame)), "nothing changes")
					require.False(t, frame.TextModified)
				}
			}
		})
	}
}

// TestEditsWithinALineAgainstAModel makes random inserts and removes in a
// line, some of characters that need runes, checking each against the same
// edit made to a plain list of characters.
func TestEditsWithinALineAgainstAModel(t *testing.T) {
	pieces := []string{"a", "bc", "é", "жук", "x y", "日本", "\t", "a\tb", strings.Repeat("long", 10)}
	for seed := range uint64(50) {
		r := rand.New(rand.NewPCG(seed, 11))
		frame := loadedFrame("the first text")
		line := frame.FirstLine()
		want := []rune("the first text")
		for range 100 {
			if r.IntN(2) == 0 {
				piece := pieces[r.IntN(len(pieces))]
				count, at := 1+r.IntN(2), r.IntN(len(want)+4)
				str, spaced := tabbedStr(piece)
				require.True(t, Insert(true, count, str, str.Len(), &Mark{Line: line, Col: at + 1}))
				for len(want) < at {
					want = append(want, ' ')
				}
				want = slices.Insert(want, at, []rune(strings.Repeat(spaced.String(), count))...)
			} else {
				from, size := r.IntN(len(want)+4), r.IntN(30)
				if r.IntN(2) == 0 {
					DeleteChars(&Mark{Line: line, Col: from + 1}, size)
				} else {
					require.True(t, Remove(&Mark{Line: line, Col: from + 1}, &Mark{Line: line, Col: from + 1 + size}))
				}
				if from < len(want) {
					want = slices.Delete(want, from, min(from+size, len(want)))
				}
			}
			require.Equal(t, string(want), line.Str.Slice(1, line.Used), "seed %d", seed)
			requireWholeTabs(t, frame, "seed %d", seed)
			require.LessOrEqual(t, line.Str.TrimmedLen(' ', line.Len()), line.Used, "seed %d: nothing but spaces beyond the text", seed)
		}
	}
}
