// Tests for FileCommand: the FI, FO, FE, FK, FX, FGI, FGO, FGR, FGW and FR
// commands, and the slot checks behind them.

package ludwig

import (
	"fmt"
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

// literalTpar returns a trailing parameter holding s literally, as the user
// would get by typing it between ' delimiters.
func literalTpar(s string) *text.TPar {
	str := text.NewStrFrom(s)
	return &text.TPar{Dlm: text.TpdLit, Len: str.Len(), Str: str}
}

// promptTpar returns the parameter that prompts for one.
func promptTpar() *text.TPar {
	return &text.TPar{Dlm: text.TpdPrompt, Str: text.EmptyStr()}
}

// closeFilesAfter closes any files of fs still open at the end of the test.
func closeFilesAfter(t testing.TB, fs *FileState) {
	t.Cleanup(func() {
		for _, f := range fs.Files {
			if f != nil && f.OsFile != nil {
				f.OsFile.Close()
			}
		}
	})
}

// fileTest sets up the start-up frames, with an empty file table, and a
// temporary directory to work in.
func fileTest(t testing.TB) (*Frame, *FileState, string, *fakeTerminal) {
	t.Helper()
	frame, ed, ft := editorStructure(t)
	fs := ed.Files()

	oldFileData := FileData
	closeFilesAfter(t, fs)
	t.Cleanup(func() { FileData = oldFileData })
	FileData.Versions = 1
	FileData.TabWidth = 0
	FileData.Space = MaxSpace
	Defaults.Options.Set(text.OptHighlight)
	frame.Options.Set(text.OptHighlight)

	return frame, fs, t.TempDir(), ft
}

// frameText returns the lines of frame, excluding the null line.
func frameText(frame *Frame) []string {
	var out []string
	for line := frame.FirstLine(); line.Next() != nil; line = line.Next() {
		out = append(out, line.Str.Slice(1, line.Used))
	}
	return out
}

// insertText inserts s at Dot and marks the frame modified, as the I command
// does. TextInsertTpar on its own does not set TextModified.
func insertText(t *testing.T, frame *Frame, s string) {
	t.Helper()
	var err error
	frame.Marks[text.MarkEquals], err = text.InsertTpar(literalTpar(s), frame.Dot, frame.Marks[text.MarkEquals])
	require.NoError(t, err, "insert %q", s)
	frame.TextModified = true
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
}

func TestFileCommandInput(t *testing.T) {
	t.Run("ReadsFileIntoFrame", func(t *testing.T) {
		frame, fs, dir, _ := fileTest(t)
		path := filepath.Join(dir, "in.txt")
		writeFile(t, path, "one\ntwo\nthree\n")

		ok := fs.command(frame, CmdFileInput, LeadParamNone, 0, nil, literalTpar(path), true)

		require.True(t, ok)
		assert.NotZero(t, frame.InputFile, "frame should have an input file")
		assert.Equal(t, []string{"one", "two", "three"}, frameText(frame))
	})

	t.Run("DefaultSpaceReadsALargeFileWhole", func(t *testing.T) {
		_, fs, dir, _ := fileTest(t)
		FileData.Space = defaultSpace
		frame, ok := FrameEdit(nil, "LARGE")
		require.True(t, ok)
		lines := make([]string, 20000)
		for i := range lines {
			lines[i] = fmt.Sprintf("line %06d of a file larger than a frame once held", i+1)
		}
		path := filepath.Join(dir, "large.txt")
		writeFile(t, path, strings.Join(lines, "\n")+"\n")

		require.True(t, fs.command(frame, CmdFileInput, LeadParamNone, 0, nil, literalTpar(path), true))

		assert.True(t, fs.Files[frame.InputFile].EOF, "the whole file should be read")
		assert.Equal(t, lines, frameText(frame))
	})

	t.Run("SecondInputFileRejected", func(t *testing.T) {
		frame, fs, dir, ft := fileTest(t)
		path := filepath.Join(dir, "in.txt")
		writeFile(t, path, "one\n")
		require.True(t, fs.command(frame, CmdFileInput, LeadParamNone, 0, nil, literalTpar(path), true))

		ok := fs.command(frame, CmdFileInput, LeadParamNone, 0, nil, literalTpar(path), true)

		assert.False(t, ok)
		assert.Equal(t, files.MsgFileAlreadyOpen, ft.Shown())
	})

	t.Run("MissingFileReportedOnce", func(t *testing.T) {
		// FilesysParse reports the open error itself and FileCreateOpen returns
		// ErrQuiet, so the message must not be shown a second time.
		frame, fs, dir, ft := fileTest(t)

		fs.command(frame, CmdFileInput, LeadParamNone, 0, nil, literalTpar(filepath.Join(dir, "missing")), true)

		// Any second message would leave extra text behind the first.
		assert.Regexp(t, `^Error opening \(.*missing\) as input$`, ft.Messages(),
			"the open error should be the only message shown")
	})

	t.Run("MissingFileFails", func(t *testing.T) {
		frame, fs, dir, _ := fileTest(t)

		ok := fs.command(frame, CmdFileInput, LeadParamNone, 0, nil, literalTpar(filepath.Join(dir, "nope")), true)

		assert.False(t, ok)
		assert.Zero(t, frame.InputFile, "no input file should be attached")
	})

	t.Run("CloseWithMinus", func(t *testing.T) {
		frame, fs, dir, _ := fileTest(t)
		path := filepath.Join(dir, "in.txt")
		writeFile(t, path, "one\n")
		require.True(t, fs.command(frame, CmdFileInput, LeadParamNone, 0, nil, literalTpar(path), true))
		slot := frame.InputFile

		ok := fs.command(frame, CmdFileInput, LeadParamMinus, 0, nil, nil, true)

		require.True(t, ok)
		assert.Zero(t, frame.InputFile, "input file should be detached")
		assert.Nil(t, fs.Files[slot], "slot should be freed")
	})

	t.Run("CloseWithNoFileFails", func(t *testing.T) {
		frame, fs, _, ft := fileTest(t)

		ok := fs.command(frame, CmdFileInput, LeadParamMinus, 0, nil, nil, true)

		assert.False(t, ok)
		assert.Equal(t, files.MsgNoFileOpen, ft.Shown())
	})
}

func TestFileCommandOutput(t *testing.T) {
	t.Run("WritesFrameOnClose", func(t *testing.T) {
		frame, fs, dir, _ := fileTest(t)
		path := filepath.Join(dir, "out.txt")
		require.True(t, fs.command(frame, CmdFileOutput, LeadParamNone, 0, nil, literalTpar(path), true))
		insertText(t, frame, "hello")

		require.True(t, fs.command(frame, CmdFileOutput, LeadParamMinus, 0, nil, nil, true))

		got, err := os.ReadFile(path)
		require.NoError(t, err)
		assert.Equal(t, "hello\n", string(got))
		assert.Zero(t, frame.OutputFile, "output file should be detached")
	})

	t.Run("KillDeletesOutput", func(t *testing.T) {
		frame, fs, dir, _ := fileTest(t)
		path := filepath.Join(dir, "out.txt")
		require.True(t, fs.command(frame, CmdFileOutput, LeadParamNone, 0, nil, literalTpar(path), true))

		ok := fs.command(frame, CmdFileKill, LeadParamNone, 0, nil, nil, true)

		require.True(t, ok)
		assert.NoFileExists(t, path, "a killed output file should not be created")
		assert.Zero(t, frame.OutputFile)
	})

	t.Run("KillWithNoOutputFails", func(t *testing.T) {
		frame, fs, _, ft := fileTest(t)

		ok := fs.command(frame, CmdFileKill, LeadParamNone, 0, nil, nil, true)

		assert.False(t, ok)
		assert.Equal(t, files.MsgNoFileOpen, ft.Shown())
	})
}

func TestFileCommandEdit(t *testing.T) {
	frame, fs, dir, _ := fileTest(t)
	path := filepath.Join(dir, "edit.txt")
	writeFile(t, path, "a\nb\n")

	require.True(t, fs.command(frame, CmdFileEdit, LeadParamNone, 0, nil, literalTpar(path), true))
	assert.NotZero(t, frame.InputFile, "edit should attach an input file")
	assert.NotZero(t, frame.OutputFile, "edit should attach an output file")
	assert.Equal(t, []string{"a", "b"}, frameText(frame))

	// Change the text, then close the edit: the change is written back and
	// the original is kept as a backup.
	insertText(t, frame, "x")
	require.True(t, fs.command(frame, CmdFileEdit, LeadParamMinus, 0, nil, nil, true))

	got, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "xa\nb\n", string(got))
	backup, err := os.ReadFile(path + "~1")
	require.NoError(t, err, "a backup of the original should be kept")
	assert.Equal(t, "a\nb\n", string(backup))
}

func TestFileCommandGlobalReadWrite(t *testing.T) {
	t.Run("ReadFromGlobalInput", func(t *testing.T) {
		frame, fs, dir, _ := fileTest(t)
		path := filepath.Join(dir, "g.txt")
		writeFile(t, path, "1\n2\n3\n")
		require.True(t, fs.command(frame, CmdFileGlobalInput, LeadParamNone, 0, nil, literalTpar(path), true))

		ok := fs.command(frame, CmdFileRead, LeadParamNone, 2, nil, nil, true)

		require.True(t, ok)
		assert.Equal(t, []string{"1", "2"}, frameText(frame), "two lines should be read")
	})

	t.Run("ReadWithoutGlobalInputFails", func(t *testing.T) {
		frame, fs, _, ft := fileTest(t)

		ok := fs.command(frame, CmdFileRead, LeadParamNone, 1, nil, nil, true)

		assert.False(t, ok)
		assert.Equal(t, files.MsgNoFileOpen, ft.Shown())
	})

	t.Run("WriteToGlobalOutput", func(t *testing.T) {
		frame, fs, dir, _ := fileTest(t)
		path := filepath.Join(dir, "gout.txt")
		insertText(t, frame, "line")
		frame.Dot = text.MarkCreate(frame.FirstLine(), 1, frame.Dot)
		require.True(t, fs.command(frame, CmdFileGlobalOutput, LeadParamNone, 0, nil, literalTpar(path), true))

		require.True(t, fs.command(frame, CmdFileWrite, LeadParamNone, 1, nil, nil, true))
		require.True(t, fs.command(frame, CmdFileGlobalOutput, LeadParamMinus, 0, nil, nil, true))

		got, err := os.ReadFile(path)
		require.NoError(t, err)
		assert.Equal(t, "line\n", string(got))
	})

	t.Run("WriteWithoutGlobalOutputFails", func(t *testing.T) {
		frame, fs, _, ft := fileTest(t)

		ok := fs.command(frame, CmdFileWrite, LeadParamNone, 1, nil, nil, true)

		assert.False(t, ok)
		assert.Equal(t, files.MsgNoFileOpen, ft.Shown())
	})
}

func TestFileCommandRewind(t *testing.T) {
	t.Run("RewindWithoutInputFails", func(t *testing.T) {
		frame, fs, _, ft := fileTest(t)

		ok := fs.command(frame, CmdFileRewind, LeadParamNone, 0, nil, nil, true)

		assert.False(t, ok)
		assert.Equal(t, files.MsgNoFileOpen, ft.Shown())
	})

	t.Run("RewindOutputFileFails", func(t *testing.T) {
		frame, fs, dir, ft := fileTest(t)
		path := filepath.Join(dir, "out.txt")
		require.True(t, fs.command(frame, CmdFileOutput, LeadParamNone, 0, nil, literalTpar(path), true))
		// Make the output slot the frame's "input" file, which FR rejects.
		frame.InputFile = frame.OutputFile

		ok := fs.command(frame, CmdFileRewind, LeadParamNone, 0, nil, nil, true)

		assert.False(t, ok)
		assert.Equal(t, files.MsgNotInputFile, ft.Shown())
	})
}

// requireFilesInStep checks that frame's file pointers match its slots.
func requireFilesInStep(t *testing.T, fs *FileState, frame *Frame) {
	t.Helper()
	require.Same(t, fs.Files[frame.InputFile], frame.inputFileObj(), "input file should match slot %d", frame.InputFile)
	require.Same(t, fs.Files[frame.OutputFile], frame.outputFileObj(), "output file should match slot %d", frame.OutputFile)
}

func TestFrameFilesStayInStep(t *testing.T) {
	t.Run("InputOpenAndClose", func(t *testing.T) {
		frame, fs, dir, _ := fileTest(t)
		path := filepath.Join(dir, "in.txt")
		writeFile(t, path, "one\n")

		require.True(t, fs.command(frame, CmdFileInput, LeadParamNone, 0, nil, literalTpar(path), true))
		require.NotNil(t, frame.inputFileObj())
		assert.Equal(t, path, frame.inputFileObj().Filename)
		requireFilesInStep(t, fs, frame)

		require.True(t, fs.command(frame, CmdFileInput, LeadParamMinus, 0, nil, nil, true))
		assert.Nil(t, frame.inputFileObj(), "closing should detach the input file")
		requireFilesInStep(t, fs, frame)
	})

	t.Run("EditAttachesBoth", func(t *testing.T) {
		frame, fs, dir, _ := fileTest(t)
		path := filepath.Join(dir, "edit.txt")
		writeFile(t, path, "a\n")

		require.True(t, fs.command(frame, CmdFileEdit, LeadParamNone, 0, nil, literalTpar(path), true))
		require.NotNil(t, frame.inputFileObj())
		require.NotNil(t, frame.outputFileObj())
		assert.False(t, frame.inputFileObj().OutputFlag, "the input side should be the input file")
		assert.True(t, frame.outputFileObj().OutputFlag, "the output side should be the output file")
		requireFilesInStep(t, fs, frame)

		require.True(t, fs.command(frame, CmdFileEdit, LeadParamMinus, 0, nil, nil, true))
		assert.Nil(t, frame.inputFileObj())
		assert.Nil(t, frame.outputFileObj())
		requireFilesInStep(t, fs, frame)
	})

	t.Run("KillDetachesOutput", func(t *testing.T) {
		frame, fs, dir, _ := fileTest(t)
		require.True(t, fs.command(frame, CmdFileOutput, LeadParamNone, 0, nil, literalTpar(filepath.Join(dir, "o")), true))
		requireFilesInStep(t, fs, frame)

		require.True(t, fs.command(frame, CmdFileKill, LeadParamNone, 0, nil, nil, true))
		assert.Nil(t, frame.outputFileObj())
		requireFilesInStep(t, fs, frame)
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
		_, fs, _, _ := fileTest(t)
		fs.Files[2] = &files.File{}
		assert.NoError(t, fs.checkSlotUsage(2, true))
		assert.ErrorIs(t, fs.checkSlotUsage(3, true), errNoFileOpen)
		assert.ErrorIs(t, fs.checkSlotUsage(2, false), errFileAlreadyOpen)
		assert.ErrorIs(t, fs.checkSlotUsage(0, true), errNoFileOpen, "slot 0 is never allocated")
	})

	t.Run("checkSlotDirection", func(t *testing.T) {
		_, fs, _, _ := fileTest(t)
		fs.Files[1] = &files.File{OutputFlag: false}
		fs.Files[2] = &files.File{OutputFlag: true}
		assert.NoError(t, fs.checkSlotDirection(1, false))
		assert.NoError(t, fs.checkSlotDirection(2, true))
		assert.ErrorIs(t, fs.checkSlotDirection(1, true), errNotOutputFile)
		assert.ErrorIs(t, fs.checkSlotDirection(2, false), errNotInputFile)
	})

	t.Run("getFreeSlot", func(t *testing.T) {
		_, fs, _, _ := fileTest(t)
		fs.Files[1] = &files.File{}

		slot, err := fs.getFreeSlot(0)
		require.NoError(t, err)
		assert.Equal(t, 2, slot, "the first unused slot should be returned")

		slot, err = fs.getFreeSlot(2)
		require.NoError(t, err)
		assert.Equal(t, 3, slot, "the slot being excluded should be skipped")

		for i := 1; i <= maxFiles; i++ {
			fs.Files[i] = &files.File{}
		}
		_, err = fs.getFreeSlot(0)
		assert.ErrorIs(t, err, errNoMoreFilesAllowed)
	})
}

func TestFileCommandOptions(t *testing.T) {
	t.Run("UTF8OutputWithASpacedName", func(t *testing.T) {
		frame, fs, dir, _ := fileTest(t)
		in := filepath.Join(dir, "in.txt")
		writeFile(t, in, "caf\xe9\n")
		require.True(t, fs.command(frame, CmdFileInput, LeadParamNone, 0, nil, literalTpar(in), true))
		out := filepath.Join(dir, "out file.txt")
		require.True(t, fs.command(frame, CmdFileOutput, LeadParamNone, 0, nil, literalTpar("-U "+out), true))
		insertText(t, frame, "x")

		require.True(t, fs.command(frame, CmdFileOutput, LeadParamMinus, 0, nil, nil, true))

		got, err := os.ReadFile(out)
		require.NoError(t, err)
		assert.Equal(t, "xcafé\n", string(got), "-U should write UTF-8 though the input is Latin-1")
	})

	t.Run("Entab", func(t *testing.T) {
		frame, fs, dir, _ := fileTest(t)
		out := filepath.Join(dir, "out.txt")
		require.True(t, fs.command(frame, CmdFileOutput, LeadParamNone, 0, nil, literalTpar("-t "+out), true))
		insertText(t, frame, "        x")

		require.True(t, fs.command(frame, CmdFileOutput, LeadParamMinus, 0, nil, nil, true))

		got, err := os.ReadFile(out)
		require.NoError(t, err)
		assert.Equal(t, "\tx\n", string(got))
	})

	t.Run("EditANameWithSpaces", func(t *testing.T) {
		frame, fs, dir, _ := fileTest(t)
		path := filepath.Join(dir, "my file.txt")
		writeFile(t, path, "a\n")

		require.True(t, fs.command(frame, CmdFileEdit, LeadParamNone, 0, nil, literalTpar(path), true))
		assert.Equal(t, []string{"a"}, frameText(frame))
	})

	t.Run("DoubleDashBeforeANameStartingWithHyphen", func(t *testing.T) {
		frame, fs, dir, _ := fileTest(t)
		t.Chdir(dir)
		writeFile(t, "-in.txt", "a\n")

		require.True(t, fs.command(frame, CmdFileInput, LeadParamNone, 0, nil, literalTpar("-- -in.txt"), true))
		assert.Equal(t, []string{"a"}, frameText(frame))
	})

	t.Run("MemoryFileInTheHomeDirectory", func(t *testing.T) {
		frame, fs, dir, _ := fileTest(t)
		home := t.TempDir()
		t.Setenv("HOME", home)
		path := filepath.Join(dir, "edit.txt")
		writeFile(t, path, "a\n")

		require.True(t, fs.command(frame, CmdFileEdit, LeadParamNone, 0, nil, literalTpar("-m ~/memory "+path), true))

		assert.Equal(t, filepath.Join(home, "memory"), fs.Files[frame.OutputFile].Memory)
	})

	t.Run("StartUpOptionRejected", func(t *testing.T) {
		frame, fs, dir, ft := fileTest(t)
		out := filepath.Join(dir, "out.txt")

		ok := fs.command(frame, CmdFileOutput, LeadParamNone, 0, nil, literalTpar("-w 4 "+out), true)

		assert.False(t, ok)
		assert.Zero(t, frame.OutputFile)
		assert.Contains(t, ft.Shown(), "usage")
	})
}

func TestMinusFileCommandsTakeNoName(t *testing.T) {
	// A negative count tells the compiler that with "-" these commands close
	// a file rather than name one, so no file name follows them.
	oldTable := CmdTable
	t.Cleanup(func() { CmdTable = oldTable })
	loadCommandSpecs()
	for _, cmd := range []Commands{CmdFileInput, CmdFileOutput, CmdFileGlobalInput, CmdFileGlobalOutput} {
		assert.Equal(t, -1, CmdTable.Attributes[cmd].TpCount, "%v", cmd)
	}
	assert.Equal(t, 1, CmdTable.Attributes[CmdFileEdit].TpCount, "-FE still takes a file name")
}

func TestCloseOutputInBatchMode(t *testing.T) {
	// The screen is not set up in batch mode, so closing an output there
	// must not try to update it.
	frame, fs, dir, _ := fileTest(t)
	oldMode, oldScreen := terminal.LudwigMode, Screen
	t.Cleanup(func() { terminal.LudwigMode, Screen = oldMode, oldScreen })
	terminal.LudwigMode = terminal.LudwigBatch
	Screen = ScreenState{}
	path := filepath.Join(dir, "out.txt")
	require.True(t, fs.command(frame, CmdFileOutput, LeadParamNone, 0, nil, literalTpar(path), true))
	insertText(t, frame, "hello")

	require.True(t, fs.command(frame, CmdFileOutput, LeadParamMinus, 0, nil, nil, true))

	got, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "hello\n", string(got))
}

func TestLatinOneFileGainingAWiderCharacter(t *testing.T) {
	frame, fs, dir, ft := fileTest(t)
	path := filepath.Join(dir, "latin.txt")
	writeFile(t, path, "caf\xe9\nnext\n")
	require.True(t, fs.command(frame, CmdFileEdit, LeadParamNone, 0, nil, literalTpar(path), true))
	insertText(t, frame, "€")
	// With a frame on the screen, messages are cleared as they would be in
	// the editor; without one they only scroll.
	Screen.Fixup(frame)

	require.True(t, fs.command(frame, CmdFileEdit, LeadParamMinus, 0, nil, nil, false))

	got, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "€café\nnext\n", string(got), "the whole file should be written as UTF-8")
	assert.Contains(t, ft.Messages(), "as UTF-8: Latin-1 cannot hold €", "closing the file should not clear the report")
}

func TestFailedSwitchWritesNoneOfTheLines(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("permissions do not stop root writing the directory")
	}
	frame, fs, dir, _ := fileTest(t)
	path := filepath.Join(dir, "latin.txt")
	writeFile(t, path, "caf\xe9\nnext\n")
	require.True(t, fs.command(frame, CmdFileEdit, LeadParamNone, 0, nil, literalTpar(path), true))
	frame.Dot.Line = frame.Dot.Line.Next()
	insertText(t, frame, "€")
	out := fs.Files[frame.OutputFile]
	first, last := frame.FirstLine(), frame.LastLine().Prev()

	require.NoError(t, os.Chmod(dir, 0o500))
	t.Cleanup(func() { os.Chmod(dir, 0o700) })
	assert.False(t, fileWrite(first, last, out))
	require.NoError(t, out.Flush())
	data, err := os.ReadFile(out.Tnm)
	require.NoError(t, err)
	assert.Empty(t, data, "no line of the batch should be written")

	require.NoError(t, os.Chmod(dir, 0o700))
	require.True(t, fileWrite(first, last, out))
	require.NoError(t, out.Flush())
	data, err = os.ReadFile(out.Tnm)
	require.NoError(t, err)
	assert.Equal(t, "café\n€next\n", string(data), "written again, each line should appear once")
}

func TestWhyAFileCouldNotBeWrittenIsShown(t *testing.T) {
	const enoughToFillTheBuffer = 2000
	for _, tc := range []struct {
		name    string
		command Commands
		rept    LeadParam
		space   int // what the frame reads in
	}{
		{"SavingTheFrame", CmdFileSave, LeadParamNone, MaxSpace},
		{"SavingTheRest", CmdFileSave, LeadParamNone, 1000},
		{"ClosingTheFrame", CmdFileEdit, LeadParamMinus, MaxSpace},
		{"ClosingTheRest", CmdFileEdit, LeadParamMinus, 1000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, fs, dir, ft := fileTest(t)
			frame.SpaceLimit, frame.SpaceLeft = tc.space, tc.space
			path := filepath.Join(dir, "f.txt")
			original := strings.Repeat("line\n", enoughToFillTheBuffer)
			writeFile(t, path, original)
			require.True(t, fs.command(frame, CmdFileEdit, LeadParamNone, 0, nil, literalTpar(path), true))
			require.Equal(t, tc.space == MaxSpace, frame.inputFileObj().EOF)
			insertText(t, frame, "x")
			out := frame.outputFileObj()
			require.NoError(t, out.OsFile.Close())
			var err error
			out.OsFile, err = os.Open(out.Tnm)
			require.NoError(t, err)
			Screen.Fixup(frame)

			assert.False(t, fs.command(frame, tc.command, tc.rept, 0, nil, nil, false))

			assert.Contains(t, ft.Messages(), "Error writing (")
			got, err := os.ReadFile(path)
			require.NoError(t, err)
			assert.Equal(t, original, string(got))
		})
	}
}

func TestEndOfPageMarkerKeepsTheFrameName(t *testing.T) {
	frame, fs, dir, _ := fileTest(t)
	eop := frame.LastLine()
	marker := func() string { return strings.TrimRight(eop.Str.Slice(1, eop.Len()), " ") }
	require.Equal(t, "<End of File>   LUDWIG", marker())

	path := filepath.Join(dir, "f.txt")
	writeFile(t, path, "one\ntwo\n")
	require.True(t, fs.command(frame, CmdFileEdit, LeadParamNone, 0, nil, literalTpar(path), true))
	assert.Equal(t, "<End of File>   LUDWIG", marker(), "reaching the end of the input")

	fileFixEOP(false, eop)
	assert.Equal(t, "<Page Boundary> LUDWIG", marker())
}

func TestEditingATabIndentedFileKeepsItsTabs(t *testing.T) {
	for _, tc := range []struct {
		options string
		want    string
	}{
		{"", "\tone\n\t\ttwo\nx    four\na\tb\n"},
		{"-T ", "        one\n                two\nx    four\na       b\n"},
	} {
		frame, fs, dir, _ := fileTest(t)
		path := filepath.Join(dir, "tabbed.txt")
		writeFile(t, path, "\tone\n\t\ttwo\n    four\na\tb\n")
		require.True(t, fs.command(frame, CmdFileEdit, LeadParamNone, 0, nil, literalTpar(tc.options+path), true))
		frame.Dot.Line = frame.Dot.Line.Next().Next()
		insertText(t, frame, "x")
		require.True(t, fs.command(frame, CmdFileEdit, LeadParamMinus, 0, nil, nil, false))

		got, err := os.ReadFile(path)
		require.NoError(t, err)
		assert.Equal(t, tc.want, string(got), "options %q", tc.options)
	}
}

func TestLongLinesAreSplitWithAWarning(t *testing.T) {
	frame, fs, dir, _ := fileTest(t)
	var shown []string
	showMessageText = func(m string) { shown = append(shown, m) }
	path := filepath.Join(dir, "long.txt")
	writeFile(t, path, "short\n"+strings.Repeat("x", text.MaxStrLen)+"yz\n")

	require.True(t, fs.command(frame, CmdFileEdit, LeadParamNone, 0, nil, literalTpar(path), true))
	second := frame.FirstLine().Next()
	assert.Equal(t, text.MaxStrLen, second.Used)
	assert.Equal(t, "yz", second.Next().Str.Slice(1, second.Next().Used), "the rest is the next line")

	fs.warnOfSplitLines()
	fs.warnOfSplitLines()
	require.Len(t, shown, 1, "the warning is given once")
	assert.Contains(t, shown[0], fmt.Sprintf("over %d characters are split, the first at line 2.", text.MaxStrLen))
}

func TestFileNameFitsScreenColumns(t *testing.T) {
	const acute = "e\u0301"
	for _, tc := range []struct {
		desc, name string
		maxLen     int
		want       string
	}{
		{"ASCII that fits", "abcdefghij", 10, "abcdefghij"},
		{"ASCII, even room", "abcdefghijklmnop", 10, "abcd---nop"},
		{"ASCII, odd room", "abcdefghijklmnop", 11, "abcd---mnop"},
		{"ASCII, least room", "abcdefghij", 0, "a---j"},
		{"accented that fits", strings.Repeat("é", 10), 10, strings.Repeat("é", 10)},
		{"accented", strings.Repeat("é", 11), 10, "éééé---ééé"},
		{"wide that fits", "漢字漢字漢", 10, "漢字漢字漢"},
		{"wide", "漢字漢字漢字", 10, "漢字---字"},
		{"combining that fits", strings.Repeat(acute, 10), 10, strings.Repeat(acute, 10)},
		{"combining", strings.Repeat(acute, 11), 10, strings.Repeat(acute, 4) + "---" + strings.Repeat(acute, 3)},
	} {
		t.Run(tc.desc, func(t *testing.T) {
			assert.Equal(t, tc.want, fileName(&files.File{Filename: tc.name}, tc.maxLen))
		})
	}
}
