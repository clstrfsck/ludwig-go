package files

import (
	"bufio"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/stretchr/testify/assert"

	"ludwig-go/internal/text"
)

// TestReadingDoesNotDependOnWhatIsBuffered reads each content whole, and as it
// would arrive a byte at a time.
func TestReadingDoesNotDependOnWhatIsBuffered(t *testing.T) {
	type result struct {
		lines       []string
		tabIndented bool
		splitLines  int
		encoding    Encoding
	}
	read := func(reader io.Reader) result {
		fyle := &File{Reader: bufio.NewReader(reader)}
		var got result
		for {
			str, used, ok := Read(fyle)
			if !ok {
				break
			}
			got.lines = append(got.lines, string(str.Runes(1, used)))
		}
		got.tabIndented, got.splitLines, got.encoding = fyle.TabIndented, fyle.SplitLines, fyle.Encoding
		return got
	}
	full := strings.Repeat("x", text.MaxStrLen)
	for name, content := range map[string]string{
		"plain":               "one\n\n  two  \nthree",
		"tabs":                "a\tb\n\tc\n  \td\n",
		"space then tab":      " a\t\n",
		"line breaks":         "a\r\nb\rc\n",
		"control characters":  "a\x01b\x7fc\x00d\ve\n\f\n",
		"UTF-8":               "abc é def\n中 x\n",
		"Latin-1":             "abc \xe9 def\n",
		"undecodable":         "é \xff x\n",
		"a full line":         full + "\nnext\n",
		"a full line, no end": full,
		"too long":            full + "yz\nnext\n",
		"too long, with tabs": full[:text.MaxStrLen-3] + "\tyz\n",
		"much too long":       full + full + full + "z\n",
	} {
		t.Run(name, func(t *testing.T) {
			whole := read(strings.NewReader(content))
			assert.Equal(t, read(iotest.OneByteReader(strings.NewReader(content))), whole)
			assert.NotEmpty(t, whole.lines)
		})
	}
}
