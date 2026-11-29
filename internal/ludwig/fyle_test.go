// Tests for FileCommand: the FI, FO, FE, FK, FX, FGI, FGO, FGR, FGW and FR
// commands, and the slot checks behind them.

package ludwig

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// literalTpar returns a trailing parameter holding s literally, as the user
// would get by typing it between ' delimiters.
func literalTpar(s string) *TParObject {
	return &TParObject{Dlm: TpdLit, Len: len(s), Str: NewStrObjectFrom(s)}
}

// fileTest sets up a clean file table, the start-up frames, and a temporary
// directory to work in. It returns the LUDWIG frame and the directory.
func fileTest(t *testing.T) (*FrameObject, string, *fakeTerminal) {
	t.Helper()
	frame, _, ft := editorStructure(t)

	oldSlots, oldFileData := FileSlots, FileData
	t.Cleanup(func() {
		for _, f := range FileSlots.Files {
			if f != nil && f.OsFile != nil {
				f.OsFile.Close()
			}
		}
		FileSlots, FileData = oldSlots, oldFileData
	})
	FileSlots = FileState{}
	FileData.Versions = 1
	FileData.TabWidth = 8
	FileData.Space = MaxSpace

	return frame, t.TempDir(), ft
}

// frameText returns the lines of frame, excluding the null line.
func frameText(frame *FrameObject) []string {
	var out []string
	for line := frame.FirstGroup.FirstLine; line.FLink != nil; line = line.FLink {
		out = append(out, line.Str.Slice(1, line.Used))
	}
	return out
}

// insertText inserts s at Dot and marks the frame modified, as the I command
// does. TextInsertTpar on its own does not set TextModified.
func insertText(t *testing.T, frame *FrameObject, s string) {
	t.Helper()
	var ok bool
	frame.Marks[MarkEquals], ok = TextInsertTpar(literalTpar(s), frame.Dot, frame.Marks[MarkEquals])
	require.True(t, ok, "insert %q", s)
	frame.TextModified = true
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
}

func TestFileCommandInput(t *testing.T) {
	t.Run("ReadsFileIntoFrame", func(t *testing.T) {
		frame, dir, _ := fileTest(t)
		path := filepath.Join(dir, "in.txt")
		writeFile(t, path, "one\ntwo\nthree\n")

		ok := FileCommand(frame, CmdFileInput, LeadParamNone, 0, literalTpar(path), true)

		require.True(t, ok)
		assert.NotZero(t, frame.InputFile, "frame should have an input file")
		assert.Equal(t, []string{"one", "two", "three"}, frameText(frame))
	})

	t.Run("SecondInputFileRejected", func(t *testing.T) {
		frame, dir, ft := fileTest(t)
		path := filepath.Join(dir, "in.txt")
		writeFile(t, path, "one\n")
		require.True(t, FileCommand(frame, CmdFileInput, LeadParamNone, 0, literalTpar(path), true))

		ok := FileCommand(frame, CmdFileInput, LeadParamNone, 0, literalTpar(path), true)

		assert.False(t, ok)
		assert.Equal(t, MsgFileAlreadyOpen, ft.Row(24))
	})

	t.Run("MissingFileFails", func(t *testing.T) {
		frame, dir, _ := fileTest(t)

		ok := FileCommand(frame, CmdFileInput, LeadParamNone, 0, literalTpar(filepath.Join(dir, "nope")), true)

		assert.False(t, ok)
		assert.Zero(t, frame.InputFile, "no input file should be attached")
	})

	t.Run("CloseWithMinus", func(t *testing.T) {
		frame, dir, _ := fileTest(t)
		path := filepath.Join(dir, "in.txt")
		writeFile(t, path, "one\n")
		require.True(t, FileCommand(frame, CmdFileInput, LeadParamNone, 0, literalTpar(path), true))
		slot := frame.InputFile

		ok := FileCommand(frame, CmdFileInput, LeadParamMinus, 0, nil, true)

		require.True(t, ok)
		assert.Zero(t, frame.InputFile, "input file should be detached")
		assert.Nil(t, FileSlots.Files[slot], "slot should be freed")
	})

	t.Run("CloseWithNoFileFails", func(t *testing.T) {
		frame, _, ft := fileTest(t)

		ok := FileCommand(frame, CmdFileInput, LeadParamMinus, 0, nil, true)

		assert.False(t, ok)
		assert.Equal(t, MsgNoFileOpen, ft.Row(24))
	})
}

func TestFileCommandOutput(t *testing.T) {
	t.Run("WritesFrameOnClose", func(t *testing.T) {
		frame, dir, _ := fileTest(t)
		path := filepath.Join(dir, "out.txt")
		require.True(t, FileCommand(frame, CmdFileOutput, LeadParamNone, 0, literalTpar(path), true))
		insertText(t, frame, "hello")

		require.True(t, FileCommand(frame, CmdFileOutput, LeadParamMinus, 0, nil, true))

		got, err := os.ReadFile(path)
		require.NoError(t, err)
		assert.Equal(t, "hello\n", string(got))
		assert.Zero(t, frame.OutputFile, "output file should be detached")
	})

	t.Run("KillDeletesOutput", func(t *testing.T) {
		frame, dir, _ := fileTest(t)
		path := filepath.Join(dir, "out.txt")
		require.True(t, FileCommand(frame, CmdFileOutput, LeadParamNone, 0, literalTpar(path), true))

		ok := FileCommand(frame, CmdFileKill, LeadParamNone, 0, nil, true)

		require.True(t, ok)
		assert.NoFileExists(t, path, "a killed output file should not be created")
		assert.Zero(t, frame.OutputFile)
	})

	t.Run("KillWithNoOutputFails", func(t *testing.T) {
		frame, _, ft := fileTest(t)

		ok := FileCommand(frame, CmdFileKill, LeadParamNone, 0, nil, true)

		assert.False(t, ok)
		assert.Equal(t, MsgNoFileOpen, ft.Row(24))
	})
}

func TestFileCommandEdit(t *testing.T) {
	frame, dir, _ := fileTest(t)
	path := filepath.Join(dir, "edit.txt")
	writeFile(t, path, "a\nb\n")

	require.True(t, FileCommand(frame, CmdFileEdit, LeadParamNone, 0, literalTpar(path), true))
	assert.NotZero(t, frame.InputFile, "edit should attach an input file")
	assert.NotZero(t, frame.OutputFile, "edit should attach an output file")
	assert.Equal(t, []string{"a", "b"}, frameText(frame))

	// Change the text, then close the edit: the change is written back and
	// the original is kept as a backup.
	insertText(t, frame, "x")
	require.True(t, FileCommand(frame, CmdFileEdit, LeadParamMinus, 0, nil, true))

	got, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "xa\nb\n", string(got))
	backup, err := os.ReadFile(path + "~1")
	require.NoError(t, err, "a backup of the original should be kept")
	assert.Equal(t, "a\nb\n", string(backup))
}

func TestFileCommandGlobalReadWrite(t *testing.T) {
	t.Run("ReadFromGlobalInput", func(t *testing.T) {
		frame, dir, _ := fileTest(t)
		path := filepath.Join(dir, "g.txt")
		writeFile(t, path, "1\n2\n3\n")
		require.True(t, FileCommand(frame, CmdFileGlobalInput, LeadParamNone, 0, literalTpar(path), true))

		ok := FileCommand(frame, CmdFileRead, LeadParamNone, 2, nil, true)

		require.True(t, ok)
		assert.Equal(t, []string{"1", "2"}, frameText(frame), "two lines should be read")
	})

	t.Run("ReadWithoutGlobalInputFails", func(t *testing.T) {
		frame, _, ft := fileTest(t)

		ok := FileCommand(frame, CmdFileRead, LeadParamNone, 1, nil, true)

		assert.False(t, ok)
		assert.Equal(t, MsgNoFileOpen, ft.Row(24))
	})

	t.Run("WriteToGlobalOutput", func(t *testing.T) {
		frame, dir, _ := fileTest(t)
		path := filepath.Join(dir, "gout.txt")
		insertText(t, frame, "line")
		frame.Dot = MarkCreate(frame.FirstGroup.FirstLine, 1, frame.Dot)
		require.True(t, FileCommand(frame, CmdFileGlobalOutput, LeadParamNone, 0, literalTpar(path), true))

		require.True(t, FileCommand(frame, CmdFileWrite, LeadParamNone, 1, nil, true))
		require.True(t, FileCommand(frame, CmdFileGlobalOutput, LeadParamMinus, 0, nil, true))

		got, err := os.ReadFile(path)
		require.NoError(t, err)
		assert.Equal(t, "line\n", string(got))
	})

	t.Run("WriteWithoutGlobalOutputFails", func(t *testing.T) {
		frame, _, ft := fileTest(t)

		ok := FileCommand(frame, CmdFileWrite, LeadParamNone, 1, nil, true)

		assert.False(t, ok)
		assert.Equal(t, MsgNoFileOpen, ft.Row(24))
	})
}

func TestFileCommandRewind(t *testing.T) {
	t.Run("RewindWithoutInputFails", func(t *testing.T) {
		frame, _, ft := fileTest(t)

		ok := FileCommand(frame, CmdFileRewind, LeadParamNone, 0, nil, true)

		assert.False(t, ok)
		assert.Equal(t, MsgNoFileOpen, ft.Row(24))
	})

	t.Run("RewindOutputFileFails", func(t *testing.T) {
		frame, dir, ft := fileTest(t)
		path := filepath.Join(dir, "out.txt")
		require.True(t, FileCommand(frame, CmdFileOutput, LeadParamNone, 0, literalTpar(path), true))
		// Make the output slot the frame's "input" file, which FR rejects.
		frame.InputFile = frame.OutputFile

		ok := FileCommand(frame, CmdFileRewind, LeadParamNone, 0, nil, true)

		assert.False(t, ok)
		assert.Equal(t, MsgNotInputFile, ft.Row(24))
	})
}

// requireFilesInStep checks that frame's file pointers match its slots.
func requireFilesInStep(t *testing.T, frame *FrameObject) {
	t.Helper()
	require.Same(t, FileSlots.Files[frame.InputFile], frame.InputFileObj(), "input file should match slot %d", frame.InputFile)
	require.Same(t, FileSlots.Files[frame.OutputFile], frame.OutputFileObj(), "output file should match slot %d", frame.OutputFile)
}

func TestFrameFilesStayInStep(t *testing.T) {
	t.Run("InputOpenAndClose", func(t *testing.T) {
		frame, dir, _ := fileTest(t)
		path := filepath.Join(dir, "in.txt")
		writeFile(t, path, "one\n")

		require.True(t, FileCommand(frame, CmdFileInput, LeadParamNone, 0, literalTpar(path), true))
		require.NotNil(t, frame.InputFileObj())
		assert.Equal(t, path, frame.InputFileObj().Filename)
		requireFilesInStep(t, frame)

		require.True(t, FileCommand(frame, CmdFileInput, LeadParamMinus, 0, nil, true))
		assert.Nil(t, frame.InputFileObj(), "closing should detach the input file")
		requireFilesInStep(t, frame)
	})

	t.Run("EditAttachesBoth", func(t *testing.T) {
		frame, dir, _ := fileTest(t)
		path := filepath.Join(dir, "edit.txt")
		writeFile(t, path, "a\n")

		require.True(t, FileCommand(frame, CmdFileEdit, LeadParamNone, 0, literalTpar(path), true))
		require.NotNil(t, frame.InputFileObj())
		require.NotNil(t, frame.OutputFileObj())
		assert.False(t, frame.InputFileObj().OutputFlag, "the input side should be the input file")
		assert.True(t, frame.OutputFileObj().OutputFlag, "the output side should be the output file")
		requireFilesInStep(t, frame)

		require.True(t, FileCommand(frame, CmdFileEdit, LeadParamMinus, 0, nil, true))
		assert.Nil(t, frame.InputFileObj())
		assert.Nil(t, frame.OutputFileObj())
		requireFilesInStep(t, frame)
	})

	t.Run("KillDetachesOutput", func(t *testing.T) {
		frame, dir, _ := fileTest(t)
		require.True(t, FileCommand(frame, CmdFileOutput, LeadParamNone, 0, literalTpar(filepath.Join(dir, "o")), true))
		requireFilesInStep(t, frame)

		require.True(t, FileCommand(frame, CmdFileKill, LeadParamNone, 0, nil, true))
		assert.Nil(t, frame.OutputFileObj())
		requireFilesInStep(t, frame)
	})
}

func TestFileSlotChecks(t *testing.T) {
	t.Run("checkSlotAllocation", func(t *testing.T) {
		assert.NoError(t, checkSlotAllocation(0, false))
		assert.NoError(t, checkSlotAllocation(3, true))
		assert.ErrorIs(t, checkSlotAllocation(0, true), errNoFileOpen)
		assert.ErrorIs(t, checkSlotAllocation(3, false), errFileAlreadyOpen)
	})

	t.Run("checkSlotUsage", func(t *testing.T) {
		fileTest(t)
		FileSlots.Files[2] = &FileObject{}
		assert.NoError(t, checkSlotUsage(2, true))
		assert.ErrorIs(t, checkSlotUsage(3, true), errNoFileOpen)
		assert.ErrorIs(t, checkSlotUsage(2, false), errFileAlreadyOpen)
		assert.ErrorIs(t, checkSlotUsage(0, true), errNoFileOpen, "slot 0 is never allocated")
	})

	t.Run("checkSlotDirection", func(t *testing.T) {
		fileTest(t)
		FileSlots.Files[1] = &FileObject{OutputFlag: false}
		FileSlots.Files[2] = &FileObject{OutputFlag: true}
		assert.NoError(t, checkSlotDirection(1, false))
		assert.NoError(t, checkSlotDirection(2, true))
		assert.ErrorIs(t, checkSlotDirection(1, true), errNotOutputFile)
		assert.ErrorIs(t, checkSlotDirection(2, false), errNotInputFile)
	})

	t.Run("getFreeSlot", func(t *testing.T) {
		fileTest(t)
		FileSlots.Files[1] = &FileObject{}

		slot, err := getFreeSlot(0)
		require.NoError(t, err)
		assert.Equal(t, 2, slot, "the first unused slot should be returned")

		slot, err = getFreeSlot(2)
		require.NoError(t, err)
		assert.Equal(t, 3, slot, "the slot being excluded should be skipped")

		for i := 1; i <= MaxFiles; i++ {
			FileSlots.Files[i] = &FileObject{}
		}
		_, err = getFreeSlot(0)
		assert.ErrorIs(t, err, errNoMoreFilesAllowed)
	})
}
