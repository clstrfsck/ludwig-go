package ludwig

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/files"
	"ludwig-go/internal/text"
)

func TestSyntaxLanguages(t *testing.T) {
	names := SyntaxLanguages()
	require.Greater(t, len(names), 150)
	assert.Contains(t, names, "c++")
	assert.Contains(t, names, "OpenSCAD")
	assert.NotContains(t, names, "unknown", "the default syntax is not a language")
	assert.True(t, slices.IsSortedFunc(names, func(a, b string) int {
		return strings.Compare(strings.ToLower(a), strings.ToLower(b))
	}), "in alphabetical order, whatever the case")
}

func TestSyntaxLanguageIgnoresCase(t *testing.T) {
	for given, want := range map[string]string{"python": "python", "PYTHON": "python", "openscad": "OpenSCAD"} {
		got, ok := syntaxLanguage(given)
		assert.True(t, ok, given)
		assert.Equal(t, want, got, given)
	}
	_, ok := syntaxLanguage("perlx")
	assert.False(t, ok)
}

func TestLanguageOptionChoosesTheHighlighter(t *testing.T) {
	script := []string{"my $name = shift;", "print \"hello $name\\n\";"}
	assert.Equal(t, "unknown", openHighlighted(t, "greet", script).Highlighter.language(),
		"no name or first line tells the language")
	assert.Equal(t, "perl", openHighlightedWith(t, "-L perl ", "greet", script).Highlighter.language())
	assert.Equal(t, "python", openHighlightedWith(t, "-L python ", "x.go", []string{"package main"}).Highlighter.language(),
		"-L wins over the name")
}

// commandLineFrame starts editing a file as Ludwig does when given it on
// the command line, with the given options. The file holds lines, or with
// none, does not exist yet.
func commandLineFrame(t *testing.T, name string, lines []string, options ...string) (*Frame, *FileState, string) {
	t.Helper()
	syntaxInitPlain()
	frame, fs, dir, _ := fileTest(t)
	path := filepath.Join(dir, name)
	if lines != nil {
		writeFile(t, path, strings.Join(lines, "\n")+"\n")
	}
	args := append([]string{"-M", "-I"}, options...)
	in, out, err := FileCreateOpen(append(args, path), files.ParseCommand, nil, nil)
	require.NoError(t, err)
	require.Equal(t, lines != nil, in != nil, "only an existing file has an input file")
	require.NotNil(t, out)
	if in != nil {
		fs.Files[1] = in
		fs.Attach(1, frame)
	}
	fs.Files[2] = out
	fs.Attach(2, frame)
	require.True(t, fs.Page(frame))
	return frame, fs, dir
}

// newFileFrame starts editing a file that does not exist yet, as Ludwig
// does when given one on the command line, with the given options.
func newFileFrame(t *testing.T, name string, options ...string) (*Frame, *FileState, string) {
	t.Helper()
	return commandLineFrame(t, name, nil, options...)
}

func TestLanguageOptionOnTheCommandLine(t *testing.T) {
	frame, _, _ := commandLineFrame(t, "x.go", []string{"package main"}, "-L", "python")
	require.NotNil(t, frame.Highlighter)
	assert.Equal(t, "python", frame.Highlighter.language(), "an existing file is highlighted as -L says")
}

func TestLanguageOptionWithFE(t *testing.T) {
	syntaxInitPlain()
	frame, fs, dir, _ := fileTest(t)
	path := filepath.Join(dir, "greet")
	writeFile(t, path, "my $name = shift;\n")
	require.True(t, fs.command(frame, CmdFileEdit, LeadParamNone, 0, nil, literalTpar("-L perl "+path), true))
	require.NotNil(t, frame.Highlighter)
	assert.Equal(t, "perl", frame.Highlighter.language())
}

func TestNewFileKeepsItsLanguageWhenPagedAgain(t *testing.T) {
	frame, fs, _ := newFileFrame(t, "greet", "-L", "perl")
	for range 2 {
		fs.Page(frame)
		require.NotNil(t, frame.Highlighter)
		assert.Equal(t, "perl", frame.Highlighter.language())
	}
}

func TestNewFileIsHighlighted(t *testing.T) {
	byName, _, _ := newFileFrame(t, "new.go")
	require.NotNil(t, byName.Highlighter, "a new file is highlighted by its name")
	assert.Equal(t, "go", byName.Highlighter.language())

	byOption, _, _ := newFileFrame(t, "greet", "-L", "perl")
	require.NotNil(t, byOption.Highlighter)
	assert.Equal(t, "perl", byOption.Highlighter.language())
}

// The text of a new file is the same whatever it is saved as, so it keeps
// its language when its output file changes.
func TestNewFileKeepsItsLanguageWhenSavedElsewhere(t *testing.T) {
	for _, tc := range []struct{ name, option, want string }{
		{"greet", "perl", "perl"},
		{"new.go", "", "go"},
	} {
		var options []string
		if tc.option != "" {
			options = []string{"-L", tc.option}
		}
		frame, fs, dir := newFileFrame(t, tc.name, options...)
		require.True(t, fs.command(frame, CmdFileOutput, LeadParamMinus, 0, nil, nil, true))
		require.True(t, fs.command(frame, CmdFileOutput, LeadParamNone, 0, nil, literalTpar(filepath.Join(dir, "notes.txt")), true))
		fs.Page(frame)
		require.NotNil(t, frame.Highlighter, tc.name)
		assert.Equal(t, tc.want, frame.Highlighter.language(), tc.name)
	}
}

// FO takes its file's name from the input file, and must leave that file's
// language alone.
func TestLanguageLastsThroughFO(t *testing.T) {
	syntaxInitPlain()
	frame, fs, dir, _ := fileTest(t)
	path := filepath.Join(dir, "greet")
	writeFile(t, path, "my $name = shift;\n")
	require.True(t, fs.command(frame, CmdFileInput, LeadParamNone, 0, nil, literalTpar("-L perl "+path), true))
	require.False(t, fs.command(frame, CmdFileOutput, LeadParamNone, 0, nil, literalTpar("-L python "+filepath.Join(dir, "x")), true),
		"FO refuses -L")
	require.True(t, fs.command(frame, CmdFileOutput, LeadParamNone, 0, nil, literalTpar(filepath.Join(dir, "out")), true))
	fs.Page(frame)
	require.NotNil(t, frame.Highlighter)
	assert.Equal(t, "perl", frame.Highlighter.language())
	assert.Equal(t, "perl", frame.inputFileObj().Language)
}

func TestGlobalInputRefusesALanguage(t *testing.T) {
	frame, fs, dir, ft := fileTest(t)
	path := filepath.Join(dir, "in.txt")
	writeFile(t, path, "a\n")
	assert.False(t, fs.command(frame, CmdFileGlobalInput, LeadParamNone, 0, nil, literalTpar("-L perl "+path), true))
	assert.Contains(t, ft.Shown(), "usage")
	assert.True(t, fs.command(frame, CmdFileGlobalInput, LeadParamNone, 0, nil, literalTpar(path), true))
}

func TestAnOutputFileDecidesHowNewTextIsHighlighted(t *testing.T) {
	frame, ed, dir, ft := directoryTest(t)
	initTestRules(t, []testRule{{"keyword", "keyword"}})
	frame.Options.Set(text.OptHighlight)
	insertText(t, frame, "x")
	Screen.Fixup(frame)

	frame, ok := runCommands(t, frame, ed, "FO'"+dir+"/new.go'")

	require.True(t, ok)
	require.NotNil(t, frame.Highlighter)
	assert.NotNil(t, frame.FirstLine().HlRuns(), "text on the screen should be drawn again")
	assert.Equal(t, "x", ft.Row(1))
}
