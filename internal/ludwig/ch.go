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

package ludwig

import (
	"cmp"
	"ludwig-go/internal/text"
	"unicode"
)

// ChCompareStr compares two string regions and returns their ordering:
// -1 if target < text, 0 if equal, 1 if target > text. It also returns the
// number of identical leading characters.
// If exactcase is true, the comparison is case-sensitive.
func ChCompareStr(
	target *text.Str,
	st1 int,
	len1 int,
	str *text.Str,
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
			textCh := ChToUpper(str.Get(st2 + i))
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
			ch2 = ChToUpper(ch2)
		}
		diff = cmp.Compare(int(ch1), int(ch2))
	} else {
		diff = cmp.Compare(len1, len2)
	}
	return diff, i
}

// ChReverseStr reverses len bytes from src and stores them in dst.
// If src and dst are the same, it reverses in place.
func ChReverseStr(src *text.Str, dst *text.Str, len int) {
	half := (len + 1) / 2
	if half > 0 {
		for i := range half {
			ch := src.Get(i + 1)
			dst.Set(i+1, src.Get(len-i))
			dst.Set(len-i, ch)
		}
	}
}

func ChIsPrintable(ch rune) bool {
	if ch < 0 || ch > text.MaxSetRange {
		return false
	}
	return unicode.IsPrint(ch)
}

func ChIsSpace(ch rune) bool {
	if ch < 0 || ch > text.MaxSetRange {
		return false
	}
	return unicode.IsSpace(ch)
}

func ChIsLetter(ch rune) bool {
	if ch < 0 || ch > text.MaxSetRange {
		return false
	}
	return unicode.IsLetter(ch)
}

func ChIsLower(ch rune) bool {
	if ch < 0 || ch > text.MaxSetRange {
		return false
	}
	return unicode.IsLower(ch)
}

func ChIsUpper(ch rune) bool {
	if ch < 0 || ch > text.MaxSetRange {
		return false
	}
	return unicode.IsUpper(ch)
}

func ChIsNumeric(ch rune) bool {
	if ch < 0 || ch > text.MaxSetRange {
		return false
	}
	return unicode.IsNumber(ch)
}

func ChIsPunctuation(ch rune) bool {
	if ch < 0 || ch > text.MaxSetRange {
		return false
	}
	// Broad definition of punctuation.
	return ChIsPrintable(ch) && !ChIsLetter(ch) && !ChIsNumeric(ch) && !ChIsSpace(ch)
}

func ChIsWordElement(set int, ch rune) bool {
	switch set {
	case 0:
		return ChIsSpace(ch)
	case 1:
		return ChIsPrintable(ch) && !ChIsSpace(ch)
	default:
		return false
	}
}

func ChKeyToUpper(key int) int {
	if key >= 0 && key <= text.MaxSetRange {
		return int(ChToUpper(byte(key)))
	}
	return key
}

// ChToUpper converts a character to uppercase.
func ChToUpper(ch byte) byte {
	return byte(unicode.ToUpper(rune(ch)))
}

// ChToLower converts a character to lowercase.
func ChToLower(ch byte) byte {
	return byte(unicode.ToLower(rune(ch)))
}

// ChSearchStr searches for a target string within a text string.
// It returns the location found (a 0-based offset into the text) and
// whether the target was found.
// If backwards is true, searches from the end of the text.
// If exactcase is true, the search is case-sensitive.
func ChSearchStr(
	target *text.Str,
	st1 int,
	len1 int,
	str *text.Str,
	st2 int,
	len2 int,
	exactcase bool,
	backwards bool,
) (foundLoc int, found bool) {
	// Create a copy of the text segment to search
	s := text.NewStrCopy(str, st2, len2, len2)

	// Reverse if searching backwards
	if backwards {
		ChReverseStr(s, s, len2)
		foundLoc = len2
	}

	// Convert to uppercase if case-insensitive search
	if !exactcase {
		s.ApplyN(ChToUpper, len2, 1)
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
