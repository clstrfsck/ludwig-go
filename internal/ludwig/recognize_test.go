package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type matchResult struct {
	found     bool
	startPos  int
	finishPos int
}

// matchPattern runs the whole pattern pipeline - parse, DFA conversion and
// recognition - over content, the way EQS and GET do.
func matchPattern(t *testing.T, pattern string, content string, startCol int) matchResult {
	t.Helper()
	frame, line := contentLineInFrame(content)
	frame.Dot = MarkCreate(line, 1, frame.Dot)

	tpar := TPar{Str: NewStrFrom(pattern), Len: len(pattern), Dlm: TpdSmart}
	patternDefinition := PatternDef{Strng: *NewBlankStr(MaxStrLen)}
	var nfaTable NFATable
	var firstPatternStart, patternFinalState, leftContextEnd, middleContextEnd, statesUsed int

	err := PatternParser(frame, &tpar, &nfaTable, &firstPatternStart, &patternFinalState,
		&leftContextEnd, &middleContextEnd, &patternDefinition, &statesUsed)
	assert.NoError(t, err, "parsing %q", pattern)

	table := PatternDFATableInitialize(nil, patternDefinition)
	var dfaStart, dfaEnd int
	err = PatternDFAConvert(&nfaTable, table, firstPatternStart, &patternFinalState,
		leftContextEnd, middleContextEnd, &dfaStart, &dfaEnd)
	assert.NoError(t, err, "converting %q", pattern)

	markFlag := false
	var result matchResult
	result.found = PatternRecognize(frame, table, line, startCol, &markFlag,
		&result.startPos, &result.finishPos)
	return result
}

func assertMatchAt(t *testing.T, pattern, content string, wantStart, wantFinish int) {
	t.Helper()
	got := matchPattern(t, pattern, content, 1)
	assert.True(t, got.found, "%q should match %q", pattern, content)
	assert.Equal(t, wantStart, got.startPos, "start of %q in %q", pattern, content)
	assert.Equal(t, wantFinish, got.finishPos, "finish of %q in %q", pattern, content)
}

func assertNoMatch(t *testing.T, pattern, content string) {
	t.Helper()
	assert.False(t, matchPattern(t, pattern, content, 1).found,
		"%q should not match %q", pattern, content)
}

func TestPatternRecognizeStrings(t *testing.T) {
	assertMatchAt(t, "'bc'", "abcd", 2, 4)
	assertNoMatch(t, "'xy'", "abcd")
	assertMatchAt(t, "'a'", "zA", 2, 3)
	assertNoMatch(t, `"a"`, "zA")
	assertNoMatch(t, `"A"`, "za")
}

func TestPatternRecognizeCharacterClasses(t *testing.T) {
	assertMatchAt(t, "a", "7z", 2, 3)
	assertMatchAt(t, "n", "ab7cd", 3, 4)
	assertNoMatch(t, "n", "abcd")
	assertMatchAt(t, "u", "abCd", 3, 4)
	assertMatchAt(t, "p", "ab,cd", 3, 4)
	assertNoMatch(t, "<p", "abcd")
	assertMatchAt(t, "s", "ab cd", 3, 4)
	assertMatchAt(t, "c", "abc", 1, 2)
}

// The matcher pushes a space through at end of line, which a negated class
// would match, so these anchor at the start of the line.
func TestPatternRecognizeNegatedClasses(t *testing.T) {
	assertMatchAt(t, "<-n", "a23", 1, 2)
	assertNoMatch(t, "<-n", "123")
	assertMatchAt(t, "<-l", "Abc", 1, 2)
	assertNoMatch(t, "<-l", "abc")
}

func TestPatternRecognizeDefinedSets(t *testing.T) {
	assertMatchAt(t, "d'xyz'", "aby", 3, 4)
	assertNoMatch(t, "<d'xyz'", "abc")
	assertMatchAt(t, "d'a..c'", "zzb", 3, 4)
	assertNoMatch(t, "<d'a..c'", "xyz")

	assertMatchAt(t, "<-d'abc'", "zbc", 1, 2)
	assertNoMatch(t, "<-d'abc'", "abc")
	assertNoMatch(t, "<-d'a..z'", "abc")
}

func TestPatternRecognizePositionals(t *testing.T) {
	assertMatchAt(t, "'bc'>", "abc", 2, 4)
	assertNoMatch(t, "'ab'>", "abc")
	assertMatchAt(t, "<3'a'", "aaab", 1, 4)
	assertNoMatch(t, "<4'a'", "aaab")
}

func TestPatternRecognizeRepetition(t *testing.T) {
	assertMatchAt(t, "3'a'", "baaa", 2, 5)
	assertNoMatch(t, "3'a'", "baa")
	assertMatchAt(t, "+n", "ab123", 3, 6)
}
