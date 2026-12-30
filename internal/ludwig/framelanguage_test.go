package ludwig

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/text"
)

// openPlain reads a file of the given name and lines into a frame that is not
// highlighted, with no theme loaded. options are those of FI.
func openPlain(t *testing.T, options, name string, lines ...string) *Frame {
	t.Helper()
	syntaxEnabled = false
	t.Cleanup(syntaxInitPlain)
	frame, fs, dir, _ := fileTest(t)
	frame.Options.Clear(text.OptHighlight)
	path := filepath.Join(dir, name)
	writeFile(t, path, strings.Join(lines, "\n")+"\n")
	require.True(t, fs.command(frame, CmdFileInput, LeadParamNone, 0, nil, literalTpar(options+path), true))
	require.Nil(t, frame.Highlighter)
	return frame
}

func TestLanguageIsFoundWithoutHighlighting(t *testing.T) {
	for _, tt := range []struct {
		options, name, line, want string
	}{
		{"", "x.go", "package main", "go"},
		{"", "go.mod", "module x", "gomod"},
		{"", "Makefile", "all:", "makefile"},
		{"", "x.gd", "extends Node", "gdscript"},
		{"", "greet", "#!/bin/sh", "shell"},
		{"", "notes.txt", "words", "unknown"},
		{"-L python ", "x.go", "package main", "python"},
	} {
		t.Run(tt.options+tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, openPlain(t, tt.options, tt.name, tt.line).language())
		})
	}
}

func TestLanguageOfANewFile(t *testing.T) {
	syntaxEnabled = false
	t.Cleanup(syntaxInitPlain)
	frame, fs, dir, _ := fileTest(t)
	assert.Empty(t, frame.language(), "without a file")

	require.True(t, fs.command(frame, CmdFileOutput, LeadParamNone, 0, nil, literalTpar(filepath.Join(dir, "new.go")), true))

	assert.Equal(t, "go", frame.language())
}

func TestLanguageOfAFrameTooLargeToHighlight(t *testing.T) {
	frame, _ := openLargeGo(t, "")
	require.Nil(t, frame.Highlighter)

	assert.Equal(t, "go", frame.language())
}

func BenchmarkLanguage(b *testing.B) {
	frame, fs, dir, _ := fileTest(b)
	require.True(b, fs.command(frame, CmdFileOutput, LeadParamNone, 0, nil, literalTpar(filepath.Join(dir, "words")), true))
	frame.Highlighter = nil
	for b.Loop() {
		frame.language()
	}
}
