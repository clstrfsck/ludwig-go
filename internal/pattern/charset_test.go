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
	s.Add(text.MaxSetRange + 1)
	assert.True(t, s.Empty(), "out-of-range elements are ignored")
	assert.False(t, s.Has(-1))
	assert.False(t, s.Has(text.MaxSetRange+1))

	s.AddRange(text.MaxSetRange-1, text.MaxSetRange+10)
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
	assert.True(t, a == same, "CharSet is comparable with ==")
	assert.False(t, a == wider)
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
