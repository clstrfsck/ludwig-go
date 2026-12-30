// Tests for saving files through symbolic links.

package files

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/text"
)

func TestSavingThroughALinkChangesTheFileItLeadsTo(t *testing.T) {
	tests := []struct {
		name  string
		links map[string]string // what each link holds; DIR is the directory
		via   string
	}{
		{"Relative", map[string]string{"home/link": "../real/f.txt"}, "home/link"},
		{"Absolute", map[string]string{"home/link": "DIR/real/f.txt"}, "home/link"},
		{"AChainOfLinks", map[string]string{"home/link": "next", "home/next": "../real/f.txt"}, "home/link"},
		{"ALinkInALinkedDirectory", map[string]string{"real/link": "f.txt", "home/dir": "../real"}, "home/dir/link"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := linkedFiles(t, tt.links)
			file := filepath.Join(dir, "real", "f.txt")
			require.NoError(t, os.WriteFile(file, []byte("old\n"), 0o640))

			saveLine(t, filepath.Join(dir, tt.via), "new")

			assert.Equal(t, "new\n", contents(t, file))
			assert.Equal(t, "old\n", contents(t, file+"~1"), "the backup is beside the file")
			for link := range tt.links {
				info, err := os.Lstat(filepath.Join(dir, link))
				require.NoError(t, err)
				assert.NotZero(t, info.Mode()&os.ModeSymlink, "%s is still a link", link)
			}
			info, err := os.Stat(file)
			require.NoError(t, err)
			assert.Equal(t, os.FileMode(0o640), info.Mode().Perm())
			assert.NoFileExists(t, file+"-lw")
		})
	}
}

func TestSavingThroughALinkToNothingMakesTheFile(t *testing.T) {
	dir := linkedFiles(t, map[string]string{"home/link": "../real/f.txt"})

	saveLine(t, filepath.Join(dir, "home", "link"), "new")

	assert.Equal(t, "new\n", contents(t, filepath.Join(dir, "real", "f.txt")))
	target, err := os.Readlink(filepath.Join(dir, "home", "link"))
	require.NoError(t, err)
	assert.Equal(t, "../real/f.txt", target)
}

func TestLinksThatGoRoundInACircleEnd(t *testing.T) {
	dir := linkedFiles(t, map[string]string{"home/a": "b", "home/b": "a"})

	home, err := filepath.EvalSymlinks(filepath.Join(dir, "home"))
	require.NoError(t, err)

	target := linkTarget(filepath.Join(dir, "home", "a"))

	assert.Contains(t, []string{filepath.Join(home, "a"), filepath.Join(home, "b")}, target)
}

// linkedFiles returns a directory with directories home and real, and links in
// it, their DIR replaced by its name.
func linkedFiles(t *testing.T, links map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for _, sub := range []string{"home", "real"} {
		require.NoError(t, os.Mkdir(filepath.Join(dir, sub), 0o755))
	}
	for link, target := range links {
		if rest, ok := strings.CutPrefix(target, "DIR/"); ok {
			target = filepath.Join(dir, rest)
		}
		require.NoError(t, os.Symlink(target, filepath.Join(dir, link)))
	}
	return dir
}

// saveLine opens name for output, writes line to it, and closes it.
func saveLine(t *testing.T, name, line string) {
	t.Helper()
	out := &File{OutputFlag: true, Filename: name, Versions: 1}
	require.NoError(t, createOpen(out, nil, true))
	require.True(t, Write(out, text.NewStrFrom(line), len(line), text.BreakDefault))
	require.NoError(t, Close(out, 0, false))
}

func contents(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(name)
	require.NoError(t, err)
	return string(data)
}
