// How a file's bytes map to characters.

package files

import (
	"fmt"
	"unicode/utf8"

	"ludwig-go/internal/text"
)

// Encoding is how a file's bytes map to characters.
//
// An input file starts Undecided and is decided by the first byte above
// ASCII that is read from it: UTF-8 if that byte begins a valid UTF-8
// sequence, Latin-1 otherwise. Deciding as the file is read, rather than by
// reading it all first, keeps opening a large file as cheap as reading its
// first page; every line read before the decision was ASCII, which both
// encodings read the same way.
//
// Once a file is UTF-8, a byte that is not part of valid UTF-8 is kept as an
// escape character (see escapeByte) and written back as the same byte, so a
// file that is mostly UTF-8, or a Latin-1 file whose first accented bytes
// happen to look like UTF-8, still comes back unchanged.
type Encoding int

// The encodings.
const (
	EncodingUndecided Encoding = iota
	EncodingUTF8
	EncodingLatin1
)

// escapeBase is the start of the range of characters that stand for bytes
// that are not valid UTF-8. Decoding UTF-8 never gives a lone surrogate, so
// U+DC80 to U+DCFF can carry the bytes 0x80 to 0xFF without being mistaken
// for text.
const escapeBase = 0xDC00

func escapeByte(b byte) rune {
	return escapeBase + rune(b)
}

// escapedByte returns the byte that r stands for, if r is an escape
// character.
func escapedByte(r rune) (byte, bool) {
	if r >= escapeBase+0x80 && r <= escapeBase+0xFF {
		return byte(r - escapeBase), true
	}
	return 0, false
}

// IsEscapedByte reports whether r stands for a byte read from a UTF-8 file
// that was not part of valid UTF-8.
func IsEscapedByte(r rune) bool {
	_, ok := escapedByte(r)
	return ok
}

// readChar returns the next character of fyle, deciding fyle's encoding if
// this is its first byte above ASCII.
func readChar(fyle *File) (rune, error) {
	if fyle.Encoding == EncodingLatin1 {
		b, err := fyle.Reader.ReadByte()
		return rune(b), err
	}
	r, size, err := fyle.Reader.ReadRune()
	if err != nil || r < utf8.RuneSelf {
		return r, err
	}
	if r == utf8.RuneError && size == 1 {
		// ReadRune consumed the one invalid byte; read it again as a byte.
		_ = fyle.Reader.UnreadRune()
		b, _ := fyle.Reader.ReadByte()
		if fyle.Encoding == EncodingUndecided {
			fyle.Encoding = EncodingLatin1
			return rune(b), nil
		}
		return escapeByte(b), nil
	}
	if fyle.Encoding == EncodingUndecided {
		fyle.Encoding = EncodingUTF8
	}
	return r, nil
}

// writeEncoding returns the encoding fyle is written in: its own, if one was
// chosen for it, otherwise that of the input file it replaces, so an edited
// file keeps its encoding. A file with neither is written as UTF-8.
func (fyle *File) writeEncoding() Encoding {
	if fyle.Encoding != EncodingUndecided {
		return fyle.Encoding
	}
	if fyle.Source != nil && fyle.Source.Encoding == EncodingLatin1 {
		return EncodingLatin1
	}
	return EncodingUTF8
}

// appendEncoded appends chars to dst in enc. If enc cannot represent one of
// them, it returns that character and false.
func appendEncoded(dst []byte, chars []rune, enc Encoding) ([]byte, rune, bool) {
	for _, r := range chars {
		if b, ok := escapedByte(r); ok {
			dst = append(dst, b)
			continue
		}
		if enc == EncodingLatin1 {
			if r > 0xFF {
				return dst, r, false
			}
			dst = append(dst, byte(r))
			continue
		}
		dst = utf8.AppendRune(dst, r)
	}
	return dst, 0, true
}

// UnencodableColumn returns the column of the first of the first used
// characters of str that fyle cannot be written with, or 0 if it can be
// written with all of them.
func UnencodableColumn(fyle *File, str *text.Str, used int) int {
	if fyle.writeEncoding() != EncodingLatin1 {
		return 0
	}
	for col := 1; col <= used; col++ {
		if r := str.Get(col); r > 0xFF && !IsEscapedByte(r) {
			return col
		}
	}
	return 0
}

// CheckEncodable returns an error naming the first of the first used
// characters of str that fyle cannot be written with, if there is one.
func CheckEncodable(fyle *File, str *text.Str, used int) error {
	if col := UnencodableColumn(fyle, str, used); col > 0 {
		return unencodableError(fyle, str.Get(col))
	}
	return nil
}

func unencodableError(fyle *File, r rune) error {
	return fmt.Errorf("Character %c (U+%04X) cannot be written in Latin-1 to (%s); reopen the output with -U for UTF-8",
		r, r, fyle.Filename)
}
