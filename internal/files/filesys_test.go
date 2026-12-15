package files

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/text"
)

// newReadFyle creates a File backed by a temp file containing content.
func newReadFyle(t *testing.T, content string) *File {
	t.Helper()
	f, err := os.CreateTemp("", "filesys-read-test-*")
	require.NoError(t, err)
	t.Cleanup(func() {
		f.Close()
		os.Remove(f.Name())
	})
	_, err = f.WriteString(content)
	require.NoError(t, err)
	_, err = f.Seek(0, 0)
	require.NoError(t, err)
	return &File{OsFile: f, Reader: bufio.NewReader(f)}
}

// readLine reads one line via FilesysRead into a fresh MaxStrLen buffer.
func readLine(fyle *File) (string, int, bool) {
	buf := text.NewBlankStr(text.MaxStrLen)
	outlen, ok := Read(fyle, buf)
	return buf.Slice(1, outlen), outlen, ok
}

// newTestStr creates a Str of size MaxStrLen with the given
// content at the start and spaces filling the rest, matching how line
// buffers are allocated in the editor.
func newTestStr(content string) *text.Str {
	return text.NewStrFrom(content)
}

func TestFilesysRead(t *testing.T) {
	useTabWidth(t, 8)
	t.Run("empty file returns false and sets Eof", func(t *testing.T) {
		fyle := newReadFyle(t, "")
		buf := text.NewBlankStr(text.MaxStrLen)
		outlen, ok := Read(fyle, buf)
		assert.False(t, ok)
		assert.True(t, fyle.EOF)
		assert.Equal(t, 0, outlen)
	})

	t.Run("single line no newline returns content and sets Eof", func(t *testing.T) {
		fyle := newReadFyle(t, "hello")
		line, outlen, ok := readLine(fyle)
		assert.True(t, ok)
		assert.Equal(t, "hello", line)
		assert.Equal(t, 5, outlen)
		assert.True(t, fyle.EOF)
		// next read returns false
		_, _, ok2 := readLine(fyle)
		assert.False(t, ok2)
	})

	t.Run("single line with newline", func(t *testing.T) {
		fyle := newReadFyle(t, "hello\n")
		line, outlen, ok := readLine(fyle)
		assert.True(t, ok)
		assert.Equal(t, "hello", line)
		assert.Equal(t, 5, outlen)
	})

	t.Run("multiple lines", func(t *testing.T) {
		fyle := newReadFyle(t, "foo\nbar\nbaz\n")
		lines := []string{"foo", "bar", "baz"}
		for i, want := range lines {
			line, _, ok := readLine(fyle)
			assert.True(t, ok, "line %d should succeed", i+1)
			assert.Equal(t, want, line, "line %d content", i+1)
		}
		_, _, ok := readLine(fyle)
		assert.False(t, ok, "should be EOF after last line")
		assert.Equal(t, 3, fyle.LCounter)
	})

	t.Run("LCounter increments per line", func(t *testing.T) {
		fyle := newReadFyle(t, "a\nb\n")
		readLine(fyle)
		assert.Equal(t, 1, fyle.LCounter)
		readLine(fyle)
		assert.Equal(t, 2, fyle.LCounter)
	})

	t.Run("tab expansion to 8-column boundary", func(t *testing.T) {
		// \t at position 0 → 8 spaces; \t at position 3 → 5 spaces
		fyle := newReadFyle(t, "\tabc\tX\n")
		line, outlen, ok := readLine(fyle)
		assert.True(t, ok)
		// col 0: tab → 8 spaces; "abc" at cols 8-10; tab at col 11 → 5 spaces to col 16; "X"
		assert.Equal(t, strings.Repeat(" ", 8)+"abc"+strings.Repeat(" ", 5)+"X", line)
		assert.Equal(t, 17, outlen)
	})

	t.Run("carriage return terminates line", func(t *testing.T) {
		fyle := newReadFyle(t, "hi\rworld\n")
		line, outlen, ok := readLine(fyle)
		assert.True(t, ok)
		assert.Equal(t, "hi", line)
		assert.Equal(t, 2, outlen)
	})

	t.Run("control characters other than tab and line breaks are kept", func(t *testing.T) {
		fyle := newReadFyle(t, "a\x01b\x07c\n")
		line, outlen, ok := readLine(fyle)
		assert.True(t, ok)
		assert.Equal(t, "a\x01b\x07c", line)
		assert.Equal(t, 5, outlen)
	})

	t.Run("unicode characters are read correctly", func(t *testing.T) {
		fyle := newReadFyle(t, "héllo wörld\n")
		line, outlen, ok := readLine(fyle)
		assert.True(t, ok)
		assert.Equal(t, "héllo wörld", line)
		assert.Equal(t, 11, outlen, "the length should count characters, not bytes")
	})

	t.Run("line limit counts characters", func(t *testing.T) {
		long := strings.Repeat("ж", text.MaxStrLen+1)
		fyle := newReadFyle(t, long+"\n")
		line, outlen, ok := readLine(fyle)
		assert.True(t, ok)
		assert.Equal(t, text.MaxStrLen, outlen)
		assert.Equal(t, strings.Repeat("ж", text.MaxStrLen), line)
	})

	t.Run("line truncated at MaxStrLen", func(t *testing.T) {
		long := strings.Repeat("x", text.MaxStrLen+10)
		fyle := newReadFyle(t, long+"\n")
		line, outlen, ok := readLine(fyle)
		assert.True(t, ok)
		assert.Equal(t, text.MaxStrLen, outlen)
		assert.Equal(t, strings.Repeat("x", text.MaxStrLen), line)
	})
}

func TestFilesysWriteEntab(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		bufsiz   int
		entab    Entab
		expected string
	}{
		{
			name:     "no entab passthrough",
			input:    "        hello",
			bufsiz:   13,
			entab:    EntabNever,
			expected: "        hello\n",
		},
		{
			name:     "entab replaces 8 leading spaces with tab",
			input:    "        hello",
			bufsiz:   13,
			entab:    EntabAlways,
			expected: "\thello\n",
		},
		{
			name:     "entab replaces 16 leading spaces with two tabs",
			input:    "                hello",
			bufsiz:   21,
			entab:    EntabAlways,
			expected: "\t\thello\n",
		},
		{
			name:     "entab with 7 leading spaces does nothing",
			input:    "       hello",
			bufsiz:   12,
			entab:    EntabAlways,
			expected: "       hello\n",
		},
		{
			name:     "entab with no leading spaces does nothing",
			input:    "hello",
			bufsiz:   5,
			entab:    EntabAlways,
			expected: "hello\n",
		},
		{
			name:     "non-ASCII text is written as UTF-8",
			input:    "héllo €",
			bufsiz:   7,
			entab:    EntabNever,
			expected: "héllo €\n",
		},
		{
			name:     "entab before non-ASCII text",
			input:    "        жук",
			bufsiz:   11,
			entab:    EntabAlways,
			expected: "\tжук\n",
		},
	}

	useTabWidth(t, 8)

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f, err := os.CreateTemp("", "filesys-test-*")
			require.NoError(t, err)
			defer os.Remove(f.Name())
			defer f.Close()

			fyle := &File{
				OsFile: f,
				Entab:  tc.entab,
			}
			buf := newTestStr(tc.input)
			ok := Write(fyle, buf, tc.bufsiz)
			assert.True(t, ok, "FilesysWrite should succeed")
			require.NoError(t, fyle.Flush())

			_, err = f.Seek(0, 0)
			require.NoError(t, err)
			data, err := io.ReadAll(f)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, string(data))
		})
	}
}

// useTabWidth sets the tab width the file layer uses for the duration of
// the test.
func useTabWidth(t *testing.T, width int) {
	t.Helper()
	old := TabWidth
	TabWidth = func() int { return width }
	t.Cleanup(func() { TabWidth = old })
}

func TestCloseWritesOutBufferedLines(t *testing.T) {
	out := newWriteFyle(t, nil)
	out.Filename = filepath.Join(filepath.Dir(out.Tnm), "closed.txt")
	out.Mode = 0o644
	for _, s := range []string{"one", "two"} {
		line := text.NewStrFrom(s)
		require.True(t, Write(out, line, line.Len()))
	}

	require.NoError(t, Close(out, 0, false))

	data, err := os.ReadFile(out.Filename)
	require.NoError(t, err)
	assert.Equal(t, "one\ntwo\n", string(data))
}

func TestCloseReportsALineItCouldNotWrite(t *testing.T) {
	dir := t.TempDir()
	tnm := filepath.Join(dir, "out-lw")
	require.NoError(t, os.WriteFile(tnm, nil, 0o600))
	readOnly, err := os.Open(tnm)
	require.NoError(t, err)
	t.Cleanup(func() { readOnly.Close() })
	out := &File{OsFile: readOnly, OutputFlag: true, Filename: filepath.Join(dir, "out"), Tnm: tnm}
	line := text.NewStrFrom("lost")
	require.True(t, Write(out, line, line.Len()), "the line is only buffered")

	err = Close(out, 0, false)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "Error writing")
	assert.NoFileExists(t, out.Filename, "an incomplete output must not replace the file")
}

func TestFailedSaveLeavesTheOriginal(t *testing.T) {
	dir := t.TempDir()
	original := filepath.Join(dir, "f.txt")
	require.NoError(t, os.WriteFile(original, []byte("keep me\n"), 0o644))
	tnm := filepath.Join(dir, "f.txt-lw")
	require.NoError(t, os.WriteFile(tnm, nil, 0o600))
	readOnly, err := os.Open(tnm)
	require.NoError(t, err)
	t.Cleanup(func() { readOnly.Close() })
	out := &File{OsFile: readOnly, OutputFlag: true, Filename: original, Tnm: tnm, Mode: 0o644}
	line := text.NewStrFrom("edited")
	require.True(t, Write(out, line, line.Len()), "the line is only buffered")

	assert.False(t, Save(nil, out, 1), "the buffered line cannot be written")

	assert.Error(t, Close(out, 0, false), "an output missing lines must not be closed over the original")
	data, err := os.ReadFile(original)
	require.NoError(t, err)
	assert.Equal(t, "keep me\n", string(data))
}

func TestReadSplitsLinesTooLongForTheEditor(t *testing.T) {
	useTabWidth(t, 8)
	full := strings.Repeat("x", text.MaxStrLen)
	tabs := strings.Repeat("\t", text.MaxStrLen/8)
	fyle := newReadFyle(t, full+"\nshort\n"+tabs+"\n"+full+"yz\n"+full+"!\n"+full)

	var got []string
	for {
		line, _, ok := readLine(fyle)
		if !ok {
			break
		}
		got = append(got, line)
	}

	spaces := strings.Repeat(" ", text.MaxStrLen)
	assert.Equal(t, []string{full, "short", spaces, full, "yz", full, "!", full}, got,
		"a line exactly as long as the limit keeps its line break")
	assert.Equal(t, 2, fyle.SplitLines)
	assert.Equal(t, 4, fyle.FirstSplitLine)
	assert.Equal(t, fmt.Sprintf("Lines of (f.txt) over %d characters are split, the first at line 4.", text.MaxStrLen),
		SplitMessage(&File{Filename: "f.txt", FirstSplitLine: fyle.FirstSplitLine}))

	fyle.SplitWarned = true
	require.True(t, Rewind(fyle))
	assert.Zero(t, fyle.SplitLines, "reading the file again counts again")
	assert.Zero(t, fyle.FirstSplitLine)
	assert.False(t, fyle.SplitWarned)
}

func TestClosingAnInputReportsSplitLines(t *testing.T) {
	messages := captureMessages(t)
	fyle := newReadFyle(t, strings.Repeat("x", text.MaxStrLen+1)+"\n")
	fyle.Filename = "long.txt"
	for range 2 {
		_, _, ok := readLine(fyle)
		require.True(t, ok)
	}

	require.NoError(t, Close(fyle, 0, true))

	assert.Equal(t, []string{fmt.Sprintf("File long.txt closed (2 lines read; 1 over %d characters split).", text.MaxStrLen)},
		*messages)
}

func TestCopyRestKeepsLongLinesWhole(t *testing.T) {
	useTabWidth(t, 3)
	long := strings.Repeat("x", text.MaxStrLen-1) + "\tz" + strings.Repeat("y", text.MaxStrLen)
	// The tab is in the last column a line can have, so it takes the columns
	// up to the next tab stop, not the 1 column Read would stop at.
	tabTo := 3 - (text.MaxStrLen-1)%3
	require.Greater(t, tabTo, 1)
	expanded := strings.Repeat("x", text.MaxStrLen-1) + strings.Repeat(" ", tabTo) + "z" + strings.Repeat("y", text.MaxStrLen)

	t.Run("without trim", func(t *testing.T) {
		in := newReadFyle(t, "loaded\n"+long+"\na  \n")
		_, _, ok := readLine(in)
		require.True(t, ok)
		out := newWriteFyle(t, nil)

		require.True(t, CopyRest(in, out, false))

		assert.Equal(t, expanded+"\na  \n", written(t, out))
		assert.Zero(t, in.SplitLines, "a line that is copied, not loaded, is not split")
		assert.True(t, in.EOF)
	})

	t.Run("with trim", func(t *testing.T) {
		in := newReadFyle(t, long+"  \na  \n")
		out := newWriteFyle(t, nil)

		require.True(t, CopyRest(in, out, true))

		assert.Equal(t, expanded+"\na\n", written(t, out))
	})
}

func TestSaveKeepsUnreadLongLinesWhole(t *testing.T) {
	useTabWidth(t, 8)
	captureMessages(t)
	long := strings.Repeat("x", text.MaxStrLen+5)
	name := filepath.Join(t.TempDir(), "f.txt")
	require.NoError(t, os.WriteFile(name, []byte("first\n"+long+"\n"), 0o644))
	in := &File{Filename: name}
	require.NoError(t, createOpen(in, nil, true))
	out := &File{Filename: name, OutputFlag: true}
	require.NoError(t, createOpen(out, in, true))
	t.Cleanup(func() { in.OsFile.Close(); out.OsFile.Close(); os.Remove(out.Tnm) })
	first, _, ok := readLine(in)
	require.True(t, ok)
	require.True(t, Write(out, text.NewStrFrom(first), len(first)))

	require.True(t, Save(in, out, 1))

	saved, err := os.ReadFile(name)
	require.NoError(t, err)
	assert.Equal(t, "first\n"+long+"\n", string(saved))
}
