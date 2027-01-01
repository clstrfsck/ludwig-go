package ludwig

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ludwig-go/internal/terminal"
)

func openTest(t *testing.T) (*Frame, *Editor, string, *fakeTerminal) {
	t.Helper()
	frame, ed, ft := editorStructure(t)
	oldFileData := FileData
	closeFilesAfter(t, ed.Files())
	t.Cleanup(func() { FileData = oldFileData })
	FileData.Versions = 1
	FileData.TabWidth = 8
	FileData.Space = MaxSpace
	return frame, ed, t.TempDir(), ft
}

func TestAFileOpensInAnEmptyFrame(t *testing.T) {
	frame, ed, dir, _ := openTest(t)
	path := filepath.Join(dir, "my file.txt")
	writeFile(t, path, "a\n")

	opened, ok := openFiles(frame, ed, []string{path})

	require.True(t, ok)
	assert.Same(t, frame, opened)
	assert.Equal(t, []string{"a"}, frameText(opened))
	assert.Equal(t, path, opened.outputFileObj().Filename)
}

func TestAFileOpensInANewFrameBesideAnother(t *testing.T) {
	frame, ed, dir, _ := openTest(t)
	insertText(t, frame, "x")
	first, second := filepath.Join(dir, "f.txt"), filepath.Join(dir, "sub", "f.txt")
	require.NoError(t, os.Mkdir(filepath.Dir(second), 0o700))
	writeFile(t, first, "a\n")
	writeFile(t, second, "b\n")

	opened, ok := openFiles(frame, ed, []string{first, second})

	require.True(t, ok)
	assert.Equal(t, "F.TXT-2", opened.Span.Name)
	assert.Equal(t, []string{"b"}, frameText(opened))
	assert.Equal(t, "F.TXT", opened.ReturnFrame.Span.Name)
	assert.Equal(t, []string{"a"}, frameText(opened.ReturnFrame))
	assert.Same(t, frame, opened.ReturnFrame.ReturnFrame)

	link := filepath.Join(dir, "link")
	require.NoError(t, os.Symlink(first, link))
	again, ok := openFiles(opened, ed, []string{link})
	require.True(t, ok)
	assert.Equal(t, "F.TXT", again.Span.Name, "a file being edited should be shown again")
	assert.Same(t, opened, again.ReturnFrame)
}

func TestAFileThatCannotBeOpenedLeavesNoFrame(t *testing.T) {
	frame, ed, dir, ft := openTest(t)
	insertText(t, frame, "x")
	good := filepath.Join(dir, "good")
	writeFile(t, good, "a\n")

	opened, ok := openFiles(frame, ed, []string{filepath.Join(dir, "gone")})
	assert.False(t, ok)
	assert.Same(t, frame, opened)
	assert.Contains(t, ft.Messages(), "as input")
	_, found := spans.find("GONE")
	assert.False(t, found)

	readOnly := filepath.Join(dir, "read-only")
	writeFile(t, readOnly, "a\n")
	require.NoError(t, os.Chmod(readOnly, 0o400))
	_, ok = openFiles(frame, ed, []string{readOnly})
	assert.False(t, ok)
	assert.Contains(t, ft.Messages(), "is denied")
	for slot, f := range ed.Files().Files {
		assert.Nil(t, f, "slot %d should be free", slot)
	}

	opened, ok = openFiles(frame, ed, []string{filepath.Join(dir, "gone"), good})
	assert.False(t, ok)
	assert.Equal(t, "GOOD", opened.Span.Name)
	assert.Contains(t, ft.Messages(), "Could not open gone.")
}

func TestUnusedFrameName(t *testing.T) {
	openTest(t)
	long := strings.Repeat("é", nameLen+5)
	want := strings.Repeat("É", nameLen)
	assert.Equal(t, want, unusedFrameName(long))
	newNamedFrame(t, want)
	assert.Equal(t, want[:len(want)-4]+"-2", unusedFrameName(long))
}

func TestOpeningAFileCancelsClosing(t *testing.T) {
	frame, fs, dir, ft := fileTest(t)
	editedFile(t, fs, frame, filepath.Join(dir, "f.txt"))
	ft.Type(terminal.OpenKey)

	_, settled, err := settleEdits(frame, fs)

	require.NoError(t, err)
	assert.False(t, settled)
	assert.Equal(t, []int{terminal.OpenKey}, ft.keys, "the command loop should read it next")
}

func TestADirectoryIsListed(t *testing.T) {
	frame, ed, dir, _ := openTest(t)
	path := filepath.Join(dir, "f.txt")
	writeFile(t, path, "a\n")

	opened, ok := openFiles(frame, ed, []string{dir})
	require.True(t, ok)
	assert.Equal(t, dir, opened.listing.dir)

	opened, ok = openFiles(opened, ed, []string{path})
	require.True(t, ok)
	assert.Equal(t, "F.TXT", opened.Span.Name)
}

func TestFEOfAFileThatTheFrameMayHave(t *testing.T) {
	for _, tc := range []struct {
		name      string
		has, asks string // with DIR for the directory
		want      bool
	}{
		{"TheSameFile", "FE|DIR/a.txt|", "FE|DIR/a.txt|", true},
		{"TheSameFileByAnotherName", "FE|DIR/a.txt|", "FE|DIR/sub/../link.txt|", true},
		{"ANewFile", "FO|DIR/new.txt|", "FE|DIR/new.txt|", true},
		{"AnotherNewFile", "FO|DIR/new.txt|", "FE|DIR/newer.txt|", false},
		{"AnotherFile", "FE|DIR/a.txt|", "FE|DIR/b.txt|", false},
		{"OnlyRead", "FI|DIR/a.txt|", "FE|DIR/a.txt|", false},
		{"ReadFromAnother", "FI|DIR/b.txt| FO|DIR/a.txt|", "FE|DIR/a.txt|", false},
		{"WithSettings", "FE|DIR/a.txt|", "FE|-z DIR/a.txt|", false},
		{"AsksForNoName", "FE|DIR/a.txt|", "FE&&", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, dir, ft := directoryTest(t)
			require.NoError(t, os.Symlink(filepath.Join(dir, "a.txt"), filepath.Join(dir, "link.txt")))
			in := func(commands string) string { return strings.ReplaceAll(commands, "DIR", dir) }
			_, ok := runCommands(t, frame, ed, in(tc.has), "I/typed/")
			require.True(t, ok)
			before, files := resultOf(frame), [2]int{frame.InputFile, frame.OutputFile}
			ft.idle = func() { panic("it asked for a name") }

			_, ok = runCommands(t, frame, ed, in(tc.asks))

			assert.Equal(t, tc.want, ok)
			assert.Equal(t, before, resultOf(frame))
			assert.Equal(t, files, [2]int{frame.InputFile, frame.OutputFile})
		})
	}
}
