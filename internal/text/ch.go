// Character array handling routines.

package text

import (
	"bytes"
	"cmp"
	"unicode"
)

// CompareStr compares two string regions and returns their ordering:
// -1 if target < text, 0 if equal, 1 if target > text. It also returns the
// number of identical leading characters.
// If exactcase is true, the comparison is case-sensitive; otherwise the
// target must already be folded with FoldCase, and the text is folded as it
// is compared.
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
		for i < len1 && i < len2 {
			targetCh := target.Get(st1 + i)
			textCh := FoldCase(str.Get(st2 + i))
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
			ch2 = FoldCase(ch2)
		}
		diff = cmp.Compare(int(ch1), int(ch2))
	} else {
		diff = cmp.Compare(len1, len2)
	}
	return diff, i
}

// IsDelimiter reports whether ch may delimit a command's trailing parameter
// or be typed as the command introducer: a punctuation mark or a symbol. For
// ASCII that is every printable character that is not a letter, a digit or a
// space, as in the original. Beyond ASCII it leaves out combining marks,
// which are printable but draw over the character before them.
func IsDelimiter(ch rune) bool {
	return unicode.In(ch, unicode.P, unicode.S)
}

// IsWordElement reports whether ch belongs to the given word-character set:
// 0 is whitespace, and 1 is everything else, so a character that cannot be
// printed, such as a control character or a zero-width space, is part of the
// word it is in. The word commands look for the set a character is in by
// trying each in turn, so every character must be in one.
func IsWordElement(set int, ch rune) bool {
	switch set {
	case 0:
		return unicode.IsSpace(ch)
	case 1:
		return !unicode.IsSpace(ch)
	default:
		return false
	}
}

// KeyToUpper uppercases a key code that can have a binding, up to
// MaxBindableChar, leaving other codes unchanged.
func KeyToUpper(key int) int {
	if key >= 0 && key <= MaxBindableChar {
		// A few Latin-1 letters, such as ÿ and µ, upper-case to characters
		// beyond MaxBindableChar, which would index the wrong binding.
		if upper := int(unicode.ToUpper(rune(key))); upper <= MaxBindableChar {
			return upper
		}
	}
	return key
}

// FoldCase returns the one character that ch and all its case variants
// stand for under Unicode's simple case folding, so that two characters are
// the same letter, ignoring case, when they fold to the same character. It
// is the smallest of them, which for an ASCII letter is the uppercase
// letter, so folded ASCII text compares and orders as uppercased text does.
// Upper-casing alone would not do: ß and ẞ are the same letter, but ß has no
// simple uppercase.
func FoldCase(ch rune) rune {
	if ch >= 0 && int(ch) < len(latin1Folds) {
		return latin1Folds[ch]
	}
	return foldCase(ch)
}

// latin1Folds holds FoldCase for Latin-1, which covers most text, so that
// case-blind searches and comparisons look a character up instead of
// walking its case variants each time.
var latin1Folds = func() (folds [unicode.MaxLatin1 + 1]rune) {
	for ch := range folds {
		folds[ch] = foldCase(rune(ch))
	}
	return folds
}()

func foldCase(ch rune) rune {
	folded := ch
	for r := unicode.SimpleFold(ch); r != ch; r = unicode.SimpleFold(r) {
		folded = min(folded, r)
	}
	return folded
}

// foldText is FoldCase for a character as a line stores it, which can be a tab
// marker and then folds to a space.
func foldText(ch rune) rune {
	if ch >= 0 && int(ch) < len(textFolds) {
		return textFolds[ch]
	}
	return foldCase(ch)
}

// textFolds is latin1Folds but with the tab markers as spaces, so that a
// case-blind search need not look for them.
var textFolds = func() [unicode.MaxLatin1 + 1]rune {
	folds := latin1Folds
	folds[tabFill], folds[tabEnd] = ' ', ' '
	return folds
}()

// hasTab reports whether any of chars is in a tab. If the last is not, any tab
// among them has its end there too, so one search is enough.
func hasTab(chars []byte) bool {
	return len(chars) > 0 && isTabMarker(chars[len(chars)-1]) || bytes.IndexByte(chars, tabEnd) >= 0
}

// firstWord returns the first run of chars that are not spaces, and its offset.
func firstWord(chars []byte) (word []byte, at int) {
	for at < len(chars) && chars[at] == ' ' {
		at++
	}
	word = chars[at:]
	if end := bytes.IndexByte(word, ' '); end >= 0 {
		word = word[:end]
	}
	return word, at
}

// searchTabbed is the exact search of SearchStr for text with tabs in it. word
// is the first word of want, at offset at. No tab can be in that, so it is
// searched for by its bytes, and only what is around it is compared a character
// at a time.
func searchTabbed(want, word []byte, at int, within []byte, backwards bool) (foundLoc int, found bool) {
	// The offsets of word in the first and last places that want can be.
	low, high := at, len(within)-len(want)+at
	for low <= high {
		places := within[low : high+len(word)]
		var i int
		if backwards {
			i = bytes.LastIndex(places, word)
		} else {
			i = bytes.Index(places, word)
		}
		if i < 0 {
			break
		}
		if start := low + i - at; matchesText(want, within[start:]) {
			return start, true
		}
		if backwards {
			high = low + i - 1
		} else {
			low += i + 1
		}
	}
	return 0, false
}

// matchesText reports whether text starts with want, taking tabs as spaces.
func matchesText(want, text []byte) bool {
	for i, c := range want {
		if withoutMarker(text[i]) != c {
			return false
		}
	}
	return true
}

// SearchStr looks for the len1 characters of target starting at st1 among
// the len2 characters of str starting at st2, and returns the 0-based offset
// of the match from st2. It finds the first match, or the last if backwards
// is true. If exactcase is false, the target must already be folded with
// FoldCase, and the text is folded as it is compared. The target must hold no
// tabs, which ExpandTabs ensures; those in str are searched as spaces.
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
	if len1 == 0 {
		if backwards {
			return len2, true
		}
		return 0, true
	}
	if len1 > len2 {
		return 0, false
	}
	if exactcase && !target.isWide() && !str.isWide() {
		want := target.narrow()[st1-1 : st1-1+len1]
		within := str.narrow()[st2-1 : st2-1+len2]
		// The bytes of a tab differ from the spaces it stands for, which
		// matters only to a target with spaces in it.
		if !hasTab(within) || bytes.IndexByte(want, ' ') < 0 {
			var i int
			if backwards {
				i = bytes.LastIndex(within, want)
			} else {
				i = bytes.Index(within, want)
			}
			return max(i, 0), i >= 0
		}
		if word, at := firstWord(want); len(word) > 0 {
			return searchTabbed(want, word, at, within, backwards)
		}
	}

	textAt := func(offset int) rune {
		if exactcase {
			return str.Get(st2 + offset)
		}
		return foldText(str.raw(st2 - minIndex + offset))
	}
	first := target.Get(st1)
	matchesAt := func(offset int) bool {
		if textAt(offset) != first {
			return false
		}
		for i := 1; i < len1; i++ {
			if textAt(offset+i) != target.Get(st1+i) {
				return false
			}
		}
		return true
	}
	last := len2 - len1
	if backwards {
		for offset := last; offset >= 0; offset-- {
			if matchesAt(offset) {
				return offset, true
			}
		}
	} else {
		for offset := 0; offset <= last; offset++ {
			if matchesAt(offset) {
				return offset, true
			}
		}
	}
	return 0, false
}
