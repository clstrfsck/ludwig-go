/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         CH
//
// Description:  Character array handling routines.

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

// ReverseStr reverses len bytes from src and stores them in dst.
// If src and dst are the same, it reverses in place.
func ReverseStr(src *Str, dst *Str, len int) {
	half := (len + 1) / 2
	if half > 0 {
		for i := range half {
			ch := src.Get(i + 1)
			dst.Set(i+1, src.Get(len-i))
			dst.Set(len-i, ch)
		}
	}
}

func IsPrintable(ch rune) bool {
	if ch < 0 || ch > MaxSetRange {
		return false
	}
	return unicode.IsPrint(ch)
}

func IsSpace(ch rune) bool {
	if ch < 0 || ch > MaxSetRange {
		return false
	}
	return unicode.IsSpace(ch)
}

func IsLetter(ch rune) bool {
	if ch < 0 || ch > MaxSetRange {
		return false
	}
	return unicode.IsLetter(ch)
}

func IsLower(ch rune) bool {
	if ch < 0 || ch > MaxSetRange {
		return false
	}
	return unicode.IsLower(ch)
}

func IsUpper(ch rune) bool {
	if ch < 0 || ch > MaxSetRange {
		return false
	}
	return unicode.IsUpper(ch)
}

func IsNumeric(ch rune) bool {
	if ch < 0 || ch > MaxSetRange {
		return false
	}
	return unicode.IsNumber(ch)
}

func IsPunctuation(ch rune) bool {
	if ch < 0 || ch > MaxSetRange {
		return false
	}
	// Broad definition of punctuation.
	return IsPrintable(ch) && !IsLetter(ch) && !IsNumeric(ch) && !IsSpace(ch)
}

func IsWordElement(set int, ch rune) bool {
	switch set {
	case 0:
		return IsSpace(ch)
	case 1:
		return IsPrintable(ch) && !IsSpace(ch)
	default:
		return false
	}
}

func KeyToUpper(key int) int {
	if key >= 0 && key <= MaxSetRange {
		return int(ToUpper(byte(key)))
	}
	return key
}

// ToUpper converts a character to uppercase.
func ToUpper(ch byte) byte {
	return byte(unicode.ToUpper(rune(ch)))
}

// ToLower converts a character to lowercase.
func ToLower(ch byte) byte {
	return byte(unicode.ToLower(rune(ch)))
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
