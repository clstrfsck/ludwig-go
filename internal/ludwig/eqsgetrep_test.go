package ludwig

import (
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/pattern"
	"ludwig-go/internal/text"
)

func caseBlindTpar(target string, dlm rune) text.TPar {
	return text.TPar{Str: text.NewStrFrom(target), Len: utf8.RuneCountInString(target), Dlm: dlm}
}

func TestCaseBlindGetFolds(t *testing.T) {
	useFakeTerminal(t, 40, 6)
	for _, tc := range []struct{ target, line string }{
		{"\u00df", "x\u1e9ey"}, // ß finds ẞ
		{"\u03c2", "x\u03a3y"}, // ς finds Σ
		{"k", "x\u212ay"},      // k finds the Kelvin sign
		{"\u017f", "xSy"},      // ſ finds S
	} {
		frame, _ := contentLineInFrame(tc.line)

		found := eqsGetRepGet(frame, 1, caseBlindTpar(tc.target, '/'), true)

		assert.True(t, found, "%q should find %q", tc.target, tc.line)
		assert.Equal(t, 3, frame.Dot.Col, "Dot should be after the match")
	}

	frame, _ := contentLineInFrame("x\u1e9ey")
	assert.False(t, eqsGetRepGet(frame, 1, caseBlindTpar("\u00df", '"'), true),
		"in double quotes the case must match exactly")
}

func TestCaseBlindEqsFolds(t *testing.T) {
	useFakeTerminal(t, 40, 6)
	frame, _ := contentLineInFrame("\u1e9e\u03a3!")

	assert.True(t, eqsGetRepEqs(frame, LeadParamNone, caseBlindTpar("\u00df\u03c2", '/')))
	assert.Equal(t, 3, frame.Marks[text.MarkEquals].Col)
}

func TestSetPatternLineReusesItsBufferAcrossLines(t *testing.T) {
	frame, lines := contentLinesInFrame([]string{"a longer first line", "short"})
	frame.Marks[1] = text.MarkCreate(lines[0], 4, frame.Marks[1])
	var pl pattern.Line

	setPatternLine(&pl, frame, lines[0])
	assert.Equal(t, "a longer first line", string(pl.Text))
	assert.Equal(t, 4, pl.MarkCols[1])
	first := &pl.Text[0]

	setPatternLine(&pl, frame, lines[1])
	assert.Equal(t, "short", string(pl.Text), "nothing should be left from the longer line")
	assert.Zero(t, pl.MarkCols[1], "the mark is on the other line")
	assert.Same(t, first, &pl.Text[0], "the buffer should be reused")
}

func TestPatternCommandsFindMatchesInsideFailedAttempts(t *testing.T) {
	for _, tc := range []struct {
		name, line, commands, want string
		col                        int
	}{
		{"Get", "aab ab", "G`'ab'`", "aab ab", 4},
		{"GetTheSecond", "aab aab", "2G`'ab'`", "aab aab", 8},
		{"GetBackwards", "aab b", ">J -G`'ab'`", "aab b", 2},
		{"ReplaceAll", "aab aaab b", ">R`'ab'`X`", "aX aaX b", 7},
		{"ReplaceTheLongest", "aaab ab b", ">R`+'a''b'`X`", "X X b", 4},
		{"GetEmptyMatchesMovesOn", "bbab", "3G`*'a'`", "bbab", 4},
		{"GetTestsAMarkAfterTheLastMatch", "ab c", "J 1M -J 2G`'a'|@1'b'`", "ab c", 3},
		{"EqualStringAtDot", "aab", "J EQS`'ab'`[I/!/]", "a!ab", 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, ft := commandFrame(t, tc.line, "")

			frame, ok := runCommands(t, frame, ed, tc.commands)

			require.True(t, ok, "message: %q", ft.Shown())
			assert.Equal(t, tc.want, frameText(frame)[0])
			assert.Equal(t, tc.col, frame.Dot.Col, "Dot's column")
		})
	}
}
