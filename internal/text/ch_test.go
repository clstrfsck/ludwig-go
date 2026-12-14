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

// TestChReverseStr tests string reversal
func TestChReverseStr(t *testing.T) {
	t.Run("ReverseOddLength", func(t *testing.T) {
		src := NewStrFrom("HELLO")
		dst := NewBlankStr(MaxStrLen)

		ReverseStr(src, dst, 5)

		assert.Equal(t, "OLLEH", dst.Slice(1, 5))
	})

	t.Run("ReverseEvenLength", func(t *testing.T) {
		src := NewStrFrom("TEST")
		dst := NewBlankStr(MaxStrLen)

		ReverseStr(src, dst, 4)

		assert.Equal(t, "TSET", dst.Slice(1, 4))
	})

	t.Run("ReverseSingleChar", func(t *testing.T) {
		src := NewStrFrom("A")
		dst := NewBlankStr(MaxStrLen)

		ReverseStr(src, dst, 1)

		assert.Equal(t, "A", dst.Slice(1, 1))
	})

	t.Run("ReverseInPlace", func(t *testing.T) {
		str := NewStrFrom("ABCDE")

		ReverseStr(str, str, 5)

		assert.Equal(t, "EDCBA", str.Slice(1, 5))
	})

	t.Run("ReverseZeroLength", func(t *testing.T) {
		src := NewStrFrom("HELLO")
		dst := NewStrFrom("XXXXX")

		ReverseStr(src, dst, 0)

		// Should not modify dst
		if dst.Slice(1, 5) != "XXXXX" {
			t.Errorf("Expected 'XXXXX' (unchanged), got '%s'", dst.Slice(1, 5))
		}
	})
}

// TestChToUpper tests character uppercasing
func TestChToUpper(t *testing.T) {
	tests := []struct {
		name     string
		input    rune
		expected rune
	}{
		{"LowercaseA", 'a', 'A'},
		{"LatinOneLetter", 'é', 'É'},
		{"BeyondLatinOne", 'ж', 'Ж'},
		{"SharpSStaysOneCharacter", 'ß', 'ß'},
		{"LowercaseZ", 'z', 'Z'},
		{"UppercaseA", 'A', 'A'},
		{"UppercaseZ", 'Z', 'Z'},
		{"Digit", '5', '5'},
		{"Space", ' ', ' '},
		{"Punctuation", '!', '!'},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ToUpper(tt.input)
			assert.Equal(t, tt.expected, result, "ChToUpper(%c)", tt.input)
		})
	}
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
		target := NewStrFrom("DLROW") // "WORLD" reversed
		text := NewStrFrom("HELLO WORLD TEST")

		foundLoc, found := SearchStr(target, 1, 5, text, 1, 16, true, true)

		assert.True(t, found, "Expected to find 'WORLD'")
		assert.Equal(t, 6, foundLoc, "Expected foundLoc=6")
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

func TestCharacterClassesBeyondLatinOne(t *testing.T) {
	assert.True(t, IsLetter('ж'))
	assert.True(t, IsLetter('字'))
	assert.True(t, IsUpper('Ж'))
	assert.True(t, IsLower('ж'))
	assert.True(t, IsNumeric('\u0663'))
	assert.True(t, IsNumeric('½'), "numbers, not just digits")
	assert.True(t, IsNumeric('\u216b'), "ROMAN NUMERAL TWELVE")
	assert.True(t, IsSpace('\u3000'))
	assert.True(t, IsPunctuation('«'))
	assert.True(t, IsPunctuation('€'))
	assert.False(t, IsPunctuation('ж'))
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
