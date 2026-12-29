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
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// roundTrips are files to edit and save. The tests edit only the first line of
// each.
var roundTrips = []struct {
	name    string
	content string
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
	},
	{
		name:    "TrailingBlanks",
		content: "edit\none \ntwo\t\n  \n\t\n",
	},
	{
		name:    "MixedLineBreaks",
		content: "edit\none\r\ntwo\nthree\r\n",
	},
	{
		name:    "OtherLineBreaks",
		content: "edit\none\rtwo\n",
	},
	{
		name:    "ControlCharacters",
		content: "edit\n\f\none\vtwo\x00\n",
	},
	{
		name:    "NoFinalLineBreak",
		content: "edit\none",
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

			test(t, frame, fs, path, "X"+tt.content)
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
	const rest = "\tone \n\t\ttwo\r\nthree  four\tfive\t\n  \tsix\n        seven"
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
	frame, ed, _ := commandFrame(t)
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
		{"insert before the tabs", atCol(1, execute(t, CmdInsertText, LeadParamNone, 1, literalTpar("X"))),
			"Xa\tb\tc"},
		{"insert inside a tab", atCol(4, execute(t, CmdInsertText, LeadParamNone, 1, literalTpar("12345678"))),
			"a  12345678\tb\tc"},
		{"overtype inside a tab", atCol(4, execute(t, CmdOvertypeText, LeadParamNone, 1, literalTpar("X"))), "a  X\tb\tc"},
		{"overtype the end of a tab", atCol(8, execute(t, CmdOvertypeText, LeadParamNone, 1, literalTpar("X"))), "a      Xb\tc"},
		{"delete a tab", atCol(2, execute(t, CmdDeleteChar, LeadParamPInt, 7, nil)), "ab\tc"},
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

// TestWhatAnEditKeepsOfALine edits files with trailing blanks and unusual line
// breaks. Dot starts on the second line.
func TestWhatAnEditKeepsOfALine(t *testing.T) {
	run := func(t *testing.T, commands string) func(*Frame, *Editor) {
		return func(frame *Frame, ed *Editor) {
			_, ok := runCommands(t, frame, ed, commands)
			require.True(t, ok, commands)
		}
	}
	for _, tt := range []struct {
		name     string
		content  string
		commands string
		want     string
	}{
		{"trailing blanks stay", "a \nb \t \nc \n", "i/x/", "a \nxb \t \nc \n"},
		{"and stay on a line only moved through", "a \nb \nc \n", "zd 5zr zc", "a \nb \nc \n"},
		{"a trailing tab that text is put after stays", "a\nb\t\nc\n", "8zri/x/", "a\nb\tx\nc\n"},
		{"spaces of an edited line stay", "\ta\n        b\n        c\n", "10zri/x/", "\ta\n        b x\n        c\n"},
		{"an unusual break stays", "a\nb \r\nc\n", "i/x/", "a\nxb \r\nc\n"},
		{"splitting gives it to the rest", "a\nbc\r\nd\n", "zr sl", "a\nb\nc\r\nd\n"},
		{"unless there is no rest", "a\nb \r\nd\n", "2zr sl i/x/", "a\nb \r\nx\nd\n"},
		{"a missing final break stays missing", "a\nb", "i/x/", "a\nxb"},
		{"in the last of the lines a split makes", "a\nbc", "zr sl", "a\nb\nc"},
		{"even an empty one", "a\nb ", "2zr sl i/x/", "a\nb \nx"},
		{"but not once a line follows", "a\nb ", "zc i/x/", "a\nb \nx\n"},
		{"deleting the last line", "a\nb", "k", "a\n"},
		{"inserting lines before it", "a\nb", "l i/x/", "a\nx\nb"},
		{"undo brings all of it back", "a \nb \t\r\nc\t", "i/x/ zd i/y/ uu", "a \nb \t\r\nc\t"},
		{"undoing a split", "a\nb \t", "zr sl uu", "a\nb \t"},
		{"undoing a deletion", "a\nb \t\r\nc ", "2k uu", "a\nb \t\r\nc "},
		{"redoing one", "a\nb \t\r\nc ", "2k uu -uu", "a\n"},
		{"swapping twice", "a\nb \r\nc \nd\n", "sw zu sw", "a\nb \r\nc \nd\n"},
		{"swapping, undone", "a\nb \r\nc \nd\n", "sw uu", "a\nb \r\nc \nd\n"},
		{"swapping, undone and redone", "a\nb \r\nc \nd\n", "sw uu -uu", "a\nc \nb \r\nd\n"},
		{"swapping with an empty line", "a\nb \r\n\nd\n", "sw", "a\n\nb \r\nd\n"},
		{"swapped lines", "a\nb \r\nc \nd\n", "sw", "a\nc \nb \r\nd\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, editing(t, "", tt.content, run(t, tt.commands)))
		})
	}
}

func TestPuttingLinesBeforeALineLeavesItAsItWas(t *testing.T) {
	const (
		first = "\tone \n"
		line  = "        two \t \r\n"
		rest  = "three \nfour\t"
	)
	for _, tt := range []struct {
		name     string
		commands string
		want     string
	}{
		{"splitting", "sl", first + "\n" + line + rest},
		{"swapping", "-sw", line + first + rest},
		{"swapping before the last", "zu sw", line + first + rest},
		{"copying", "1m a @1sd/x/ -a sc/x/", first + "        two \t \n" + line + rest},
		{"transferring", "1m a @1sd/x/ -2a st/x/", line + first + rest},
	} {
		t.Run(tt.name, func(t *testing.T) {
			commands := func(commands string) func(*Frame, *Editor) {
				return func(frame *Frame, ed *Editor) {
					_, ok := runCommands(t, frame, ed, commands)
					require.True(t, ok, commands)
				}
			}
			content := first + line + rest
			assert.Equal(t, tt.want, editing(t, "", content, commands(tt.commands)))
			assert.Equal(t, content, editing(t, "", content, commands(tt.commands+" >uu")), "undone")
			assert.Equal(t, tt.want, editing(t, "", content, commands(tt.commands+" >uu <uu")), "redone")
		})
	}

	t.Run("pasting", func(t *testing.T) {
		saved := editing(t, "", first+line+rest, func(frame *Frame, _ *Editor) {
			require.NoError(t, insertPaste(frame, terminal.Paste{Text: "a\nb\n"}))
		})
		assert.Equal(t, first+"a\nb\n"+line+rest, saved)
	})
}

func TestJoinedLinesKeepTheLastBreak(t *testing.T) {
	join := func(frame *Frame, _ *Editor) {
		next := frame.Dot.Line.Next()
		require.True(t, text.Remove(&text.Mark{Line: frame.Dot.Line, Col: 2}, &text.Mark{Line: next, Col: 1}))
	}
	assert.Equal(t, "a \nbc \r\nd\n", editing(t, "", "a \nb\nc \r\nd\n", join))
	assert.Equal(t, "a \nbc \nd\n", editing(t, "", "a \nb\r\nc \nd\n", join))
	assert.Equal(t, "a \nbc", editing(t, "", "a \nb \nc", join))
}

func TestFileSettingsWhenSaving(t *testing.T) {
	const linesBefore = 200
	for _, tt := range []struct {
		options, content, want string
		page                   bool
	}{
		{"-z -e crlf -n", "a \nb \nc \nd ", "a\r\nb\r\nc\r\nd\r\n", false},
		{"-N", "a\nb\n\n\n", "a\nb", false},
		{"-N", "a\nb\n\n\n", "a\nb", true},
		{"-z", "a \nb\n  ", "a\nb\n", true},
		{"-n", "a\nb", "a\nb\n", true},
		{"-e cr", "a\nb\n", "a\rb\r", true},
	} {
		tt.content = strings.Repeat("-\n", linesBefore) + tt.content
		lineBreak := strings.TrimLeft(tt.want, "a")[:1]
		if strings.Contains(tt.want, "\r\n") {
			lineBreak = "\r\n"
		}
		tt.want = "X" + strings.Repeat("-"+lineBreak, linesBefore) + tt.want
		// What is not read into the frame gets them as well.
		for _, space := range []int{100, 100000} {
			frame, fs, dir, _ := fileTest(t)
			frame.SpaceLimit, frame.SpaceLeft = space, space
			path := filepath.Join(dir, "f.txt")
			writeFile(t, path, tt.content)
			require.True(t, fs.command(frame, CmdFileEdit, LeadParamNone, 0, nil, literalTpar(tt.options+" "+path), true))
			require.False(t, frame.TextModified, "opening a file does not edit it")
			require.Equal(t, space > linesBefore, frame.inputFileObj().EOF)
			insertText(t, frame, "X")
			if tt.page {
				frame.Dot = text.MarkCreate(frame.LastLine(), 1, frame.Dot)
				require.True(t, fs.Page(frame))
			}

			require.True(t, fs.command(frame, CmdFileSave, LeadParamNone, 0, nil, nil, true), "%+v", tt)
			assertFile(t, path, tt.want)

			frame.TextModified = true
			require.True(t, fs.command(frame, CmdFileEdit, LeadParamMinus, 0, nil, nil, true), "%+v", tt)
			assertFile(t, path, tt.want)
		}
	}
}
