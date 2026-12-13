package pattern

import (
	"testing"
	"unicode/utf8"

	"ludwig-go/internal/text"

	"github.com/stretchr/testify/assert"
)

type matchResult struct {
	found     bool
	startPos  int
	finishPos int
}

// matchPattern runs the whole pattern pipeline - parse, DFA conversion and
// recognition - over content, the way EQS and GET do, with Dot at column 1.
func matchPattern(t *testing.T, pattern string, content string, startCol int) matchResult {
	t.Helper()
	tpar := text.TPar{Str: text.NewStrFrom(pattern), Len: utf8.RuneCountInString(pattern), Dlm: text.TpdSmart}
	definition := Definition{Strng: *text.NewBlankStr(text.MaxStrLen)}
	var nfaTable NFATable

	nfa, err := Parse(noDeref, &tpar, &nfaTable, &definition)
	assert.NoError(t, err, "parsing %q", pattern)

	table := NewTable(nil, definition)
	assert.NoError(t, Convert(&nfaTable, table, nfa, func() bool { return false }), "converting %q", pattern)

	line := &Line{Text: []rune(content), MarginLeft: 1, MarginRight: text.MaxStrLen, DotCol: 1}
	markFlag := false
	match, found := Recognize(table, line, startCol, &markFlag)
	return matchResult{found: found, startPos: match.Start, finishPos: match.Finish}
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

func TestPatternRecognizeBeyondLatinOne(t *testing.T) {
	t.Run("QuotedText", func(t *testing.T) {
		assertMatchAt(t, "'ж'", "aжb", 2, 3)
		assertMatchAt(t, "'жук'", "xжук!", 2, 5)
		assertMatchAt(t, `"€"`, "5€", 2, 3)
		assertNoMatch(t, "'ж'", "ук")
	})

	t.Run("CatchAllSkipsUnmatchedCharacters", func(t *testing.T) {
		// Every character the pattern does not accept must reach the DFA's
		// catch-all transition, or the search stops at the first one.
		assertMatchAt(t, "'a'", "жжa", 3, 4)
		assertMatchAt(t, "'ab'", "aжab", 3, 5)
	})

	t.Run("NegatedClasses", func(t *testing.T) {
		assertMatchAt(t, "-a", "abжc1", 5, 6)
		assertMatchAt(t, "<-n", "ж1", 1, 2)
		assertMatchAt(t, "-d'ж'", "жжx", 3, 4)
	})

	t.Run("DefinedSets", func(t *testing.T) {
		assertMatchAt(t, "d'а..я'", "abвc", 3, 4)
		assertNoMatch(t, "d'а..я'", "abc")
		assertMatchAt(t, "+d'а..я'", "xжук!", 2, 5)
	})

	t.Run("OverlappingAlternatives", func(t *testing.T) {
		// Both alternatives start with ж, so the DFA has to recognise their
		// accept sets as equal and merge them.
		assertMatchAt(t, "('жa'|'жb')", "xжb", 2, 4)
		assertMatchAt(t, "('жa'|'жb')", "xжa", 2, 4)
		assertNoMatch(t, "('жa'|'жb')", "xжc")
	})

	t.Run("DistinctAlternatives", func(t *testing.T) {
		// These start with different characters whose sets differ only
		// above U+00FF, so the DFA must not take them as equal and merge
		// them, which would let ж be followed by b.
		assertMatchAt(t, "('жa'|'зb')", "xзb", 2, 4)
		assertMatchAt(t, "('жa'|'зb')", "xжa", 2, 4)
		assertNoMatch(t, "('жa'|'зb')", "xжb")
	})
}

func TestPatternClassesBeyondASCII(t *testing.T) {
	t.Run("Alphabetic", func(t *testing.T) {
		assertMatchAt(t, "a", "1жx", 2, 3)
		assertMatchAt(t, "a", "1éx", 2, 3)
		assertMatchAt(t, "+a", "1жукé2", 2, 6)
	})

	t.Run("Case", func(t *testing.T) {
		assertMatchAt(t, "l", "ЖжX", 2, 3)
		assertMatchAt(t, "u", "жЖx", 2, 3)
		assertMatchAt(t, "u", "éÉx", 2, 3)
		assertNoMatch(t, "u", "жук")
	})

	t.Run("Numeric", func(t *testing.T) {
		assertMatchAt(t, "n", "x\u0663", 2, 3) // ARABIC-INDIC DIGIT THREE
		assertNoMatch(t, "n", "x\u00bd")       // \u00bd is a number but not a digit
	})

	t.Run("Space", func(t *testing.T) {
		assertMatchAt(t, "s", "a\u00a0b", 2, 3)
		assertMatchAt(t, "s", "a\u3000b", 2, 3)
	})

	t.Run("Printable", func(t *testing.T) {
		assertMatchAt(t, "c", "\u200bж", 2, 3)
		assertNoMatch(t, "<c", "\u200b") // anchored: past the end of a line is a space
	})

	t.Run("Punctuation", func(t *testing.T) {
		assertMatchAt(t, "p", "a«b", 2, 3)
		assertMatchAt(t, "p", "a\u2026b", 2, 3) // HORIZONTAL ELLIPSIS
		assertMatchAt(t, "p", "a-b", 2, 3)
		assertNoMatch(t, "<p", "`") // the backquote is a symbol, not punctuation
	})
}

func TestPatternCaseBlindQuotedText(t *testing.T) {
	assertMatchAt(t, "'Ж'", "xжy", 2, 3)
	assertMatchAt(t, "'жук'", "xЖУКy", 2, 5)
	assertMatchAt(t, "'é'", "cafÉ", 4, 5)
	assertMatchAt(t, "'k'", "x\u212a", 2, 3) // KELVIN SIGN folds to k
	assertNoMatch(t, `"Ж"`, "xжy")
	assertMatchAt(t, `"ж"`, "xЖжy", 3, 4)
}

func TestPatternClassesOnLettersWithoutPlainCase(t *testing.T) {
	// 字 has no case, and ǅ (U+01C5) is titlecase: both are letters, and
	// neither is lowercase or uppercase.
	assertMatchAt(t, "a", "1字", 2, 3)
	assertMatchAt(t, "a", "1\u01c5", 2, 3)
	assertNoMatch(t, "l", "字\u01c5")
	assertNoMatch(t, "u", "字\u01c5")
}

func TestPatternCaseFoldingCycles(t *testing.T) {
	// ToUpper alone would not connect all of these: ToUpper('ß') is ß, and
	// ς and σ upper-case to Σ but not to each other.
	for _, tc := range []struct{ pattern, text string }{
		{"'\u03c3'", "\u03a3"}, {"'\u03c3'", "\u03c2"},
		{"'\u03c2'", "\u03a3"}, {"'\u03c2'", "\u03c3"},
		{"'\u03a3'", "\u03c2"},
		{"'\u00df'", "\u1e9e"}, {"'\u1e9e'", "\u00df"},
		{"'s'", "\u017f"}, {"'\u017f'", "S"},
		{"'\u01c5'", "\u01c4"}, {"'\u01c5'", "\u01c6"},
	} {
		assertMatchAt(t, tc.pattern, "x"+tc.text, 2, 3)
	}
	assertNoMatch(t, `"\u00df"`, "x\u1e9e")
}

func TestPatternPrintableAndPunctuationDiffer(t *testing.T) {
	assertMatchAt(t, "<c", "\u0301", 1, 2) // a combining mark on its own
	assertMatchAt(t, "<c", "€", 1, 2)
	assertNoMatch(t, "<p", "€") // a currency symbol, not punctuation
}

func TestPatternSpaceIsSpaceSeparators(t *testing.T) {
	// Anchored, since past the end of a line is a space.
	assertNoMatch(t, "<s", "\u2028")       // LINE SEPARATOR is not a space separator
	assertMatchAt(t, "<s", "\u2003", 1, 2) // EM SPACE is
}
