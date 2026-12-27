package ludwig

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTheDocumentShownFollowsTheFrame(t *testing.T) {
	frame, fs, dir, ft := fileTest(t)
	Screen.Fixup(frame)
	assert.Empty(t, ft.document)
	assert.False(t, ft.documentEdited)

	editedFile(t, fs, frame, filepath.Join(dir, "f.txt"))
	frame.TextModified = true
	Screen.Fixup(frame)
	assert.Equal(t, "f.txt", ft.document)
	assert.True(t, ft.documentEdited)

	Screen.Fixup(newNamedFrame(t, "OTHER"))
	assert.Empty(t, ft.document)
	assert.False(t, ft.documentEdited)

	require.True(t, fs.command(frame, CmdFileSave, LeadParamNone, 1, nil, nil, true))
	Screen.Fixup(frame)
	assert.Equal(t, "f.txt", ft.document)
	assert.False(t, ft.documentEdited)
}

func TestTheDocumentIsEditedFromTheFirstCharacterTyped(t *testing.T) {
	frame, fs, dir, ft := fileTest(t)
	path := filepath.Join(dir, "f.txt")
	writeFile(t, path, "a\n")
	require.True(t, fs.command(frame, CmdFileEdit, LeadParamNone, 0, nil, literalTpar(path), true))
	Screen.Fixup(frame)
	ft.TypeString("x")
	edited := false
	ft.idle = func() {
		edited = ft.documentEdited
		ft.idle = nil
		ft.Type(13)
	}

	_, ok := typeText(frame, 10)

	require.True(t, ok)
	assert.True(t, edited)
}
