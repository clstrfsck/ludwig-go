package ludwig

import (
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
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

		found := eqsgetrepDumbGet(frame, 1, caseBlindTpar(tc.target, '/'), true)

		assert.True(t, found, "%q should find %q", tc.target, tc.line)
		assert.Equal(t, 3, frame.Dot.Col, "Dot should be after the match")
	}

	frame, _ := contentLineInFrame("x\u1e9ey")
	assert.False(t, eqsgetrepDumbGet(frame, 1, caseBlindTpar("\u00df", '"'), true),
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
