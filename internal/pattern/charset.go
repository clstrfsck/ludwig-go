package pattern

import (
	"ludwig-go/internal/text"
	"math/bits"
)

// CharSet is a set of pattern elements: character codes, and the positional
// markers below PatternAlphaStart such as PatternBegLine and the mark
// positions. Every member is in 0..MaxSetRange, so the set is a fixed
// four words and is comparable with ==.
type CharSet [(text.MaxSetRange + 64) / 64]uint64

// Add puts elt in the set. Elements outside 0..MaxSetRange are ignored.
func (s *CharSet) Add(elt int) {
	if elt < 0 || elt > text.MaxSetRange {
		return
	}
	s[elt/64] |= 1 << (elt % 64)
}

// AddRange puts start..end in the set, clipped to 0..MaxSetRange.
func (s *CharSet) AddRange(start, end int) {
	start = max(start, 0)
	end = min(end, text.MaxSetRange)
	for elt := start; elt <= end; elt++ {
		s[elt/64] |= 1 << (elt % 64)
	}
}

// Has reports whether elt is in the set.
func (s CharSet) Has(elt int) bool {
	if elt < 0 || elt > text.MaxSetRange {
		return false
	}
	return s[elt/64]&(1<<(elt%64)) != 0
}

// Clear empties the set.
func (s *CharSet) Clear() {
	*s = CharSet{}
}

// Empty reports whether the set has no members.
func (s CharSet) Empty() bool {
	for _, w := range s {
		if w != 0 {
			return false
		}
	}
	return true
}

// Len returns the number of members.
func (s CharSet) Len() int {
	n := 0
	for _, w := range s {
		n += bits.OnesCount64(w)
	}
	return n
}

// Union returns the members of either set.
func (s CharSet) Union(other CharSet) CharSet {
	for i := range s {
		s[i] |= other[i]
	}
	return s
}

// Intersection returns the members of both sets.
func (s CharSet) Intersection(other CharSet) CharSet {
	for i := range s {
		s[i] &= other[i]
	}
	return s
}

// Difference returns the members of s that are not in other.
func (s CharSet) Difference(other CharSet) CharSet {
	for i := range s {
		s[i] &^= other[i]
	}
	return s
}

// Intersects reports whether the sets have any member in common.
func (s CharSet) Intersects(other CharSet) bool {
	for i := range s {
		if s[i]&other[i] != 0 {
			return true
		}
	}
	return false
}

// SingletonCharSet returns the set holding just elt.
func SingletonCharSet(elt int) CharSet {
	var s CharSet
	s.Add(elt)
	return s
}

// RangeCharSet returns the set holding start..end.
func RangeCharSet(start, end int) CharSet {
	var s CharSet
	s.AddRange(start, end)
	return s
}
