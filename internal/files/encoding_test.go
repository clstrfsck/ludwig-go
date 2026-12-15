package files

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/text"
)

// readAll reads every line of content through Read, returning each line's
// characters and the file it read them with.
func readAll(t *testing.T, content string) ([][]rune, *File) {
	t.Helper()
	fyle := newReadFyle(t, content)
	var lines [][]rune
	for {
		buf := text.NewBlankStr(text.MaxStrLen)
		n, ok := Read(fyle, buf)
		if !ok {
			break
		}
		lines = append(lines, buf.Runes(1, n))
		if fyle.EOF {
			break
		}
	}
	return lines, fyle
}

// newWriteFyle creates an output File backed by a temporary file, in a
// directory of its own as an output's -lw file would be, replacing source.
func newWriteFyle(t *testing.T, source *File) *File {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "filesys-write-test-*")
	require.NoError(t, err)
	fyle := &File{OsFile: f, OutputFlag: true, Source: source, Filename: "out.txt", Tnm: f.Name()}
	t.Cleanup(func() { fyle.OsFile.Close() })
	return fyle
}

func written(t *testing.T, fyle *File) string {
	t.Helper()
	require.NoError(t, fyle.Flush())
	data, err := os.ReadFile(fyle.Tnm)
	require.NoError(t, err)
	return string(data)
}

func captureMessages(t *testing.T) *[]string {
	t.Helper()
	var messages []string
	old := ShowMessage
	ShowMessage = func(m string) { messages = append(messages, m) }
	t.Cleanup(func() { ShowMessage = old })
	return &messages
}

func TestReadDecidesEncoding(t *testing.T) {
	useTabWidth(t, 8)
	tests := []struct {
		name     string
		content  string
		encoding Encoding
		lines    []string
	}{
		{"ASCII", "abc\ndef\n", EncodingUndecided, []string{"abc", "def"}},
		{"UTF8", "abc\ncafé жук\n", EncodingUTF8, []string{"abc", "café жук"}},
		{"Latin1", "abc\ncaf\xe9 \xff\n", EncodingLatin1, []string{"abc", "café ÿ"}},
		{"Latin1LooksLikeUTF8First", "\xc3\xa9\ncaf\xe9\n", EncodingUTF8,
			[]string{"é", "caf" + string(rune(0xDCE9))}},
		{"UTF8WithAStrayByte", "жук\n\xff!\n", EncodingUTF8, []string{"жук", string(rune(0xDCFF)) + "!"}},
		{"ControlCharactersKept", "a\x00b\x1bc\x7f\n", EncodingUndecided, []string{"a\x00b\x1bc\x7f"}},
		{"InvisibleCharactersKept", "a\u200bb\u00a0c\n", EncodingUTF8, []string{"a\u200bb\u00a0c"}},
		{"LatinOneC1Kept", "a\x85b\n", EncodingLatin1, []string{"a\u0085b"}},
		{"VerticalTabAndFormFeedStillEndLines", "a\vb\fc\n", EncodingUndecided, []string{"a", "b", "c"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lines, fyle := readAll(t, tt.content)
			got := make([]string, len(lines))
			for i, l := range lines {
				got[i] = string(l)
			}
			assert.Equal(t, tt.lines, got)
			assert.Equal(t, tt.encoding, fyle.Encoding)
		})
	}
}

func TestReadThenWriteGivesBackTheSameBytes(t *testing.T) {
	useTabWidth(t, 8)
	for name, content := range map[string]string{
		"ASCII":                    "abc\ndef\n",
		"UTF8":                     "café\nжук €\n🙂\n",
		"Latin1":                   "caf\xe9\n\xa3\xff\x85\n",
		"Latin1LooksLikeUTF8First": "\xc3\xa9\ncaf\xe9\n",
		"UTF8WithStrayBytes":       "жук\n\xff\xfe!\n\xe2\x82\n",
		"ControlCharacters":        "a\x00b\x01c\x1bd\x7f\n",
		"InvisibleCharacters":      "a\u200bb\u00a0c\ufeffd\n",
		"ReplacementCharacter":     "a\ufffdb\n",
	} {
		t.Run(name, func(t *testing.T) {
			lines, in := readAll(t, content)
			out := newWriteFyle(t, in)
			for _, l := range lines {
				str := text.NewBlankStr(max(len(l), 1))
				for i, r := range l {
					str.Set(i+1, r)
				}
				require.True(t, Write(out, str, len(l)))
			}
			assert.Equal(t, content, written(t, out))
		})
	}
}

func TestLatinOneOutputSwitchesToUTF8(t *testing.T) {
	useTabWidth(t, 8)
	_, in := readAll(t, "caf\xe9\n")
	require.Equal(t, EncodingLatin1, in.Encoding)
	out := newWriteFyle(t, in)
	messages := captureMessages(t)
	write := func(s string) {
		t.Helper()
		line := text.NewStrFrom(s)
		require.True(t, Write(out, line, line.Len()))
	}

	write("café £5")
	assert.Equal(t, "caf\xe9 \xa35\n", written(t, out), "Latin-1 text is written as Latin-1")
	assert.Empty(t, *messages)

	write("5€")
	assert.Equal(t, "café £5\n5€\n", written(t, out), "what was written is converted, and the new line follows")
	assert.Equal(t, EncodingUTF8, out.Encoding)
	require.Len(t, *messages, 1)
	assert.Contains(t, (*messages)[0], "UTF-8")
	assert.Contains(t, (*messages)[0], "U+20AC")

	write("ü")
	assert.Equal(t, "café £5\n5€\nü\n", written(t, out))
	assert.Len(t, *messages, 1, "the switch is reported once")
}

func TestFailedSwitchLeavesTheOutputAsItWas(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("permissions do not stop root writing the directory")
	}
	useTabWidth(t, 8)
	_, in := readAll(t, "caf\xe9\n")
	out := newWriteFyle(t, in)
	messages := captureMessages(t)
	write := func(s string) bool {
		t.Helper()
		line := text.NewStrFrom(s)
		return Write(out, line, line.Len())
	}
	require.True(t, write("café"))

	dir := filepath.Dir(out.Tnm)
	require.NoError(t, os.Chmod(dir, 0o500))
	t.Cleanup(func() { os.Chmod(dir, 0o700) })
	assert.False(t, write("5€"), "with nowhere to put the conversion, the switch fails")
	assert.Equal(t, "caf\xe9\n", written(t, out), "the output should be untouched")
	assert.Equal(t, EncodingLatin1, out.writeEncoding())
	require.NotEmpty(t, *messages)
	assert.Contains(t, (*messages)[len(*messages)-1], "Cannot convert")

	require.NoError(t, os.Chmod(dir, 0o700))
	assert.True(t, write("5€"))
	assert.Equal(t, "café\n5€\n", written(t, out), "the retry should follow the earlier line, once")
}

func TestOutputEncodingIsSettledByItsFirstAccentedLine(t *testing.T) {
	// An input file is decided by its first accented byte, which a large
	// file may not have reached when the output is written. The output must
	// not change encoding part way when it does.
	useTabWidth(t, 8)
	in := &File{}
	out := newWriteFyle(t, in)
	write := func(s string) {
		t.Helper()
		line := text.NewStrFrom(s)
		require.True(t, Write(out, line, line.Len()))
	}

	write("plain")
	assert.Equal(t, EncodingUndecided, out.Encoding, "ASCII settles nothing")
	write("é")
	assert.Equal(t, EncodingUTF8, out.Encoding)

	in.Encoding = EncodingLatin1
	write("ü")
	assert.Equal(t, "plain\né\nü\n", written(t, out))
}

func TestWriteEncodingOfAnOutputFile(t *testing.T) {
	_, latin := readAll(t, "caf\xe9\n")
	_, utf := readAll(t, "café\n")
	_, ascii := readAll(t, "cafe\n")

	assert.Equal(t, EncodingLatin1, newWriteFyle(t, latin).writeEncoding(), "an edited Latin-1 file stays Latin-1")
	assert.Equal(t, EncodingUTF8, newWriteFyle(t, utf).writeEncoding())
	assert.Equal(t, EncodingUTF8, newWriteFyle(t, ascii).writeEncoding(), "new text in an ASCII file is written as UTF-8")
	assert.Equal(t, EncodingUTF8, newWriteFyle(t, nil).writeEncoding())

	forced := newWriteFyle(t, latin)
	forced.Encoding = EncodingUTF8
	assert.Equal(t, EncodingUTF8, forced.writeEncoding(), "-U overrides the input's encoding")
	euro := text.NewStrFrom("é€")
	assert.True(t, Write(forced, euro, euro.Len()))
	assert.Equal(t, "é€\n", written(t, forced))
}

func TestParseUTF8Option(t *testing.T) {
	dir := t.TempDir()
	name := dir + "/f.txt"
	require.NoError(t, os.WriteFile(name, []byte("caf\xe9\n"), 0o644))
	captureMessages(t)

	t.Run("OnAnEdit", func(t *testing.T) {
		var in, out File
		out.OutputFlag = true
		fileData := FileDefaults{Space: 1000, TabWidth: 8}
		require.True(t, Parse([]string{"-U", name}, ParseEdit, &fileData, &in, &out))
		t.Cleanup(func() { in.OsFile.Close(); out.OsFile.Close(); os.Remove(out.Tnm) })
		assert.Equal(t, EncodingUTF8, out.Encoding)
		assert.Same(t, &in, out.Source)
	})

	t.Run("NotOnAnInputFile", func(t *testing.T) {
		var in File
		fileData := FileDefaults{Space: 1000, TabWidth: 8}
		assert.False(t, Parse([]string{"-U", name}, ParseInput, &fileData, &in, nil))
	})
}

func TestSaveAfterASwitch(t *testing.T) {
	// File save as the editor does it: lines paged out earlier, then the
	// frame, whose € makes the output switch, then Save copies the unread
	// tail and must leave the input at the start of that tail.
	useTabWidth(t, 8)
	captureMessages(t)
	name := filepath.Join(t.TempDir(), "f.txt")
	require.NoError(t, os.WriteFile(name, []byte("caf\xe9\npaged\nframe\nt\xfcil\nend\n"), 0o644))

	in := &File{Filename: name}
	require.NoError(t, createOpen(in, nil, true))
	out := &File{Filename: name, OutputFlag: true}
	require.NoError(t, createOpen(out, in, true))
	t.Cleanup(func() { in.OsFile.Close(); out.OsFile.Close(); os.Remove(out.Tnm) })
	buf := text.NewBlankStr(text.MaxStrLen)
	readLine := func() string {
		t.Helper()
		n, ok := Read(in, buf)
		require.True(t, ok)
		return buf.Slice(1, n)
	}

	for range 2 {
		line := text.NewStrFrom(readLine())
		require.True(t, Write(out, line, line.Len()))
	}
	require.Equal(t, EncodingLatin1, out.writeEncoding(), "the paged lines are written as Latin-1")
	frame := text.NewStrFrom("€" + readLine())
	require.NoError(t, PrepareFor(out, frame, frame.Len()))
	require.True(t, Write(out, frame, frame.Len()))

	require.True(t, Save(in, out, 2))

	saved, err := os.ReadFile(name)
	require.NoError(t, err)
	assert.Equal(t, "café\npaged\n€frame\ntüil\nend\n", string(saved))
	assert.Equal(t, "tüil", readLine(), "reading should carry on at the unread tail")
	assert.Equal(t, "café\npaged\n", written(t, out), "the new output starts with the paged lines")
}

func TestSaveReadsBackInTheEncodingWritten(t *testing.T) {
	useTabWidth(t, 8)
	captureMessages(t)
	dir := t.TempDir()
	name := dir + "/f.txt"
	require.NoError(t, os.WriteFile(name, []byte("caf\xe9\nnext\n"), 0o644))

	in := &File{Filename: name}
	require.NoError(t, createOpen(in, nil, true))
	out := &File{Filename: name, OutputFlag: true, Encoding: EncodingUTF8}
	require.NoError(t, createOpen(out, in, true))
	t.Cleanup(func() { out.OsFile.Close(); os.Remove(out.Tnm) })

	buf := text.NewBlankStr(text.MaxStrLen)
	n, ok := Read(in, buf)
	require.True(t, ok)
	require.Equal(t, EncodingLatin1, in.Encoding)
	require.True(t, Write(out, buf, n))

	require.True(t, Save(in, out, 1))

	data, err := os.ReadFile(name)
	require.NoError(t, err)
	assert.Equal(t, "café\nnext\n", string(data), "-U should have written the file as UTF-8")
	assert.Equal(t, EncodingUTF8, in.Encoding, "the saved file should be read back as UTF-8")
	reread := text.NewBlankStr(text.MaxStrLen)
	n, ok = Read(in, reread)
	require.True(t, ok)
	assert.Equal(t, "next", reread.Slice(1, n), "reading should carry on after the lines copied")
	assert.Equal(t, "café", strings.TrimSpace(written(t, out)), "the copied line should be written as UTF-8 again")
}
