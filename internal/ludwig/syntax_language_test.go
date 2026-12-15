package ludwig

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/files"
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
	assert.Equal(t, "unknown", openHighlighted(t, "greet", script).Highlighter.Def.FileType,
		"no name or first line tells the language")
	assert.Equal(t, "perl", openHighlightedWith(t, "-L perl ", "greet", script).Highlighter.Def.FileType)
	assert.Equal(t, "python", openHighlightedWith(t, "-L python ", "x.go", []string{"package main"}).Highlighter.Def.FileType,
		"-L wins over the name")
}

// newFileFrame starts editing a file that does not exist yet, as Ludwig
// does when given one on the command line, with the given options.
func newFileFrame(t *testing.T, name string, options ...string) *Frame {
	t.Helper()
	SyntaxInit(map[string]int{})
	frame, fs, dir, _ := fileTest(t)
	args := append([]string{"-M", "-I"}, options...)
	in, out, err := FileCreateOpen(append(args, filepath.Join(dir, name)), files.ParseCommand, nil, nil)
	require.NoError(t, err)
	require.Nil(t, in, "the file is new")
	require.NotNil(t, out)
	fs.Files[2] = out
	fs.Attach(2, frame)
	require.True(t, fs.Page(frame))
	return frame
}

func TestNewFileIsHighlighted(t *testing.T) {
	byName := newFileFrame(t, "new.go")
	require.NotNil(t, byName.Highlighter, "a new file is highlighted by its name")
	assert.Equal(t, "go", byName.Highlighter.Def.FileType)

	byOption := newFileFrame(t, "greet", "-L", "perl")
	require.NotNil(t, byOption.Highlighter)
	assert.Equal(t, "perl", byOption.Highlighter.Def.FileType)
}
