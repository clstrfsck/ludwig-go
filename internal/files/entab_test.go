package files

import (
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
			require.True(t, Write(out, line, line.Len()))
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
	buf := text.NewBlankStr(text.MaxStrLen)
	for range 2 {
		n, ok := Read(in, buf)
		require.True(t, ok)
		require.True(t, Write(out, buf, n))
	}
	assert.Equal(t, "        spaces\n\ttab\n", written(t, out))
}
