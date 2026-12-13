package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/highlight"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// liveTypingFrame loads a Go-highlighted frame onto a fake terminal, ready
// for typeTextLive.
func liveTypingFrame(t *testing.T, mode keyboardMode, lines []string) (*Frame, []*text.Line, *fakeTerminal) {
	t.Helper()
	ft := useFakeTerminal(t, 40, 6)
	if !syntaxEnabled {
		SyntaxInit(map[string]int{})
	}
	h := syntaxDetectFilename("x.go")
	require.NotNil(t, h, "the Go highlighter should be available")

	frame, textLines := screenFrame(t, 40, 6, lines)
	frame.Highlighter = h
	syntaxHighlightFrame(frame, h)
	Screen.load(textLines[0])
	terminal.NewIntroducer(CommandIntroducer)

	oldMode := editMode
	editMode = mode
	t.Cleanup(func() { editMode = oldMode })
	return frame, textLines, ft
}

func TestTypeTextLive(t *testing.T) {
	src := []string{"x := 1", "y := 2"}
	const ctrlR = 18

	t.Run("HighlightsBeforeTheBatchEnds", func(t *testing.T) {
		frame, lines, ft := liveTypingFrame(t, modeInsert, src)
		before := lines[1].HlState
		var whileWaiting highlight.State
		ft.Type('`')
		ft.idle = func() {
			whileWaiting = lines[1].HlState
			ft.idle = nil
			ft.Type(ctrlR)
		}

		n, ok := typeTextLive(frame, 10)

		assert.True(t, ok)
		assert.Equal(t, 1, n)
		assert.Equal(t, "`x := 1", ft.Row(1), "typed text should be in the line and on screen")
		assert.NotEqual(t, before, whileWaiting, "the open raw string should change the next line's state before the next key")
		assert.Equal(t, []int{ctrlR}, ft.keys, "the terminator should be handed back")
		assert.Equal(t, 2, frame.Dot.Col)
	})

	t.Run("WaitsForQueuedKeys", func(t *testing.T) {
		frame, lines, ft := liveTypingFrame(t, modeInsert, src)
		before := lines[1].HlState
		// A paste: the backquote and the text after it arrive together.
		ft.Type('`', 'a', 'b', ctrlR)

		n, ok := typeTextLive(frame, 10)

		assert.True(t, ok)
		assert.Equal(t, 3, n)
		assert.Equal(t, "`abx := 1", ft.Row(1), "the text should still be drawn")
		assert.Equal(t, before, lines[1].HlState, "highlighting should wait while keys are queued")
		assert.NotZero(t, frame.DirtyLine, "the line should be left marked for highlighting")

		Screen.Fixup(frame)
		assert.NotEqual(t, before, lines[1].HlState, "the next screen fix-up should highlight it")
	})

	t.Run("TypedUTF8IsOneCharacterPerColumn", func(t *testing.T) {
		frame, lines, ft := liveTypingFrame(t, modeInsert, src)
		ft.Type(0xC3, 0xA9, 0xD0, 0xB6, ctrlR) // é ж

		n, ok := typeTextLive(frame, 10)

		assert.True(t, ok)
		assert.Equal(t, 2, n)
		assert.Equal(t, "éжx := 1", lines[0].Str.Slice(1, lines[0].Used))
		assert.Equal(t, 3, frame.Dot.Col)
		assert.Equal(t, "éжx := 1", ft.Row(1))
	})

	t.Run("StopsAtTheLengthLimit", func(t *testing.T) {
		frame, lines, ft := liveTypingFrame(t, modeInsert, src)
		ft.TypeString("abc")

		n, ok := typeTextLive(frame, 2)

		assert.True(t, ok)
		assert.Equal(t, 2, n)
		assert.Equal(t, "abx := 1", lines[0].Str.Slice(1, lines[0].Used))
		assert.Equal(t, []int{'c'}, ft.keys)
	})

	t.Run("OvertypeReplacesInPlace", func(t *testing.T) {
		frame, lines, ft := liveTypingFrame(t, modeOvertype, src)
		ft.Type('z', ctrlR)

		n, ok := typeTextLive(frame, 10)

		assert.True(t, ok)
		assert.Equal(t, 1, n)
		assert.Equal(t, "z := 1", lines[0].Str.Slice(1, lines[0].Used))
		assert.Equal(t, "z := 1", ft.Row(1))
	})
}

func TestTypeTextLiveInterrupt(t *testing.T) {
	src := []string{"x := 1", "y := 2"}

	for name, mode := range map[string]keyboardMode{"Insert": modeInsert, "Overtype": modeOvertype} {
		t.Run(name, func(t *testing.T) {
			frame, lines, ft := liveTypingFrame(t, mode, src)
			before := lines[1].HlState
			beforeMatch := lines[1].HlMatch
			// The fake terminal raises an interrupt when it runs out of keys.
			ft.TypeString("`abcdefgh")

			typeTextLive(frame, 20)

			assert.True(t, terminal.Interrupted())
			assert.Equal(t, "x := 1", lines[0].Str.Slice(1, lines[0].Used), "the batch should be undone")
			assert.Equal(t, "x := 1", ft.Row(1), "the screen should show the original line")
			assert.Equal(t, 1, frame.Dot.Col, "Dot should return to where typing began")
			assert.Equal(t, before, lines[1].HlState, "the following line's highlight state should be restored")
			assert.Equal(t, beforeMatch, lines[1].HlMatch, "the following line's colours should be restored")
		})
	}
}
