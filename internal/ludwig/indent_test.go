package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ludwig-go/internal/text"
)

func TestSetIndentation(t *testing.T) {
	frame, _ := paramTest(t)
	require.Equal(t, text.IndentAuto, frame.Indent)

	require.NoError(t, setParams(frame, "I=T"))
	assert.Equal(t, text.IndentTabs, frame.Indent)
	assert.Equal(t, text.IndentAuto, Defaults.Indent, "only in this frame")

	require.NoError(t, setParams(frame, "$I=S"))
	assert.Equal(t, text.IndentSpaces, frame.Indent)
	assert.Equal(t, text.IndentSpaces, Defaults.Indent)
	made, ok := FrameEdit(frame, "NEW")
	require.True(t, ok)
	assert.Equal(t, text.IndentSpaces, made.Indent)

	require.NoError(t, setParams(frame, "I=A,O=I"))
	assert.Equal(t, text.IndentAuto, frame.Indent)
	require.ErrorIs(t, setParams(frame, "I=X"), MsgIndentError)
	assert.Equal(t, text.IndentAuto, frame.Indent)
}

func TestIndentationDisplayed(t *testing.T) {
	for name, tt := range map[string]struct {
		file, line, param, want string
	}{
		"by language":    {"x.go", "package main", "A", "Automatic (tabs)"},
		"by nearby text": {"x.go", "    package main", "A", "Automatic (spaces)"},
		"other language": {"x.py", "import os", "A", "Automatic (spaces)"},
		"tabs":           {"x.py", "import os", "T", "Tabs"},
		"spaces":         {"x.go", "package main", "S", "Spaces"},
	} {
		t.Run(name, func(t *testing.T) {
			frame := openPlain(t, "", tt.file, tt.line)
			require.NoError(t, setParams(frame, "I="+tt.param))
			assert.Equal(t, tt.want, frame.indentName())
		})
	}
}

func TestTabLanguagesExist(t *testing.T) {
	for _, name := range tabLanguages {
		assert.Contains(t, SyntaxLanguages(), name)
	}
}
