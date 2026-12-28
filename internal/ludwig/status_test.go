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

// messagesTo returns where the messages shown until the test ends are kept.
func messagesTo(t *testing.T) *[]string {
	t.Helper()
	old := showMessageText
	t.Cleanup(func() { showMessageText = old })
	shown := &[]string{}
	showMessageText = func(message string) { *shown = append(*shown, message) }
	return shown
}

func TestESInBothCommandSets(t *testing.T) {
	for _, oldCmds := range []bool{true, false} {
		frame, ed, ft := commandFrame(t, "one", "two")
		FileData.OldCmds = oldCmds
		CmdTable.LoadKeysAndNames(oldCmds)
		frame.Dot = text.MarkCreate(frame.LineFromNumber(2), 3, frame.Dot)
		frame.TextModified = true
		before, marks := frameText(frame), frameMarks(frame)

		after, ok := runCommands(t, frame, ed, "ES")

		assert.True(t, ok)
		assert.Same(t, frame, after)
		assert.Equal(t, text.Error("Frame LUDWIG, no file: line 2, column 3, modified, insert"), ft.Shown())
		assert.Equal(t, before, frameText(frame))
		assert.Equal(t, marks, frameMarks(frame))
	}
}

func TestESTakesNoLeadingParameter(t *testing.T) {
	frame, ed, _ := commandFrame(t, "one")

	_, ok := runCommands(t, frame, ed, "2ES")

	assert.False(t, ok)
}

func TestESShowsTheKeyboardMode(t *testing.T) {
	frame, _, _ := commandFrame(t, "one")
	for mode, want := range map[keyboardMode]string{
		modeInsert: "insert", modeOvertype: "overtype", modeCommand: "command",
	} {
		editMode = mode
		assert.True(t, strings.HasSuffix(frameStatus(frame, 80), ", "+want), want)
	}
}

func TestESShowsWhetherTheFileHasChanged(t *testing.T) {
	frame, fs, dir, _ := fileTest(t)
	path := filepath.Join(dir, "f.txt")
	writeFile(t, path, "a\n")
	require.True(t, fs.command(frame, CmdFileEdit, LeadParamNone, 0, nil, literalTpar(path), true))
	assert.Equal(t, path+": line 1, column 1, unmodified, insert", frameStatus(frame, maxInt))

	insertText(t, frame, "x")
	assert.Equal(t, path+": line 1, column 2, modified, insert", frameStatus(frame, maxInt))

	require.True(t, fs.command(frame, CmdFileSave, LeadParamNone, 1, nil, nil, true))
	assert.Equal(t, path+": line 1, column 2, unmodified, insert", frameStatus(frame, maxInt))
}

func TestESNamesAFileOnlyRead(t *testing.T) {
	frame, fs, dir, _ := fileTest(t)
	path := filepath.Join(dir, "f.txt")
	writeFile(t, path, "a\n")
	require.True(t, fs.command(frame, CmdFileInput, LeadParamNone, 0, nil, literalTpar(path), true))

	assert.True(t, strings.HasPrefix(frameStatus(frame, maxInt), path+": line "))
}

func TestESNamesAFileFromTheCurrentDirectory(t *testing.T) {
	frame, fs, dir, _ := fileTest(t)
	here := filepath.Join(dir, "here")
	require.NoError(t, os.MkdirAll(filepath.Join(here, "sub"), 0o700))
	require.NoError(t, os.Mkdir(filepath.Join(dir, "here2"), 0o700))
	t.Chdir(here)
	for _, tc := range []struct{ path, want string }{
		{"f.txt", "f.txt"},
		{"sub/f.txt", "sub/f.txt"},
		{"..f.txt", "..f.txt"},
		{"../f.txt", filepath.Join(dir, "f.txt")},
		{"../here2/f.txt", filepath.Join(dir, "here2", "f.txt")},
	} {
		writeFile(t, tc.path, "a\n")
		require.True(t, fs.command(frame, CmdFileInput, LeadParamNone, 0, nil, literalTpar(tc.path), true))

		got := frameStatus(frame, maxInt)

		assert.True(t, strings.HasPrefix(got, tc.want+": line "), got)
		require.True(t, fs.command(frame, CmdFileInput, LeadParamMinus, 0, nil, nil, true))
	}
}

func TestESInTheDirectoryListing(t *testing.T) {
	frame, ed, ft := commandFrame(t)
	dir := t.TempDir()

	listing, ok := runCommands(t, frame, ed, "FD'"+dir+"' ES")

	require.True(t, ok)
	require.Equal(t, "FILEDIR", listing.Span.Name)
	assert.Contains(t, ft.Messages(), "Frame FILEDIR, no file: line ")
	assert.Contains(t, ft.Messages(), ", read-only, insert")
}

func TestESCutsTheStartOfALongFileName(t *testing.T) {
	const rest = ": line 1, column 1, unmodified, insert"
	for _, tc := range []struct {
		name, file string
		room       int
		want       string
	}{
		{"JustFits", "/home/me/f.txt", 14, "/home/me/f.txt"},
		{"TooLong", "/home/me/f.txt", 13, "...e/me/f.txt"},
		{"WideCharacters", "/家家家/家.txt", 12, "...家/家.txt"},
		{"HalfAWideCharacter", "/家家家/家.txt", 11, ".../家.txt"},
		{"CombiningMark", "/home/me\u0301/f.txt", 10, "...e\u0301/f.txt"},
		{"CombiningMarkWithoutItsCharacter", "/home/me\u0301/fi.txt", 10, ".../fi.txt"},
		{"NarrowScreen", "/home/me/f.txt", 1, "...e/f.txt"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, _, _ := commandFrame(t, "one")
			frame.TextModified = false
			frame.outputFile = &files.File{Filename: tc.file}

			assert.Equal(t, tc.want+rest, frameStatus(frame, tc.room+len(rest)))
		})
	}
}

func TestESFillsOneRowWithALongFileName(t *testing.T) {
	frame, ed, ft := commandFrame(t, "one")
	frame.outputFile = &files.File{Filename: strings.Repeat("/directory", 20) + "/f.txt"}
	Screen.Fixup(frame)

	_, ok := runCommands(t, frame, ed, "ES")

	require.True(t, ok)
	assert.Equal(t, terminal.TerminalInfo.Height, Screen.MsgRow)
	assert.Len(t, string(ft.Shown()), terminal.TerminalInfo.Width-1)
	assert.Contains(t, string(ft.Shown()), "/f.txt: line 1,")
}

func TestESInBatchModeShowsTheWholeName(t *testing.T) {
	frame, ed, _ := commandFrame(t, "one")
	shown := messagesTo(t)
	terminal.LudwigMode = terminal.LudwigBatch
	name := strings.Repeat("/directory", 20) + "/f.txt"
	frame.TextModified = false
	frame.outputFile = &files.File{Filename: name}

	_, ok := runCommands(t, frame, ed, "ES")

	assert.True(t, ok)
	assert.Equal(t, []string{name + ": line 1, column 1, unmodified, insert"}, *shown)
}

func TestESRemovesSearchMarks(t *testing.T) {
	frame, ed, ft := searchCommandFrame(t, "x ab ab", "ab")
	run(t, frame, ed, ft, "G/ab/")
	require.NotNil(t, Screen.searchFrame)

	_, ok := runCommands(t, frame, ed, "ES")

	require.True(t, ok)
	assert.Nil(t, Screen.searchFrame)
	assert.Empty(t, markedText(ft, frame))
}
