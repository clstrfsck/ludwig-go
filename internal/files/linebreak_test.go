// Tests for the line breaks files are read and written with.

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

func TestLineBreaksAreKept(t *testing.T) {
	useTabWidth(t, 8)
	long := strings.Repeat("x", text.MaxStrLen)
	tests := []struct {
		name    string
		content string
		lines   int
		want    string
		mixed   bool
	}{
		{"LF", "a\n\nb\n", 3, "a\n\nb\n", false},
		{"CRLF", "a\r\n\r\nb\r\n", 3, "a\r\n\r\nb\r\n", false},
		{"CRLFLatin1", "caf\xe9\r\n\xa3\r\n", 2, "caf\xe9\r\n\xa3\r\n", false},
		{"CRLFButForTheLastLine", "a\r\nb", 2, "a\r\nb\r\n", false},
		{"MostlyCRLF", "a\r\nb\nc\r\n", 3, "a\r\nb\r\nc\r\n", true},
		{"MostlyLF", "a\nb\r\nc\n", 3, "a\nb\nc\n", true},
		{"CRAlone", "a\rb\r", 2, "a\nb\n", false},
		{"CRBeforeACRLF", "a\r\r\nb\r\n", 3, "a\r\n\r\nb\r\n", false},
		{"LineAsLongAsCanBe", long + "\r\nb\r\n", 2, long + "\r\nb\r\n", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lines, in := readAll(t, tt.content)
			out := newWriteFyle(t, in)

			for _, l := range lines {
				line := text.NewStrFrom(string(l))
				require.True(t, Write(out, line, len(l)))
			}

			assert.Equal(t, tt.want, written(t, out))
			assert.Equal(t, tt.lines, in.LCounter)
			assert.Equal(t, tt.mixed, in.MixedBreaks)
			assert.Zero(t, in.SplitLines)
		})
	}
}

func TestCopyRestKeepsLineBreaks(t *testing.T) {
	in := newReadFyle(t, "a\r\nb\r\n")
	out := newWriteFyle(t, in)

	require.True(t, CopyRest(in, out, false))

	assert.Equal(t, "a\r\nb\r\n", written(t, out))
}

func TestWarnOfMixedBreaks(t *testing.T) {
	messages := captureMessages(t)
	_, in := readAll(t, "a\r\nb\n")
	in.Filename = "f.txt"

	WarnOfMixedBreaks(in)
	WarnOfMixedBreaks(in)

	assert.Equal(t, []string{"Lines of (f.txt) end in both LF and CRLF; saving ends them all in CRLF."}, *messages)
}

func TestMixedBreaksInTheUnreadRestAreReportedOnClosing(t *testing.T) {
	messages := captureMessages(t)
	in := newReadFyle(t, "a\nb\r\n")
	in.Filename = "f.txt"
	require.True(t, CopyRest(in, newWriteFyle(t, in), false))

	require.NoError(t, Close(in, 0, true))

	require.Len(t, *messages, 2)
	assert.Contains(t, (*messages)[0], "saving ends them all in LF.")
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
