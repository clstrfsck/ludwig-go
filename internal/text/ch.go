// Character array handling routines.

package text

import (
	"cmp"
	"unicode"
)

// CompareStr compares two string regions and returns their ordering:
// -1 if target < text, 0 if equal, 1 if target > text. It also returns the
// number of identical leading characters.
// If exactcase is true, the comparison is case-sensitive.
func CompareStr(
	target *Str,
	st1 int,
	len1 int,
	str *Str,
	st2 int,
	len2 int,
	exactcase bool,
) (diff int, nchIdent int) {
	i := 0
	if exactcase {
		// Exact case comparison
		for i < len1 && i < len2 {
			if target.Get(st1+i) != str.Get(st2+i) {
				break
			}
			i++
		}
	} else {
		// Case-insensitive comparison (uppercase text characters)
		for i < len1 && i < len2 {
			targetCh := target.Get(st1 + i)
			textCh := ToUpper(str.Get(st2 + i))
			if targetCh != textCh {
				break
			}
			i++
		}
	}
	if i < len1 && i < len2 {
		ch1 := target.Get(st1 + i)
		ch2 := str.Get(st2 + i)
		if !exactcase {
			ch2 = ToUpper(ch2)
		}
		diff = cmp.Compare(int(ch1), int(ch2))
	} else {
		diff = cmp.Compare(len1, len2)
	}
	return diff, i
}

// ReverseStr reverses n characters from src and stores them in dst.
// If src and dst are the same, it reverses in place.
func ReverseStr(src *Str, dst *Str, n int) {
	half := (n + 1) / 2
	if half > 0 {
		for i := range half {
			ch := src.Get(i + 1)
			dst.Set(i+1, src.Get(n-i))
			dst.Set(n-i, ch)
		}
	}
}

// IsPrintable reports whether ch is a printable character, from anywhere in
// Unicode.
func IsPrintable(ch rune) bool {
	return unicode.IsPrint(ch)
}

// IsSpace reports whether ch is whitespace.
func IsSpace(ch rune) bool {
	return unicode.IsSpace(ch)
}

// IsLetter reports whether ch is a letter.
func IsLetter(ch rune) bool {
	return unicode.IsLetter(ch)
}

// IsLower reports whether ch is a lowercase letter.
func IsLower(ch rune) bool {
	return unicode.IsLower(ch)
}

// IsUpper reports whether ch is an uppercase letter.
func IsUpper(ch rune) bool {
	return unicode.IsUpper(ch)
}

// IsNumeric reports whether ch is a number in Unicode's sense: a digit, but
// also a numeral such as Ⅻ or a fraction such as ½. Pattern N is narrower:
// decimal digits only.
func IsNumeric(ch rune) bool {
	return unicode.IsNumber(ch)
}

// IsPunctuation reports whether ch is printable and neither a letter,
// a digit nor whitespace.
func IsPunctuation(ch rune) bool {
	// Broad definition of punctuation.
	return IsPrintable(ch) && !IsLetter(ch) && !IsNumeric(ch) && !IsSpace(ch)
}

// IsWordElement reports whether ch belongs to the given word-character set:
// 0 is whitespace, and 1 is everything else, so a character that cannot be
// printed, such as a control character or a zero-width space, is part of the
// word it is in. The word commands look for the set a character is in by
// trying each in turn, so every character must be in one.
func IsWordElement(set int, ch rune) bool {
	switch set {
	case 0:
		return IsSpace(ch)
	case 1:
		return !IsSpace(ch)
	default:
		return false
	}
}

// KeyToUpper uppercases a key code, leaving codes outside the character
// range unchanged.
func KeyToUpper(key int) int {
	if key >= 0 && key <= MaxSetRange {
		// A few Latin-1 letters, such as ÿ and µ, upper-case to characters
		// beyond the key range, which would index the wrong binding.
		if upper := int(ToUpper(rune(key))); upper <= MaxSetRange {
			return upper
		}
	}
	return key
}

// ToUpper converts a character to uppercase. It uses Unicode's simple case
// mapping, which always gives exactly one character, so a column's text
// keeps its length; ß, for example, is left unchanged.
func ToUpper(ch rune) rune {
	return unicode.ToUpper(ch)
}

// ToLower converts a character to lowercase, by the simple case mapping as
// for ToUpper.
func ToLower(ch rune) rune {
	return unicode.ToLower(ch)
}

// SearchStr searches for a target string within a text string.
// It returns the location found (a 0-based offset into the text) and
// whether the target was found.
// If backwards is true, searches from the end of the text.
// If exactcase is true, the search is case-sensitive.
func SearchStr(
	target *Str,
	st1 int,
	len1 int,
	str *Str,
	st2 int,
	len2 int,
	exactcase bool,
	backwards bool,
) (foundLoc int, found bool) {
	// Create a copy of the text segment to search
	s := NewStrCopy(str, st2, len2, len2)

	// Reverse if searching backwards
	if backwards {
		ReverseStr(s, s, len2)
		foundLoc = len2
	}

	// Convert to uppercase if case-insensitive search
	if !exactcase {
		s.ApplyN(ToUpper, len2, 1)
	}

	// Search for the target
	for i := 1; i <= len2-len1+1; i++ {
		if s.EqualAt(target, len1, i, st1) {
			if backwards {
				return len2 - (i + len1) + 1, true
			}
			return i - 1, true
		}
	}
	return foundLoc, false
}
