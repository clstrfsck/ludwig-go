package pattern

import (
	"math/rand"
	"regexp"
	"slices"
	"strings"
	"testing"

	"ludwig-go/internal/text"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type matchResult struct {
	found     bool
	startPos  int
	finishPos int
}

func lineOf(content string) *Line {
	return &Line{Text: []rune(content), MarginLeft: 1, MarginRight: text.MaxStrLen, DotCol: 1}
}

// matchPattern runs the whole pattern pipeline - parse, DFA conversion and
// recognition - over content, the way EQS and GET do, with Dot at column 1.
func matchPattern(t *testing.T, pattern string, content string, startCol int) matchResult {
	t.Helper()
	table, err := compile(pattern)
	require.NoError(t, err, "compiling %q", pattern)

	match, found := Recognize(table, lineOf(content), startCol, false)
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

func TestPatternRecognizeCombinations(t *testing.T) {
	assertMatchAt(t, "  'a'  ", "ba", 2, 3)
	assertMatchAt(t, "(('a''b'))", "xab", 2, 4)
	assertNoMatch(t, "(('a''b'))", "ba")
	for _, content := range []string{"xa", "xb", "xc"} {
		assertMatchAt(t, "'a'|'b'|'c'", content, 2, 3)
	}
	assertNoMatch(t, "'a'|'b'|'c'", "xyz")

	for _, classes := range []string{"alsn", "ALSN"} {
		assertMatchAt(t, classes, "Xy 7", 1, 5)
		assertNoMatch(t, classes, "xY 7")
	}

	assertMatchAt(t, "+a'@'+a'.'+a", "7ab@cd.ef", 2, 10)
	assertNoMatch(t, "+a'@'+a'.'+a", "ab@.ef")
	assertMatchAt(t, "<+a>", "word", 1, 5)
	assertNoMatch(t, "<+a>", "two words")
	assertMatchAt(t, "('+'|'-'|)+n", "a-42", 2, 5)
	assertMatchAt(t, "('+'|'-'|)+n", "a42", 2, 4)
	assertNoMatch(t, "('+'|'-'|)+n", "+x")
}

func TestPatternRecognizeRepetition(t *testing.T) {
	assertMatchAt(t, "3'a'", "baaa", 2, 5)
	assertNoMatch(t, "3'a'", "baa")
	assertMatchAt(t, "+n", "ab123", 3, 6)
	assertMatchAt(t, "+s", "ab  cd", 3, 5)
	assertMatchAt(t, "[0,3]'a''b'", "b", 1, 2)
	assertMatchAt(t, "[0,3]'a''b'", "aaab", 1, 5)
	assertMatchAt(t, "[1,1]'a''b'", "xab", 2, 4)
	assertNoMatch(t, "[1,1]'a''b'", "b")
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

func TestPatternMatchesFromInsideAFailedAttempt(t *testing.T) {
	assertMatchAt(t, "'ab'", "aab", 2, 4)
	assertMatchAt(t, "'aab'", "xaaab", 3, 6)
	assertMatchAt(t, "'abac'", "ababac", 3, 7)
	assertMatchAt(t, "'-'n", "--7", 2, 4)
	assertMatchAt(t, "2n'x'", "123x", 2, 5)
	assertMatchAt(t, "'ab'>", "abab", 3, 5)
	assertMatchAt(t, "'abcd'|'bx'", "abx", 2, 4)
	assertMatchAt(t, "'b','a'", "bba", 3, 4)
}

func TestPatternFirstMatchIsTheOneThatStartsFirst(t *testing.T) {
	assertMatchAt(t, "[0,3]'a''b'", "aaaab", 2, 6)
	assertMatchAt(t, "'abcd'|'c'", "abcd", 1, 5)
	assertMatchAt(t, "'abcd'|'c'", "abce", 3, 4)
	assertMatchAt(t, "'a'|'abc'", "abd", 1, 2)
	assertMatchAt(t, "'a'|'abc'", "abc", 1, 4)
	assertMatchAt(t, "'a'|'abc'", "ab", 1, 2)
}

func TestPatternContextsThatOverlap(t *testing.T) {
	assertMatchAt(t, "*'a',*'a'", "aaa", 1, 4)
	assertMatchAt(t, "*c'/',*c", "a/b/c", 3, 6)
	assertMatchAt(t, "*c'/',*-d'/',>", "a/b/c", 5, 6)
	assertMatchAt(t, "*c,'.'*c", "a.b.c", 2, 6)
	assertMatchAt(t, "'x='*s,+c", "x=  12", 3, 7)
	assertMatchAt(t, "'x='*s,-s*c", "x=  12", 5, 7)
	assertMatchAt(t, "*'a','a',s", "xaaa b", 4, 5)
	assertMatchAt(t, "*'a','a'", "aaab", 1, 2)
	assertMatchAt(t, "'x',*'a',*'a''b'", "xaaab", 2, 5)
	assertMatchAt(t, "*'a',+'a','a'", "aaaa", 1, 4)
	assertMatchAt(t, "'a',('b'|'bc'),('cde'|'d')", "abcde", 2, 4)
	assertMatchAt(t, "<,*'a',>", "aaa", 1, 4)
	assertMatchAt(t, "'a',s,", "ba", 3, 3)
	assertMatchAt(t, "<,s", "", 1, 1)
	assertMatchAt(t, "'a',", "ba", 2, 3)
	assertMatchAt(t, "('a'|'ab'),('bcd'|'c')", "abcd", 2, 5)
	assertMatchAt(t, "('a'|'ab'),('bcd'|'c')", "abcx", 3, 4)
}

// TestEveryPatternMatchAlongALine compares all the matches of random patterns on
// a line with those that trying every way to divide it finds.
func TestEveryPatternMatchAlongALine(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	leaves := slices.Concat(characterLeaves, positionalLeaves)
	matched := map[bool]int{}
	for i := range 4000 {
		hasContexts := i%2 == 0
		parts := [3]sample{{reach: nothing}, randomPattern(r, 3, leaves), {reach: nothing}}
		pattern := parts[1].pattern
		if hasContexts {
			parts[0], parts[2] = randomPattern(r, 2, leaves), randomPattern(r, 2, leaves)
			pattern = parts[0].pattern + "," + pattern + "," + parts[2].pattern
		}
		table, err := compile(pattern)
		require.NoError(t, err, "compiling %q", pattern)
		for range 5 {
			line := lineOf(randomContent(r, 8))
			line.MarginLeft, line.MarginRight, line.DotCol = 1+r.Intn(4), 1+r.Intn(10), 1+r.Intn(10)
			line.MarkCols[1], line.MarkCols[2] = r.Intn(10), r.Intn(10)
			for column, past := 1, false; column <= len(line.Text); {
				got, found := Recognize(table, line, column, past)

				want, wanted := divide(parts, line, column, past)
				require.Equal(t, wanted, found, "%s in %+v from %d, past %t", pattern, line, column, past)
				require.Equal(t, want, got, "%s in %+v from %d, past %t", pattern, line, column, past)
				if !found {
					break
				}
				matched[hasContexts]++
				column, past = got.Finish, got.Start == got.Finish
			}
		}
	}
	assert.Greater(t, matched[true], 2000)
	assert.Greater(t, matched[false], 2000)
}

// divide returns the first match of parts from column on, with the shortest left
// part and then the longest middle one. An empty middle part is no match at
// column if past, and nor is an empty match there unless it has positionals.
func divide(parts [3]sample, line *Line, column int, past bool) (Match, bool) {
	gaps := gapsOf(line)
	hasPositionals := gaps[column-1] != ""
	if past {
		gaps[column-1] = ""
	}
	end := len(line.Text)
	for first := column - 1; first <= end; first++ {
		atColumn := first == column-1
		for start, isStart := range parts[0].from(line, gaps, first) {
			if !isStart {
				continue
			}
			for finish, isFinish := range slices.Backward(parts[1].from(line, gaps, start)) {
				if !isFinish || atColumn && past && finish == first {
					continue
				}
				ends := parts[2].from(line, gaps, finish)
				if atColumn && !hasPositionals {
					ends[first] = false
				}
				if slices.Contains(ends, true) {
					return Match{min(start, end) + 1, min(finish, end) + 1}, true
				}
			}
		}
	}
	return Match{}, false
}

// gapsOf returns the positionals to the left of each character of line, and of
// the space past the end of it that a pattern can match.
func gapsOf(line *Line) []string {
	gaps := make([]string, len(line.Text)+2)
	for positional, column := range map[string]int{
		"<": 1, ">": len(line.Text) + 1, "{": line.MarginLeft, "}": line.MarginRight,
		"^": line.DotCol, "@1": line.MarkCols[1], "@2": line.MarkCols[2],
	} {
		if column >= 1 && column <= len(line.Text)+1 {
			gaps[column-1] += positional
		}
	}
	return gaps
}

func TestPatternsUseEveryPositionalOfAGap(t *testing.T) {
	assertMatchAt(t, "<>", "", 1, 1)
	assertMatchAt(t, "><", "", 1, 1)
	assertMatchAt(t, "<{^>", "", 1, 1)
	assertMatchAt(t, "<,*c,>", "", 1, 1)
	assertMatchAt(t, "^,<{,'a'", "a", 1, 1)
	assertNoMatch(t, "<>", "a")
	assertNoMatch(t, "<'a'<", "a")
}

func TestPatternPositionalsThatNeedNotBeUsed(t *testing.T) {
	assertMatchAt(t, "<'b'|'a'", "ab", 1, 2)
	assertMatchAt(t, "*<'a'", "aa", 1, 2)
	assertMatchAt(t, "('x'|*<)'a'", "xa", 1, 3)
	assertMatchAt(t, "(<'b'|'a'),'b'", "ab", 2, 3)
}

func TestControlCharactersAreNotPositionals(t *testing.T) {
	assertMatchAt(t, "<", "\x00a", 1, 1)
	assertMatchAt(t, ">", "a\x01b", 4, 4)
	assertMatchAt(t, "'\x01'", "a\x01", 2, 3)
	assertNoMatch(t, "'\x01'", "a")
	assertMatchAt(t, "*c,<,*c", "\x00a", 1, 1)
	assertMatchAt(t, "*c,'\x01',*c", "a\x01", 2, 3)
	assertNoMatch(t, "*c,'\x01',*c", "a")
}

func TestPatternWithContextsMovesOnFromEmptyMatches(t *testing.T) {
	for _, tc := range []struct {
		pattern, content string
		want             []Match
	}{
		{"*'a',*'b'", "ac", []Match{{1, 1}, {2, 2}, {3, 3}}},
		{"*'z',*'b','c'", "cbc", []Match{{1, 1}, {2, 3}, {3, 3}}},
		{"*'a',*'b',*'c'", "bb", []Match{{1, 3}}},
		{"*'z',*'b'", "acac", []Match{{1, 1}, {2, 2}, {3, 3}, {4, 4}, {5, 5}}},
	} {
		table, err := compile(tc.pattern)
		require.NoError(t, err)
		line := lineOf(tc.content)
		var got []Match
		column, past := 1, false
		for column <= len(tc.content) && len(got) < 10 {
			match, found := Recognize(table, line, column, past)
			if !found {
				break
			}
			got = append(got, match)
			column, past = match.Finish, match.Start == match.Finish
		}
		assert.Equal(t, tc.want, got, "%s in %q", tc.pattern, tc.content)
	}
}

func TestPatternPastThePositionals(t *testing.T) {
	for _, tc := range []struct {
		name, pattern, content string
		startCol               int
		want                   Match
	}{
		{"AnEmptyMatchMovesOn", "*'a'", "bb", 1, Match{2, 2}},
		{"ContextsFromTheStart", "'a','b'", "abx", 1, Match{2, 3}},
		{"ContextsFromALaterPositional", "^'a','b'", "xab", 1, Match{3, 4}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			table, err := compile(tc.pattern)
			require.NoError(t, err)
			line := &Line{Text: []rune(tc.content), MarginLeft: 1, MarginRight: 80, DotCol: 2}

			got, found := Recognize(table, line, tc.startCol, true)

			assert.True(t, found)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestPatternAttemptsDoNotGrowWithTheLine(t *testing.T) {
	table, err := compile("+'a''x'")
	require.NoError(t, err)
	line := lineOf(strings.Repeat("a", 1000))

	Recognize(table, line, 1, false)

	assert.LessOrEqual(t, cap(table.attempts.going), 2*len(table.States))
}

// TestPatternMatchesAgreeWithRegexp compares random patterns with the leftmost
// and longest matches of the same regular expressions. A pattern can match one
// space past the end of a line, so the expressions are given one.
func TestPatternMatchesAgreeWithRegexp(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	matched := 0
	for range 2000 {
		sample := randomPattern(r, 3, characterLeaves)
		pattern := sample.pattern
		table, err := compile(pattern)
		require.NoError(t, err, "compiling %q", pattern)
		re := regexp.MustCompile(sample.expr)
		re.Longest()
		for range 10 {
			content := randomContent(r, 14)

			got, found := Recognize(table, lineOf(content), 1, false)

			want := re.FindStringIndex(content + " ")
			require.Equal(t, want != nil, found, "%s in %q", pattern, content)
			if found {
				matched++
				start, finish := min(want[0], len(content))+1, min(want[1], len(content))+1
				require.Equal(t, Match{start, finish}, got, "%s in %q", pattern, content)
			}
		}
	}
	assert.Greater(t, matched, 5000)
}

func randomContent(r *rand.Rand, longest int) string {
	content := make([]byte, 1+r.Intn(longest))
	for i := range content {
		content[i] = "aaabbb1 "[r.Intn(8)]
	}
	return string(content)
}

// sample is a pattern, the regular expression for the same text if it has no
// positionals, and what it can reach on a line.
type sample struct {
	pattern string
	expr    string
	reach   reach
}

// reach returns where a pattern can finish on a line if it can start at any of
// from. Both are by offset into the line's text, or one past the space after it.
type reach func(line *Line, gaps []string, from []bool) []bool

func (s sample) from(line *Line, gaps []string, offset int) []bool {
	from := make([]bool, len(line.Text)+2)
	from[offset] = true
	return s.reach(line, gaps, from)
}

func nothing(_ *Line, _ []string, from []bool) []bool {
	return slices.Clone(from)
}

func characters(expr string) reach {
	re := regexp.MustCompile("^" + expr + "$")
	return func(line *Line, _ []string, from []bool) []bool {
		to := make([]bool, len(from))
		for i := range len(from) - 1 {
			to[i+1] = from[i] && re.MatchString(string(line.charAt(i+1)))
		}
		return to
	}
}

func positional(symbol string) reach {
	return func(_ *Line, gaps []string, from []bool) []bool {
		to := make([]bool, len(from))
		for i := range from {
			to[i] = from[i] && strings.Contains(gaps[i], symbol)
		}
		return to
	}
}

func (r reach) then(next reach) reach {
	return func(line *Line, gaps []string, from []bool) []bool {
		return next(line, gaps, r(line, gaps, from))
	}
}

func (r reach) or(other reach) reach {
	return func(line *Line, gaps []string, from []bool) []bool {
		to := r(line, gaps, from)
		for i, reached := range other(line, gaps, from) {
			to[i] = to[i] || reached
		}
		return to
	}
}

// upTo returns r repeated from 0 to most times.
func (r reach) upTo(most int) reach {
	repeated := reach(nothing)
	for range most {
		repeated = reach(nothing).or(repeated.then(r))
	}
	return repeated
}

var (
	characterLeaves = []sample{
		{`"a"`, "a", characters("a")},
		{`"b"`, "b", characters("b")},
		{`"ab"`, "ab", characters("a").then(characters("b"))},
		{"n", "[0-9]", characters("[0-9]")},
		{"-n", "[^0-9]", characters("[^0-9]")},
		{"s", " ", characters(" ")},
	}
	positionalLeaves = []sample{
		{"<", "", positional("<")},
		{">", "", positional(">")},
		{"{", "", positional("{")},
		{"}", "", positional("}")},
		{"^", "", positional("^")},
		{"@1 ", "", positional("@1")},
		{"@2 ", "", positional("@2")},
	}
)

func randomPattern(r *rand.Rand, depth int, leaves []sample) sample {
	if depth == 0 || r.Intn(3) == 0 {
		return leaves[r.Intn(len(leaves))]
	}
	a, b := randomPattern(r, depth-1, leaves), randomPattern(r, depth-1, leaves)
	switch r.Intn(3) {
	case 0:
		return sample{"(" + a.pattern + "|" + b.pattern + ")", "(?:" + a.expr + "|" + b.expr + ")", a.reach.or(b.reach)}
	case 1:
		const longest = 10
		repeats := []struct {
			before, after string
			reach         reach
		}{
			{"*", "*", a.reach.upTo(longest)},
			{"+", "+", a.reach.then(a.reach.upTo(longest))},
			{"2", "{2}", a.reach.then(a.reach)},
			{"[0,2]", "{0,2}", a.reach.upTo(2)},
		}
		repeat := repeats[r.Intn(len(repeats))]
		return sample{repeat.before + "(" + a.pattern + ")", "(?:" + a.expr + ")" + repeat.after, repeat.reach}
	}
	return sample{a.pattern + b.pattern, a.expr + b.expr, a.reach.then(b.reach)}
}

func TestPatternWithContextsStopsOnceNothingCanBeatTheMatch(t *testing.T) {
	table, err := compile("('ab'|'b'+c),'c'")
	require.NoError(t, err)
	line := lineOf("ab" + strings.Repeat("c", 1000))
	in := patternInput{line: line, length: len(line.Text), column: 1}

	match, found := table.contexts.recognize(&in, &table.starts)

	assert.True(t, found)
	assert.Equal(t, Match{3, 4}, match)
	assert.Less(t, in.column, 10)
}

func TestPatternPastThePositionalsDoesNotSkipTheNext(t *testing.T) {
	table, err := compile("^")
	require.NoError(t, err)
	line := lineOf("abcdef")
	line.DotCol = 4

	got, found := Recognize(table, line, 2, true)

	assert.True(t, found)
	assert.Equal(t, Match{4, 4}, got)
}

func TestPatternSkippingToAStartStopsAtPositionals(t *testing.T) {
	line := &Line{Text: []rune("xxxxaxxéxaж"), MarginLeft: 3, MarginRight: 7, DotCol: 6}
	line.MarkCols[1] = 4
	line.MarkCols[2] = 9
	for _, tc := range []struct {
		pattern string
		want    Match
	}{
		{"'a'", Match{5, 6}},
		{"'é'", Match{8, 9}},
		{"'ж'", Match{11, 12}},
		{"{'x'", Match{3, 4}},
		{"}'x'", Match{7, 8}},
		{"^'x'", Match{6, 7}},
		{"@1'xa'", Match{4, 6}},
		{"@2'x'", Match{9, 10}},
		{"@2,'x','a'", Match{9, 10}},
		{"'ж',>", Match{12, 12}},
		{"'q'|>", Match{12, 12}},
	} {
		table, err := compile(tc.pattern)
		require.NoError(t, err)

		got, found := Recognize(table, line, 1, false)

		assert.True(t, found, tc.pattern)
		assert.Equal(t, tc.want, got, tc.pattern)
	}
}

func TestPatternPositionalsInTheSameColumn(t *testing.T) {
	line := &Line{Text: []rune("xab"), MarginLeft: 2, MarginRight: 4, DotCol: 2}
	line.MarkCols[1] = 2
	for _, tc := range []struct {
		pattern string
		want    Match
	}{
		{"{'a'", Match{2, 3}},
		{"^'a'", Match{2, 3}},
		{"@1'a'", Match{2, 3}},
		{"'b'}", Match{3, 4}},
		{"'b'>", Match{3, 4}},
	} {
		table, err := compile(tc.pattern)
		require.NoError(t, err)

		got, found := Recognize(table, line, 1, false)

		assert.True(t, found, tc.pattern)
		assert.Equal(t, tc.want, got, tc.pattern)
	}
}

func TestPatternEqualsAndModifiedMarks(t *testing.T) {
	line := lineOf("aaa")
	line.MarkCols[patternMarksEquals-patternMarksStart] = 2
	line.MarkCols[patternMarksModified-patternMarksStart] = 3
	for pattern, want := range map[string]Match{"='a'": {2, 3}, "%'a'": {3, 4}} {
		table, err := compile(pattern)
		require.NoError(t, err)

		got, found := Recognize(table, line, 1, false)

		assert.True(t, found, pattern)
		assert.Equal(t, want, got, pattern)
	}
}

func TestPatternFromPastTheEndOfTheLine(t *testing.T) {
	for _, content := range []string{"", "ab"} {
		line := &Line{Text: []rune(content), MarginLeft: 1, MarginRight: 80, DotCol: 6}
		for _, tc := range []struct {
			pattern string
			found   bool
		}{
			{"'a'", false},
			{"'z','a'", false},
			{">", true},
			{"'z'|>", true},
			{"^", true},
			{"<", false},
		} {
			table, err := compile(tc.pattern)
			require.NoError(t, err)

			_, found := Recognize(table, line, 6, false)

			assert.Equal(t, tc.found, found, "%s in %q", tc.pattern, content)
		}
	}
}

func TestPatternReadsOneSpacePastTheEndOfTheLine(t *testing.T) {
	for _, content := range []string{"", "a"} {
		for pattern, want := range map[string]bool{"s": true, "2s": false, "*c,s": true, "s,s": false} {
			table, err := compile(pattern)
			require.NoError(t, err)

			_, found := Recognize(table, lineOf(content), len(content)+1, false)

			assert.Equal(t, want, found, "%s after %q", pattern, content)
		}
	}
}

func BenchmarkRecognize(b *testing.B) {
	prose := strings.Repeat("The quick brown fox jumps over the lazy dog, 42 times. ", 600)
	for _, bc := range []struct{ name, pattern, text string }{
		{"Literal", "'lazy cat'", prose[:80]},
		{"Classes", "+u+l' '+n", prose[:80]},
		{"Contexts", "+l' ',+l,' '", prose[:80]},
		{"LiteralOnALongLine", "'lazy cat'", prose[:32000]},
		{"ContextsOnALongLine", "'!',+l,' '", prose[:32000]},
		{"RepeatOnALongLine", "+a'zz'", prose[:32000]},
		{"ManyAttemptsAtOnce", "100'a''b'", strings.Repeat("a", 32000)},
	} {
		b.Run(bc.name, func(b *testing.B) {
			table, err := compile(bc.pattern)
			require.NoError(b, err)
			line := &Line{Text: []rune(bc.text), MarginLeft: 1, MarginRight: 80}
			b.ReportAllocs()
			for b.Loop() {
				Recognize(table, line, 1, false)
			}
		})
	}
}

func TestSearchingALineDoesNotAllocate(t *testing.T) {
	for _, pattern := range []string{"+'a''b'", "*'a',+'a','b'"} {
		table, err := compile(pattern)
		require.NoError(t, err)
		line := lineOf("aaa aaab")
		Recognize(table, line, 1, false)

		assert.Zero(t, testing.AllocsPerRun(10, func() { Recognize(table, line, 1, false) }), pattern)
	}
}
