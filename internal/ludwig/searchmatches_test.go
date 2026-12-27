package ludwig

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/text"
)

// searchFrame returns a frame holding lines whose last G target is target,
// compiled if it is a pattern, as G leaves it.
func searchFrame(t *testing.T, lines []string, dlm rune, target string) (*Frame, []*text.Line, text.TPar) {
	t.Helper()
	frame, textLines := contentLinesInFrame(lines)
	tpar := text.TPar{Dlm: dlm, Len: utf8.RuneCountInString(target), Str: text.NewStrFrom(target)}
	frame.GetTpar = tpar
	if dlm == text.TpdSmart {
		var ok bool
		frame.GetPatternPtr, ok = eqsgetrepPatternBuild(frame, tpar, nil)
		require.True(t, ok, "the pattern should compile")
	}
	return frame, textLines, tpar
}

// assertGetAgrees checks that G with count n from column 1 of line lands on
// the nth of matches, and that one more count leaves the line.
func assertGetAgrees(t *testing.T, frame *Frame, line *text.Line, tpar text.TPar, matches []searchMatch) {
	t.Helper()
	get := func(count int) bool {
		frame.Dot = text.MarkCreate(line, 1, frame.Dot)
		request := tpar
		request.Str = tpar.Str.Clone()
		return eqsGetRepGet(frame, count, request, true)
	}
	for i, m := range matches {
		require.True(t, get(i+1), "G should find match %d", i+1)
		assert.Same(t, line, frame.Marks[text.MarkEquals].Line)
		assert.Equal(t, m.start, frame.Marks[text.MarkEquals].Col, "start of match %d", i+1)
		assert.Same(t, line, frame.Dot.Line)
		assert.Equal(t, m.finish, frame.Dot.Col, "finish of match %d", i+1)
	}
	if get(len(matches) + 1) {
		assert.NotSame(t, line, frame.Dot.Line, "G should find no more matches on the line")
	}
}

func TestSearchMatches(t *testing.T) {
	useFakeTerminal(t, 80, 24)
	for _, tc := range []struct {
		name   string
		line   string
		dlm    rune
		target string
		want   []searchMatch
	}{
		{"CaseBlind", "ab xAB abab", '/', "ab", []searchMatch{{1, 3}, {5, 7}, {8, 10}, {10, 12}}},
		{"ExactCase", "ab xAB abab", '"', "AB", []searchMatch{{5, 7}}},
		{"NoOverlap", "aaaaa", '/', "aa", []searchMatch{{1, 3}, {3, 5}}},
		{"TrailingSpace", "ab abc ab", '/', "ab ", []searchMatch{{1, 4}, {8, 11}}},
		{"WideCharacters", "bêta ÊTA 漢字ê", '/', "ê", []searchMatch{{2, 3}, {6, 7}, {12, 13}}},
		{"NoMatch", "abc", '/', "x", nil},
		{"EmptyLine", "", '/', "a", nil},
		{"Pattern", "a12 b3 456", text.TpdSmart, "+N", []searchMatch{{2, 4}, {6, 7}, {8, 11}}},
		{"PatternLiteral", "Ab ab AB", text.TpdSmart, "'ab'", []searchMatch{{1, 3}, {4, 6}, {7, 9}}},
		{"PatternExactCase", "Ab ab AB", text.TpdSmart, `"ab"`, []searchMatch{{4, 6}}},
		{"PatternContext", "x1 y2 x3", text.TpdSmart, "'x',N", []searchMatch{{2, 3}, {8, 9}}},
		{"PatternNoMatch", "abc", text.TpdSmart, "+N", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, lines, tpar := searchFrame(t, []string{tc.line, "a1 ab"}, tc.dlm, tc.target)
			matches := lastTarget(frame).matchesOn(frame, lines[0])
			assert.Equal(t, tc.want, matches)
			assertGetAgrees(t, frame, lines[0], tpar, matches)
		})
	}
}

func TestSearchMatchesLeavesTheTargetAlone(t *testing.T) {
	frame, lines, _ := searchFrame(t, []string{"AB"}, '/', "AB")
	require.Len(t, lastTarget(frame).matchesOn(frame, lines[0]), 1)
	assert.Equal(t, "AB", frame.GetTpar.Str.Slice(1, 2))
}

func TestSearchMatchesLeaveOutEmptyMatches(t *testing.T) {
	useFakeTerminal(t, 80, 24)
	frame, lines, _ := searchFrame(t, []string{"a1b22c"}, text.TpdSmart, "*N")
	assert.Equal(t, []searchMatch{{2, 3}, {4, 6}}, lastTarget(frame).matchesOn(frame, lines[0]))
}

func TestSearchMatchesWithoutATarget(t *testing.T) {
	frame, lines := contentLinesInFrame([]string{"abc"})
	assert.Nil(t, lastTarget(frame).matchesOn(frame, lines[0]))

	frame.GetTpar = text.TPar{Dlm: text.TpdSmart, Len: 2, Str: text.NewStrFrom("+N")}
	assert.Nil(t, lastTarget(frame).matchesOn(frame, lines[0]), "a pattern G has not compiled has no matches")
}

// TestGetWithATrailingSpace checks how G matches a target that ends in a
// space: before a space, or at the end of a line that is not full.
func TestGetWithATrailingSpace(t *testing.T) {
	get := func(frame *Frame, line *text.Line, col, count int) (int, int, bool) {
		frame.Dot = text.MarkCreate(line, col, frame.Dot)
		tpar := text.TPar{Dlm: '/', Len: 3, Str: text.NewStrFrom("ab ")}
		if !eqsGetRepGet(frame, count, tpar, true) {
			return 0, 0, false
		}
		return frame.Dot.Col, frame.Marks[text.MarkEquals].Col, true
	}

	t.Run("Forwards", func(t *testing.T) {
		frame, lines := contentLinesInFrame([]string{"ab abc ab"})
		dot, equals, ok := get(frame, lines[0], 1, 2)
		require.True(t, ok)
		assert.Equal(t, [2]int{11, 8}, [2]int{dot, equals}, "abc is passed over, and the end of the line is a space")
	})

	t.Run("Backwards", func(t *testing.T) {
		frame, lines := contentLinesInFrame([]string{"ab abc ab"})
		dot, equals, ok := get(frame, lines[0], 10, -1)
		require.True(t, ok)
		assert.Equal(t, [2]int{8, 11}, [2]int{dot, equals})

		dot, equals, ok = get(frame, lines[0], 8, -1)
		require.True(t, ok)
		assert.Equal(t, [2]int{1, 4}, [2]int{dot, equals}, "abc is passed over")
	})

	t.Run("NotAtTheEndOfAFullLine", func(t *testing.T) {
		full := strings.Repeat("x", text.MaxStrLen-2) + "ab"
		frame, lines := contentLinesInFrame([]string{full})
		_, _, ok := get(frame, lines[0], 1, 1)
		assert.False(t, ok)
	})
}
