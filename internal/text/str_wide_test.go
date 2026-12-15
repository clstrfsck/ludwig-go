package text

import (
	"testing"
	"unicode"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStrStaysNarrowForLatinOne(t *testing.T) {
	s := NewStrFrom("café ÿ")
	assert.False(t, s.isWide(), "Latin-1 text should be stored as bytes")
	assert.Equal(t, 6, s.Len(), "é and ÿ are one character each")
	assert.Equal(t, 'é', s.Get(4))
	assert.Equal(t, "café ÿ", s.String())
}

func TestStrWidensForCharactersBeyondLatinOne(t *testing.T) {
	t.Run("NewStrFrom", func(t *testing.T) {
		s := NewStrFrom("x€y")
		assert.True(t, s.isWide())
		assert.Equal(t, 3, s.Len())
		assert.Equal(t, '€', s.Get(2))
		assert.Equal(t, "x€y", s.String())
	})

	t.Run("Set", func(t *testing.T) {
		s := NewStrFrom("abc")
		s.Set(2, 'ж')
		assert.True(t, s.isWide())
		assert.Equal(t, "aжc", s.String(), "existing characters should survive widening")
	})

	t.Run("Fill", func(t *testing.T) {
		s := NewBlankStr(4)
		s.Fill('→', 2, 3)
		assert.Equal(t, " →→ ", s.String())
	})

	t.Run("ApplyN", func(t *testing.T) {
		s := NewStrFrom("µ")
		s.ApplyN(unicode.ToUpper, 1, 1)
		assert.Equal(t, "Μ", s.String(), "µ upper-cases to Greek capital mu, beyond Latin-1")
	})
}

func TestStrNewStrCopyNarrowsAgain(t *testing.T) {
	wide := NewStrFrom("ab€")
	require.True(t, wide.isWide())

	copied := NewStrCopy(wide, 1, 2, 5)
	assert.False(t, copied.isWide(), "a copy holding only Latin-1 text should be bytes")
	assert.Equal(t, "ab   ", copied.String())

	all := NewStrCopy(wide, 1, 3, 3)
	assert.True(t, all.isWide())
	assert.Equal(t, "ab€", all.String())
}

func TestStrCopyBetweenForms(t *testing.T) {
	t.Run("WideIntoNarrow", func(t *testing.T) {
		dst := NewStrFrom("-----")
		dst.Copy(NewStrFrom("x€"), 1, 2, 2)
		assert.Equal(t, "-x€--", dst.String())
	})

	t.Run("NarrowIntoWide", func(t *testing.T) {
		dst := NewStrFrom("€€€€")
		dst.Copy(NewStrFrom("ab"), 1, 2, 2)
		assert.Equal(t, "€ab€", dst.String())
	})

	t.Run("OverlappingWide", func(t *testing.T) {
		s := NewStrFrom("ж1234")
		s.Copy(s, 1, 3, 2)
		assert.Equal(t, "жж124", s.String())
	})
}

func TestStrWideEditing(t *testing.T) {
	t.Run("Erase", func(t *testing.T) {
		s := NewStrFrom("aжbc")
		s.Erase(1, 2)
		assert.Equal(t, "abc ", s.String())
	})

	t.Run("Insert", func(t *testing.T) {
		s := NewStrFrom("жab ")
		s.Insert(1, 2)
		assert.Equal(t, "жaab", s.String())
	})

	t.Run("TrimmedLen", func(t *testing.T) {
		s := NewStrFrom("ж   ")
		assert.Equal(t, 1, s.TrimmedLen(' ', s.Len()))
	})

	t.Run("SliceCountsCharacters", func(t *testing.T) {
		s := NewStrFrom("aжbc")
		assert.Equal(t, "жb", s.Slice(2, 2))
		assert.Equal(t, []rune("жb"), s.Runes(2, 2))
	})
}

func TestStrAppendRunes(t *testing.T) {
	buf := make([]rune, 0, 8)
	buf = append(buf, '>')

	buf = NewStrFrom("abc").AppendRunes(buf, 2, 2)
	assert.Equal(t, []rune(">bc"), buf, "narrow characters follow what is there")

	buf = NewStrFrom("aжb").AppendRunes(buf, 2, 2)
	assert.Equal(t, []rune(">bcжb"), buf, "and so do wide ones")

	reused := NewStrFrom("xyz").AppendRunes(buf[:0], 1, 3)
	assert.Equal(t, []rune("xyz"), reused)
	assert.Same(t, &buf[0], &reused[0], "a buffer with room is reused, not reallocated")

	assert.Equal(t, []rune("xyz"), NewStrFrom("abc").AppendRunes(reused, 1, 0), "nothing is appended")
}

func TestStrEqualityIgnoresForm(t *testing.T) {
	narrow := NewStrFrom("abc")
	wide := NewStrFrom("abж")
	wide.Set(3, 'c')
	require.True(t, wide.isWide())

	assert.True(t, narrow.Equal(wide), "the same characters in either form should be equal")
	assert.True(t, wide.EqualAt(narrow, 3, 1, 1))
	assert.Equal(t, 0, narrow.Compare(wide))
	assert.Equal(t, -1, NewStrFrom("é").Compare(NewStrFrom("ж")), "ordering should be by character")
}

func TestStrDecodingKeepsInvalidBytes(t *testing.T) {
	s := NewStrFrom("caf\xe9")
	assert.Equal(t, 4, s.Len(), "an invalid byte should become one character")
	assert.Equal(t, 'é', s.Get(4), "it should be read as Latin-1")
}

func TestStrAssignAndFillCopyString(t *testing.T) {
	s := NewStrFrom("€€€€€")
	s.Assign("ab")
	assert.False(t, s.isWide(), "Assign of Latin-1 text should store bytes again")
	assert.Equal(t, "ab   ", s.String())

	s.FillCopyString("ж", 2, 3, '.')
	assert.Equal(t, "aж.. ", s.String())
}

func TestKeyToUpperStaysInKeyRange(t *testing.T) {
	assert.Equal(t, int('A'), KeyToUpper('a'))
	assert.Equal(t, int('É'), KeyToUpper('é'))
	assert.Equal(t, int('ÿ'), KeyToUpper('ÿ'), "Ÿ is beyond the key range, so ÿ is left alone")
	assert.Equal(t, int('µ'), KeyToUpper('µ'), "Greek capital mu is beyond the key range")
}

func TestStrAssignASCII(t *testing.T) {
	t.Run("ReusesTheBufferWhenItFits", func(t *testing.T) {
		s := NewBlankStr(10)
		allocs := testing.AllocsPerRun(100, func() { s.Assign("hello") })
		assert.Zero(t, allocs, "ASCII that fits should be copied into the existing buffer")
		assert.Equal(t, "hello     ", s.String())
	})

	t.Run("OverwritesLongerText", func(t *testing.T) {
		s := NewStrFrom("abcdefgh")
		s.Assign("xy")
		assert.Equal(t, "xy      ", s.String())
	})

	t.Run("Grows", func(t *testing.T) {
		s := NewBlankStr(2)
		s.Assign("abcd")
		assert.Equal(t, 4, s.Len())
		assert.Equal(t, "abcd", s.String())
	})

	t.Run("NarrowsAWideStr", func(t *testing.T) {
		s := NewStrFrom("жжжж")
		s.Assign("ab")
		assert.False(t, s.isWide())
		assert.Equal(t, "ab  ", s.String())
	})
}

func TestStrNarrowComparisonsDoNotAllocate(t *testing.T) {
	a, b := NewStrFrom("abcdef"), NewStrFrom("xxcdex")
	allocs := testing.AllocsPerRun(100, func() { _ = a.EqualAt(b, 3, 3, 3) })
	assert.Zero(t, allocs)
	assert.True(t, a.EqualAt(b, 3, 3, 3))
}
