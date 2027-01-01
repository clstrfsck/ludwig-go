package ludwig

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// editedFile gives frame a file to edit that holds "a", and puts "x" before
// it.
func editedFile(t *testing.T, fs *FileState, frame *Frame, path string) {
	t.Helper()
	writeFile(t, path, "a\n")
	require.True(t, fs.command(frame, CmdFileEdit, LeadParamNone, 0, nil, literalTpar(path), true))
	insertText(t, frame, "x")
}

func newNamedFrame(t *testing.T, name string) *Frame {
	t.Helper()
	frame, ok := FrameEdit(nil, name)
	require.True(t, ok)
	return frame
}

func TestClosingWithNothingToSaveAsksNothing(t *testing.T) {
	frame, fs, dir, ft := fileTest(t)
	path := filepath.Join(dir, "f.txt")
	writeFile(t, path, "a\n")
	require.True(t, fs.command(frame, CmdFileEdit, LeadParamNone, 0, nil, literalTpar(path), true))
	for span := range spans.frames() {
		if span.Frame.Options.Has(text.OptSpecialFrame) {
			span.Frame.TextModified = true
		}
	}
	emptied := newNamedFrame(t, "EMPTIED")
	emptied.TextModified = true
	ft.idle = func() { t.Error("a question was asked") }

	_, settled, err := settleEdits(frame, fs)

	require.NoError(t, err)
	assert.True(t, settled)
}

func TestClosingAsksAboutAnEditedFile(t *testing.T) {
	for _, tc := range []struct {
		name     string
		keys     []int
		settled  bool
		modified bool
		saved    string
	}{
		{"Save", []int{'S'}, true, false, "xa\n"},
		{"SaveInLowerCase", []int{'s'}, true, false, "xa\n"},
		{"Discard", []int{'d'}, true, false, "a\n"},
		{"Cancel", []int{'c'}, false, true, "a\n"},
		{"Escape", []int{terminal.ESC}, false, true, "a\n"},
		{"Interrupt", []int{3}, false, true, "a\n"},
		{"OtherKeysAskAgain", []int{'y', 13, terminal.PasteKey, terminal.CloseKey, 'd'}, true, false, "a\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, fs, dir, ft := fileTest(t)
			path := filepath.Join(dir, "f.txt")
			editedFile(t, fs, frame, path)
			ft.pastes = []terminal.Paste{{Text: "d"}}
			var asked string
			ft.idle = func() {
				asked = ft.Messages()
				ft.idle = nil
				ft.Type(tc.keys...)
			}

			shown, settled, err := settleEdits(frame, fs)

			require.NoError(t, err)
			assert.Contains(t, asked, "Save changes to f.txt? S(ave),D(iscard),C(ancel)")
			assert.Same(t, frame, shown)
			assert.Equal(t, tc.settled, settled)
			assert.Equal(t, tc.modified, frame.TextModified)
			assert.Equal(t, tc.saved, readFile(t, path))
			assert.NotContains(t, ft.Messages(), "Save changes", "the question should be cleared")
		})
	}
}

func TestDiscardedEditsLeaveNoFileBehind(t *testing.T) {
	frame, fs, dir, ft := fileTest(t)
	path := filepath.Join(dir, "f.txt")
	editedFile(t, fs, frame, path)
	ft.Type('d')
	_, settled, err := settleEdits(frame, fs)
	require.NoError(t, err)
	require.True(t, settled)

	keepWindupState(t)
	LudwigAborted = false
	require.True(t, QuitCloseFiles(fs))

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	assert.Len(t, entries, 1)
	assert.Equal(t, "a\n", readFile(t, path))
}

func TestClosingAsksOnceAboutSeveralFiles(t *testing.T) {
	frame, fs, dir, ft := fileTest(t)
	one, two := filepath.Join(dir, "one.txt"), filepath.Join(dir, "two.txt")
	editedFile(t, fs, frame, one)
	editedFile(t, fs, newNamedFrame(t, "OTHER"), two)
	var asked string
	ft.idle = func() { asked = ft.Messages(); ft.idle = nil; ft.Type('s') }

	_, settled, err := settleEdits(frame, fs)

	require.NoError(t, err)
	assert.True(t, settled)
	assert.Contains(t, asked, "Save changes to 2 files?")
	assert.Equal(t, "xa\n", readFile(t, one))
	assert.Equal(t, "xa\n", readFile(t, two))
}

func TestClosingAsksAboutAnEmptiedFrameOnlyIfItHadAFile(t *testing.T) {
	for _, tc := range []struct {
		name, commands, state string
		asks                  bool
	}{
		{"HadAFile", "fo'new' fk i'a' k", "modified", true},
		{"NeverHadAFile", "i'a' k", "unmodified", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, _, dir, _ := openTest(t)
			t.Chdir(dir)
			frame, ed, ft := commandFrame(t)
			for command := range strings.FieldsSeq(tc.commands) {
				_, ok := runStep(t, frame, ed, command)
				require.True(t, ok, command)
			}
			require.Empty(t, frameText(frame))
			require.True(t, frame.TextModified)
			assert.Contains(t, frameStatus(frame, maxInt), ", "+tc.state+",")
			Screen.ClearMsgs(false)
			asked := false
			ft.idle = func() { asked = true; ft.idle = nil; ft.Type('c') }

			_, settled, err := settleEdits(frame, ed.Files())

			require.NoError(t, err)
			assert.Equal(t, tc.asks, asked)
			assert.Equal(t, !tc.asks, settled)
		})
	}
}

func TestClosingAsksAboutTextWithNoFile(t *testing.T) {
	setUp := func(t *testing.T, keys ...int) (shown, scratch, file *Frame, settled bool, path string) {
		frame, fs, dir, ft := fileTest(t)
		path = filepath.Join(dir, "f.txt")
		editedFile(t, fs, frame, path)
		scratch = newNamedFrame(t, "SCRATCH")
		insertText(t, scratch, "text")
		Screen.Fixup(frame)
		var asked string
		ft.idle = func() { asked = ft.Messages(); ft.idle = nil; ft.Type(keys...) }
		shown, settled, err := settleEdits(frame, fs)
		require.NoError(t, err)
		assert.Contains(t, asked, "SCRATCH has no output file. D(iscard) its edits,C(ancel)")
		return shown, scratch, frame, settled, path
	}

	t.Run("CancellingLeavesTheUserInIt", func(t *testing.T) {
		shown, scratch, _, settled, _ := setUp(t, 's', 'c')
		assert.False(t, settled)
		assert.Same(t, scratch, shown)
	})
	t.Run("CancellingALaterQuestionDiscardsNothing", func(t *testing.T) {
		_, scratch, file, settled, _ := setUp(t, 'd', 'c')
		assert.False(t, settled)
		assert.True(t, scratch.TextModified)
		assert.True(t, file.TextModified)
	})
	t.Run("TheFileCanStillBeSaved", func(t *testing.T) {
		_, _, _, settled, path := setUp(t, 'd', 's')
		assert.True(t, settled)
		assert.Equal(t, "xa\n", readFile(t, path))
	})
}

func TestAFileThatCannotBeSavedStopsTheClose(t *testing.T) {
	frame, fs, dir, ft := fileTest(t)
	path := filepath.Join(dir, "f.txt")
	editedFile(t, fs, frame, path)
	require.NoError(t, fs.Files[frame.OutputFile].OsFile.Close())
	ft.Type('s')

	frame, ok := closeCommand(frame, fs)

	assert.False(t, ok)
	assert.True(t, frame.TextModified)
	assert.Equal(t, "a\n", readFile(t, path))
	assert.Contains(t, ft.Messages(), string(MsgNotAllSaved))
}

func TestClosingAbandonsAPrompt(t *testing.T) {
	ft := useFakeTerminal(t, 40, 5)
	ft.TypeString("ab")
	ft.Type(terminal.CloseKey)

	terminal.GetInput("File : ", 20)

	assert.True(t, terminal.Interrupted())
	assert.Equal(t, []int{terminal.CloseKey}, ft.keys, "the command loop should read it next")
}
