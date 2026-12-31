package files

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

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

// readLine reads one line with Read.
func readLine(fyle *File) (string, int, bool) {
	buf, outlen, ok := Read(fyle)
	return buf.Slice(1, outlen), outlen, ok
}

// newTestStr creates a Str of size MaxStrLen with the given
// content at the start and spaces filling the rest, matching how line
// buffers are allocated in the editor.
func newTestStr(content string) *text.Str {
	return text.NewStrFrom(content)
}

// openToEdit opens name as an input file, and to be replaced by an output file
// with the fields of out.
func openToEdit(t *testing.T, name string, out File) (*File, *File) {
	t.Helper()
	in := &File{Filename: name}
	require.NoError(t, createOpen(in, nil, true))
	out.OutputFlag = true
	require.NoError(t, createOpen(&out, in, true))
	t.Cleanup(func() { in.OsFile.Close(); out.OsFile.Close(); os.Remove(out.Tnm) })
	return in, &out
}

func writeLines(t *testing.T, out *File, lines ...string) {
	t.Helper()
	for _, line := range lines {
		str := text.NewStrFrom(line)
		require.True(t, Write(out, str, str.Len(), text.BreakDefault))
	}
}

func TestFilesysRead(t *testing.T) {
	t.Run("empty file returns false and sets Eof", func(t *testing.T) {
		fyle := newReadFyle(t, "")
		_, outlen, ok := Read(fyle)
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

	t.Run("a tab goes no further than MaxStrLen", func(t *testing.T) {
		require.Greater(t, 3-(text.MaxStrLen-1)%3, 1, "the tab should have to be cut short")
		long := strings.Repeat("x", text.MaxStrLen-1)
		fyle := newReadFyle(t, long+"\tz\n")
		fyle.TabWidth = 3
		line, outlen, ok := readLine(fyle)
		assert.True(t, ok)
		assert.Equal(t, text.MaxStrLen, outlen)
		assert.Equal(t, long+" ", line)
		line, _, ok = readLine(fyle)
		assert.True(t, ok)
		assert.Equal(t, "z", line)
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

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f, err := os.CreateTemp("", "filesys-test-*")
			require.NoError(t, err)
			defer os.Remove(f.Name())
			defer f.Close()

			fyle := &File{
				OsFile:   f,
				Settings: Settings{Entab: tc.entab},
			}
			buf := newTestStr(tc.input)
			ok := Write(fyle, buf, tc.bufsiz, text.BreakDefault)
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

func TestCloseWritesOutBufferedLines(t *testing.T) {
	out := newWriteFyle(t, nil)
	out.Filename = filepath.Join(filepath.Dir(out.Tnm), "closed.txt")
	out.Mode = 0o644
	writeLines(t, out, "one", "two")

	require.NoError(t, Close(out, 0, false))

	assert.Equal(t, "one\ntwo\n", contents(t, out.Filename))
}

// newUnwritableFyle returns an output File to replace name, whose lines are
// buffered but cannot be written to its temporary file.
func newUnwritableFyle(t *testing.T, name string) *File {
	t.Helper()
	tnm := name + "-lw"
	require.NoError(t, os.WriteFile(tnm, nil, 0o600))
	readOnly, err := os.Open(tnm)
	require.NoError(t, err)
	t.Cleanup(func() { readOnly.Close() })
	return &File{OsFile: readOnly, OutputFlag: true, Filename: name, Tnm: tnm, Mode: 0o644}
}

func TestALineThatCannotBeWrittenIsReported(t *testing.T) {
	closeFile := func(out *File) error { return Close(out, 0, false) }
	abandon := func(out *File) error {
		kept, err := Abandon(out)
		assert.False(t, kept)
		return err
	}
	for _, tt := range []struct {
		name       string
		finalBreak FinalBreak
		end        func(*File) error
	}{
		{"Close", FinalAsIs, closeFile},
		{"CloseWithNoFinalBreak", FinalNever, closeFile},
		{"CloseWithAFinalBreak", FinalAlways, closeFile},
		{"Abandon", FinalAsIs, abandon},
	} {
		t.Run(tt.name, func(t *testing.T) {
			out := newUnwritableFyle(t, filepath.Join(t.TempDir(), "out"))
			out.FinalBreak = tt.finalBreak
			writeLines(t, out, "lost")

			err := tt.end(out)

			assert.ErrorContains(t, err, "Error writing ("+out.Tnm+")")
			assert.NoFileExists(t, out.Filename, "an incomplete output must not replace the file")
		})
	}
}

func TestFailedSaveLeavesTheOriginal(t *testing.T) {
	for _, tt := range []struct {
		name, unread string
		lines        []string
		noInput      bool
	}{
		{name: "WithNoInput", lines: []string{"edited"}, noInput: true},
		{name: "WithAnInput", lines: []string{"edited"}, unread: "tail\n"},
		{name: "CopyingTheRest", unread: strings.Repeat("tail\n", 2000)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			messages := captureMessages(t)
			original := filepath.Join(t.TempDir(), "f.txt")
			require.NoError(t, os.WriteFile(original, []byte("keep me\n"), 0o644))
			out := newUnwritableFyle(t, original)
			writeLines(t, out, tt.lines...)
			var in *File
			if !tt.noInput {
				in = newReadFyle(t, tt.unread)
			}

			assert.False(t, Save(in, out, len(tt.lines)))

			require.Len(t, *messages, 1)
			assert.Contains(t, (*messages)[0], "Error writing ("+out.Tnm+")")
			if in != nil {
				assert.NoError(t, in.OsFile.Close(), "the input should be left open")
			}
			assert.Error(t, Close(out, 0, false), "an output missing lines must not be closed over the original")
			assert.Equal(t, "keep me\n", contents(t, original))
		})
	}
}

func TestReadSplitsLinesTooLongForTheEditor(t *testing.T) {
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
	assert.False(t, fyle.EOF)
	assert.Zero(t, fyle.LCounter)
	line, _, ok := readLine(fyle)
	assert.True(t, ok)
	assert.Equal(t, full, line)

	require.NoError(t, fyle.OsFile.Close())
	assert.False(t, Rewind(fyle))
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
	long := strings.Repeat("x", text.MaxStrLen-1) + "\tz" + strings.Repeat("y", text.MaxStrLen)
	// The tab is in the last column a line can have, so it takes the columns
	// up to the next tab stop, not the 1 column Read would stop at, which
	// would not be written as a tab.
	require.Greater(t, 3-(text.MaxStrLen-1)%3, 1)

	in := newReadFyle(t, "loaded\n"+long+"\na  \n")
	in.TabWidth = 3
	_, _, ok := readLine(in)
	require.True(t, ok)
	out := newWriteFyle(t, nil)
	out.TabWidth = 3

	require.NoError(t, CopyRest(in, out))

	assert.Equal(t, long+"\na  \n", written(t, out))
	assert.Zero(t, in.SplitLines, "a line that is copied, not loaded, is not split")
	assert.True(t, in.EOF)
}

func TestWritingReportsFailure(t *testing.T) {
	messages := captureMessages(t)
	in := newReadFyle(t, strings.Repeat("line\n", 2000))
	out := newUnwritableFyle(t, filepath.Join(t.TempDir(), "out"))

	assert.ErrorContains(t, CopyRest(in, out), "Error writing ("+out.Tnm+")")

	line := text.NewStrFrom("line")
	assert.False(t, Write(out, line, line.Len(), text.BreakDefault))
	require.Len(t, *messages, 1, "only Write shows the reason itself")
	assert.Contains(t, (*messages)[0], "Error writing ("+out.Tnm+")")
}

func TestSaveKeepsUnreadLongLinesWhole(t *testing.T) {
	captureMessages(t)
	long := strings.Repeat("x", text.MaxStrLen+5)
	name := filepath.Join(t.TempDir(), "f.txt")
	require.NoError(t, os.WriteFile(name, []byte("first\n"+long+"\n"), 0o644))
	in, out := openToEdit(t, name, File{})
	first, _, ok := readLine(in)
	require.True(t, ok)
	require.True(t, Write(out, text.NewStrFrom(first), len(first), text.BreakDefault))

	require.True(t, Save(in, out, 1))

	saved, err := os.ReadFile(name)
	require.NoError(t, err)
	assert.Equal(t, "first\n"+long+"\n", string(saved))
}

func TestSaveCarriesOnFromWhereItWas(t *testing.T) {
	for _, tt := range []struct {
		name, content string
		out           File
		loaded        int // lines read and written before the save
		copied        int // of those, how many the new output starts with
		saved         string
		rewritten     string
		rest          []string
		lineBreak     text.LineBreak
	}{
		{
			name: "ALineBreakHeldBack", content: "a\nb\nc\n",
			out: File{Settings: Settings{FinalBreak: FinalNever}}, loaded: 1, copied: 1,
			saved: "a\nb\nc", rewritten: "a", rest: []string{"b", "c"}, lineBreak: text.BreakLF,
		},
		{
			name: "EmptyLinesLeftOut", content: "a\n\n\n",
			out: File{Settings: Settings{FinalBreak: FinalNever}}, loaded: 3, copied: 3,
			saved: "a", rewritten: "a", lineBreak: text.BreakLF,
		},
		{
			name: "Latin1ThatIsPartlyValidUTF8", content: "\xe9\xc3\xa9\nt\xfcil\nend\n", loaded: 1, copied: 1,
			saved: "\xe9\xc3\xa9\nt\xfcil\nend\n", rewritten: "\xe9\xc3\xa9\n", rest: []string{"tüil", "end"}, lineBreak: text.BreakLF,
		},
		{
			name: "CRLF", content: "a\r\nb\r\n", loaded: 1,
			saved: "a\r\nb\r\n", rest: []string{"b"}, lineBreak: text.BreakCRLF,
		},
		{
			name: "ChangedToCRLF", content: "a\nb\n",
			out: File{Settings: Settings{WriteBreak: text.BreakCRLF}}, loaded: 1,
			saved: "a\r\nb\r\n", rest: []string{"b"}, lineBreak: text.BreakCRLF,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			captureMessages(t)
			name := filepath.Join(t.TempDir(), "f.txt")
			require.NoError(t, os.WriteFile(name, []byte(tt.content), 0o644))
			in, out := openToEdit(t, name, tt.out)
			for range tt.loaded {
				line, n, ok := Read(in)
				require.True(t, ok)
				require.True(t, Write(out, line, n, in.BreakToKeep()))
			}

			require.True(t, Save(in, out, tt.copied))

			assert.Equal(t, tt.saved, contents(t, name))
			assert.Equal(t, tt.rewritten, written(t, out))
			assert.Equal(t, tt.lineBreak, in.LineBreak)
			var rest []string
			for {
				line, _, ok := readLine(in)
				if !ok {
					break
				}
				rest = append(rest, line)
			}
			assert.Equal(t, tt.rest, rest)
		})
	}
}

func TestSaveToAnotherFile(t *testing.T) {
	messages := captureMessages(t)
	dir := t.TempDir()
	from, to := filepath.Join(dir, "from.txt"), filepath.Join(dir, "to.txt")
	require.NoError(t, os.WriteFile(from, []byte("a\nb"), 0o644))
	in, out := openToEdit(t, from, File{Filename: to, Create: true})
	for range 2 {
		_, _, ok := Read(in)
		require.True(t, ok)
	}
	writeLines(t, out, "A", "B")

	require.True(t, Save(in, out, 1), "it is there after the save, though it had to be new before")

	assert.Equal(t, []string{
		"File " + from + " closed (2 lines read).",
		"File " + to + " created (2 lines written).",
	}, *messages)
	assert.Equal(t, "a\nb", contents(t, from))
	assert.Equal(t, "A\nB\n", contents(t, to))
	assert.Equal(t, to, in.Filename)
	assert.True(t, in.EOF, "it had all been read before the save")
	assert.Equal(t, 1, out.LCounter, "only the line copied has been written since")

	require.True(t, Save(nil, out, 1), "a frame can have no input file")
	assert.Equal(t, "A\n", contents(t, to))
	assert.Equal(t, "A\n", written(t, out))
}

func TestOpeningThatIsRefused(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "there"), nil, 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "protected"), nil, 0o200))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "unwritable"), nil, 0o400))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "sub", "sub"), 0o755))
	inDir := func(name string) string { return filepath.Join(dir, name) }
	isRoot := os.Geteuid() == 0
	const nobody = "~no-such-user-here/f"
	quiet := text.ErrQuiet.Error()

	for _, tt := range []struct {
		name      string
		fyle      File
		related   string
		want      string
		notAsRoot bool
	}{
		{name: "InputWithNoName", want: quiet},
		{name: "InputNotThere", fyle: File{Filename: inDir("missing")}, want: quiet},
		{name: "InputDirectory", fyle: File{Filename: inDir("sub")}, want: quiet},
		{name: "InputUnreadable", fyle: File{Filename: inDir("protected")}, want: quiet, notAsRoot: true},
		{name: "InputOfNobody", fyle: File{Filename: nobody}, want: "Error in filename (" + nobody + ")"},
		{name: "OutputWithNoName", fyle: File{OutputFlag: true}, want: quiet},
		{name: "OutputOfNobody", fyle: File{OutputFlag: true, Filename: nobody}, want: "Error in filename (" + nobody + ")"},
		{
			name: "OutputDirectory", fyle: File{OutputFlag: true, Filename: inDir("sub")},
			want: "File (" + inDir("sub") + ") is a directory",
		},
		{
			name: "OutputDirectoryInADirectory", fyle: File{OutputFlag: true, Filename: inDir("sub")}, related: inDir("sub"),
			want: "File (" + inDir("sub/sub") + ") is a directory",
		},
		{
			name: "NewOutputAlreadyThere", fyle: File{OutputFlag: true, Create: true, Filename: inDir("there")},
			want: "File (" + inDir("there") + ") already exists",
		},
		{
			name: "OutputUnwritable", fyle: File{OutputFlag: true, Filename: inDir("unwritable")},
			want: "Write access to file (" + inDir("unwritable") + ") is denied", notAsRoot: true,
		},
		{
			name: "OutputInNoDirectory", fyle: File{OutputFlag: true, Filename: inDir("missing/f")},
			want: "Error opening (" + inDir("missing/f-lw") + ") as output",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if tt.notAsRoot && isRoot {
				t.Skip("root can open any file")
			}
			var related *File
			if tt.related != "" {
				related = &File{Filename: tt.related}
			}

			assert.EqualError(t, createOpen(&tt.fyle, related, true), tt.want)
			assert.Nil(t, tt.fyle.OsFile)
		})
	}
}

func TestOutputFileNames(t *testing.T) {
	dir := t.TempDir()
	related := &File{Filename: filepath.Join(dir, "in.txt")}
	require.NoError(t, os.Mkdir(filepath.Join(dir, "sub"), 0o755))
	for _, name := range []string{"busy-lw", "busy-lw1"} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte("another's"), 0o600))
	}
	for _, tt := range []struct{ name, given, want, temporary string }{
		{"AsGiven", "out.txt", "out.txt", "out.txt-lw"},
		{"TheInputsInADirectory", "sub", "sub/in.txt", "sub/in.txt-lw"},
		{"TemporaryNamesInUse", "busy", "busy", "busy-lw2"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			out := &File{OutputFlag: true, Filename: filepath.Join(dir, tt.given)}
			require.NoError(t, createOpen(out, related, true))
			t.Cleanup(func() { out.OsFile.Close() })

			assert.Equal(t, filepath.Join(dir, tt.want), out.Filename)
			assert.Equal(t, filepath.Join(dir, tt.temporary), out.Tnm)
			assert.FileExists(t, out.Tnm)
		})
	}
}

func TestNewFilesHaveTheUsualPermissions(t *testing.T) {
	dir := t.TempDir()
	usual, name := filepath.Join(dir, "usual"), filepath.Join(dir, "new")
	require.NoError(t, os.WriteFile(usual, nil, 0o666))

	saveLine(t, name, "text")

	want, err := os.Stat(usual)
	require.NoError(t, err)
	got, err := os.Stat(name)
	require.NoError(t, err)
	assert.Equal(t, want.Mode(), got.Mode())
}

func TestCloseSaysWhatItDid(t *testing.T) {
	name := filepath.Join(t.TempDir(), "f.txt")
	for _, tt := range []struct {
		name  string
		lines []string
		// action is as Close takes it, with -1 for an input file.
		action int
		want   string
	}{
		{"ReadOneLine", []string{"a"}, -1, "File " + name + " closed (1 line read)."},
		{"ReadLines", []string{"a", "b"}, -1, "File " + name + " closed (2 lines read)."},
		{"WroteOneLine", []string{"a"}, 0, "File " + name + " created (1 line written)."},
		{"WroteLines", []string{"a", "b"}, 0, "File " + name + " created (2 lines written)."},
		{"Deleted", []string{"a"}, 1, "Output file " + name + "-lw deleted."},
	} {
		for _, msgs := range []bool{true, false} {
			t.Run(fmt.Sprint(tt.name, msgs), func(t *testing.T) {
				messages := captureMessages(t)
				content := strings.Join(tt.lines, "\n") + "\n"
				require.NoError(t, os.WriteFile(name, []byte(content), 0o644))
				in, out := openToEdit(t, name, File{})
				fyle, action := out, tt.action
				if action < 0 {
					fyle, action = in, 0
					for range tt.lines {
						_, _, ok := Read(in)
						require.True(t, ok)
					}
				} else {
					writeLines(t, out, tt.lines...)
				}

				require.NoError(t, Close(fyle, action, msgs))

				var want []string
				if msgs {
					want = []string{tt.want}
				}
				assert.Equal(t, want, *messages)
				assert.Equal(t, content, contents(t, name))
				if fyle == out {
					assert.NoFileExists(t, out.Tnm)
				}
			})
		}
	}
}

func TestCloseReportsFailure(t *testing.T) {
	name := filepath.Join(t.TempDir(), "f.txt")
	require.NoError(t, os.WriteFile(name, nil, 0o644))
	in, out := openToEdit(t, name, File{})
	require.NoError(t, os.Remove(out.Tnm))

	assert.EqualError(t, Close(out, 2, false), "Cannot rename "+out.Tnm+" to "+name)
	assert.Equal(t, text.ErrQuiet, Close(out, 1, false), "there is no temporary file to delete")

	require.NoError(t, in.OsFile.Close())
	assert.Equal(t, text.ErrQuiet, Close(in, 0, false), "it is closed already")
	assert.Equal(t, text.ErrQuiet, Close(out, 0, false), "it is closed already")
}

func TestCloseWarnsOfAFileAnotherProcessChanged(t *testing.T) {
	changed := func(t *testing.T, name string) {
		require.NoError(t, os.WriteFile(name, []byte("theirs\n"), 0o644))
		later := time.Now().Add(time.Hour)
		require.NoError(t, os.Chtimes(name, later, later))
	}
	for _, tt := range []struct {
		name   string
		exists bool
		during func(t *testing.T, name string)
		warns  bool
	}{
		{name: "Unchanged", exists: true},
		{name: "Changed", exists: true, during: changed, warns: true},
		{name: "New"},
		{name: "MadeMeanwhile", during: changed, warns: true},
		{name: "Removed", exists: true, during: func(t *testing.T, name string) { require.NoError(t, os.Remove(name)) }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			messages := captureMessages(t)
			name := filepath.Join(t.TempDir(), "f.txt")
			if tt.exists {
				require.NoError(t, os.WriteFile(name, []byte("old\n"), 0o644))
			}
			out := &File{OutputFlag: true, Filename: name}
			require.NoError(t, createOpen(out, nil, true))
			writeLines(t, out, "ours")
			if tt.during != nil {
				tt.during(t, name)
			}

			require.NoError(t, Close(out, 0, false))

			var want []string
			if tt.warns {
				want = []string{name + " was modified by another process"}
			}
			assert.Equal(t, want, *messages)
			assert.Equal(t, "ours\n", contents(t, name))
		})
	}
}

func TestBackups(t *testing.T) {
	for _, tt := range []struct {
		option string
		before []int
		// after has the number of each backup there is once the file has been
		// saved. The last is of the file, if it is not in before.
		after []int
	}{
		{"-b 1", nil, []int{1}},
		{"-b 1", []int{1}, []int{2}},
		{"-b 3", []int{1, 2}, []int{1, 2, 3}},
		{"-b 2", []int{1, 2}, []int{2, 3}},
		{"-b 2", []int{1, 2, 3}, []int{2, 3, 4}},
		{"-b 2", []int{9, 10}, []int{10, 11}},
		{"-b 0", nil, nil},
		{"-b 0", []int{1, 2}, []int{2, 3}},
		{"-B 1", []int{4, 7}, []int{8}},
		{"-B 2", []int{1, 2, 3}, []int{3, 4}},
		{"-B 3", []int{1, 2}, []int{1, 2, 3}},
		{"-B 5", []int{1}, []int{1, 2}},
		{"-B 0", []int{1, 2}, nil},
		{"-B 0", nil, nil},
	} {
		t.Run(fmt.Sprint(tt.option, tt.before), func(t *testing.T) {
			dir := t.TempDir()
			name := filepath.Join(dir, "f.txt")
			backup := func(n int) string { return fmt.Sprintf("f.txt~%d", n) }
			require.NoError(t, os.WriteFile(name, []byte("old\n"), 0o644))
			for _, n := range tt.before {
				require.NoError(t, os.WriteFile(filepath.Join(dir, backup(n)), []byte(backup(n)), 0o644))
			}
			out := File{OutputFlag: true}
			fileData := FileDefaults{Space: 1000, TabWidth: 8}
			require.True(t, Parse(append(strings.Fields(tt.option), name), ParseOutput, &fileData, nil, &out))
			writeLines(t, &out, "new")

			require.NoError(t, Close(&out, 0, false))

			want := map[string]string{"f.txt": "new\n"}
			for _, n := range tt.after {
				want[backup(n)] = "old\n"
				if slices.Contains(tt.before, n) {
					want[backup(n)] = backup(n)
				}
			}
			got := map[string]string{}
			entries, err := os.ReadDir(dir)
			require.NoError(t, err)
			for _, entry := range entries {
				got[entry.Name()] = contents(t, filepath.Join(dir, entry.Name()))
			}
			assert.Equal(t, want, got)
		})
	}
}

func TestTheLastFileIsRememberedUnlessTemporary(t *testing.T) {
	for _, tt := range []struct {
		// prefix leads back to the root, so that it changes how the file's name
		// starts but not which file it is.
		prefix string
		want   bool
	}{
		{"/", true},
		{"/tmp/../../..", false},
		{"/var/tmp/../../../..", false},
	} {
		t.Run(tt.prefix, func(t *testing.T) {
			dir := t.TempDir()
			out := &File{OutputFlag: true, Filename: filepath.Join(dir, "f.txt"), Memory: filepath.Join(dir, "memory")}
			require.NoError(t, createOpen(out, nil, true))
			out.Filename = tt.prefix + out.Filename

			require.NoError(t, Close(out, 0, false))

			if tt.want {
				assert.Equal(t, out.Filename+"\n", contents(t, out.Memory))
			} else {
				assert.NoFileExists(t, out.Memory)
			}
		})
	}
}

func TestAbandon(t *testing.T) {
	name := filepath.Join(t.TempDir(), "f.txt")
	require.NoError(t, os.WriteFile(name, []byte("old\n"), 0o644))
	in, out := openToEdit(t, name, File{})
	_, _, ok := Read(in)
	require.True(t, ok)

	kept, err := Abandon(in)
	require.NoError(t, err)
	assert.False(t, kept)
	assert.ErrorIs(t, in.OsFile.Close(), os.ErrClosed)

	kept, err = Abandon(out)
	require.NoError(t, err)
	assert.False(t, kept)
	assert.NoFileExists(t, out.Tnm, "nothing had been written to it")

	_, out = openToEdit(t, name, File{})
	writeLines(t, out, "new")
	kept, err = Abandon(out)
	require.NoError(t, err)
	assert.True(t, kept)
	assert.Equal(t, "new\n", contents(t, out.Tnm))
	assert.Equal(t, "old\n", contents(t, name))
	assert.ErrorIs(t, out.OsFile.Close(), os.ErrClosed)
}

func TestWouldChangeFindsTheFirstDifferentLine(t *testing.T) {
	var lines []*text.Line
	for _, content := range []string{"a", "X", "c"} {
		line := text.NewLine()
		line.ChangeLength(len(content))
		line.Str.FillCopyString(content, 1, len(content), ' ')
		line.Used = len(content)
		lines = append(lines, line)
	}

	changed, line, err := WouldChange(newReadFyle(t, "a\nb\nc\n"), newWriteFyle(t, nil), slices.Values(lines))

	require.NoError(t, err)
	assert.True(t, changed)
	assert.Same(t, lines[1], line)
}

func TestCommandReturnsItsOutput(t *testing.T) {
	run := func(command string) ([]string, bool) {
		lines, ok := Command(&text.TPar{Len: len(command), Str: text.NewStrFrom(command)})
		var got []string
		for _, line := range lines {
			got = append(got, line.Str.Slice(1, line.Used))
		}
		return got, ok
	}

	got, ok := run("echo out; echo; echo err >&2")
	assert.True(t, ok)
	assert.Equal(t, []string{"out", "", "err"}, got)

	_, ok = run(strings.Repeat(" ", FileNameLen+1))
	assert.False(t, ok, "it is too long")
}

func TestClosingAnInputReapsCommandsThatHaveEnded(t *testing.T) {
	command := exec.Command("true")
	require.NoError(t, command.Start())

	require.Eventually(t, func() bool {
		require.NoError(t, Close(newReadFyle(t, ""), 0, false))
		return errors.Is(syscall.Kill(command.Process.Pid, 0), syscall.ESRCH)
	}, 10*time.Second, time.Millisecond)
}
