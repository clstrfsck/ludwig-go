// Tests for the names messages give files.

package files

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDisplayPath(t *testing.T) {
	t.Chdir(t.TempDir())
	wd, err := os.Getwd()
	require.NoError(t, err)

	assert.Equal(t, "f.txt", DisplayPath(filepath.Join(wd, "f.txt")))
	assert.Equal(t, filepath.Join("sub", "f.txt"), DisplayPath(filepath.Join(wd, "sub", "f.txt")))
	outside := filepath.Join(filepath.Dir(wd), "f.txt")
	assert.Equal(t, outside, DisplayPath(outside))
}

func TestWarningsNameFilesFromTheWorkingDirectory(t *testing.T) {
	t.Chdir(t.TempDir())
	wd, err := os.Getwd()
	require.NoError(t, err)
	messages := captureMessages(t)
	fyle := &File{Filename: filepath.Join(wd, "f.txt"), MixedBreaks: true, FirstSplitLine: 1, SwitchedFor: '€'}

	WarnOfMixedBreaks(fyle)

	for _, message := range append(*messages, SplitMessage(fyle), SwitchMessage(fyle)) {
		assert.Contains(t, message, " (f.txt) ")
	}
	assert.Len(t, *messages, 1)
}
