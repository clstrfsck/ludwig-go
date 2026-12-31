// Tests for nextbridge.go

package ludwig

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"ludwig-go/internal/text"
)

// oneOf returns a predicate for the characters of chars.
func oneOf(chars string) predicate {
	return func(ch rune) bool { return strings.ContainsRune(chars, ch) }
}

func TestSearchForward(t *testing.T) {
	for _, tc := range []struct {
		name, text, chars string
		from, want        markPlace
	}{
		{"AtTheStart", "hello", "h", markPlace{1, 1}, markPlace{1, 1}},
		{"FirstOfTwo", "hello", "l", markPlace{1, 1}, markPlace{1, 3}},
		{"OnTheNextLine", "aaa|bbb", "b", markPlace{1, 1}, markPlace{2, 1}},
		{"AtTheStartOfTheNextLineFromFurtherAlong", "aaa|bbb", "b", markPlace{1, 3}, markPlace{2, 1}},
		{"TheEndOfALineIsASpace", "abc", " ", markPlace{1, 1}, markPlace{1, 4}},
		{"FromTheEndOfALine", "abc", " ", markPlace{1, 4}, markPlace{1, 4}},
		{"FromPastTheEndOfALine", "abc|x", " ", markPlace{1, 6}, markPlace{2, 2}},
		{"NotFound", "abc", "x", markPlace{1, 1}, markPlace{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, lines := contentLinesInFrame(strings.Split(tc.text, "|"))

			line, col := searchForward(oneOf(tc.chars), lines[tc.from[0]-1], tc.from[1])

			assertFound(t, tc.want, line, col)
		})
	}
}

func TestSearchBackward(t *testing.T) {
	for _, tc := range []struct {
		name, text, chars string
		from              markPlace
		bridge            bool
		want              markPlace
	}{
		{"LastOfTwo", "hello", "l", markPlace{1, 5}, false, markPlace{1, 4}},
		{"AtTheStart", "hello", "h", markPlace{1, 5}, false, markPlace{1, 1}},
		{"OnTheLineBefore", "abc|xyz", "b", markPlace{2, 1}, false, markPlace{1, 2}},
		{"TheEndOfTheLineBeforeIsASpace", "abc|xyz", " ", markPlace{2, 1}, false, markPlace{1, 4}},
		{"PastTheEndOfALineIsASpace", "abc", " ", markPlace{1, 5}, false, markPlace{1, 5}},
		{"TheLastCharacterIsNotPastTheEnd", "abc", " ", markPlace{1, 3}, false, markPlace{}},
		{"FromPastTheEndOfALine", "abc", "c", markPlace{1, 5}, false, markPlace{1, 3}},
		{"NotFound", "abc", "x", markPlace{1, 3}, false, markPlace{}},
		{"NotFoundByBridge", "abc", "x", markPlace{1, 3}, true, markPlace{1, 0}},
		{"BridgeStopsAtTheEndOfTheLineBefore", "abc|xyz", " c", markPlace{2, 3}, true, markPlace{2, 0}},
		{"BridgeGoesOnToTheLineBefore", "abc|xyz", "c", markPlace{2, 3}, true, markPlace{1, 3}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, lines := contentLinesInFrame(strings.Split(tc.text, "|"))

			line, col := searchBackward(oneOf(tc.chars), lines[tc.from[0]-1], tc.from[1], tc.bridge)

			assertFound(t, tc.want, line, col)
		})
	}
}

// assertFound checks what a search returned. The zero want is for nothing found.
func assertFound(t *testing.T, want markPlace, line *text.Line, col int) {
	t.Helper()
	got := markPlace{0, col}
	if line != nil {
		got[0] = line.Number()
	}
	assert.Equal(t, want, got)
}

func TestNextbridgeCommand(t *testing.T) {
	const next, bridge = false, true
	for _, tc := range []struct {
		name, line string
		dot, count int
		chars      string
		bridge, ok bool
		want       int
	}{
		{"ZeroStaysPut", "hello", 3, 0, "x", next, true, 3},
		{"Forward", "hello world", 1, 1, " ", next, true, 6},
		{"SecondForward", "hello world test", 1, 2, " ", next, true, 12},
		{"SecondOfTwoTogether", "hello", 1, 2, "l", next, true, 4},
		{"NotTheCharacterAtDot", "hello", 3, 1, "l", next, true, 4},
		{"NotFoundForward", "hello", 1, 1, "x", next, false, 1},
		{"BackwardStopsAfterIt", "hello world", 8, -1, " ", next, true, 7},
		{"SecondBackward", "one two three", 10, -2, " ", next, true, 5},
		{"BackwardNotTheCharacterBeforeDot", "a b c", 5, -1, " ", next, true, 3},
		{"NotFoundBackward", "hello", 3, -1, "x", next, false, 3},
		{"BridgeStopsAtAnotherCharacter", "hello", 2, 1, "aeiou", bridge, true, 3},
		{"Range", "HELLO world", 1, 1, "a..z", next, true, 7},
		{"RangeLeavesOutItsDots", "X.b", 1, 1, "a..z", next, true, 3},
		{"TwoRanges", "X.b5", 1, 1, "0..9a..z", next, true, 3},
		{"DotsWithNoEndAreThemselves", "Xb.", 1, 1, "a..", next, true, 3},
		{"OneDotIsNoRange", "Xb.", 1, 1, "a.-z", next, true, 3},
		{"NorIsADotAfterAnotherCharacter", "Xb.", 1, 1, "a-.z", next, true, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, line := contentLineInFrame(tc.line)
			frame.Dot.Col = tc.dot

			ok := nextbridgeCommand(frame, tc.count, createTestTpar(tc.chars), tc.bridge)

			assert.Equal(t, tc.ok, ok)
			assertMarkAt(t, frame.Dot, line, tc.want)
			if tc.ok {
				assertMarkAt(t, frame.Marks[text.MarkEquals], line, tc.dot)
			} else {
				assert.Nil(t, frame.Marks[text.MarkEquals])
			}
		})
	}
}

// TestBridgeBackward checks that Dot goes back only over characters of the set.
// The end of a line counts as a space.
func TestBridgeBackward(t *testing.T) {
	for _, tc := range []struct {
		name, text, command string
		dot, want           markPlace
	}{
		{"ToAnotherCharacter", "xaab", "-BR'a'", markPlace{1, 4}, markPlace{1, 2}},
		{"ToTheStartOfTheFrame", "aaab", "-BR'a'", markPlace{1, 4}, markPlace{1, 1}},
		{"ToTheStartOfALine", "b|aaab", "-BR'a'", markPlace{2, 4}, markPlace{2, 1}},
		{"ToTheStartOfALineAfterAnEmptyOne", "b||aaab", "-BR'a'", markPlace{3, 4}, markPlace{3, 1}},
		{"OverTheEndsOfLines", "b  |  | c", "-BR' '", markPlace{3, 2}, markPlace{1, 2}},
		{"OverTheEndsOfLinesToTheStartOfTheFrame", " | c", "-BR' '", markPlace{2, 2}, markPlace{1, 1}},
		{"OverNothing", "baab", "-BR'x'", markPlace{1, 3}, markPlace{1, 3}},
		{"OverNothingAtTheStartOfTheFrame", "aaa", "-BR'x'", markPlace{1, 1}, markPlace{1, 1}},
		{"OverNothingAtTheStartOfALine", "b|aaab", "-BR'x'", markPlace{2, 1}, markPlace{2, 1}},
		{"OverNothingPastTheEndOfALine", "aaa", "-BR'a'", markPlace{1, 6}, markPlace{1, 6}},
		{"FromPastTheEndOfALine", "ab", "-BR' '", markPlace{1, 6}, markPlace{1, 3}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, _ := commandFrame(t, strings.Split(tc.text, "|")...)
			putDot(frame, tc.dot)

			_, ok := runCommands(t, frame, ed, tc.command)

			assert.True(t, ok)
			assert.Equal(t, tc.want, placeOf(frame.Dot))
			assert.Equal(t, tc.dot, placeOf(frame.Marks[text.MarkEquals]))
		})
	}
}
