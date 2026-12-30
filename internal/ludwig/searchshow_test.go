package ludwig

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// searchCommandFrame returns a frame holding lines, on the screen, that
// shows the matches of G with option G, ready for runCommands.
func searchCommandFrame(t *testing.T, lines ...string) (*Frame, *Editor, *fakeTerminal) {
	t.Helper()
	withoutTheme(t)
	frame, ed, ft := commandFrame(t, lines...)
	frame.Options.Set(text.OptSearchMatches)
	Screen.Fixup(frame)
	return frame, ed, ft
}

// markedText returns the marked cells on the rows of frame's text, leaving
// out the end of the frame, which is drawn dim.
func markedText(ft *fakeTerminal, frame *Frame) [][2]int {
	var cells [][2]int
	for _, cell := range markedCells(ft) {
		if cell[1] < frame.LastLine().ScrRowNr() {
			cells = append(cells, cell)
		}
	}
	return cells
}

// run runs commands on frame, requires them to succeed, and draws the
// screen as the editor does before it waits for the next key.
func run(t *testing.T, frame *Frame, ed *Editor, ft *fakeTerminal, commands string) {
	t.Helper()
	_, ok := runCommands(t, frame, ed, commands)
	require.True(t, ok, ft.Messages())
	Screen.Fixup(frame)
}

func TestGShowsTheMatchesOfItsTarget(t *testing.T) {
	frame, ed, ft := searchCommandFrame(t, "x ab ab", "ab")

	run(t, frame, ed, ft, "G/ab/")

	assert.Same(t, frame, Screen.searchFrame)
	assert.ElementsMatch(t, [][2]int{{3, 1}, {4, 1}, {6, 1}, {7, 1}, {1, 2}, {2, 2}}, markedText(ft, frame))
}

func TestGShowsTheMatchesOfAPattern(t *testing.T) {
	frame, ed, ft := searchCommandFrame(t, "a1 b22")

	run(t, frame, ed, ft, "G`+N`")

	assert.ElementsMatch(t, [][2]int{{2, 1}, {5, 1}, {6, 1}}, markedText(ft, frame))
}

func TestWithoutTheOptionGShowsNothing(t *testing.T) {
	frame, ed, ft := searchCommandFrame(t, "ab")
	frame.Options.Clear(text.OptSearchMatches)

	run(t, frame, ed, ft, "G/ab/")

	assert.Nil(t, Screen.searchFrame)
	assert.Empty(t, markedText(ft, frame))
}

func TestInBatchModeGShowsNothing(t *testing.T) {
	frame, ed, ft := searchCommandFrame(t, "ab")
	terminal.LudwigMode = terminal.LudwigBatch

	_, ok := runCommands(t, frame, ed, "G/ab/")

	require.True(t, ok)
	assert.Nil(t, Screen.searchFrame)
	assert.Empty(t, markedText(ft, frame))
}

func TestAnotherCommandHidesTheMatches(t *testing.T) {
	frame, ed, ft := searchCommandFrame(t, "ab", "ab")
	run(t, frame, ed, ft, "G/ab/")
	require.NotEmpty(t, markedText(ft, frame))

	run(t, frame, ed, ft, "A")

	assert.Nil(t, Screen.searchFrame)
	assert.Empty(t, markedText(ft, frame))
}

func TestAPasteByTheMouseHidesTheMatches(t *testing.T) {
	frame, ed, ft := searchCommandFrame(t, "ab ab")
	run(t, frame, ed, ft, "G/ab/")
	require.Same(t, frame, Screen.searchFrame)
	ft.SetClipboard("X")

	require.NoError(t, mouseCommand(frame, terminal.Mouse{X: 1, Y: 1, Secondary: true}))

	assert.Nil(t, Screen.searchFrame)
	assert.Empty(t, markedText(ft, frame))
}

func TestTheSameCommandLineCanHideTheMatches(t *testing.T) {
	frame, ed, ft := searchCommandFrame(t, "ab", "ab")

	run(t, frame, ed, ft, "G/ab/ A")

	assert.Nil(t, Screen.searchFrame, "the A after G hides them")
	assert.Empty(t, markedText(ft, frame))
}

func TestWindowCommandsKeepTheMatches(t *testing.T) {
	for _, command := range []string{"WU", "WM", "WT", "WE", "WR", "WL"} {
		t.Run(command, func(t *testing.T) {
			frame, ed, ft := searchCommandFrame(t, strings.Repeat("ab ", 60))
			run(t, frame, ed, ft, "G/ab/")

			_, _ = runCommands(t, frame, ed, command)
			Screen.Fixup(frame)

			assert.Same(t, frame, Screen.searchFrame)
			assert.NotEmpty(t, markedText(ft, frame))
		})
	}
}

func TestAnotherGShowsItsOwnTarget(t *testing.T) {
	frame, ed, ft := searchCommandFrame(t, "ab cd ab cd")
	run(t, frame, ed, ft, "G/ab/")

	run(t, frame, ed, ft, "G/cd/")

	assert.ElementsMatch(t, [][2]int{{4, 1}, {5, 1}, {10, 1}, {11, 1}}, markedText(ft, frame))
}

func TestRepeatingGKeepsTheMatches(t *testing.T) {
	frame, ed, ft := searchCommandFrame(t, "ab ab")
	run(t, frame, ed, ft, "G/ab/")

	run(t, frame, ed, ft, "G//")

	assert.Equal(t, 6, frame.Dot.Col, "the repeat found the second match")
	assert.ElementsMatch(t, [][2]int{{1, 1}, {2, 1}, {4, 1}, {5, 1}}, markedText(ft, frame))
}

func TestAFailedGHidesTheMatches(t *testing.T) {
	frame, ed, ft := searchCommandFrame(t, "ab")
	run(t, frame, ed, ft, "G/ab/")

	_, ok := runCommands(t, frame, ed, "G/zz/")
	Screen.Fixup(frame)

	assert.False(t, ok)
	assert.Nil(t, Screen.searchFrame)
	assert.Empty(t, markedText(ft, frame))
}

func TestRShowsItsMatchesWhileItAsks(t *testing.T) {
	frame, ed, ft := searchCommandFrame(t, "ab ab", "ab")
	var marked [][][2]int
	replies := []int{'Y', 'N', 'Y'}
	ft.idle = func() {
		marked = append(marked, markedText(ft, frame))
		if len(replies) > 0 {
			ft.Type(replies[0])
			replies = replies[1:]
		}
	}
	target := &text.TPar{Dlm: '/', Len: 2, Str: text.NewStrFrom("ab")}
	target.Nxt = &text.TPar{Dlm: '/', Len: 1, Str: text.NewStrFrom("x")}

	_, ok := Execute(frame, ed, CmdReplace, LeadParamPInt, 2, target, false)

	require.True(t, ok)
	assert.Equal(t, "x ab", frame.FirstLine().Str.Slice(1, frame.FirstLine().Used))
	require.Len(t, marked, 3)
	assert.Len(t, marked[0], 6)
	assert.Len(t, marked[1], 4, "the one replaced is no longer a match")
	assert.Nil(t, Screen.searchFrame)
	assert.Empty(t, markedText(ft, frame))
}

func TestKeepsSearchShown(t *testing.T) {
	for cmd := Commands(0); cmd <= CmdNoSuch; cmd++ {
		want := cmd == CmdGet || cmd == CmdMouse ||
			(cmd >= CmdWindowForward && cmd <= CmdWindowUpdate)
		assert.Equal(t, want, keepsSearchShown(cmd), "%v", cmd)
	}
}

func TestSearchMatchesOption(t *testing.T) {
	t.Run("OffByDefault", func(t *testing.T) {
		frame, _ := paramTest(t)

		assert.False(t, frame.Options.Has(text.OptSearchMatches))
	})

	t.Run("SetAndCleared", func(t *testing.T) {
		frame, _ := paramTest(t)

		require.NoError(t, setParams(frame, "O=G"))
		assert.True(t, frame.Options.Has(text.OptSearchMatches))

		require.NoError(t, setParams(frame, "O=(-G)"))
		assert.False(t, frame.Options.Has(text.OptSearchMatches))
	})

	t.Run("DollarSetsTheDefaultForNewFrames", func(t *testing.T) {
		frame, _ := paramTest(t)

		require.NoError(t, setParams(frame, "$O=G"))

		assert.True(t, Defaults.Options.Has(text.OptSearchMatches))
		other, ok := FrameEdit(nil, "OTHER")
		require.True(t, ok)
		assert.True(t, other.Options.Has(text.OptSearchMatches))
	})

	t.Run("ShownWithTheOtherOptions", func(t *testing.T) {
		frame, ed, ft := commandFrame(t)
		frame.Options = 0
		frame.Options.Set(text.OptSearchMatches)

		screens, _, ok := runAnswering(t, frame, ed, ft, "EP'O=S'", "\r")

		require.True(t, ok)
		require.Len(t, screens, 1)
		assert.Contains(t, screens[0], "Search Matches        G       On")
		assert.Contains(t, screens[0], "Matching Brackets     B       Off")
	})

	t.Run("ShownByEP", func(t *testing.T) {
		screens, _, _ := parameterScreens(t, func(frame *Frame) {
			frame.Options = 0
			frame.Options.Set(text.OptBracketMatch)
			frame.Options.Set(text.OptSearchMatches)
		}, "\r")

		require.Len(t, screens, 1)
		assert.Contains(t, screens[0], "Editing options                   O = (B,G)")
	})
}
