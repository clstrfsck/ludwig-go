package files

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFileParamArgs(t *testing.T) {
	tests := []struct {
		param string
		want  []string
	}{
		{"f.txt", []string{"f.txt"}},
		{"my file.txt", []string{"my file.txt"}},
		{"  padded name  ", []string{"padded name"}},
		{"-U out.txt", []string{"-U", "out.txt"}},
		{"-U my file.txt", []string{"-U", "my file.txt"}},
		{"-U", []string{"-U"}},
		{"-t -U out.txt", []string{"-t", "-U", "out.txt"}},
		{"-tU out.txt", []string{"-tU", "out.txt"}},
		{"-b 3 out.txt", []string{"-b", "3", "out.txt"}},
		{"-tb 3 out.txt", []string{"-tb", "3", "out.txt"}},
		{"-C monokai out.txt", []string{"-C", "monokai", "out.txt"}},
		{"-m my memory out.txt", []string{"-m", "my", "memory out.txt"}},
		{"-- -out.txt", []string{"--", "-out.txt"}},
		{"-U -- -out file.txt", []string{"-U", "--", "-out file.txt"}},
		{"-- -U", []string{"--", "-U"}},
		{"name -U", []string{"name -U"}},
		{"", []string{""}},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, FileParamArgs(tt.param), "FileParamArgs(%q)", tt.param)
	}
}

func TestParseDoubleDashEndsOptions(t *testing.T) {
	t.Chdir(t.TempDir())
	require.NoError(t, os.WriteFile("-in.txt", []byte("a\n"), 0o644))
	captureMessages(t)
	fileData := FileDefaults{Space: 1000, TabWidth: 8}

	var in File
	require.True(t, Parse([]string{"--", "-in.txt"}, ParseInput, &fileData, &in, nil))
	t.Cleanup(func() { in.OsFile.Close() })
	assert.Equal(t, "-in.txt", filepath.Base(in.Filename))
}

func TestParseRejectsStartUpOptionsForFiles(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{
		{"-h", "out.txt"},
		{"-H", "out.txt"},
		{"-w", "4", "out.txt"},
		{"-C", "monokai", "out.txt"},
	} {
		messages := captureMessages(t)
		out := File{OutputFlag: true}
		fileData := FileDefaults{Space: 1000, TabWidth: 8}
		args[len(args)-1] = filepath.Join(dir, args[len(args)-1])

		assert.False(t, Parse(args, ParseOutput, &fileData, nil, &out), "%v", args)
		require.Len(t, *messages, 1, "%v", args)
		assert.Contains(t, (*messages)[0], "usage", "%v", args)
	}
	assert.NoFileExists(t, filepath.Join(dir, "out.txt"))
}

func TestParseExpandsTheMemoryFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := t.TempDir()
	captureMessages(t)
	fileData := FileDefaults{Space: 1000, TabWidth: 8}

	out := File{OutputFlag: true}
	require.True(t, Parse([]string{"-m", "~/memory", filepath.Join(dir, "out.txt")}, ParseOutput, &fileData, nil, &out))
	t.Cleanup(func() { out.OsFile.Close(); os.Remove(out.Tnm) })
	assert.Equal(t, filepath.Join(home, "memory"), out.Memory)

	messages := captureMessages(t)
	unknown := File{OutputFlag: true}
	assert.False(t, Parse([]string{"-m", "~no-such-user-here/memory", filepath.Join(dir, "x.txt")}, ParseOutput, &fileData, nil, &unknown))
	require.Len(t, *messages, 1)
	assert.Contains(t, (*messages)[0], "usage")
}

func TestParseColorScheme(t *testing.T) {
	t.Chdir(t.TempDir())
	captureMessages(t)
	fileData := FileDefaults{Space: 1000, TabWidth: 8, ColorScheme: "from-environment"}

	require.True(t, Parse([]string{"-C", "solarized"}, ParseCommand, &fileData, &File{}, &File{OutputFlag: true}))
	assert.Equal(t, "solarized", fileData.ColorScheme, "-C overrides the environment")

	listing := FileDefaults{Space: 1000, TabWidth: 8}
	in, out := File{}, File{OutputFlag: true}
	require.True(t, Parse([]string{"-C", "list", "in.txt"}, ParseCommand, &listing, &in, &out))
	assert.True(t, listing.ListColorSchemes)
	assert.Empty(t, listing.ColorScheme)
	assert.False(t, in.Valid || out.Valid, "no files are opened")
	assert.NoFileExists(t, "in.txt")

	messages := captureMessages(t)
	assert.False(t, Parse([]string{"-C"}, ParseCommand, &fileData, &File{}, &File{OutputFlag: true}))
	require.Len(t, *messages, 1)
	assert.Contains(t, (*messages)[0], "-C name", "a missing name is a usage error")
}
