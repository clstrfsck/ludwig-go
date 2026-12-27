package files

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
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
		{"-L perl my script", []string{"-L", "perl", "my script"}},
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
		{"-p", "out.txt"},
		{"-P", "out.txt"},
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

func TestParseMouse(t *testing.T) {
	for _, tc := range []struct {
		args  []string
		mouse bool
	}{
		{[]string{"-M", "-I"}, true},
		{[]string{"-M", "-I", "-P"}, false},
		{[]string{"-M", "-I", "-P", "-p"}, true},
	} {
		fileData := FileDefaults{Space: 1000, TabWidth: 8, Mouse: true}
		require.True(t, Parse(tc.args, ParseCommand, &fileData, &File{}, &File{OutputFlag: true}), "%v", tc.args)
		assert.Equal(t, tc.mouse, fileData.Mouse, "%v", tc.args)
	}
}

func TestParseTheme(t *testing.T) {
	t.Chdir(t.TempDir())
	captureMessages(t)
	fileData := FileDefaults{Space: 1000, TabWidth: 8, Theme: "from-environment"}

	require.True(t, Parse([]string{"-M", "-I", "-C", "solarized"}, ParseCommand, &fileData, &File{}, &File{OutputFlag: true}))
	assert.Equal(t, "solarized", fileData.Theme, "-C overrides the environment")

	listing := FileDefaults{Space: 1000, TabWidth: 8}
	in, out := File{}, File{OutputFlag: true}
	require.True(t, Parse([]string{"-C", "list", "in.txt"}, ParseCommand, &listing, &in, &out))
	assert.True(t, listing.ListThemes)
	assert.Empty(t, listing.Theme)
	assert.False(t, in.Valid || out.Valid, "no files are opened")
	assert.NoFileExists(t, "in.txt")

	messages := captureMessages(t)
	assert.False(t, Parse([]string{"-C"}, ParseCommand, &fileData, &File{}, &File{OutputFlag: true}))
	require.Len(t, *messages, 1)
	assert.Contains(t, (*messages)[0], "-C name", "a missing name is a usage error")
}

// knowOnlyPython makes Python the only language -L knows.
func knowOnlyPython(t *testing.T) {
	old := Language
	Language = func(name string) (string, bool) {
		if strings.EqualFold(name, "python") {
			return "python", true
		}
		return "", false
	}
	t.Cleanup(func() { Language = old })
}

func TestParseLanguage(t *testing.T) {
	t.Chdir(t.TempDir())
	knowOnlyPython(t)
	captureMessages(t)
	require.NoError(t, os.WriteFile("in.txt", []byte("a\n"), 0o644))

	fileData := FileDefaults{Space: 1000, TabWidth: 8}
	in, out := File{}, File{OutputFlag: true}
	require.True(t, Parse([]string{"-M", "-I", "-L", "PYTHON", "in.txt"}, ParseCommand, &fileData, &in, &out))
	t.Cleanup(func() { in.OsFile.Close(); out.OsFile.Close(); os.Remove(out.Tnm) })
	assert.Equal(t, "python", in.Language, "the language's own name, whatever the case it was given in")
	assert.Equal(t, "python", out.Language, "a new file has only its output file to go by")

	input := File{}
	require.True(t, Parse([]string{"-L", "python", "in.txt"}, ParseInput, &fileData, &input, nil))
	t.Cleanup(func() { input.OsFile.Close() })
	assert.Equal(t, "python", input.Language)

	plain := File{}
	require.True(t, Parse([]string{"in.txt"}, ParseInput, &fileData, &plain, nil))
	t.Cleanup(func() { plain.OsFile.Close() })
	assert.Empty(t, plain.Language)

	// FO passes the frame's input file, which names the output file.
	output := File{OutputFlag: true}
	require.True(t, Parse([]string{"out.txt"}, ParseOutput, &fileData, &input, &output))
	t.Cleanup(func() { output.OsFile.Close(); os.Remove(output.Tnm) })
	assert.Equal(t, "python", input.Language, "FO leaves the input file's language alone")
	assert.Empty(t, output.Language)
}

func TestParseListLanguages(t *testing.T) {
	t.Chdir(t.TempDir())
	captureMessages(t)
	fileData := FileDefaults{Space: 1000, TabWidth: 8}
	in, out := File{}, File{OutputFlag: true}
	require.True(t, Parse([]string{"-L", "list", "in.txt"}, ParseCommand, &fileData, &in, &out))
	assert.True(t, fileData.ListLanguages)
	assert.False(t, fileData.ListThemes)
	assert.False(t, in.Valid || out.Valid, "no files are opened")
	assert.NoFileExists(t, "in.txt")
}

func TestParseRejectsBadLanguages(t *testing.T) {
	dir := t.TempDir()
	knowOnlyPython(t)
	tests := []struct {
		args    []string
		kind    ParseKind
		message string
	}{
		{[]string{"-L", "perlx", "in.txt"}, ParseInput, "Unknown language (perlx)"},
		{[]string{"-L", "list", "in.txt"}, ParseInput, "Unknown language (list)"},
		{[]string{"-L", "-M", "in.txt"}, ParseInput, "usage"},
		{[]string{"-L", "python", "out.txt"}, ParseOutput, "usage"},
		{[]string{"-L", "python", "in.txt"}, ParseGlobalInput, "usage"},
		{[]string{"-L", "python", "x.lud"}, ParseExecute, "usage"},
	}
	for _, tc := range tests {
		messages := captureMessages(t)
		fileData := FileDefaults{Space: 1000, TabWidth: 8}
		args := slices.Clone(tc.args)
		args[len(args)-1] = filepath.Join(dir, args[len(args)-1])
		var in, out *File
		if tc.kind == ParseOutput {
			out = &File{OutputFlag: true}
		} else {
			in = &File{}
		}

		assert.False(t, Parse(args, tc.kind, &fileData, in, out), "%v", tc.args)
		require.Len(t, *messages, 1, "%v", tc.args)
		assert.Contains(t, (*messages)[0], tc.message, "%v", tc.args)
	}
	assert.NoFileExists(t, filepath.Join(dir, "out.txt"))
}

func TestParseProgramOptions(t *testing.T) {
	quietMessages := captureMessages(t)
	oldName, oldOptions := ProgramName, ProgramOptions
	t.Cleanup(func() { ProgramName, ProgramOptions = oldName, oldOptions })
	var set []string
	ProgramName = "test"
	ProgramOptions = []ProgramOption{{Letter: 'G', Usage: "size", Description: "how big", Set: func(value string) error {
		if value == "bad" {
			return errors.New("bad size")
		}
		set = append(set, value)
		return nil
	}}}
	parse := func(kind ParseKind, args ...string) (bool, *File) {
		*quietMessages = nil
		input := &File{}
		fileData := FileDefaults{TabWidth: 8}
		ok := Parse(args, kind, &fileData, input, &File{})
		return ok, input
	}

	path := filepath.Join(t.TempDir(), "f.txt")
	require.NoError(t, os.WriteFile(path, nil, 0o644))
	ok, input := parse(ParseCommand, "-hG", "9x9", "-M", path)
	assert.True(t, ok)
	assert.Equal(t, []string{"9x9"}, set)
	assert.Equal(t, path, input.Filename, "the value should not be taken for a file")
	input.OsFile.Close()

	ok, _ = parse(ParseCommand, "-G", "bad")
	assert.False(t, ok)
	assert.Equal(t, []string{"bad size"}, *quietMessages)

	ok, _ = parse(ParseCommand, "-G")
	assert.False(t, ok, "it needs a value")
	require.Len(t, *quietMessages, 1)
	assert.Regexp(t, `^usage: test `, (*quietMessages)[0])
	assert.Regexp(t, `(?m)^  -G size +how big$`, (*quietMessages)[0])

	ok, _ = parse(ParseEdit, "-G", "8x8", path)
	assert.False(t, ok, "it is only for starting up")
	assert.Equal(t, []string{"9x9"}, set)
}

func TestParseADirectoryToList(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	t.Chdir(dir)
	require.NoError(t, os.Mkdir("src", 0o700))
	captureMessages(t)

	for _, tc := range []struct{ name, want string }{
		{".", dir}, {"./", dir}, {"src/", filepath.Join(dir, "src")}, {dir + "/src", filepath.Join(dir, "src")},
	} {
		fileData := FileDefaults{Space: 1000, TabWidth: 8}
		in, out := File{}, File{OutputFlag: true}
		require.True(t, Parse([]string{"-M", "-I", tc.name}, ParseCommand, &fileData, &in, &out), tc.name)
		assert.Equal(t, tc.want, fileData.Directory)
		assert.False(t, in.Valid || out.Valid, "no files are opened")
	}
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	assert.Len(t, entries, 1, "no output file is left")
}
