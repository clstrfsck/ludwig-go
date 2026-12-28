// Handles a fixed-size string of characters with 1-based indexing.
// Calls to methods will panic if indices are out of range.

package text

import (
	"bytes"
	"fmt"
	"math"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	// minIndex is the minimum index (1-based indexing)
	minIndex = 1

	// maxNarrow is the largest character a narrow Str can hold.
	maxNarrow = 0xFF
)

// Str is a fixed-size sequence of characters with 1-based indexing.
//
// While every character it holds is in U+0000 to U+00FF, a Str stores one
// byte per character. Storing a character above that switches it to one
// rune per character, so ASCII and Latin-1 text costs no more than bytes
// while any other character can still be held. The switch is invisible to
// callers: every method works in characters, whichever form is in use.
type Str struct {
	// narrowChars holds the characters while they are all bytes. Once one
	// needs a rune, wideChars holds them all instead and narrowChars is nil.
	// wideChars is a pointer so that a Str, which every line holds, costs a
	// slice and a word rather than two slices, as few lines need runes.
	narrowChars []byte
	wideChars   *[]rune
}

func narrowStr(chars []byte) Str {
	return Str{narrowChars: chars}
}

func wideStr(chars []rune) Str {
	return Str{wideChars: &chars}
}

// narrow returns the characters of a Str that is not wide.
func (s *Str) narrow() []byte {
	return s.narrowChars
}

// runes returns the characters of a Str that is wide.
func (s *Str) runes() []rune {
	return *s.wideChars
}

func (s *Str) isWide() bool {
	return s.wideChars != nil
}

// at returns the character at 0-based position i.
func (s *Str) at(i int) rune {
	if s.isWide() {
		return s.runes()[i]
	}
	return rune(s.narrow()[i])
}

// put stores r at 0-based position i, switching to runes if r needs it.
func (s *Str) put(i int, r rune) {
	if !s.isWide() {
		if r >= 0 && r <= maxNarrow {
			s.narrowChars[i] = byte(r)
			return
		}
		s.widen()
	}
	(*s.wideChars)[i] = r
}

func (s *Str) widen() {
	wide := make([]rune, len(s.narrowChars))
	for i, b := range s.narrow() {
		wide[i] = rune(b)
	}
	s.narrowChars, s.wideChars = nil, &wide
}

// checkIndex validates that an index with optional offset is within valid range
func (s *Str) checkIndex(index, offset int) {
	if offset > math.MaxInt-index {
		panic("index + offset overflow")
	}

	combinedIndex := index + offset

	if combinedIndex < minIndex || combinedIndex > s.Len() {
		panic("index out of range")
	}
}

// adjustIndex converts 1-based index to 0-based array index
func (s *Str) adjustIndex(index, offset int) int {
	s.checkIndex(index, offset)
	return index + offset - minIndex
}

// decodeString returns the characters of str read as UTF-8. A byte that is
// not part of valid UTF-8 is taken as the Latin-1 character with that value,
// so every byte of str yields a character and none is lost.
func decodeString(str string) []rune {
	chars := make([]rune, 0, len(str))
	for i := 0; i < len(str); {
		r, size := utf8.DecodeRuneInString(str[i:])
		if r == utf8.RuneError && size == 1 {
			r = rune(str[i])
		}
		chars = append(chars, r)
		i += size
	}
	return chars
}

func isASCII[T string | []byte](str T) bool {
	for i := 0; i < len(str); i++ {
		if str[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// NewBlankStr creates a new Str of the given size filled with
// spaces
func NewBlankStr(size int) *Str {
	s := narrowStr(bytes.Repeat([]byte{' '}, size))
	return &s
}

// NewStrFrom creates a new Str holding the characters of str, which is read
// as UTF-8. A byte of str that is not valid UTF-8 becomes the Latin-1
// character with that value.
func NewStrFrom(str string) *Str {
	if isASCII(str) {
		s := narrowStr([]byte(str))
		return &s
	}
	chars := decodeString(str)
	s := narrowStr(make([]byte, len(chars)))
	for i, r := range chars {
		s.put(i, r)
	}
	return &s
}

// NewStrCopy creates a new Str by copying srcLen characters from
// src starting at srcIndex, and filling the rest of dstLen with spaces if
// dstLen > srcLen. The new Str holds bytes unless a copied character needs
// a rune.
func NewStrCopy(src *Str, srcIndex int, srcLen int, dstLen int) *Str {
	s := narrowStr(make([]byte, dstLen))
	s.Copy(src, srcIndex, min(dstLen, srcLen), 1)
	s.Fill(' ', srcLen+1, dstLen)
	return &s
}

// EmptyStr returns a Str with an empty, zero length string
func EmptyStr() *Str {
	return &Str{}
}

// Clone creates a copy of the Str
func (s *Str) Clone() *Str {
	var clone Str
	if s.isWide() {
		clone = wideStr(slices.Clone(s.runes()))
	} else {
		clone = narrowStr(slices.Clone(s.narrow()))
	}
	return &clone
}

// Get returns the character at the given 1-based index
func (s *Str) Get(index int) rune {
	return s.at(s.adjustIndex(index, 0))
}

// Set sets the character at the given 1-based index
func (s *Str) Set(index int, value rune) {
	s.put(s.adjustIndex(index, 0), value)
}

// SetGrowing is Set for a Str that is being built. It first adds spaces up to
// index if the Str is shorter, with room for more, so that storing characters
// one after another does not copy those before each time.
func (s *Str) SetGrowing(index int, value rune) {
	if more := index - s.Len(); more > 0 {
		if s.isWide() {
			*s.wideChars = slices.Grow(*s.wideChars, more)
		} else {
			s.narrowChars = slices.Grow(s.narrowChars, more)
		}
		for range more {
			if s.isWide() {
				*s.wideChars = append(*s.wideChars, ' ')
			} else {
				s.narrowChars = append(s.narrowChars, ' ')
			}
		}
	}
	s.Set(index, value)
}

// Assign sets the content from str, read as for NewStrFrom, and fills the
// rest with spaces. The Str grows if str does not fit; it never shrinks.
func (s *Str) Assign(str string) {
	if isASCII(str) {
		if s.isWide() || s.Len() < len(str) {
			*s = narrowStr(make([]byte, max(s.Len(), len(str))))
		}
		copy(s.narrow(), str)
		s.Fill(' ', len(str)+1, s.Len())
		return
	}
	chars := decodeString(str)
	*s = narrowStr(make([]byte, max(s.Len(), len(chars))))
	for i, r := range chars {
		s.put(i, r)
	}
	s.Fill(' ', len(chars)+1, s.Len())
}

// EqualAt compares n characters starting at srcOffset with another Str starting at dstOffset
func (s *Str) EqualAt(other *Str, n, srcOffset, dstOffset int) bool {
	if n == 0 {
		return true
	}
	s.checkIndex(srcOffset, n-1)
	other.checkIndex(dstOffset, n-1)
	srcIdx := s.adjustIndex(srcOffset, 0)
	dstIdx := other.adjustIndex(dstOffset, 0)
	if !s.isWide() && !other.isWide() {
		return bytes.Equal(s.narrow()[srcIdx:srcIdx+n], other.narrow()[dstIdx:dstIdx+n])
	}
	for i := range n {
		if s.at(srcIdx+i) != other.at(dstIdx+i) {
			return false
		}
	}
	return true
}

// ApplyN applies a function to n characters starting at start
func (s *Str) ApplyN(f func(rune) rune, n, start int) {
	if n <= 0 {
		return
	}
	s.checkIndex(start, n-1)
	idx := s.adjustIndex(start, 0)
	for i := idx; i < idx+n; i++ {
		s.put(i, f(s.at(i)))
	}
}

// Copy copies count characters from src starting at srcOffset to this object at dstOffset
func (s *Str) Copy(src *Str, srcOffset, count, dstOffset int) {
	if count <= 0 {
		return
	}
	src.checkIndex(srcOffset, count-1)
	s.checkIndex(dstOffset, count-1)
	srcIdx := src.adjustIndex(srcOffset, 0)
	dstIdx := s.adjustIndex(dstOffset, 0)
	switch {
	case !s.isWide() && !src.isWide():
		copy(s.narrow()[dstIdx:dstIdx+count], src.narrow()[srcIdx:srcIdx+count])
	case s.isWide() && src.isWide():
		copy(s.runes()[dstIdx:dstIdx+count], src.runes()[srcIdx:srcIdx+count])
	default:
		// The two forms differ, so src and s are different objects and the
		// ranges cannot overlap.
		for i := range count {
			s.put(dstIdx+i, src.at(srcIdx+i))
		}
	}
}

// Erase removes n characters starting at from
func (s *Str) Erase(n, from int) {
	if n <= 0 {
		return
	}
	dstIdx := s.adjustIndex(from, 0)
	if s.isWide() {
		copy(s.runes()[dstIdx:], s.runes()[dstIdx+n:])
	} else {
		copy(s.narrow()[dstIdx:], s.narrow()[dstIdx+n:])
	}
	s.Fill(' ', s.Len()-n+1, s.Len())
}

// Fill fills the range [start, end] with value
func (s *Str) Fill(value rune, start, end int) {
	if start > end {
		return
	}
	startIdx := s.adjustIndex(start, 0)
	endIdx := s.adjustIndex(end, 0) + 1
	if !s.isWide() && value >= 0 && value <= maxNarrow {
		chunk := s.narrow()[startIdx:endIdx]
		for i := range chunk {
			chunk[i] = byte(value)
		}
		return
	}
	for i := startIdx; i < endIdx; i++ {
		s.put(i, value)
	}
}

// FillN fills n characters starting at start with value
func (s *Str) FillN(value rune, n, start int) {
	s.Fill(value, start, start+n-1)
}

// FillCopy copies srcLen characters from src at srcIndex to dstLen positions at dstIndex,
// filling remaining positions with value if dstLen > srcLen
func (s *Str) FillCopy(src *Str, srcIndex, srcLen, dstIndex, dstLen int, value rune) {
	if dstLen <= 0 {
		return
	}
	length := min(srcLen, dstLen)
	s.Copy(src, srcIndex, length, dstIndex)
	s.Fill(value, dstIndex+max(length, 0), dstIndex+dstLen-1)
}

// FillCopyString copies the characters of src, read as for NewStrFrom, to
// dstLen positions at dstIndex, filling remaining positions with value if
// src is shorter. dstLen is clamped to the space available from dstIndex.
func (s *Str) FillCopyString(src string, dstIndex, dstLen int, value rune) {
	dstLen = min(dstLen, s.Len()-dstIndex+minIndex)
	if dstLen <= 0 {
		return
	}
	dstIdx := s.adjustIndex(dstIndex, 0)
	chars := decodeString(src)
	length := min(len(chars), dstLen)
	for i := range length {
		s.put(dstIdx+i, chars[i])
	}
	s.Fill(value, dstIndex+length, dstIndex+dstLen-1)
}

// Insert makes space for n characters at position at by shifting characters right
func (s *Str) Insert(n, at int) {
	if n <= 0 {
		return
	}
	atIdx := s.adjustIndex(at, 0)
	if s.isWide() {
		copy(s.runes()[atIdx+n:], s.runes()[atIdx:s.Len()-n])
	} else {
		copy(s.narrow()[atIdx+n:], s.narrow()[atIdx:s.Len()-n])
	}
}

// Len returns the allocated size, which is also the largest valid 1-based
// index. For a line this is its buffer, not its text; see Line.Used.
func (s *Str) Len() int {
	if s.isWide() {
		return len(*s.wideChars)
	}
	return len(s.narrowChars)
}

// TrimmedLen returns the position of the last character that is not equal to
// value, searching backwards from the 'from' position.
// Note that 'from' is adjusted to start within the array bounds.
func (s *Str) TrimmedLen(value rune, from int) int {
	from = min(from, s.Len())
	if from > 0 {
		lastIdx := s.adjustIndex(from, 0)
		for i := lastIdx; i >= 0; i-- {
			if s.at(i) != value {
				return i + 1
			}
		}
	}
	return 0
}

// encode returns the characters at 0-based positions [from, to) as UTF-8.
func (s *Str) encode(from, to int) string {
	if !s.isWide() {
		chunk := s.narrow()[from:to]
		if isASCII(chunk) {
			return string(chunk)
		}
	}
	var sb strings.Builder
	sb.Grow(to - from)
	for i := from; i < to; i++ {
		sb.WriteRune(s.at(i))
	}
	return sb.String()
}

// Slice returns length characters starting at index (1-based), as UTF-8.
// The result can be longer in bytes than length.
func (s *Str) Slice(index, length int) string {
	if length == 0 {
		return ""
	}
	s.checkIndex(index, length-1)
	idx := s.adjustIndex(index, 0)
	return s.encode(idx, idx+length)
}

// Runes returns length characters starting at index (1-based).
func (s *Str) Runes(index, length int) []rune {
	return s.AppendRunes(make([]rune, 0, length), index, length)
}

// AppendRunes appends length characters starting at index (1-based) to dst
// and returns the extended slice, so that a caller can reuse one buffer.
func (s *Str) AppendRunes(dst []rune, index, length int) []rune {
	if length == 0 {
		return dst
	}
	s.checkIndex(index, length-1)
	idx := s.adjustIndex(index, 0)
	if s.isWide() {
		return append(dst, s.runes()[idx:idx+length]...)
	}
	for _, b := range s.narrow()[idx : idx+length] {
		dst = append(dst, rune(b))
	}
	return dst
}

// String returns every character, as UTF-8
func (s *Str) String() string {
	return s.encode(0, s.Len())
}

// TrimmedString returns the string up to the last non-space character, as UTF-8
func (s *Str) TrimmedString() string {
	return s.encode(0, s.TrimmedLen(' ', s.Len()))
}

// Compare orders this Str against another by character, returning -1, 0 or 1
func (s *Str) Compare(other *Str) int {
	n := min(s.Len(), other.Len())
	for i := range n {
		a, b := s.at(i), other.at(i)
		if a != b {
			if a < b {
				return -1
			}
			return 1
		}
	}
	switch {
	case s.Len() < other.Len():
		return -1
	case s.Len() > other.Len():
		return 1
	}
	return 0
}

// Equal returns true if this Str holds the same characters as another
func (s *Str) Equal(other *Str) bool {
	return s.Len() == other.Len() && (s.Len() == 0 || s.EqualAt(other, s.Len(), 1, 1))
}

// Format implements fmt.Formatter for pretty printing
func (s *Str) Format(f fmt.State, verb rune) {
	switch verb {
	case 's', 'v':
		_, _ = f.Write([]byte(s.TrimmedString()))
	case 'q':
		fmt.Fprintf(f, "%q", s.String())
	default:
		fmt.Fprintf(f, "%%!%c(Str)", verb)
	}
}
