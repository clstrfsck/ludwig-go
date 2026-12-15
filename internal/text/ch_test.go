// Tests for ch.go functions
package text

import (
	"testing"
	"unicode"

	"github.com/stretchr/testify/assert"
)

// TestChCompareStr tests string comparison
func TestChCompareStr(t *testing.T) {
	t.Run("ExactMatch", func(t *testing.T) {
		s1 := NewStrFrom("HELLO")
		s2 := NewStrFrom("HELLO")

		result, nchIdent := CompareStr(s1, 1, 5, s2, 1, 5, true)

		assert.Equal(t, 0, result, "Expected equal")
		assert.Equal(t, 5, nchIdent, "Expected 5 identical chars")
	})

	t.Run("FirstLessThanSecond", func(t *testing.T) {
		s1 := NewStrFrom("HELLO")
		s2 := NewStrFrom("WORLD")

		result, nchIdent := CompareStr(s1, 1, 5, s2, 1, 5, false)

		assert.Equal(t, -1, result, "Expected less than")
		assert.Equal(t, 0, nchIdent, "Expected 0 identical chars")
	})

	t.Run("FirstGreaterThanSecond", func(t *testing.T) {
		s1 := NewStrFrom("WORLD")
		s2 := NewStrFrom("HELLO")

		result, nchIdent := CompareStr(s1, 1, 5, s2, 1, 5, false)

		assert.Equal(t, 1, result, "Expected greater than")
		assert.Equal(t, 0, nchIdent, "Expected 0 identical chars")
	})

	t.Run("PartialMatch", func(t *testing.T) {
		s1 := NewStrFrom("HELLO")
		s2 := NewStrFrom("HELP")

		result, nchIdent := CompareStr(s1, 1, 5, s2, 1, 4, false)

		assert.Equal(t, -1, result, "Expected -1 (L < P)")
		assert.Equal(t, 3, nchIdent, "Expected 3 identical chars (HEL)")
	})

	t.Run("DifferentLengths", func(t *testing.T) {
		s1 := NewStrFrom("HELLO")
		s2 := NewStrFrom("HEL")

		result, nchIdent := CompareStr(s1, 1, 5, s2, 1, 3, false)

		assert.Equal(t, 1, result, "Expected 1 (longer)")
		assert.Equal(t, 3, nchIdent, "Expected 3 identical chars")
	})

	t.Run("CaseInsensitiveMatch", func(t *testing.T) {
		s1 := NewStrFrom("HELLO")
		s2 := NewStrFrom("hello")

		// exactcase=true means case-insensitive (confusing name but per code/comment)
		result, nchIdent := CompareStr(s1, 1, 5, s2, 1, 5, false)

		assert.Equal(t, 0, result, "Expected 0 (equal case-insensitive)")
		assert.Equal(t, 5, nchIdent, "Expected 5 identical chars")
	})

	t.Run("CaseInsensitiveDifferent", func(t *testing.T) {
		s1 := NewStrFrom("HELLO")
		s2 := NewStrFrom("world")

		result, _ := CompareStr(s1, 1, 5, s2, 1, 5, true)

		assert.Equal(t, -1, result, "Expected -1 (H < W)")
	})

	t.Run("EmptyStrings", func(t *testing.T) {
		s1 := NewBlankStr(MaxStrLen)
		s2 := NewBlankStr(MaxStrLen)

		result, nchIdent := CompareStr(s1, 1, 0, s2, 1, 0, false)

		assert.Equal(t, 0, result, "Expected 0 (both empty)")
		assert.Equal(t, 0, nchIdent, "Expected 0 identical chars")
	})
}

// TestChSearchStr tests string searching
func TestChSearchStr(t *testing.T) {
	t.Run("SearchForward", func(t *testing.T) {
		target := NewStrFrom("WORLD")
		text := NewStrFrom("HELLO WORLD TEST")

		foundLoc, found := SearchStr(target, 1, 5, text, 1, 16, true, false)

		assert.True(t, found, "Expected to find 'WORLD'")
		assert.Equal(t, 6, foundLoc, "Expected foundLoc=6")
	})

	t.Run("SearchReverse", func(t *testing.T) {
		target := NewStrFrom("WORLD")
		text := NewStrFrom("HELLO WORLD TEST")

		foundLoc, found := SearchStr(target, 1, 5, text, 1, 16, true, true)

		assert.True(t, found, "Expected to find 'WORLD'")
		assert.Equal(t, 6, foundLoc, "Expected foundLoc=6")
	})

	t.Run("SearchReverseFindsTheLastMatch", func(t *testing.T) {
		target := NewStrFrom("AB")
		text := NewStrFrom("xABxABx")

		for _, exactcase := range []bool{true, false} {
			foundLoc, found := SearchStr(target, 1, 2, text, 1, 7, exactcase, true)

			assert.True(t, found)
			assert.Equal(t, 4, foundLoc, "exactcase=%v", exactcase)
		}
	})

	t.Run("SearchWideText", func(t *testing.T) {
		target := NewStrFrom("жB")
		text := NewStrFrom("aжbжBжb")

		foundLoc, found := SearchStr(target, 1, 2, text, 1, 7, true, false)
		assert.True(t, found)
		assert.Equal(t, 3, foundLoc)

		folded := NewStrFrom("жB")
		folded.ApplyN(FoldCase, 2, 1)
		foundLoc, found = SearchStr(folded, 1, 2, text, 1, 7, false, true)
		assert.True(t, found)
		assert.Equal(t, 5, foundLoc, "the last of жb, жB and жb ignoring case")
	})

	t.Run("SearchEmptyTargetMatchesAtOnce", func(t *testing.T) {
		target := NewStrFrom("")
		text := NewStrFrom("HELLO")

		foundLoc, found := SearchStr(target, 1, 0, text, 1, 5, true, false)
		assert.True(t, found)
		assert.Equal(t, 0, foundLoc)

		foundLoc, found = SearchStr(target, 1, 0, text, 1, 5, true, true)
		assert.True(t, found)
		assert.Equal(t, 5, foundLoc, "backwards, at the end")
	})

	t.Run("SearchNotFound", func(t *testing.T) {
		target := NewStrFrom("XYZ")
		text := NewStrFrom("HELLO WORLD")

		_, found := SearchStr(target, 1, 3, text, 1, 11, true, false)

		assert.False(t, found, "Expected not to find 'XYZ'")
	})

	t.Run("SearchCaseInsensitive", func(t *testing.T) {
		target := NewStrFrom("WORLD")
		text := NewStrFrom("hello world test")

		// exactcase=false for case-insensitive search (text is uppercased)
		foundLoc, found := SearchStr(target, 1, 5, text, 1, 16, false, false)

		assert.True(t, found, "Expected to find 'world' (case-insensitive)")
		assert.Equal(t, 6, foundLoc, "Expected foundLoc=6")
	})

	t.Run("SearchAtBeginning", func(t *testing.T) {
		target := NewStrFrom("HELLO")
		text := NewStrFrom("HELLO WORLD")

		foundLoc, found := SearchStr(target, 1, 5, text, 1, 11, true, false)

		assert.True(t, found, "Expected to find 'HELLO'")
		assert.Equal(t, 0, foundLoc, "Expected foundLoc=0")
	})

	t.Run("SearchAtEnd", func(t *testing.T) {
		target := NewStrFrom("TEST")
		text := NewStrFrom("HELLO TEST")

		foundLoc, found := SearchStr(target, 1, 4, text, 1, 10, false, false)

		assert.True(t, found, "Expected to find 'TEST'")
		assert.Equal(t, 6, foundLoc, "Expected foundLoc=6")
	})

	t.Run("SearchSingleChar", func(t *testing.T) {
		target := NewStrFrom("W")
		text := NewStrFrom("HELLO WORLD")

		foundLoc, found := SearchStr(target, 1, 1, text, 1, 11, false, false)

		assert.True(t, found, "Expected to find 'W'")
		assert.Equal(t, 6, foundLoc, "Expected foundLoc=6")
	})

	t.Run("SearchTargetLongerThanText", func(t *testing.T) {
		target := NewStrFrom("HELLO WORLD")
		text := NewStrFrom("HI")

		_, found := SearchStr(target, 1, 11, text, 1, 2, false, false)

		assert.False(t, found, "Expected not to find target longer than text")
	})

	t.Run("SearchMultipleOccurrences", func(t *testing.T) {
		target := NewStrFrom("L")
		text := NewStrFrom("HELLO")

		// Should find first occurrence
		foundLoc, found := SearchStr(target, 1, 1, text, 1, 5, false, false)

		assert.True(t, found, "Expected to find 'L'")
		assert.Equal(t, 2, foundLoc, "Expected foundLoc=2 (first L)")
	})

	t.Run("SearchWithOffset", func(t *testing.T) {
		target := NewStrFrom("LO")
		text := NewStrFrom("HELLO")

		foundLoc, found := SearchStr(target, 1, 2, text, 3, 3, false, false)

		assert.True(t, found, "Expected to find 'LO'")
		assert.Equal(t, 1, foundLoc, "Expected foundLoc=1")
	})
}

func TestIsDelimiter(t *testing.T) {
	for _, ch := range "!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~«§€" {
		assert.True(t, IsDelimiter(ch), "%q", ch)
	}
	for _, ch := range "aZ09 \t\x01жé½\u0301\u20dd" {
		assert.False(t, IsDelimiter(ch), "%q", ch)
	}
	for ch := rune(0); ch < 0x80; ch++ {
		pascal := ch > ' ' && ch < 0x7f && !unicode.IsLetter(ch) && !unicode.IsDigit(ch)
		assert.Equal(t, pascal, IsDelimiter(ch), "ASCII delimiters as in Pascal: %q", ch)
	}
}

func TestIsWordElement(t *testing.T) {
	assert.True(t, IsWordElement(1, 'ж'), "letters beyond Latin-1 are part of words")
	assert.True(t, IsWordElement(0, '\u3000'), "Unicode spaces separate words")
	for _, ch := range []rune{'\x01', '\u200b'} {
		assert.True(t, IsWordElement(0, ch) != IsWordElement(1, ch), "%q must be in exactly one word set", ch)
	}
}

func TestFoldCase(t *testing.T) {
	for r := rune(0); r < 0x80; r++ {
		assert.Equal(t, unicode.ToUpper(r), FoldCase(r),
			"ASCII should fold as it upper-cases, so its order is unchanged: %q", r)
	}
	for _, group := range []string{
		"\u00df\u1e9e",       // ß ẞ: ß has no simple uppercase
		"\u03c3\u03c2\u03a3", // σ ς Σ
		"kK\u212a",           // k K and the Kelvin sign
		"sS\u017f",           // s S and the long s
		"\u01c4\u01c5\u01c6", // Ǆ ǅ ǆ
		"\u00e9\u00c9",       // é É
		"\u0436\u0416",       // ж Ж
	} {
		chars := []rune(group)
		for _, r := range chars[1:] {
			assert.Equal(t, FoldCase(chars[0]), FoldCase(r), "%q and %q should fold together", chars[0], r)
		}
	}
	assert.NotEqual(t, FoldCase('s'), FoldCase('\u00df'))
	for r := rune(0); r < 0x400; r++ {
		assert.Equal(t, foldCase(r), FoldCase(r), "the Latin-1 table agrees with folding: %q", r)
	}
}

func TestCaseBlindSearchFolds(t *testing.T) {
	target := NewStrFrom("\u00df\u03c3")
	target.ApplyN(FoldCase, target.Len(), 1)
	text := NewStrFrom("ab\u1e9e\u03c2c")

	loc, found := SearchStr(target, 1, 2, text, 1, text.Len(), false, false)
	assert.True(t, found, "ß finds ẞ and σ finds ς when case is ignored")
	assert.Equal(t, 2, loc)

	diff, same := CompareStr(target, 1, 2, text, 3, 2, false)
	assert.Equal(t, 0, diff)
	assert.Equal(t, 2, same)

	exact := NewStrFrom("\u00df")
	_, found = SearchStr(exact, 1, 1, text, 1, text.Len(), true, false)
	assert.False(t, found)
}
