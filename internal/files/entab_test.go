package files

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ludwig-go/internal/text"
)

func TestOutputEntabbing(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		entab  Entab
		source bool
		want   string
	}{
		{"spaces stay, though the input has tabs", "\tx\n", EntabAuto, true, "                deep\n"},
		{"and in a new file", "", EntabAuto, false, "                deep\n"},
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
			require.True(t, Write(out, line, line.Len(), text.BreakDefault))
			assert.Equal(t, tc.want, written(t, out))
		})
	}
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
			in := newReadFyle(t, content)
			in.Entab, in.TabWidth = tt.in, 4
			out := newWriteFyle(t, in)
			out.Entab, out.TabWidth = tt.out, 4

			require.NoError(t, CopyRest(in, out))

			assert.Equal(t, tt.want, written(t, out))
		})
	}
}

func TestATabThatAnEditMovedIsFittedAsItIsWritten(t *testing.T) {
	line := text.NewStrFrom("ab      c        d")
	line.SetTab(3, 5)
	line.SetTab(10, 8)
	for entab, want := range map[Entab]string{
		EntabAuto:  "ab\t c\td\n",
		EntabNever: "ab       c      d\n",
	} {
		out := newWriteFyle(t, nil)
		out.Entab = entab

		require.True(t, Write(out, line, line.Len(), text.BreakDefault))

		assert.Equal(t, want, written(t, out))
		assert.Equal(t, "ab      c        d", line.String(), "the line itself should not change")
	}
}

func TestSwitchingToUTF8KeepsTheTabsBefore(t *testing.T) {
	captureMessages(t)
	in := newReadFyle(t, "\xe9\n")
	_, _, ok := Read(in)
	require.True(t, ok)
	line := text.NewStrFrom("\u00e9       \u4e2d")
	line.SetTab(2, 7)
	out := newWriteFyle(t, in)
	out.Tnm = out.OsFile.Name()

	require.True(t, Write(out, line, line.Len(), text.BreakDefault))

	require.NoError(t, out.Flush())
	data, err := os.ReadFile(out.Tnm)
	require.NoError(t, err)
	assert.Equal(t, "\u00e9\t\u4e2d\n", string(data))
}
