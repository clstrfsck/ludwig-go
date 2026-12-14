package pattern

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/assert"
	"ludwig-go/internal/text"
)

func TestCharSetBasics(t *testing.T) {
	var s charSet
	assert.True(t, s.Empty())

	s.Add(0)
	s.Add(63)
	s.Add(64)
	s.Add(text.MaxSetRange)
	for _, elt := range []int{0, 63, 64, text.MaxSetRange} {
		assert.True(t, s.Has(elt), "should contain %d", elt)
	}
	assert.False(t, s.Has(1))
	assert.False(t, s.Has(65))
	assert.Equal(t, 4, s.Len())
	assert.False(t, s.Empty())

	s.Clear()
	assert.True(t, s.Empty())
}

func TestCharSetOutOfRange(t *testing.T) {
	var s charSet
	s.Add(-1)
	s.Add(maxElement + 1)
	assert.True(t, s.Empty(), "out-of-range elements are ignored")
	assert.False(t, s.Has(-1))
	assert.False(t, s.Has(maxElement+1))

	s.AddRange(maxElement-1, maxElement+10)
	assert.Equal(t, 2, s.Len(), "a range is clipped to the set's bounds")
}

func TestCharSetAddRangeCrossesWords(t *testing.T) {
	var s charSet
	s.AddRange(60, 70)
	assert.Equal(t, 11, s.Len())
	assert.True(t, s.Has(60))
	assert.True(t, s.Has(63))
	assert.True(t, s.Has(64))
	assert.True(t, s.Has(70))
	assert.False(t, s.Has(59))
	assert.False(t, s.Has(71))
}

func TestCharSetAlgebra(t *testing.T) {
	a := rangeCharSet(10, 20)
	b := rangeCharSet(15, 25)

	assert.Equal(t, rangeCharSet(10, 25), a.Union(b))
	assert.Equal(t, rangeCharSet(15, 20), a.Intersection(b))
	assert.Equal(t, rangeCharSet(10, 14), a.Difference(b))
	assert.True(t, a.Intersects(b))

	c := rangeCharSet(30, 40)
	assert.False(t, a.Intersects(c))
	assert.True(t, a.Intersection(c).Empty())
}

func TestCharSetValueSemantics(t *testing.T) {
	// Union and friends return a new set and leave the receiver alone, as the
	// big.Int code they replace did by allocating a fresh result.
	a := singletonCharSet(5)
	b := singletonCharSet(6)
	_ = a.Union(b)
	assert.Equal(t, singletonCharSet(5), a, "Union must not modify its receiver")
}

func TestCharSetEquality(t *testing.T) {
	a, same, wider := rangeCharSet(3, 7), rangeCharSet(3, 7), rangeCharSet(3, 8)
	assert.Equal(t, a, same)
	assert.True(t, a.Equal(same))
	assert.False(t, a.Equal(wider))
	assert.True(t, rangeCharSet('а', 'в').Equal(rangeCharSet('а', 'в')))
	assert.False(t, rangeCharSet('а', 'в').Equal(rangeCharSet('а', 'г')),
		"sets that differ only above U+00FF should not be equal")
}

func TestCharSetBeyondLatinOne(t *testing.T) {
	var s charSet
	s.Add('ж')
	s.AddRange('а', 'в')
	s.AddRange(0xF0, 0x105) // straddles the bitmap and the ranges
	assert.True(t, s.Has('ж'))
	assert.True(t, s.Has('б'))
	assert.False(t, s.Has('г'))
	assert.True(t, s.Has(0xFF))
	assert.True(t, s.Has(0x100))
	assert.Equal(t, 1+3+22, s.Len())
	assert.Equal(t, []runeRange{{0x100, 0x105}, {'а', 'в'}, {'ж', 'ж'}}, s.high)

	cyrillic := rangeCharSet('а', 'я')
	assert.True(t, s.Intersects(cyrillic))
	assert.Equal(t, []runeRange{{'а', 'в'}, {'ж', 'ж'}}, s.Intersection(cyrillic).high)
	assert.Equal(t, []runeRange{{'г', 'е'}, {'з', 'я'}}, cyrillic.Difference(s).high)
	assert.True(t, cyrillic.Union(s).Has(0x100))
	assert.True(t, s.Difference(s).Empty())
	assert.True(t, rangeCharSet('а', 'в').Union(singletonCharSet('г')).Equal(rangeCharSet('а', 'г')),
		"touching ranges should merge")
}

func TestCharSetAddDoesNotChangeCopies(t *testing.T) {
	original := rangeCharSet('а', 'в')
	copied := original
	copied.Add('я')
	assert.False(t, original.Has('я'), "adding to a copy must not change the original")
}

// TestCharSetMatchesBigInt checks charSet against the math/big code it
// replaces, over every element and a spread of ranges.
func TestCharSetMatchesBigInt(t *testing.T) {
	ranges := [][2]int{{0, 0}, {0, 31}, {32, 126}, {48, 57}, {63, 64}, {100, 255}, {0, text.MaxSetRange}}
	for _, ra := range ranges {
		for _, rb := range ranges {
			var bigA, bigB big.Int
			for i := ra[0]; i <= ra[1]; i++ {
				bigA.SetBit(&bigA, i, 1)
			}
			for i := rb[0]; i <= rb[1]; i++ {
				bigB.SetBit(&bigB, i, 1)
			}
			a, b := rangeCharSet(ra[0], ra[1]), rangeCharSet(rb[0], rb[1])

			var or, and, andNot big.Int
			or.Or(&bigA, &bigB)
			and.And(&bigA, &bigB)
			andNot.AndNot(&bigA, &bigB)
			u, in, d := a.Union(b), a.Intersection(b), a.Difference(b)
			for elt := 0; elt <= text.MaxSetRange; elt++ {
				assert.Equal(t, or.Bit(elt) == 1, u.Has(elt), "union %v %v at %d", ra, rb, elt)
				assert.Equal(t, and.Bit(elt) == 1, in.Has(elt), "intersection %v %v at %d", ra, rb, elt)
				assert.Equal(t, andNot.Bit(elt) == 1, d.Has(elt), "difference %v %v at %d", ra, rb, elt)
			}
			assert.Equal(t, and.Sign() != 0, a.Intersects(b), "intersects %v %v", ra, rb)
		}
	}
}

// TestClassesMatchPascalWithinASCII checks that each pattern class but P has
// exactly the ASCII members it has in the Pascal editor, so taking those
// classes from Unicode changes nothing for ASCII text. P is Unicode
// punctuation, which is not the Pascal editor's fixed set.
func TestClassesMatchPascalWithinASCII(t *testing.T) {
	pascal := map[string]charSet{
		"S": singletonCharSet(' '),
		"L": rangeCharSet('a', 'z'),
		"U": rangeCharSet('A', 'Z'),
		"A": rangeCharSet('a', 'z').Union(rangeCharSet('A', 'Z')),
		"N": rangeCharSet('0', '9'),
		"C": rangeCharSet(32, 126),
	}
	ours := map[string]charSet{
		"S": spaceSet, "L": lowerSet, "U": upperSet, "A": alphaSet,
		"N": numericSet, "C": printableSet,
	}
	ascii := rangeCharSet(0, 127)
	for name, want := range pascal {
		assert.True(t, ours[name].Intersection(ascii).Equal(want), "class %s within ASCII", name)
	}
}
