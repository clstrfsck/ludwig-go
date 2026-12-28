// Tests for turning highlighting on and off with option H.

package ludwig

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

func TestOptionHTurnsHighlightingOffAndOn(t *testing.T) {
	frame := openHighlighted(t, "x.go", goLines(5))
	Screen.Fixup(frame)
	first := frame.FirstLine()
	require.NotNil(t, first.HlRuns())

	require.NoError(t, setParams(frame, "O=(-H)"))
	assert.Nil(t, frame.Highlighter)
	assert.Nil(t, first.HlRuns())

	require.True(t, text.Insert(true, 1, text.NewStrFrom("/*"), 2, text.MarkCreate(first, 1, nil)))
	Screen.Fixup(frame)
	assert.Nil(t, first.HlRuns(), "an edit should not colour the line")

	require.NoError(t, setParams(frame, "O=H"))
	require.NotNil(t, frame.Highlighter)
	assert.Equal(t, "go", frame.Highlighter.language())
	assert.NotNil(t, first.HlRuns(), "the screen should be drawn again")
}

func TestHighlightingChangesOnceForAListOfOptions(t *testing.T) {
	frame := openHighlighted(t, "x.go", goLines(5))
	highlighter := frame.Highlighter

	require.NoError(t, setParams(frame, "O=(-H,I,H)"))

	assert.Same(t, highlighter, frame.Highlighter)
}

func TestHighlightingFollowsTheOptionsBeforeABadOne(t *testing.T) {
	frame := openHighlighted(t, "x.go", goLines(5))

	require.ErrorIs(t, setParams(frame, "O=(-H,Z)"), MsgUnknownOption)

	assert.Nil(t, frame.Highlighter)
}

func TestReadingAFileLeavesHighlightingOff(t *testing.T) {
	syntaxInitPlain()
	frame, fs, dir, _ := fileTest(t)
	frame.Options.Clear(text.OptHighlight)
	path := filepath.Join(dir, "greet")
	writeFile(t, path, "my $name = shift;\n")
	require.True(t, fs.command(frame, CmdFileInput, LeadParamNone, 0, nil, literalTpar("-L perl "+path), true))
	require.True(t, fs.Page(frame))
	assert.Nil(t, frame.Highlighter)

	require.NoError(t, setParams(frame, "O=H"))

	require.NotNil(t, frame.Highlighter)
	assert.Equal(t, "perl", frame.Highlighter.language(), "-L still gives the language")
}

func TestAnOutputFileLeavesHighlightingOff(t *testing.T) {
	syntaxInitPlain()
	frame, fs, dir, _ := fileTest(t)
	frame.Options.Clear(text.OptHighlight)

	require.True(t, fs.command(frame, CmdFileOutput, LeadParamNone, 0, nil, literalTpar(filepath.Join(dir, "new.go")), true))

	assert.Nil(t, frame.Highlighter)
}

func TestOptionHWaitsForAFile(t *testing.T) {
	syntaxInitPlain()
	frame, fs, dir, _ := fileTest(t)
	frame.Options.Clear(text.OptHighlight)
	require.NoError(t, setParams(frame, "O=H"))
	require.Nil(t, frame.Highlighter)

	require.True(t, fs.command(frame, CmdFileOutput, LeadParamNone, 0, nil, literalTpar(filepath.Join(dir, "new.go")), true))

	assert.NotNil(t, frame.Highlighter)
}

func TestOptionHForNewFrames(t *testing.T) {
	syntaxInitPlain()
	frame, _, _, _ := fileTest(t)
	require.NoError(t, setParams(frame, "$O=(-H)"))
	off, ok := FrameEdit(frame, "OFF")
	require.True(t, ok)
	require.NoError(t, setParams(frame, "$O=H"))
	on, ok := FrameEdit(frame, "ON")
	require.True(t, ok)

	assert.False(t, off.Options.Has(text.OptHighlight))
	assert.True(t, on.Options.Has(text.OptHighlight))
}

func TestOptionHRefusesAFrameTooLarge(t *testing.T) {
	frame, fs := openLargeGo(t, "")
	fs.warnOfUnhighlightedFrames()
	shown := shownMessages(t)

	require.ErrorIs(t, setParams(frame, "O=H"), MsgTooLargeToHighlight)

	assert.Nil(t, frame.Highlighter)
	assert.False(t, frame.Options.Has(text.OptHighlight))
	fs.warnOfUnhighlightedFrames()
	assert.Empty(t, *shown, "the error is the only message")
}

func TestOptionHStartsAgainAfterAnInterrupt(t *testing.T) {
	frame := openHighlighted(t, "big.go", goLines(1000))
	terminal.Interrupt()
	t.Cleanup(terminal.ClearInterrupt)
	syntaxHighlightThrough(frame, frame.LastLine().Prev())
	terminal.ClearInterrupt()
	assert.False(t, frame.Options.Has(text.OptHighlight))

	require.NoError(t, setParams(frame, "O=H"))

	assert.NotNil(t, frame.Highlighter)
}

func TestOptionHNeedsEnoughColours(t *testing.T) {
	frame, _, _, _ := fileTest(t)
	syntaxEnabled = false
	t.Cleanup(syntaxInitPlain)

	require.ErrorIs(t, setParams(frame, "$O=H"), MsgTooFewColors)

	assert.False(t, frame.Options.Has(text.OptHighlight))
	assert.False(t, Defaults.Options.Has(text.OptHighlight))
}

func TestOptionHLeavesAListingItsColours(t *testing.T) {
	syntaxInitPlain()
	frame, _, dir, _ := directoryTest(t)
	frame, ok := ListDirectory(frame, dir, "")
	require.True(t, ok)
	require.NotNil(t, frame.FirstLine().HlRuns())

	for _, option := range []string{"O=(-H)", "O=H"} {
		require.NoError(t, setParams(frame, option))
		assert.NotNil(t, frame.FirstLine().HlRuns(), option)
	}
}
