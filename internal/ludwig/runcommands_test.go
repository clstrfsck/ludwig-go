// A helper that compiles and runs Ludwig commands in-process, as the editor
// runs the commands typed after the command introducer.

package ludwig

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// runCommands puts the lines of commands into frame COMMAND, compiles them as
// a span and runs them on frame, as the editor does for a command line. It
// returns the frame that is current afterwards, and whether the commands
// succeeded. Messages appear on the fake terminal's bottom row; a compile
// error is also written into frame COMMAND, which is returned.
func runCommands(t *testing.T, frame *Frame, ed *Editor, commands ...string) (*Frame, bool) {
	t.Helper()
	cmd := ed.cmdFrame()
	first, last := cmd.FirstLine(), cmd.LastLine().Prev()
	if last != nil {
		text.MarksSqueeze(first, 1, last.Next(), 1)
		text.LinesExtract(first, last)
	}
	cmd.Dot = text.MarkCreate(cmd.LastLine(), 1, cmd.Dot)
	var err error
	cmd.Marks[text.MarkEquals], err = text.InsertTpar(linesTpar(commands), cmd.Dot, cmd.Marks[text.MarkEquals])
	require.NoError(t, err, "put %q into frame COMMAND", commands)
	cmd.Span.MarkOne = text.MarkCreate(cmd.FirstLine(), 1, cmd.Span.MarkOne)
	cmd.Span.MarkTwo = text.MarkCreate(cmd.Dot.Line, cmd.Dot.Col, cmd.Span.MarkTwo)

	ExitAbort = false
	terminal.ClearInterrupt()

	frame, ok := codeCompile(frame, ed.codeStore(), cmd.Span, true)
	if !ok {
		return frame, false
	}
	frame, ok, _ = codeInterpret(frame, ed, LeadParamNone, 1, cmd.Span.Code, true)
	return frame, ok
}

// runAnswering runs commands with runCommands, and each time the editor waits
// for a key it records the screen and types the next of replies. Once the
// replies run out, waiting for a key interrupts the commands.
func runAnswering(
	t *testing.T, frame *Frame, ed *Editor, ft *fakeTerminal, commands string, replies ...string,
) ([]string, *Frame, bool) {
	t.Helper()
	var screens []string
	ft.idle = func() {
		screens = append(screens, strings.Join(ft.Rows(), "\n"))
		if len(replies) > 0 {
			ft.TypeString(replies[0])
			replies = replies[1:]
		}
	}
	frame, ok := runCommands(t, frame, ed, commands)
	return screens, frame, ok
}

// commandFrame returns the LUDWIG frame holding lines, with Dot at the start
// of the first, ready for runCommands. The command table is loaded with the
// default command set. It, the introducer and the keyboard mode are restored when
// the test ends.
func commandFrame(t testing.TB, lines ...string) (*Frame, *Editor, *fakeTerminal) {
	t.Helper()
	frame, ed, ft := editorStructure(t)
	keepKeyboardMode(t)
	oldTable, oldIntroducer, oldCmds := CmdTable, CommandIntroducer, FileData.OldCmds
	t.Cleanup(func() { CmdTable, CommandIntroducer, FileData.OldCmds = oldTable, oldIntroducer, oldCmds })
	loadCommandSpecs()
	loadCommands(true)
	CommandIntroducer = '\\'
	editMode = modeInsert
	if len(lines) > 0 {
		var err error
		frame.Marks[text.MarkEquals], err = text.InsertTpar(linesTpar(lines), frame.Dot, frame.Marks[text.MarkEquals])
		require.NoError(t, err)
		frame.Dot = text.MarkCreate(frame.FirstLine(), 1, frame.Dot)
	}
	return frame, ed, ft
}

// bindProcedure makes key run procedure, as UK does. commandFrame puts back what
// it replaces.
func bindProcedure(t *testing.T, frame *Frame, ed *Editor, key int, procedure string) {
	t.Helper()
	_, err := userKey(frame, ed.codeStore(), ed.heapFrame(), literalTpar(string(rune(key))), literalTpar(procedure))
	require.NoError(t, err)
}

// loadCommands changes to the old or the new command set. commandFrame puts back
// what it replaces.
func loadCommands(old bool) {
	FileData.OldCmds = old
	CmdTable.LoadKeysAndNames(old)
}

// linesTpar returns a trailing parameter that inserts lines, the last without
// a line break after it.
func linesTpar(lines []string) *text.TPar {
	head := literalTpar(lines[0])
	tail := head
	for _, l := range lines[1:] {
		tail.Con = literalTpar(l)
		tail = tail.Con
	}
	return head
}

func TestRunCommands(t *testing.T) {
	t.Run("RunsACommandLine", func(t *testing.T) {
		frame, ed, ft := commandFrame(t, "one", "two")

		frame, ok := runCommands(t, frame, ed, "A I'X'")

		require.True(t, ok, "message: %q %q", ft.Shown(), frameText(frame))
		assert.Equal(t, []string{"one", "Xtwo"}, frameText(frame))
	})

	t.Run("RunsLinesWithComments", func(t *testing.T) {
		frame, ed, _ := commandFrame(t, "one", "two")

		frame, ok := runCommands(t, frame, ed, "A ! to the second line", "I'X'")

		require.True(t, ok)
		assert.Equal(t, []string{"one", "Xtwo"}, frameText(frame))
	})

	t.Run("ReportsAFailingCommand", func(t *testing.T) {
		frame, ed, _ := commandFrame(t, "one")

		frame, ok := runCommands(t, frame, ed, "2A")

		assert.False(t, ok)
		assert.Equal(t, 1, frame.Dot.Line.Number(), "Dot should not move")
	})

	t.Run("WritesACompileErrorIntoFrameCommand", func(t *testing.T) {
		frame, ed, ft := commandFrame(t, "one")

		frame, ok := runCommands(t, frame, ed, "A I'X")

		assert.False(t, ok)
		assert.Equal(t, MsgSyntaxError, ft.Shown())
		assert.Same(t, ed.cmdFrame(), frame)
		assert.Contains(t, frameText(frame)[0], "! Missing trailing delimiter")
	})

	t.Run("ReplacesTheCommandsRunBefore", func(t *testing.T) {
		frame, ed, _ := commandFrame(t, "one")

		frame, ok := runCommands(t, frame, ed, "I'X'")
		require.True(t, ok)
		frame, ok = runCommands(t, frame, ed, "I'Y'")
		require.True(t, ok)

		assert.Equal(t, []string{"XYone"}, frameText(frame))
		assert.Equal(t, []string{"I'Y'"}, frameText(ed.cmdFrame()))
	})
}

// dotMove is a command that moves Dot from dot to want, or that fails and leaves
// it there if want is zero.
type dotMove struct {
	command   string
	dot, want markPlace
}

func (m dotMove) check(t *testing.T, frame *Frame, ed *Editor, ft *fakeTerminal) {
	t.Helper()
	putDot(frame, m.dot)

	_, ok := runCommands(t, frame, ed, m.command)

	want := m.want
	if want == (markPlace{}) {
		want = m.dot
	}
	assert.Equal(t, m.want != markPlace{}, ok)
	assert.Equal(t, want, placeOf(frame.Dot))
	assert.Empty(t, ft.Messages())
}

// noMark is the place of a mark that is not set.
var noMark markPlace

// checkOldDotMoves checks each of moves in the old command set, in a frame of its
// own that holds lines.
func checkOldDotMoves(t *testing.T, lines []string, moves []dotMove) {
	t.Helper()
	checkDotMoves(t, true, lines, noMark, moves)
}

// checkNewDotMoves is checkOldDotMoves for the new command set, with mark 1 at mark.
func checkNewDotMoves(t *testing.T, lines []string, mark markPlace, moves []dotMove) {
	t.Helper()
	checkDotMoves(t, false, lines, mark, moves)
}

func checkDotMoves(t *testing.T, old bool, lines []string, mark markPlace, moves []dotMove) {
	t.Helper()
	for _, move := range moves {
		t.Run(fmt.Sprint(move.command, move.dot), func(t *testing.T) {
			frame, ed, ft := commandFrame(t, lines...)
			loadCommands(old)
			if mark != noMark {
				frame.Marks[1] = text.MarkCreate(frame.LineFromNumber(mark[0]), mark[1], nil)
			}
			move.check(t, frame, ed, ft)
		})
	}
}
