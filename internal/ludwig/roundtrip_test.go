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
	{name: "TabsInText", content: "edit\na\tb\n1234567\tb\n12345678\tb\na\t\tb\tc\n"},
	{name: "TabsInWideText", content: "edit\n\u4e2d\tb\u4e2d\t\tc\n"},
	{name: "TabsInLatin1", content: "edit\ncaf\xe9\t\xa3\n"},
	{name: "SpacesBeforeTabs", content: "edit\n  \tone\n\t  \ttwo\n"},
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
	const rest = "\tone\n\t\ttwo\nthree  four\tfive\n  \tsix\n"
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

// editing runs edit on a frame that has read content, and returns the file as
// it is then saved. Dot starts on the second line. options are those of FE.
func editing(t *testing.T, options, content string, edit func(frame *Frame, ed *Editor)) string {
	t.Helper()
	frame, ed, _ := editorStructure(t)
	oldFileData := FileData
	t.Cleanup(func() { FileData = oldFileData })
	FileData.Versions, FileData.TabWidth, FileData.Entab = 1, 8, files.EntabAuto
	fs := ed.Files()
	closeFilesAfter(t, fs)
	path := filepath.Join(t.TempDir(), "f.txt")
	writeFile(t, path, content)
	require.True(t, fs.command(frame, CmdFileEdit, LeadParamNone, 0, nil, literalTpar(options+path), true))
	frame.Dot = text.MarkCreate(frame.LineFromNumber(2), 1, frame.Dot)

	text.BeginStep(frame.Frame)
	edit(frame, ed)
	text.EndStep()
	frame.TextModified = true

	require.True(t, fs.command(frame, CmdFileEdit, LeadParamMinus, 0, nil, nil, true))
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	return string(data)
}

func execute(t *testing.T, command Commands, rept LeadParam, count int, tpar *text.TPar) func(*Frame, *Editor) {
	return func(frame *Frame, ed *Editor) {
		_, ok := ed.Execute(frame, command, rept, count, tpar, true)
		require.True(t, ok)
	}
}

func TestEditingALineWithTabs(t *testing.T) {
	atCol := func(col int, then func(*Frame, *Editor)) func(*Frame, *Editor) {
		return func(frame *Frame, ed *Editor) {
			frame.Dot.Col = col
			then(frame, ed)
		}
	}
	const content = "one\na\tb\tc\nthree\n"
	tests := []struct {
		name string
		edit func(*Frame, *Editor)
		want string
	}{
		{"insert after the tabs", atCol(17, execute(t, CmdInsertText, LeadParamNone, 1, literalTpar("X"))), "a\tb\tXc"},
		{"insert a tab stop's worth", atCol(1, execute(t, CmdInsertText, LeadParamNone, 1, literalTpar("12345678"))),
			"12345678a\tb\tc"},
		{"insert so that the tabs miss their stops", atCol(1, execute(t, CmdInsertText, LeadParamNone, 1, literalTpar("X"))),
			"Xa       b       c"},
		{"insert inside a tab", atCol(4, execute(t, CmdInsertText, LeadParamNone, 1, literalTpar("12345678"))),
			"a  12345678\tb\tc"},
		{"overtype inside a tab", atCol(4, execute(t, CmdOvertypeText, LeadParamNone, 1, literalTpar("X"))), "a  X\tb\tc"},
		{"overtype the end of a tab", atCol(8, execute(t, CmdOvertypeText, LeadParamNone, 1, literalTpar("X"))), "a      Xb\tc"},
		{"delete a tab", atCol(2, execute(t, CmdDeleteChar, LeadParamPInt, 7, nil)), "ab       c"},
		{"delete part of a tab", atCol(4, execute(t, CmdDeleteChar, LeadParamPInt, 8, nil)), "a       c"},
		{"upper case", execute(t, CmdCaseUp, LeadParamPIndef, 0, nil), "A\tB\tC"},
		{"upper case inside a tab", atCol(3, execute(t, CmdCaseUp, LeadParamPInt, 9, nil)), "a\tB\tc"},
		{"edit case across tabs", execute(t, CmdCaseEdit, LeadParamPIndef, 0, nil), "A\tB\tC"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, "one\n"+tt.want+"\nthree\n", editing(t, "", content, tt.edit))
		})
	}
}

func TestTabsAreCopiedBetweenLines(t *testing.T) {
	const content = "a\tb\tc\n\nd\te\n"
	copySpan := func(command Commands) func(*Frame, *Editor) {
		return func(frame *Frame, ed *Editor) {
			from := text.MarkCreate(frame.LineFromNumber(1), 1, nil)
			to := text.MarkCreate(frame.LineFromNumber(1), 18, nil)
			require.NoError(t, spans.create(ed.codeStore(), "S", from, to))
			execute(t, command, LeadParamNone, 1, literalTpar("S"))(frame, ed)
		}
	}

	assert.Equal(t, "a\tb\tc\na\tb\tc\nd\te\n", editing(t, "", content, copySpan(CmdSpanCopy)))
	assert.Equal(t, "\na\tb\tc\nd\te\n", editing(t, "", content, copySpan(CmdSpanTransfer)))
	assert.Equal(t, "a\tb\tc\na\tb\tc\nd\te\n",
		editing(t, "", content, execute(t, CmdDittoUp, LeadParamPIndef, 0, nil)))
	assert.Equal(t, "a\tb\tc\nd\te\n\n",
		editing(t, "", content, execute(t, CmdSwapLine, LeadParamNone, 1, nil)))
}

func TestUndoneEditsLeaveTheFileAsItWas(t *testing.T) {
	contents := []string{
		"one\na\tb\t\tc\n\tthree\n",
		"caf\u00e9\n\xff\xfeb \u4e2d \xc3 \xa9c d\n\xe9three\n",
	}
	for _, edit := range []func(*Frame, *Editor){
		execute(t, CmdInsertText, LeadParamNone, 1, literalTpar("X")),
		execute(t, CmdDeleteLine, LeadParamPIndef, 0, nil),
		execute(t, CmdDeleteChar, LeadParamPInt, 5, nil),
		execute(t, CmdDeleteChar, LeadParamPIndef, 0, nil),
		func(frame *Frame, ed *Editor) {
			frame.Dot.Col = 12
			execute(t, CmdSplitLine, LeadParamNone, 1, nil)(frame, ed)
		},
	} {
		for _, content := range contents {
			saved := editing(t, "", content, func(frame *Frame, ed *Editor) {
				edit(frame, ed)
				text.EndStep()
				text.BeginStep(frame.Frame)
				require.True(t, frame.Undo())
			})
			assert.Equal(t, content, saved)
		}
	}
}

func TestTheOptionForNoTabsExpandsThem(t *testing.T) {
	saved := editing(t, "-T ", "one\na\tb\n\tthree\n", execute(t, CmdInsertText, LeadParamNone, 1, literalTpar("X")))

	assert.Equal(t, "one\nXa       b\n        three\n", saved)
}
