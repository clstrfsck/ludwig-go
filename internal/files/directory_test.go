package files

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCheckDirectory(t *testing.T) {
	t.Chdir(t.TempDir())
	require.NoError(t, os.Mkdir("source", 0o755))
	require.NoError(t, os.WriteFile("file", nil, 0o644))
	for param, want := range map[string]string{
		"":              "",
		"source":        "",
		"source/":       "",
		"..":            "",
		"file":          "That is not a directory",
		"soruce":        "No such directory (source?)",
		"~nobody-known": "No such home directory",
	} {
		assert.Equal(t, want, CheckDirectory(param), "%q", param)
	}
}

func TestReadDirectoryDescribesLinks(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "file"), []byte("four"), 0o600))
	require.NoError(t, os.Symlink("file", filepath.Join(dir, "good")))
	require.NoError(t, os.Symlink("nowhere", filepath.Join(dir, "lost")))

	entries, err := ReadDirectory(dir, false)

	require.NoError(t, err)
	require.Len(t, entries, 3)
	assert.Empty(t, entries[0].Target)
	assert.Equal(t, "file", entries[1].Target)
	assert.True(t, entries[1].Regular)
	assert.Equal(t, int64(4), entries[1].Size)
	assert.Equal(t, DirEntry{Name: "lost", Target: "nowhere"}, entries[2])
}

func TestCompareNamesIgnoresCase(t *testing.T) {
	want := []string{".git", "_x", "bin", "CLAUDE.md", "cmd", "Émile", "émile", "Étude"}
	names := []string{"Étude", "cmd", "émile", "_x", "CLAUDE.md", "Émile", ".git", "bin"}

	slices.SortFunc(names, CompareNames)

	assert.Equal(t, want, names)
	assert.Negative(t, CompareNames("Makefile", "makefile"))
	assert.Zero(t, CompareNames("a", "a"))
}

func TestReadDirectoryIgnoresCaseInItsOrder(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"README.md", "Zoo", "bin", "revive.toml"} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), nil, 0o600))
	}

	entries, err := ReadDirectory(dir, false)

	require.NoError(t, err)
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name)
	}
	assert.Equal(t, []string{"bin", "README.md", "revive.toml", "Zoo"}, names)
}

func TestNameIn(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	for name, want := range map[string]string{
		"f": "/d/f", " f ": "/d/f", "sub/f": "/d/sub/f", "../f": "/f", "/x/f": "/x/f", "~/f": filepath.Join(home, "f"),
	} {
		full, err := NameIn("/d", name)
		require.NoError(t, err, name)
		assert.Equal(t, want, full, name)
	}

	_, err := NameIn("/d", "~no-such-user/f")
	assert.EqualError(t, err, "No such home directory.")
}
