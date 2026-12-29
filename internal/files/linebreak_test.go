// Tests for the line breaks files are read and written with.

package files

import (
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/text"
)

func TestLineBreaksAreKept(t *testing.T) {
	useTabWidth(t, 8)
	long := strings.Repeat("x", text.MaxStrLen)
	tests := []struct {
		name    string
		content string
		lines   int
		// edited is the file once every line has been replaced by a new one.
		edited string
	}{
		{"LF", "a\n\nb\n", 3, "a\n\nb\n"},
		{"CRLF", "a\r\n\r\nb\r\n", 3, "a\r\n\r\nb\r\n"},
		{"CRLFLatin1", "caf\xe9\r\n\xa3\r\n", 2, "caf\xe9\r\n\xa3\r\n"},
		{"NoFinalBreak", "a\r\nb", 2, "a\r\nb\r\n"},
		{"OnlyALineWithNoBreak", "a", 1, "a\n"},
		{"MostlyCRLF", "a\r\nb\nc\r\n", 3, "a\r\nb\r\nc\r\n"},
		{"MostlyLF", "a\nb\r\nc\n", 3, "a\nb\nc\n"},
		{"CRAlone", "a\rb\r", 2, "a\rb\r"},
		{"CRBeforeLF", "a\rb\nc\n", 3, "a\nb\nc\n"},
		{"CRBeforeCRLF", "a\rb\r\nc\r\n", 3, "a\r\nb\r\nc\r\n"},
		{"CRAfterLF", "a\nb\rc\n", 3, "a\nb\nc\n"},
		{"CRBeforeACRLF", "a\r\r\nb\r\n", 3, "a\r\n\r\nb\r\n"},
		{"VTAndFFAreText", "a\vb\n\f\n", 2, "a\vb\n\f\n"},
		{"LineAsLongAsCanBe", long + "\r\nb\r\n", 2, long + "\r\nb\r\n"},
		{"LineAsLongAsCanBeWithNoBreak", long, 1, long + "\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := newReadFyle(t, tt.content)
			kept, edited := newWriteFyle(t, in), newWriteFyle(t, in)
			for {
				line, n, ok := Read(in)
				if !ok {
					break
				}
				require.True(t, Write(kept, line, n, in.LineForm()))
			}
			lines, _ := readAll(t, tt.content)
			for _, l := range lines {
				require.True(t, Write(edited, text.NewStrFrom(string(l)), len(l), text.LineForm{}))
			}

			assert.Equal(t, tt.content, written(t, kept))
			assert.Equal(t, tt.edited, written(t, edited))
			assert.Equal(t, tt.lines, in.LCounter)
			assert.Zero(t, in.SplitLines)
		})
	}
}

// TestRandomFilesAreWrittenAsRead reads lines as the editor does, their trailing
// blanks apart from their text.
func TestRandomFilesAreWrittenAsRead(t *testing.T) {
	useTabWidth(t, 8)
	pieces := []string{"a", "bcd", " ", "        ", "\t", "\n", "\r\n", "\r", "\v", "\f", "\u00e9", "\x00"}
	for seed := range uint64(300) {
		r := rand.New(rand.NewPCG(seed, 11))
		var content strings.Builder
		for range r.IntN(40) {
			content.WriteString(pieces[r.IntN(len(pieces))])
		}
		in := newReadFyle(t, content.String())
		out := newWriteFyle(t, in)
		for {
			line, n, ok := Read(in)
			if !ok {
				break
			}
			require.True(t, Write(out, line, n, in.LineForm()))
		}
		require.Equal(t, content.String(), written(t, out), "seed %d", seed)
	}
}

func TestALineWithNoBreakGetsOneBeforeAnother(t *testing.T) {
	_, in := readAll(t, "a\r\n")
	out := newWriteFyle(t, in)

	require.True(t, Write(out, text.NewStrFrom("x"), 1, text.LineForm{Break: text.BreakNone}))
	require.True(t, Write(out, text.NewStrFrom("y"), 1, text.LineForm{Break: text.BreakNone}))

	assert.Equal(t, "x\r\ny", written(t, out))
}

func TestTrailingBlanksAreWritten(t *testing.T) {
	useTabWidth(t, 8)
	for _, tt := range []struct {
		entab Entab
		want  string
	}{
		{EntabAuto, "ab \t \t\n"},
		{EntabNever, "ab" + strings.Repeat(" ", 14) + "\n"},
	} {
		in := newReadFyle(t, "ab \t \t\n")
		line, n, ok := Read(in)
		require.True(t, ok)
		out := newWriteFyle(t, in)
		out.Entab = tt.entab

		require.True(t, Write(out, line, n, in.LineForm()))

		assert.Equal(t, tt.want, written(t, out))
	}
}

func TestCopyRestKeepsLineBreaks(t *testing.T) {
	in := newReadFyle(t, "a\r\nb\r\n")
	out := newWriteFyle(t, in)

	require.True(t, CopyRest(in, out))

	assert.Equal(t, "a\r\nb\r\n", written(t, out))
}

func TestSavingTwiceKeepsLineBreaks(t *testing.T) {
	useTabWidth(t, 8)
	captureMessages(t)
	path := filepath.Join(t.TempDir(), "f.txt")
	require.NoError(t, os.WriteFile(path, []byte("a\r\nb\r\n"), 0o644))
	in := &File{Filename: path}
	require.NoError(t, createOpen(in, nil, true))
	out := &File{OutputFlag: true, Versions: 1}
	require.NoError(t, createOpen(out, in, true))

	for range 2 {
		require.True(t, Save(in, out, 0))
		data, err := os.ReadFile(path)
		require.NoError(t, err)
		assert.Equal(t, "a\r\nb\r\n", string(data))
		_, err = in.OsFile.Seek(0, 0)
		require.NoError(t, err)
		require.True(t, Rewind(in))
	}
	require.NoError(t, Close(out, 1, false))
}
