// How a file's bytes map to characters.

package files

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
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

// appendEncoded appends str's characters in columns from through to
// (1-based) to dst in enc, with tabs as tabs if keepTabs, and as spaces if not.
// If enc cannot represent a character, it returns that and false.
func appendEncoded(dst []byte, str *text.Str, from, to int, enc Encoding, keepTabs bool) ([]byte, rune, bool) {
	if keepTabs {
		for start, width := range str.Tabs(from, to) {
			var bad rune
			var ok bool
			if dst, bad, ok = appendChars(dst, str, from, start-1, enc); !ok {
				return dst, bad, false
			}
			dst = append(dst, '\t')
			from = start + width
		}
	}
	return appendChars(dst, str, from, to, enc)
}

// appendChars is appendEncoded with every tab written as spaces.
func appendChars(dst []byte, str *text.Str, from, to int, enc Encoding) ([]byte, rune, bool) {
	if appended, ok := str.AppendASCII(dst, from, to); ok {
		return appended, 0, true
	}
	for col := from; col <= to; col++ {
		r := str.Get(col)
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

// encode appends str's characters in columns from through to (1-based) to
// dst in fyle's encoding. The first time it is given a character above
// ASCII, it settles the encoding for the rest of the file: later lines must
// match it even if the input file it replaces is only decided afterwards. If
// an output that is Latin-1 is given a character Latin-1 cannot hold, the
// file is switched to UTF-8 first.
func encode(fyle *File, dst []byte, str *text.Str, from, to int) ([]byte, error) {
	enc := fyle.writeEncoding()
	start := len(dst)
	keepTabs := fyle.Entab != EntabNever
	encoded, bad, ok := appendEncoded(dst, str, from, to, enc, keepTabs)
	if fyle.Encoding == EncodingUndecided && !isASCII(encoded[start:]) {
		fyle.Encoding = enc
	}
	if ok {
		return encoded, nil
	}
	if err := switchToUTF8(fyle, bad); err != nil {
		return nil, err
	}
	encoded, _, _ = appendEncoded(encoded[:start], str, from, to, EncodingUTF8, keepTabs)
	return encoded, nil
}

// PrepareFor switches fyle to UTF-8 if it is Latin-1 and the first used
// characters of str include one that Latin-1 cannot hold. Checking a batch
// of lines this way before writing any of them means a switch that fails
// leaves the whole batch unwritten, so it can be written again.
func PrepareFor(fyle *File, str *text.Str, used int) error {
	if r := fyle.cannotHold(str, used); r != 0 {
		return switchToUTF8(fyle, r)
	}
	return nil
}

// cannotHold returns the first of the used characters of str that the encoding
// fyle is written in has no form for, or 0.
func (fyle *File) cannotHold(str *text.Str, used int) rune {
	if fyle.writeEncoding() != EncodingLatin1 {
		return 0
	}
	for col := 1; col <= used; col++ {
		if r := str.Get(col); r > 0xFF && !IsEscapedByte(r) {
			return r
		}
	}
	return 0
}

// SwitchMessage describes fyle's switch to UTF-8, for showing again when
// the messages shown while it was written are cleared.
func SwitchMessage(fyle *File) string {
	r := fyle.SwitchedFor
	return fmt.Sprintf("Writing (%s) as UTF-8: Latin-1 cannot hold %c (U+%04X).", DisplayPath(fyle.Filename), r, r)
}

func isASCII(b []byte) bool {
	for _, c := range b {
		if c >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// switchToUTF8 converts what has been written to fyle so far from Latin-1
// to UTF-8, makes fyle write UTF-8 from then on, and reports the switch,
// which r caused. Every Latin-1 character has a UTF-8 form, so nothing is
// lost.
//
// The conversion is written beside the output and renamed over it, and the
// output is read without moving its offset, so if anything fails the output
// is left exactly as it was, ready for the next write.
func switchToUTF8(fyle *File, r rune) error {
	if err := convertToUTF8(fyle); err != nil {
		return fmt.Errorf("Cannot convert (%s) to UTF-8: %w", fyle.Filename, err)
	}
	fyle.SwitchedFor = r
	showMessage(SwitchMessage(fyle))
	return nil
}

func convertToUTF8(fyle *File) error {
	written, err := fyle.writtenSoFar()
	if err != nil {
		return err
	}
	converted, err := replaceOutput(fyle, func(writer *bufio.Writer) error {
		reader := bufio.NewReader(written)
		for {
			b, err := reader.ReadByte()
			if err == io.EOF {
				return nil
			}
			if err != nil {
				return err
			}
			if _, err := writer.WriteRune(rune(b)); err != nil {
				return err
			}
		}
	})
	if err != nil {
		return err
	}
	fyle.OsFile = converted
	fyle.writer = nil
	fyle.Encoding = EncodingUTF8
	return nil
}

// offsetOf returns where the character after the first n is in output file
// fyle, which is in UTF-8.
func (fyle *File) offsetOf(n int64) (int64, error) {
	written, err := fyle.writtenSoFar()
	if err != nil {
		return 0, err
	}
	reader := bufio.NewReader(written)
	offset := int64(0)
	for range n {
		_, size, err := reader.ReadRune()
		if err != nil {
			return 0, err
		}
		offset += int64(size)
	}
	return offset, nil
}

// writtenSoFar returns a reader of what has been written to output file fyle,
// but for the line breaks still held, which leaves its offset alone.
func (fyle *File) writtenSoFar() (io.Reader, error) {
	if err := fyle.Flush(); err != nil {
		return nil, err
	}
	info, err := fyle.OsFile.Stat()
	if err != nil {
		return nil, err
	}
	return io.NewSectionReader(fyle.OsFile, 0, info.Size()), nil
}

// replaceOutput puts a file holding what write writes in place of the temporary
// file of output file fyle, and returns it. If it cannot, fyle is as it was.
func replaceOutput(fyle *File, write func(*bufio.Writer) error) (replaced *os.File, err error) {
	replaced, err = os.CreateTemp(filepath.Dir(fyle.Tnm), filepath.Base(fyle.Tnm)+"-*")
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			replaced.Close()
			os.Remove(replaced.Name())
		}
	}()

	writer := bufio.NewWriter(replaced)
	if err = write(writer); err != nil {
		return nil, err
	}
	if err = writer.Flush(); err != nil {
		return nil, err
	}
	if err = replaced.Sync(); err != nil {
		return nil, err
	}
	if err = os.Rename(replaced.Name(), fyle.Tnm); err != nil {
		return nil, err
	}
	_ = fyle.OsFile.Close()
	return replaced, nil
}
