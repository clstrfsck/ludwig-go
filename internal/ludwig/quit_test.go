// Tests for closing the files when the editor winds up.

package ludwig

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/text"
)

// keepWindupState puts back what closing the files changes, once the test ends.
func keepWindupState(t *testing.T) {
	t.Helper()
	oldAborted, oldFreed := LudwigAborted, vduFreeFlag
	t.Cleanup(func() { LudwigAborted, vduFreeFlag = oldAborted, oldFreed })
}

// abortWindup closes the files as the editor does when it winds up without
// a normal quit, and returns the messages it showed.
func abortWindup(t *testing.T, fs *FileState) []string {
	t.Helper()
	keepWindupState(t)
	shown := shownMessages(t)
	LudwigAborted = true
	QuitCloseFiles(fs)
	return *shown
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	got, err := os.ReadFile(path)
	require.NoError(t, err)
	return string(got)
}

func TestAbortedWindup(t *testing.T) {
	t.Run("KeepsTheEditsBesideTheUntouchedOriginal", func(t *testing.T) {
		frame, fs, dir, _ := fileTest(t)
		path := filepath.Join(dir, "edit.txt")
		writeFile(t, path, "a\nb\n")
		require.True(t, fs.command(frame, CmdFileEdit, LeadParamNone, 0, nil, literalTpar(path), true))
		insertText(t, frame, "x")

		abortWindup(t, fs)

		assert.Equal(t, "a\nb\n", readFile(t, path), "the original should not be replaced")
		assert.Equal(t, "xa\nb\n", readFile(t, path+"-lw"), "the edits should be kept in full")
		assert.NoFileExists(t, path+"~1", "no backup is made, as nothing is renamed")
	})

	t.Run("KeepsTheRestOfAFileNotYetRead", func(t *testing.T) {
		frame, fs, dir, _ := fileTest(t)
		path := filepath.Join(dir, "big.txt")
		var content strings.Builder
		for n := range 2000 {
			fmt.Fprintf(&content, "line %d\n", n+1)
		}
		writeFile(t, path, content.String())
		frame.SpaceLimit, frame.SpaceLeft = 10000, 10000
		require.True(t, fs.command(frame, CmdFileInput, LeadParamNone, 0, nil, literalTpar(path), true))
		require.True(t, fs.command(frame, CmdFileOutput, LeadParamNone, 0, nil, literalTpar(path), true))
		require.False(t, fs.Files[frame.InputFile].EOF, "some of the file should be left unread")
		frame.Dot = text.MarkCreate(frame.FirstLine(), 1, frame.Dot)
		insertText(t, frame, "x")

		abortWindup(t, fs)

		assert.Equal(t, content.String(), readFile(t, path))
		assert.Equal(t, "x"+content.String(), readFile(t, path+"-lw"), "the input not yet read should follow the frame")
	})

	t.Run("LeavesNoTemporaryFileForAnUnchangedFrame", func(t *testing.T) {
		frame, fs, dir, _ := fileTest(t)
		path := filepath.Join(dir, "same.txt")
		writeFile(t, path, "a\n")
		require.True(t, fs.command(frame, CmdFileEdit, LeadParamNone, 0, nil, literalTpar(path), true))

		abortWindup(t, fs)

		assert.Equal(t, "a\n", readFile(t, path))
		assert.NoFileExists(t, path+"-lw")
	})

	t.Run("KeepsWhatWasWrittenToTheGlobalOutput", func(t *testing.T) {
		frame, fs, dir, _ := fileTest(t)
		path := filepath.Join(dir, "gout.txt")
		insertText(t, frame, "line")
		frame.Dot = text.MarkCreate(frame.FirstLine(), 1, frame.Dot)
		require.True(t, fs.command(frame, CmdFileGlobalOutput, LeadParamNone, 0, nil, literalTpar(path), true))
		require.True(t, fs.command(frame, CmdFileWrite, LeadParamNone, 1, nil, nil, true))

		abortWindup(t, fs)

		assert.NoFileExists(t, path)
		assert.Equal(t, "line\n", readFile(t, path+"-lw"))
	})
}

func TestAbortedWindupReport(t *testing.T) {
	t.Run("NamesEachKeptFileOnALineOfItsOwn", func(t *testing.T) {
		frame, fs, dir, _ := fileTest(t)
		t.Chdir(dir)
		first, second := filepath.Join(dir, "one.txt"), filepath.Join(dir, "two.txt")
		writeFile(t, first, "a\n")
		writeFile(t, second+"-lw", "left over from before\n")
		require.True(t, fs.command(frame, CmdFileEdit, LeadParamNone, 0, nil, literalTpar(first), true))
		insertText(t, frame, "x")
		require.True(t, fs.command(frame, CmdFileGlobalOutput, LeadParamNone, 0, nil, literalTpar(second), true))
		require.True(t, fs.command(frame, CmdFileWrite, LeadParamNone, 1, nil, nil, true))

		assert.Equal(t, []string{
			string(MsgStoppedEditsKept),
			string(MsgEditsKeptIn),
			"  one.txt-lw",
			"  two.txt-lw1",
			string(MsgCommandInterrupted),
		}, abortWindup(t, fs))
	})

	t.Run("NamesAFileOutsideTheWorkingDirectoryInFull", func(t *testing.T) {
		frame, fs, dir, _ := fileTest(t)
		t.Chdir(t.TempDir())
		path := filepath.Join(dir, "edit.txt")
		writeFile(t, path, "a\n")
		require.True(t, fs.command(frame, CmdFileEdit, LeadParamNone, 0, nil, literalTpar(path), true))
		insertText(t, frame, "x")

		assert.Contains(t, abortWindup(t, fs), "  "+path+"-lw")
	})

	t.Run("SaysSoWhenThereIsNothingToKeep", func(t *testing.T) {
		frame, fs, dir, _ := fileTest(t)
		path := filepath.Join(dir, "same.txt")
		writeFile(t, path, "a\n")
		require.True(t, fs.command(frame, CmdFileEdit, LeadParamNone, 0, nil, literalTpar(path), true))

		assert.Equal(t, []string{string(MsgStoppedNoneToKeep)}, abortWindup(t, fs))
	})
}
