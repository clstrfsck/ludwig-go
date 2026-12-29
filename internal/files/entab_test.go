package files

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ludwig-go/internal/text"
)

func TestReadNotesTabIndentation(t *testing.T) {
	useTabWidth(t, 8)
	tests := []struct {
		content string
		want    bool
	}{
		{"\tx\n", true},
		{"  \tx\n", true},
		{"plain\n\t\n", true},
		{"a\tb\n", false},
		{"        x\n", false},
		{"x\n", false},
	}
	for _, tc := range tests {
		_, in := readAll(t, tc.content)
		assert.Equal(t, tc.want, in.TabIndented, "%q", tc.content)
	}
}

func TestOutputEntabbing(t *testing.T) {
	useTabWidth(t, 8)
	tests := []struct {
		name   string
		input  string
		entab  Entab
		source bool
		want   string
	}{
		{"follows an input indented with tabs", "\tx\n", EntabAuto, true, "\t\tdeep\n"},
		{"leaves an input indented with spaces", "        x\n", EntabAuto, true, "                deep\n"},
		{"ignores tabs that do not indent", "a\tb\n", EntabAuto, true, "                deep\n"},
		{"needs an input to follow", "", EntabAuto, false, "                deep\n"},
		{"-T keeps spaces", "\tx\n", EntabNever, true, "                deep\n"},
		{"-t entabs any file", "", EntabAlways, false, "\t\tdeep\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var source *File
			if tc.source {
				_, source = readAll(t, tc.input)
			}
			out := newWriteFyle(t, source)
			out.Entab = tc.entab
			line := text.NewStrFrom("                deep")
			require.True(t, Write(out, line, line.Len(), text.LineForm{}))
			assert.Equal(t, tc.want, written(t, out))
		})
	}
}

func TestEntabStartsWithTheFirstTabIndentedLine(t *testing.T) {
	// Lines written out before the input shows a tab, as when the top of a
	// file is paged out, keep the spaces their input lines had.
	useTabWidth(t, 8)
	in := newReadFyle(t, "        spaces\n\ttab\n")
	out := newWriteFyle(t, in)
	for range 2 {
		buf, n, ok := Read(in)
		require.True(t, ok)
		require.True(t, Write(out, buf, n, text.LineForm{}))
	}
	assert.Equal(t, "        spaces\n\ttab\n", written(t, out))
}

func TestTabsAreReadAndWritten(t *testing.T) {
	const content = "a\tb\n\t\tc\n  \td\n1234\t5\n"
	const spaces = "a   b\n        c\n    d\n1234    5\n"
	tests := []struct {
		name    string
		in, out Entab
		want    string
	}{
		{"as they were", EntabAuto, EntabAuto, content},
		{"-t makes tabs of all indentation", EntabAlways, EntabAlways, "a\tb\n\t\tc\n\td\n1234\t5\n"},
		{"-T expands them", EntabNever, EntabNever, spaces},
		{"-T expands them on writing", EntabAuto, EntabNever, spaces},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useTabWidth(t, 4)
			in := newReadFyle(t, content)
			in.Entab = tt.in
			out := newWriteFyle(t, in)
			out.Entab = tt.out

			require.True(t, CopyRest(in, out))

			assert.Equal(t, tt.want, written(t, out))
		})
	}
}

func TestATabThatAnEditMovedIsWrittenAsATab(t *testing.T) {
	useTabWidth(t, 8)
	line := text.NewStrFrom("ab      c        d")
	line.SetTab(3, 5)
	line.SetTab(10, 8)
	out := newWriteFyle(t, nil)

	require.True(t, Write(out, line, line.Len(), text.LineForm{}))

	assert.Equal(t, "ab\t c\td\n", written(t, out))
	assert.Equal(t, "ab      c        d", line.String(), "the line itself should not change")
}

func TestSwitchingToUTF8KeepsTheTabsBefore(t *testing.T) {
	useTabWidth(t, 8)
	captureMessages(t)
	in := newReadFyle(t, "\xe9\n")
	_, _, ok := Read(in)
	require.True(t, ok)
	line := text.NewStrFrom("\u00e9       \u4e2d")
	line.SetTab(2, 7)
	out := newWriteFyle(t, in)
	out.Tnm = out.OsFile.Name()

	require.True(t, Write(out, line, line.Len(), text.LineForm{}))

	require.NoError(t, out.Flush())
	data, err := os.ReadFile(out.Tnm)
	require.NoError(t, err)
	assert.Equal(t, "\u00e9\t\u4e2d\n", string(data))
}
