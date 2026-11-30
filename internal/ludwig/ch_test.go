// Tests for ch.go functions
package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"ludwig-go/internal/text"
)

// TestChCompareStr tests string comparison
func TestChCompareStr(t *testing.T) {
	t.Run("ExactMatch", func(t *testing.T) {
		s1 := text.NewStrFrom("HELLO")
		s2 := text.NewStrFrom("HELLO")

		result, nchIdent := ChCompareStr(s1, 1, 5, s2, 1, 5, true)

		assert.Equal(t, 0, result, "Expected equal")
		assert.Equal(t, 5, nchIdent, "Expected 5 identical chars")
	})

	t.Run("FirstLessThanSecond", func(t *testing.T) {
		s1 := text.NewStrFrom("HELLO")
		s2 := text.NewStrFrom("WORLD")

		result, nchIdent := ChCompareStr(s1, 1, 5, s2, 1, 5, false)

		assert.Equal(t, -1, result, "Expected less than")
		assert.Equal(t, 0, nchIdent, "Expected 0 identical chars")
	})

	t.Run("FirstGreaterThanSecond", func(t *testing.T) {
		s1 := text.NewStrFrom("WORLD")
		s2 := text.NewStrFrom("HELLO")

		result, nchIdent := ChCompareStr(s1, 1, 5, s2, 1, 5, false)

		assert.Equal(t, 1, result, "Expected greater than")
		assert.Equal(t, 0, nchIdent, "Expected 0 identical chars")
	})

	t.Run("PartialMatch", func(t *testing.T) {
		s1 := text.NewStrFrom("HELLO")
		s2 := text.NewStrFrom("HELP")

		result, nchIdent := ChCompareStr(s1, 1, 5, s2, 1, 4, false)

		assert.Equal(t, -1, result, "Expected -1 (L < P)")
		assert.Equal(t, 3, nchIdent, "Expected 3 identical chars (HEL)")
	})

	t.Run("DifferentLengths", func(t *testing.T) {
		s1 := text.NewStrFrom("HELLO")
		s2 := text.NewStrFrom("HEL")

		result, nchIdent := ChCompareStr(s1, 1, 5, s2, 1, 3, false)

		assert.Equal(t, 1, result, "Expected 1 (longer)")
		assert.Equal(t, 3, nchIdent, "Expected 3 identical chars")
	})

	t.Run("CaseInsensitiveMatch", func(t *testing.T) {
		s1 := text.NewStrFrom("HELLO")
		s2 := text.NewStrFrom("hello")

		// exactcase=true means case-insensitive (confusing name but per code/comment)
		result, nchIdent := ChCompareStr(s1, 1, 5, s2, 1, 5, false)

		assert.Equal(t, 0, result, "Expected 0 (equal case-insensitive)")
		assert.Equal(t, 5, nchIdent, "Expected 5 identical chars")
	})

	t.Run("CaseInsensitiveDifferent", func(t *testing.T) {
		s1 := text.NewStrFrom("HELLO")
		s2 := text.NewStrFrom("world")

		result, _ := ChCompareStr(s1, 1, 5, s2, 1, 5, true)

		assert.Equal(t, -1, result, "Expected -1 (H < W)")
	})

	t.Run("EmptyStrings", func(t *testing.T) {
		s1 := text.NewBlankStr(text.MaxStrLen)
		s2 := text.NewBlankStr(text.MaxStrLen)

		result, nchIdent := ChCompareStr(s1, 1, 0, s2, 1, 0, false)

		assert.Equal(t, 0, result, "Expected 0 (both empty)")
		assert.Equal(t, 0, nchIdent, "Expected 0 identical chars")
	})
}

// TestChReverseStr tests string reversal
func TestChReverseStr(t *testing.T) {
	t.Run("ReverseOddLength", func(t *testing.T) {
		src := text.NewStrFrom("HELLO")
		dst := text.NewBlankStr(text.MaxStrLen)

		ChReverseStr(src, dst, 5)

		assert.Equal(t, "OLLEH", dst.Slice(1, 5))
	})

	t.Run("ReverseEvenLength", func(t *testing.T) {
		src := text.NewStrFrom("TEST")
		dst := text.NewBlankStr(text.MaxStrLen)

		ChReverseStr(src, dst, 4)

		assert.Equal(t, "TSET", dst.Slice(1, 4))
	})

	t.Run("ReverseSingleChar", func(t *testing.T) {
		src := text.NewStrFrom("A")
		dst := text.NewBlankStr(text.MaxStrLen)

		ChReverseStr(src, dst, 1)

		assert.Equal(t, "A", dst.Slice(1, 1))
	})

	t.Run("ReverseInPlace", func(t *testing.T) {
		str := text.NewStrFrom("ABCDE")

		ChReverseStr(str, str, 5)

		assert.Equal(t, "EDCBA", str.Slice(1, 5))
	})

	t.Run("ReverseZeroLength", func(t *testing.T) {
		src := text.NewStrFrom("HELLO")
		dst := text.NewStrFrom("XXXXX")

		ChReverseStr(src, dst, 0)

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
		input    byte
		expected byte
	}{
		{"LowercaseA", 'a', 'A'},
		{"LowercaseZ", 'z', 'Z'},
		{"UppercaseA", 'A', 'A'},
		{"UppercaseZ", 'Z', 'Z'},
		{"Digit", '5', '5'},
		{"Space", ' ', ' '},
		{"Punctuation", '!', '!'},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ChToUpper(tt.input)
			assert.Equal(t, tt.expected, result, "ChToUpper(%c)", tt.input)
		})
	}
}

// TestChSearchStr tests string searching
func TestChSearchStr(t *testing.T) {
	t.Run("SearchForward", func(t *testing.T) {
		target := text.NewStrFrom("WORLD")
		text := text.NewStrFrom("HELLO WORLD TEST")

		foundLoc, found := ChSearchStr(target, 1, 5, text, 1, 16, true, false)

		assert.True(t, found, "Expected to find 'WORLD'")
		assert.Equal(t, 6, foundLoc, "Expected foundLoc=6")
	})

	t.Run("SearchReverse", func(t *testing.T) {
		target := text.NewStrFrom("DLROW") // "WORLD" reversed
		text := text.NewStrFrom("HELLO WORLD TEST")

		foundLoc, found := ChSearchStr(target, 1, 5, text, 1, 16, true, true)

		assert.True(t, found, "Expected to find 'WORLD'")
		assert.Equal(t, 6, foundLoc, "Expected foundLoc=6")
	})

	t.Run("SearchNotFound", func(t *testing.T) {
		target := text.NewStrFrom("XYZ")
		text := text.NewStrFrom("HELLO WORLD")

		_, found := ChSearchStr(target, 1, 3, text, 1, 11, true, false)

		assert.False(t, found, "Expected not to find 'XYZ'")
	})

	t.Run("SearchCaseInsensitive", func(t *testing.T) {
		target := text.NewStrFrom("WORLD")
		text := text.NewStrFrom("hello world test")

		// exactcase=false for case-insensitive search (text is uppercased)
		foundLoc, found := ChSearchStr(target, 1, 5, text, 1, 16, false, false)

		assert.True(t, found, "Expected to find 'world' (case-insensitive)")
		assert.Equal(t, 6, foundLoc, "Expected foundLoc=6")
	})

	t.Run("SearchAtBeginning", func(t *testing.T) {
		target := text.NewStrFrom("HELLO")
		text := text.NewStrFrom("HELLO WORLD")

		foundLoc, found := ChSearchStr(target, 1, 5, text, 1, 11, true, false)

		assert.True(t, found, "Expected to find 'HELLO'")
		assert.Equal(t, 0, foundLoc, "Expected foundLoc=0")
	})

	t.Run("SearchAtEnd", func(t *testing.T) {
		target := text.NewStrFrom("TEST")
		text := text.NewStrFrom("HELLO TEST")

		foundLoc, found := ChSearchStr(target, 1, 4, text, 1, 10, false, false)

		assert.True(t, found, "Expected to find 'TEST'")
		assert.Equal(t, 6, foundLoc, "Expected foundLoc=6")
	})

	t.Run("SearchSingleChar", func(t *testing.T) {
		target := text.NewStrFrom("W")
		text := text.NewStrFrom("HELLO WORLD")

		foundLoc, found := ChSearchStr(target, 1, 1, text, 1, 11, false, false)

		assert.True(t, found, "Expected to find 'W'")
		assert.Equal(t, 6, foundLoc, "Expected foundLoc=6")
	})

	t.Run("SearchTargetLongerThanText", func(t *testing.T) {
		target := text.NewStrFrom("HELLO WORLD")
		text := text.NewStrFrom("HI")

		_, found := ChSearchStr(target, 1, 11, text, 1, 2, false, false)

		assert.False(t, found, "Expected not to find target longer than text")
	})

	t.Run("SearchMultipleOccurrences", func(t *testing.T) {
		target := text.NewStrFrom("L")
		text := text.NewStrFrom("HELLO")

		// Should find first occurrence
		foundLoc, found := ChSearchStr(target, 1, 1, text, 1, 5, false, false)

		assert.True(t, found, "Expected to find 'L'")
		assert.Equal(t, 2, foundLoc, "Expected foundLoc=2 (first L)")
	})

	t.Run("SearchWithOffset", func(t *testing.T) {
		target := text.NewStrFrom("LO")
		text := text.NewStrFrom("HELLO")

		foundLoc, found := ChSearchStr(target, 1, 2, text, 3, 3, false, false)

		assert.True(t, found, "Expected to find 'LO'")
		assert.Equal(t, 1, foundLoc, "Expected foundLoc=1")
	})
}
