// Tests for the window commands (W*), using the fake terminal.

package ludwig

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/text"
)

// windowFrame builds a frame of n numbered lines ("line 1", "line 2", ...)
// in a terminal of the given size, loads it onto the screen, and returns it
// with its lines. The window height is the full terminal height.
func windowFrame(t *testing.T, n, width, height int) (*Frame, []*text.Line, *fakeTerminal) {
	t.Helper()
	ft := useFakeTerminal(t, width, height)
	content := make([]string, n)
	for i := range content {
		content[i] = fmt.Sprintf("line %d", i+1)
	}
	frame, lines := screenFrame(t, width, height, content)
	return frame, lines, ft
}

// dotLineNr returns the 1-based number of the line Dot is on.
func dotLineNr(frame *Frame) int {
	return frame.Dot.Line.Number()
}

func TestWindowTopAndEnd(t *testing.T) {
	t.Run("TopMovesToFirstLine", func(t *testing.T) {
		frame, lines, _ := windowFrame(t, 5, 20, 4)
		frame.Dot = text.MarkCreate(lines[3], 3, frame.Dot)

		ok := WindowCommand(frame, CmdWindowTop, LeadParamNone, 1, true)

		require.True(t, ok)
		assert.Same(t, lines[0], frame.Dot.Line, "dot should be on the first line")
		assert.Equal(t, 3, frame.Dot.Col, "column should be kept")
	})

	t.Run("EndMovesToNullLine", func(t *testing.T) {
		frame, _, _ := windowFrame(t, 5, 20, 4)

		ok := WindowCommand(frame, CmdWindowEnd, LeadParamNone, 1, true)

		require.True(t, ok)
		assert.Same(t, frame.LastGroup.LastLine, frame.Dot.Line, "dot should be on the null line")
		assert.Nil(t, frame.Dot.Line.Next())
	})
}

func TestWindowForwardAndBackward(t *testing.T) {
	t.Run("ForwardMovesByWindowHeight", func(t *testing.T) {
		frame, _, _ := windowFrame(t, 20, 20, 4)

		ok := WindowCommand(frame, CmdWindowForward, LeadParamNone, 1, true)

		require.True(t, ok)
		assert.Equal(t, 5, dotLineNr(frame), "dot should move down ScrHeight lines")
	})

	t.Run("ForwardByCount", func(t *testing.T) {
		frame, _, _ := windowFrame(t, 20, 20, 4)

		ok := WindowCommand(frame, CmdWindowForward, LeadParamPInt, 2, true)

		require.True(t, ok)
		assert.Equal(t, 9, dotLineNr(frame), "dot should move down 2*ScrHeight lines")
	})

	t.Run("ForwardPastEndStopsAtNullLine", func(t *testing.T) {
		frame, _, _ := windowFrame(t, 5, 20, 4)

		ok := WindowCommand(frame, CmdWindowForward, LeadParamPInt, 3, true)

		require.True(t, ok)
		assert.Same(t, frame.LastGroup.LastLine, frame.Dot.Line, "dot should stop on the null line")
	})

	t.Run("BackwardMovesByWindowHeight", func(t *testing.T) {
		frame, lines, _ := windowFrame(t, 20, 20, 4)
		frame.Dot = text.MarkCreate(lines[9], 1, frame.Dot)

		ok := WindowCommand(frame, CmdWindowBackward, LeadParamNone, 1, true)

		require.True(t, ok)
		assert.Equal(t, 6, dotLineNr(frame), "dot should move up ScrHeight lines")
	})

	t.Run("BackwardPastStartStopsAtFirstLine", func(t *testing.T) {
		frame, lines, _ := windowFrame(t, 20, 20, 4)
		frame.Dot = text.MarkCreate(lines[2], 2, frame.Dot)

		ok := WindowCommand(frame, CmdWindowBackward, LeadParamNone, 1, true)

		require.True(t, ok)
		assert.Same(t, lines[0], frame.Dot.Line, "dot should stop on the first line")
		assert.Equal(t, 2, frame.Dot.Col, "column should be kept")
	})

	t.Run("ForwardScrollsLoadedScreen", func(t *testing.T) {
		frame, lines, ft := windowFrame(t, 20, 20, 4)
		Screen.Load(lines[0])

		ok := WindowCommand(frame, CmdWindowForward, LeadParamNone, 1, true)

		require.True(t, ok)
		assert.Equal(t, 5, dotLineNr(frame))
		assert.Contains(t, ft.Rows(), "line 5", "the screen should show the new dot line")
	})
}

func TestWindowLeftAndRight(t *testing.T) {
	t.Run("RightSlidesByHalfWidth", func(t *testing.T) {
		frame, lines, _ := windowFrame(t, 3, 20, 4)
		Screen.Load(lines[0])

		ok := WindowCommand(frame, CmdWindowRight, LeadParamNone, 0, true)

		require.True(t, ok)
		assert.Equal(t, 10, frame.ScrOffset, "window should slide right by half its width")
		assert.Equal(t, 11, frame.Dot.Col, "dot should be moved back into the window")
	})

	t.Run("LeftSlidesBack", func(t *testing.T) {
		frame, lines, _ := windowFrame(t, 3, 20, 4)
		Screen.Load(lines[0])
		WindowCommand(frame, CmdWindowRight, LeadParamPInt, 15, true)
		require.Equal(t, 15, frame.ScrOffset)

		ok := WindowCommand(frame, CmdWindowLeft, LeadParamPInt, 5, true)

		require.True(t, ok)
		assert.Equal(t, 10, frame.ScrOffset)
	})

	t.Run("LeftStopsAtColumnOne", func(t *testing.T) {
		frame, lines, _ := windowFrame(t, 3, 20, 4)
		Screen.Load(lines[0])

		ok := WindowCommand(frame, CmdWindowLeft, LeadParamPInt, 5, true)

		require.True(t, ok)
		assert.Equal(t, 0, frame.ScrOffset, "offset should not go below zero")
	})

	t.Run("IgnoredWhenFrameNotOnScreen", func(t *testing.T) {
		frame, _, _ := windowFrame(t, 3, 20, 4)

		ok := WindowCommand(frame, CmdWindowRight, LeadParamNone, 0, true)

		require.True(t, ok)
		assert.Equal(t, 0, frame.ScrOffset, "offset should be unchanged")
	})
}

func TestWindowNewRedraws(t *testing.T) {
	frame, lines, ft := windowFrame(t, 3, 20, 4)
	Screen.Load(lines[0])
	ft.ClearScreen()

	ok := WindowCommand(frame, CmdWindowNew, LeadParamNone, 1, true)

	require.True(t, ok)
	assert.Equal(t, []string{"line 1", "line 2", "line 3"}, ft.Rows()[:3], "the screen should be redrawn")
}

func TestWindowSetHeight(t *testing.T) {
	t.Run("SetsHeight", func(t *testing.T) {
		frame, _, _ := windowFrame(t, 3, 20, 10)

		ok := WindowCommand(frame, CmdWindowSetHeight, LeadParamPInt, 5, true)

		require.True(t, ok)
		assert.Equal(t, 5, frame.ScrHeight)
	})

	t.Run("DefaultsToTerminalHeight", func(t *testing.T) {
		frame, _, _ := windowFrame(t, 3, 20, 10)
		frame.ScrHeight = 4

		ok := WindowCommand(frame, CmdWindowSetHeight, LeadParamNone, 0, true)

		require.True(t, ok)
		assert.Equal(t, 10, frame.ScrHeight)
	})
}
