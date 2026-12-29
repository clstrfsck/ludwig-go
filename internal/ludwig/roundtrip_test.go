// Tests that saving a file leaves the lines nobody edited as they were read.

package ludwig

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/files"
	"ludwig-go/internal/text"
)

// roundTrips are files to edit and save. The tests edit only the first line of
// each.
var roundTrips = []struct {
	name    string
	content string
	// saved is the file as it is saved with nothing edited, if that is not as
	// it was read.
	saved string
}{
	{name: "Plain", content: "edit\none\n\ntwo\n"},
	{name: "InteriorSpaces", content: "edit\na  b   c\n        d\n"},
	{name: "CRLF", content: "edit\r\none\r\n\r\ntwo\r\n"},
	{name: "UTF8", content: "edit\ncaf\u00e9 \u4e2d\u6587 e\u0301\n"},
	{name: "Latin1", content: "edit\ncaf\xe9 \xa3\n"},
	{name: "InvalidUTF8", content: "edit\ncaf\u00e9 \xff\xfe\n"},
	{name: "ControlCharacters", content: "edit\na\x00b\x01c\x1bd\x7fe\n"},
	{name: "TabIndentation", content: "edit\n\tone\n\t\ttwo\n\t  three\n"},
	{
		name:    "TabsInText",
		content: "edit\na\tb\n1234567\tb\n12345678\tb\na\t\tb\tc\n",
		saved:   "edit\na       b\n1234567 b\n12345678        b\na               b       c\n",
	},
	{
		name:    "TabsInWideText",
		content: "edit\n\u4e2d\tb\u4e2d\t\tc\n",
		saved:   "edit\n\u4e2d       b\u4e2d              c\n",
	},
	{
		name:    "SpacesBeforeTabs",
		content: "edit\n  \tone\n\t  \ttwo\n",
		saved:   "edit\n\tone\n\t\ttwo\n",
	},
	{
		name:    "SpaceIndentationAmongTabs",
		content: "edit\n\tone\n        two\n",
		saved:   "edit\n\tone\n\ttwo\n",
	},
	{
		name:    "TrailingBlanks",
		content: "edit\none \ntwo\t\n  \n\t\n",
		saved:   "edit\none\ntwo\n\n\n",
	},
	{
		name:    "MixedLineBreaks",
		content: "edit\none\r\ntwo\nthree\r\n",
		saved:   "edit\none\ntwo\nthree\n",
	},
	{
		name:    "OtherLineBreaks",
		content: "edit\none\rtwo\vthree\ffour\n",
		saved:   "edit\none\ntwo\nthree\nfour\n",
	},
	{
		name:    "NoFinalLineBreak",
		content: "edit\none",
		saved:   "edit\none\n",
	},
}

// roundTripTest runs test for each of roundTrips, with the file open in frame.
// expected is the file once "X" has been inserted at its start.
func roundTripTest(t *testing.T, test func(t *testing.T, frame *Frame, fs *FileState, path, expected string)) {
	for _, tt := range roundTrips {
		t.Run(tt.name, func(t *testing.T) {
			frame, fs, dir, _ := fileTest(t)
			FileData.Entab = files.EntabAuto
			path := filepath.Join(dir, "f.txt")
			writeFile(t, path, tt.content)
			require.True(t, fs.command(frame, CmdFileEdit, LeadParamNone, 0, nil, literalTpar(path), true))

			saved := tt.saved
			if saved == "" {
				saved = tt.content
			}
			test(t, frame, fs, path, "X"+saved)
		})
	}
}

func assertFile(t *testing.T, path, expected string) {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, expected, string(data))
}

func TestClosingKeepsUneditedLines(t *testing.T) {
	roundTripTest(t, func(t *testing.T, frame *Frame, fs *FileState, path, expected string) {
		insertText(t, frame, "X")

		require.True(t, fs.command(frame, CmdFileEdit, LeadParamMinus, 0, nil, nil, true))

		assertFile(t, path, expected)
	})
}

func TestSavingTwiceKeepsUneditedLines(t *testing.T) {
	roundTripTest(t, func(t *testing.T, frame *Frame, fs *FileState, path, expected string) {
		insertText(t, frame, "X")
		require.True(t, fs.command(frame, CmdFileSave, LeadParamNone, 0, nil, nil, true))
		assertFile(t, path, expected)

		insertText(t, frame, "Y")
		require.True(t, fs.command(frame, CmdFileSave, LeadParamNone, 0, nil, nil, true))

		assertFile(t, path, "XY"+strings.TrimPrefix(expected, "X"))
	})
}

func TestPagingKeepsUneditedLines(t *testing.T) {
	roundTripTest(t, func(t *testing.T, frame *Frame, fs *FileState, path, expected string) {
		insertText(t, frame, "X")
		frame.Dot = text.MarkCreate(frame.LastLine().Prev(), 1, frame.Dot)
		require.True(t, fs.Page(frame))
		require.Equal(t, 1, frame.Dot.Line.Number(), "the lines before Dot's should have been written")

		require.True(t, fs.command(frame, CmdFileSave, LeadParamNone, 0, nil, nil, true))
		assertFile(t, path, expected)

		// The lines already written are read back from the saved file.
		require.True(t, fs.command(frame, CmdFileEdit, LeadParamMinus, 0, nil, nil, true))
		assertFile(t, path, expected)
	})
}

// TestCopyingUnreadLinesKeepsThem has a frame with room for only the first
// lines of the file, so that the rest are copied without being held.
func TestCopyingUnreadLinesKeepsThem(t *testing.T) {
	const rest = "\tone\n\t\ttwo\nthree  four\n"
	frame, fs, dir, _ := fileTest(t)
	FileData.Entab = files.EntabAuto
	path := filepath.Join(dir, "f.txt")
	content := "edit\n" + strings.Repeat("a line that takes up room\n", 200) + rest
	writeFile(t, path, content)
	frame.SpaceLimit, frame.SpaceLeft = 2000, 2000
	require.True(t, fs.command(frame, CmdFileEdit, LeadParamNone, 0, nil, literalTpar(path), true))
	require.False(t, fs.Files[frame.InputFile].EOF, "the file should not have been read whole")

	insertText(t, frame, "X")
	require.True(t, fs.command(frame, CmdFileSave, LeadParamNone, 0, nil, nil, true))
	assertFile(t, path, "X"+content)

	insertText(t, frame, "Y")
	require.True(t, fs.command(frame, CmdFileEdit, LeadParamMinus, 0, nil, nil, true))
	assertFile(t, path, "XY"+content)
}
