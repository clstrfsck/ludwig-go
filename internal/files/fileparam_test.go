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
		{"-c", "out.txt"},
		{"-r", "out.txt"},
		{"-i", "start-up", "out.txt"},
		{"-s", "500", "out.txt"},
		{"-o", "out.txt"},
		{"-O", "out.txt"},
		{"-q", "out.txt"},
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
	assert.Equal(t, []string{fileUsage}, *quietMessages)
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

func TestParseStartUpOptions(t *testing.T) {
	t.Chdir(t.TempDir())
	home, err := os.Getwd()
	require.NoError(t, err)
	t.Setenv("HOME", home)
	defaults := FileDefaults{
		OldCmds: true, Highlighting: true, Mouse: true, Space: 1000, Versions: 1,
		Initial: filepath.Join(home, ".ludwigrc"),
	}
	for _, tt := range []struct {
		options string
		change  func(*FileDefaults)
	}{
		{"", func(*FileDefaults) {}},
		{"-H", func(d *FileDefaults) { d.Highlighting = false }},
		{"-H -h", func(*FileDefaults) {}},
		{"-O", func(d *FileDefaults) { d.OldCmds = false }},
		{"-O -o", func(*FileDefaults) {}},
		{"-I", func(d *FileDefaults) { d.Initial = "" }},
		{"-i ~/start-up -H", func(d *FileDefaults) { d.Initial, d.Highlighting = filepath.Join(home, "start-up"), false }},
		{"-i -h -H", func(d *FileDefaults) { d.Initial, d.Highlighting = filepath.Join(home, "-h"), false }},
		{"-b 3 -H", func(d *FileDefaults) { d.Versions, d.Highlighting = 3, false }},
		{"-B 3 -H", func(d *FileDefaults) { d.Versions, d.Purge, d.Highlighting = 3, true, false }},
		{"-B 3 -b 2", func(d *FileDefaults) { d.Versions = 2 }},
		{"-bB 3 2", func(d *FileDefaults) { d.Versions, d.Purge = 2, true }},
		{"-s 500 -H", func(d *FileDefaults) { d.Space, d.Highlighting = 500, false }},
		{"-w 2 -H", func(d *FileDefaults) { d.TabWidth, d.Highlighting = 2, false }},
		{"-w 8 -H", func(d *FileDefaults) { d.TabWidth, d.Highlighting = 8, false }},
		{"-E", func(d *FileDefaults) { d.IgnoreEditorConfig = true }},
		{"-C blue -H", func(d *FileDefaults) { d.Theme, d.Highlighting = "blue", false }},
		{"-C list -H", func(d *FileDefaults) { d.ListThemes, d.Highlighting = true, false }},
		{"-L list -H", func(d *FileDefaults) { d.ListLanguages, d.Highlighting = true, false }},
	} {
		want, got := defaults, defaults
		got.Initial = ""
		tt.change(&want)

		assert.True(t, Parse(strings.Fields(tt.options), ParseCommand, &got, &File{}, &File{OutputFlag: true}), tt.options)
		assert.Equal(t, want, got, tt.options)
	}
}

func TestParseRejectsBadStartUpOptions(t *testing.T) {
	for _, options := range []string{
		"-b", "-b x", "-B", "-B x", "-s", "-s x", "-w", "-w x", "-w 1", "-w 9", "-c -r", "-r -c",
		"-i", "-m", "-i ~no-such-user-here/f", "-q", "-Hq", "-q value",
	} {
		messages := captureMessages(t)
		fileData := FileDefaults{}
		assert.False(t, Parse(strings.Fields(options), ParseCommand, &fileData, &File{}, &File{OutputFlag: true}), options)
		assert.Equal(t, []string{commandUsage()}, *messages, options)
		assert.Equal(t, FileDefaults{}, fileData, options)
	}
}

func TestParseWithoutAHomeDirectory(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("HOME", "")
	fileData := FileDefaults{}
	require.True(t, Parse(nil, ParseCommand, &fileData, &File{}, &File{OutputFlag: true}))
	assert.Equal(t, ".ludwigrc", fileData.Initial)
}

func TestParseOpensFiles(t *testing.T) {
	const notOpened = ""
	for _, tt := range []struct {
		name    string
		kind    ParseKind
		args    string
		in, out string // the files opened
		fails   bool
		message string
		// remembered is what the default memory file holds.
		remembered string
	}{
		{name: "Command", kind: ParseCommand, args: "a", in: "a", out: "a"},
		{name: "CommandNewFile", kind: ParseCommand, args: "new", in: notOpened, out: "new"},
		{name: "CommandTwoFiles", kind: ParseCommand, args: "a new", in: "a", out: "new"},
		{name: "CommandNoFirstFile", kind: ParseCommand, args: "new a", fails: true, message: "Error opening (DIR/new) as input"},
		{name: "CommandThreeFiles", kind: ParseCommand, args: "a b c", fails: true, message: "More than two files specified"},
		{name: "CommandNoFile", kind: ParseCommand},
		{name: "CommandRemembered", kind: ParseCommand, remembered: "a", in: "a", out: "a"},
		{name: "CommandNotToRemember", kind: ParseCommand, args: "-M", remembered: "a"},
		{name: "CommandRememberedFileGone", kind: ParseCommand, remembered: "gone"},
		{name: "CommandRememberedDirectory", kind: ParseCommand, remembered: "sub", fails: true, message: "Error opening (DIR/sub) as input"},
		{name: "CommandUnwritable", kind: ParseCommand, args: "a nowhere/a", in: "a", fails: true, message: "Error opening (DIR/nowhere/a-lw) as output"},
		{name: "ReadOnly", kind: ParseCommand, args: "-r a", in: "a", out: notOpened},
		{name: "ReadOnlyNotThere", kind: ParseCommand, args: "-r new", fails: true, message: "Error opening (DIR/new) as input"},
		{name: "ReadOnlyTwoFiles", kind: ParseCommand, args: "-r a b", fails: true, message: "Only one file name can be specified"},
		{name: "Create", kind: ParseCommand, args: "-c new", in: notOpened, out: "new"},
		{name: "CreateAlreadyThere", kind: ParseCommand, args: "-c a", fails: true, message: "File (DIR/a) already exists"},
		{name: "CreateTwoFiles", kind: ParseCommand, args: "-c new b", fails: true, message: "Only one file name can be specified"},
		{name: "Edit", kind: ParseEdit, args: "a", in: "a", out: "a"},
		{name: "EditTwoFiles", kind: ParseEdit, args: "a new", in: "a", out: "new"},
		{name: "EditNotThere", kind: ParseEdit, args: "new", fails: true, message: "Error opening (DIR/new) as input"},
		{name: "EditDirectory", kind: ParseEdit, args: "sub", fails: true, message: "Error opening (DIR/sub) as input"},
		{name: "EditNoFile", kind: ParseEdit, fails: true},
		{name: "EditRemembered", kind: ParseEdit, args: "-m memory", in: "a", out: "a"},
		{name: "EditRememberedInAFileLikeAnOption", kind: ParseEdit, args: "-m -U", in: "a", out: "a"},
		{name: "EditNothingRemembered", kind: ParseEdit, args: "-m new", fails: true, message: "Error opening memory file (DIR/new)"},
		{name: "Input", kind: ParseInput, args: "a", in: "a"},
		{name: "InputNotThere", kind: ParseInput, args: "new", fails: true, message: "Error opening (DIR/new) as input"},
		{name: "InputOfNobody", kind: ParseInput, args: "~no-such-user-here/f", fails: true, message: "Error in filename (~no-such-user-here/f)"},
		{name: "InputTwoFiles", kind: ParseInput, args: "a b", fails: true, message: "Only one file name can be specified"},
		{name: "InputNoFile", kind: ParseInput, fails: true},
		{name: "InputRemembered", kind: ParseInput, args: "-m memory", in: "a"},
		{name: "InputNothingRemembered", kind: ParseInput, args: "-m new", fails: true, message: "Error opening (DIR/new) as input"},
		{name: "GlobalInput", kind: ParseGlobalInput, args: "a", in: "a"},
		{name: "GlobalInputTwoFiles", kind: ParseGlobalInput, args: "a b", fails: true, message: "Only one file name can be specified"},
		{name: "Execute", kind: ParseExecute, args: "a", in: "a"},
		{name: "ExecuteNotThere", kind: ParseExecute, args: "new", fails: true},
		{name: "ExecuteOfNobody", kind: ParseExecute, args: "~no-such-user-here/f", fails: true, message: "Error in filename (~no-such-user-here/f)"},
		{name: "ExecuteNoFile", kind: ParseExecute, fails: true},
		{name: "ExecuteTwoFiles", kind: ParseExecute, args: "a b", fails: true, message: "Only one file name can be specified"},
		{name: "Output", kind: ParseOutput, args: "new", out: "new"},
		{name: "OutputDirectory", kind: ParseOutput, args: "sub", fails: true, message: "File (DIR/sub) is a directory"},
		{name: "OutputNoFile", kind: ParseOutput, fails: true},
		{name: "OutputTwoFiles", kind: ParseOutput, args: "a b", fails: true, message: "Only one file name can be specified"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			messages := captureMessages(t)
			dir := t.TempDir()
			t.Chdir(dir)
			dir, err := os.Getwd()
			require.NoError(t, err)
			t.Setenv("HOME", dir)
			require.NoError(t, os.Mkdir("sub", 0o755))
			for name, content := range map[string]string{"a": "", "b": "", "memory": filepath.Join(dir, "a"), "-U": filepath.Join(dir, "a")} {
				require.NoError(t, os.WriteFile(name, []byte(content), 0o644))
			}
			if tt.remembered != "" {
				require.NoError(t, os.WriteFile(".lud_memory", []byte(filepath.Join(dir, tt.remembered)), 0o644))
			}
			var in, out *File
			if tt.kind != ParseOutput {
				in = &File{}
			}
			if tt.kind == ParseCommand || tt.kind == ParseEdit || tt.kind == ParseOutput {
				out = &File{OutputFlag: true}
			}
			fileData := FileDefaults{TabWidth: 5}

			assert.Equal(t, !tt.fails, Parse(strings.Fields(tt.args), tt.kind, &fileData, in, out))

			var want []string
			if tt.message != "" {
				want = []string{strings.ReplaceAll(tt.message, "DIR", dir)}
			}
			assert.Equal(t, want, *messages)
			for fyle, want := range map[*File]string{in: tt.in, out: tt.out} {
				switch {
				case fyle == nil:
				case want == notOpened:
					assert.False(t, fyle.Valid)
					assert.Nil(t, fyle.OsFile)
				default:
					assert.True(t, fyle.Valid)
					assert.Equal(t, filepath.Join(dir, want), fyle.Filename)
					assert.Equal(t, 5, fyle.TabWidth)
					assert.NoError(t, fyle.OsFile.Close())
				}
			}
		})
	}
}

func TestParseInputWithAnEmptyName(t *testing.T) {
	messages := captureMessages(t)
	assert.False(t, Parse(FileParamArgs(""), ParseInput, &FileDefaults{}, &File{}, nil))
	assert.Equal(t, []string{"Error opening () as input"}, *messages)
}

func TestParseOutputNamedAfterItsInput(t *testing.T) {
	in := File{Filename: filepath.Join(t.TempDir(), "f.txt")}
	out := File{OutputFlag: true}
	require.True(t, Parse(nil, ParseOutput, &FileDefaults{}, &in, &out))
	t.Cleanup(func() { out.OsFile.Close() })
	assert.Equal(t, in.Filename, out.Filename)
	assert.Same(t, &in, out.Source)
}

func TestParseGivesFilesTheirSettings(t *testing.T) {
	name := filepath.Join(t.TempDir(), "f.txt")
	require.NoError(t, os.WriteFile(name, nil, 0o644))
	memory := filepath.Join(filepath.Dir(name), "memory")
	for _, kind := range []ParseKind{ParseCommand, ParseEdit} {
		in, out := File{}, File{OutputFlag: true}
		require.True(t, Parse([]string{"-tB", "3", "-m", memory, name}, kind, &FileDefaults{}, &in, &out))
		t.Cleanup(func() { in.OsFile.Close(); out.OsFile.Close() })

		assert.Equal(t, EntabAlways, in.Entab)
		assert.Equal(t, EntabAlways, out.Entab)
		assert.Equal(t, 3, out.Versions)
		assert.True(t, out.Purge)
		assert.Equal(t, memory, out.Memory)
	}
}

func TestParseIgnoresEditorConfig(t *testing.T) {
	name := filepath.Join(t.TempDir(), "f.txt")
	require.NoError(t, os.WriteFile(name, nil, 0o644))
	for _, tt := range []struct {
		name     string
		kind     ParseKind
		args     []string
		defaults bool
		want     bool
	}{
		{name: "Followed", kind: ParseInput},
		{name: "OptionE", kind: ParseInput, args: []string{"-E"}, want: true},
		{name: "ByDefault", kind: ParseInput, defaults: true, want: true},
		{name: "CommandsToExecute", kind: ParseExecute, want: true},
	} {
		var in File
		fileData := FileDefaults{IgnoreEditorConfig: tt.defaults}
		require.True(t, Parse(append(tt.args, name), tt.kind, &fileData, &in, nil), tt.name)
		require.NoError(t, in.OsFile.Close())
		assert.Equal(t, tt.want, in.IgnoreEditorConfig, tt.name)
	}
}

func TestParseStandardInput(t *testing.T) {
	in := File{EOF: true, LCounter: 3}
	require.True(t, Parse(nil, ParseStdin, &FileDefaults{TabWidth: 5}, &in, nil))
	assert.Equal(t, File{Valid: true, TabWidth: 5, OsFile: os.Stdin, Reader: Stdin}, in)
}
