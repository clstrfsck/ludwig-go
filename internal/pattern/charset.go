package pattern

import (
	"math/bits"
	"slices"
	"unicode"
	"unicode/utf8"
)

// lowLimit is the largest element held in a charSet's bitmap. Larger
// elements, characters beyond U+00FF, are held as ranges.
const lowLimit = 0xFF

// maxElement is the largest element a charSet can hold: the largest
// character.
const maxElement = unicode.MaxRune

// runeRange is the elements lo..hi inclusive.
type runeRange struct {
	lo, hi int
}

// charSet is a set of pattern elements: character codes, and the positional
// markers below patternAlphaStart such as patternBegLine and the mark
// positions. Elements up to U+00FF, which covers the positional markers and
// nearly every set a pattern builds, are a fixed four-word bitmap. Characters
// beyond that are kept as sorted, disjoint, non-adjacent ranges.
//
// A charSet is a value: Union and the other operations return a new set, and
// Add and AddRange replace the ranges rather than change them in place, so a
// copy never sees later changes to the original. Compare sets with Equal.
type charSet struct {
	low  [(lowLimit + 64) / 64]uint64
	high []runeRange // nil when empty
}

// Add puts elt in the set. Elements outside 0..maxElement are ignored.
func (s *charSet) Add(elt int) {
	s.AddRange(elt, elt)
}

// AddRange puts start..end in the set, clipped to 0..maxElement.
func (s *charSet) AddRange(start, end int) {
	start = max(start, 0)
	end = min(end, maxElement)
	if start > end {
		return
	}
	for elt := start; elt <= min(end, lowLimit); elt++ {
		s.low[elt/64] |= 1 << (elt % 64)
	}
	if end > lowLimit {
		s.high = unionRanges(s.high, []runeRange{{max(start, lowLimit+1), end}})
	}
}

// Has reports whether elt is in the set.
func (s charSet) Has(elt int) bool {
	if elt < 0 || elt > maxElement {
		return false
	}
	if elt <= lowLimit {
		return s.low[elt/64]&(1<<(elt%64)) != 0
	}
	_, found := slices.BinarySearchFunc(s.high, elt, func(r runeRange, elt int) int {
		switch {
		case r.hi < elt:
			return -1
		case r.lo > elt:
			return 1
		}
		return 0
	})
	return found
}

// Clear empties the set.
func (s *charSet) Clear() {
	*s = charSet{}
}

// Empty reports whether the set has no members.
func (s charSet) Empty() bool {
	for _, w := range s.low {
		if w != 0 {
			return false
		}
	}
	return len(s.high) == 0
}

// Len returns the number of members.
func (s charSet) Len() int {
	n := 0
	for _, w := range s.low {
		n += bits.OnesCount64(w)
	}
	for _, r := range s.high {
		n += r.hi - r.lo + 1
	}
	return n
}

// Equal reports whether the sets have the same members.
func (s charSet) Equal(other charSet) bool {
	return s.low == other.low && slices.Equal(s.high, other.high)
}

// Union returns the members of either set.
func (s charSet) Union(other charSet) charSet {
	for i := range s.low {
		s.low[i] |= other.low[i]
	}
	s.high = unionRanges(s.high, other.high)
	return s
}

// Intersection returns the members of both sets.
func (s charSet) Intersection(other charSet) charSet {
	for i := range s.low {
		s.low[i] &= other.low[i]
	}
	s.high = intersectRanges(s.high, other.high)
	return s
}

// Difference returns the members of s that are not in other.
func (s charSet) Difference(other charSet) charSet {
	for i := range s.low {
		s.low[i] &^= other.low[i]
	}
	s.high = subtractRanges(s.high, other.high)
	return s
}

// Intersects reports whether the sets have any member in common.
func (s charSet) Intersects(other charSet) bool {
	for i := range s.low {
		if s.low[i]&other.low[i] != 0 {
			return true
		}
	}
	return len(intersectRanges(s.high, other.high)) > 0
}

// beyondASCII returns the characters above ASCII in any of tables. The
// pattern classes keep their ASCII members as they always were and take the
// rest from Unicode, so a pattern over ASCII text means what it always did.
func beyondASCII(tables ...*unicode.RangeTable) charSet {
	var s charSet
	var high []runeRange
	add := func(lo, hi int) {
		lo = max(lo, utf8.RuneSelf)
		for elt := lo; elt <= min(hi, lowLimit); elt++ {
			s.low[elt/64] |= 1 << (elt % 64)
		}
		if hi > lowLimit {
			high = append(high, runeRange{max(lo, lowLimit+1), hi})
		}
	}
	for _, table := range tables {
		for _, r := range table.R16 {
			addStrided(add, int(r.Lo), int(r.Hi), int(r.Stride))
		}
		for _, r := range table.R32 {
			addStrided(add, int(r.Lo), int(r.Hi), int(r.Stride))
		}
	}
	// Merged once at the end: the tables hold thousands of ranges, and
	// merging each as it is added would take quadratic time.
	s.high = unionRanges(high, nil)
	return s
}

func addStrided(add func(lo, hi int), lo, hi, stride int) {
	if stride == 1 {
		add(lo, hi)
		return
	}
	for elt := lo; elt <= hi; elt += stride {
		add(elt, elt)
	}
}

// caseVariants returns the set of ch and every character that is the same
// letter in another case, by Unicode's simple case folding: k, K and the
// Kelvin sign, for example.
func caseVariants(ch rune) charSet {
	s := singletonCharSet(int(ch))
	for r := unicode.SimpleFold(ch); r != ch; r = unicode.SimpleFold(r) {
		s.Add(int(r))
	}
	return s
}

// singletonCharSet returns the set holding just elt.
func singletonCharSet(elt int) charSet {
	var s charSet
	s.Add(elt)
	return s
}

// rangeCharSet returns the set holding start..end.
func rangeCharSet(start, end int) charSet {
	var s charSet
	s.AddRange(start, end)
	return s
}

// unionRanges merges two range lists into a new one, joining ranges that
// overlap or touch.
func unionRanges(a, b []runeRange) []runeRange {
	if len(a) == 0 && len(b) == 0 {
		return nil
	}
	all := slices.Concat(a, b)
	slices.SortFunc(all, func(x, y runeRange) int { return x.lo - y.lo })
	merged := all[:1]
	for _, r := range all[1:] {
		last := &merged[len(merged)-1]
		if r.lo <= last.hi+1 {
			last.hi = max(last.hi, r.hi)
		} else {
			merged = append(merged, r)
		}
	}
	return merged
}

// intersectRanges returns a new list of the elements in both lists.
func intersectRanges(a, b []runeRange) []runeRange {
	var result []runeRange
	for i, j := 0, 0; i < len(a) && j < len(b); {
		lo, hi := max(a[i].lo, b[j].lo), min(a[i].hi, b[j].hi)
		if lo <= hi {
			result = append(result, runeRange{lo, hi})
		}
		if a[i].hi < b[j].hi {
			i++
		} else {
			j++
		}
	}
	return result
}

// subtractRanges returns a new list of the elements of a that are not in b.
func subtractRanges(a, b []runeRange) []runeRange {
	var result []runeRange
	j := 0
	for _, r := range a {
		lo := r.lo
		for j < len(b) && b[j].hi < lo {
			j++
		}
		for k := j; k < len(b) && b[k].lo <= r.hi; k++ {
			if b[k].lo > lo {
				result = append(result, runeRange{lo, b[k].lo - 1})
			}
			lo = max(lo, b[k].hi+1)
		}
		if lo <= r.hi {
			result = append(result, runeRange{lo, r.hi})
		}
	}
	return result
}
