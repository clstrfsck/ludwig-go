// Tests that commands that change nothing do not mark the frame as modified.

package ludwig

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/text"
)

// unchangedFrame returns an unmodified frame with Dot, mark 1 and the Equals
// mark at line and col, and the Modified mark on the fifth line. Span EMPTY is
// empty and at Dot, and span WORD holds the text of the last line.
func unchangedFrame(t *testing.T, old bool, mode keyboardMode, line, col int) (*Frame, *Editor, *fakeTerminal) {
	t.Helper()
	t.Cleanup(text.EndStep)
	frame, ed, ft := commandFrame(t, "one two", "", "UPPER", "six", "modified", "word")
	loadCommands(old)
	editMode = mode
	frame.MarginLeft, frame.MarginRight = 1, 20
	frame.Dot = text.MarkCreate(frame.LineFromNumber(line), col, frame.Dot)
	for _, mark := range []int{1, text.MarkEquals} {
		frame.Marks[mark] = text.MarkCreate(frame.Dot.Line, col, frame.Marks[mark])
	}
	last := frame.LineFromNumber(6)
	require.NoError(t, spans.create(ed.codeStore(), "EMPTY", frame.Dot, frame.Dot))
	require.NoError(t, spans.create(ed.codeStore(), "WORD",
		text.MarkCreate(last, 1, nil), text.MarkCreate(last, 5, nil)))
	frame.Marks[text.MarkModified] = text.MarkCreate(frame.LineFromNumber(5), 3, frame.Marks[text.MarkModified])
	frame.TextModified = false
	ed.oopsFrame().TextModified = false
	return frame, ed, ft
}

// runLines runs commands, which may be several lines, as one step.
func runLines(t *testing.T, frame *Frame, ed *Editor, commands string) (*Frame, bool) {
	t.Helper()
	text.BeginStep(frame.Frame)
	defer text.EndStep()
	return runCommands(t, frame, ed, strings.Split(commands, "\n")...)
}

// commandIn is a command's name in each command set, or "" if it has none.
type commandIn struct{ old, new string }

func (c commandIn) forEachSet(t *testing.T, test func(t *testing.T, old bool, command string)) {
	for _, old := range []bool{true, false} {
		command, set := c.new, "New"
		if old {
			command, set = c.old, "Old"
		}
		if command != "" {
			t.Run(set+" "+command, func(t *testing.T) { test(t, old, command) })
		}
	}
}

func TestCommandsThatChangeNothingDoNotModify(t *testing.T) {
	tests := []struct {
		command   commandIn
		line, col int
	}{
		{commandIn{"0D", "0DC"}, 1, 3},
		{commandIn{"-0D", "-0DC"}, 1, 3},
		{commandIn{"@1D", "@1DC"}, 1, 3},
		{commandIn{"=D", "=DC"}, 1, 3},
		{commandIn{"D", "DC"}, 1, 8},
		{commandIn{"D", "DC"}, 7, 1},
		{commandIn{">D", ">DC"}, 2, 1},
		{commandIn{"<D", "<DC"}, 1, 1},
		{commandIn{"-2D", "-2DC"}, 1, 12},
		{commandIn{"0C", "0CC"}, 1, 3},
		{commandIn{"0YD", "0DW"}, 1, 5},
		{commandIn{"", "@1DW"}, 1, 5},
		{commandIn{"", "0DP"}, 1, 1},
		{commandIn{"", "@1DP"}, 1, 1},
		{commandIn{"0ZZ", "0KX"}, 1, 3},
		{commandIn{">ZZ", ">KX"}, 1, 1},
		{commandIn{"ZZ", "KX"}, 1, 12},
		{commandIn{"0SW", "0TS"}, 1, 3},
		{commandIn{"@1SW", "@1TS"}, 5, 2},
		{commandIn{"%SW", "%TS"}, 4, 2},
		{commandIn{"<SW", "<TS"}, 1, 3},
		{commandIn{">SW", ">TS"}, 6, 3},
		{commandIn{"0*U", "0TCU"}, 1, 3},
		{commandIn{"0*L", "0TCL"}, 1, 3},
		{commandIn{"0*E", "0TCE"}, 1, 3},
		{commandIn{"<*U", "<TCU"}, 1, 1},
		{commandIn{"-*U", "-TCU"}, 1, 12},
		{commandIn{"0'", "0'"}, 1, 3},
		{commandIn{">'", ">'"}, 1, 1},
		{commandIn{"0\"", "0\""}, 3, 3},
		{commandIn{"0K", "0DL"}, 1, 3},
		{commandIn{"0L", "0CL"}, 1, 3},
		{commandIn{"0UI", "0UI"}, 1, 3},
		{commandIn{"0I'x'", "0TI'x'"}, 1, 3},
		{commandIn{"0I'x\ny'", "0TI'x\ny'"}, 1, 3},
		{commandIn{"0O'x'", "0TO'x'"}, 1, 3},
		{commandIn{"YL", "TFL"}, 1, 3},
		{commandIn{"YS", "TFS"}, 1, 3},
		{commandIn{"YJ", "TFJ"}, 1, 3},
		{commandIn{"YF", "TFF"}, 1, 3},
		{commandIn{"R`<``", "R`<``"}, 1, 1},
		{commandIn{"SC'empty'", "SC'empty'"}, 1, 3},
		{commandIn{"ST'empty'", "SM'empty'"}, 1, 3},
		{commandIn{"SA'empty''", "SA'empty''"}, 1, 3},
	}
	for _, mode := range []keyboardMode{modeInsert, modeOvertype} {
		for _, tc := range tests {
			tc.command.forEachSet(t, func(t *testing.T, old bool, command string) {
				frame, ed, ft := unchangedFrame(t, old, mode, tc.line, tc.col)
				before := frameText(frame)

				_, ok := runLines(t, frame, ed, command)

				require.True(t, ok, "%q", ft.Shown())
				require.Equal(t, before, frameText(frame), "the command should change nothing")
				assert.False(t, frame.TextModified)
				assert.False(t, ed.oopsFrame().TextModified)
				mark := frame.Marks[text.MarkModified]
				require.NotNil(t, mark)
				assert.Equal(t, [2]int{5, 3}, [2]int{mark.Line.Number(), mark.Col})

				frame.Dot = text.MarkCreate(frame.LineFromNumber(tc.line), tc.col, frame.Dot)
				frame.TextModified = true
				_, ok = runLines(t, frame, ed, command)
				require.True(t, ok)
				assert.True(t, frame.TextModified, "an edited frame stays modified")
			})
		}
	}
}

func TestCommandsThatChangeNothingMakeNoModifiedMark(t *testing.T) {
	for _, command := range []commandIn{{"0D", "0DC"}, {"@1D", "@1DC"}, {"0SW", "0TS"}, {"YL", "TFL"}} {
		command.forEachSet(t, func(t *testing.T, old bool, command string) {
			frame, ed, _ := unchangedFrame(t, old, modeInsert, 1, 3)
			frame.Marks[text.MarkModified] = text.MarkDestroy(frame.Marks[text.MarkModified])

			_, ok := runLines(t, frame, ed, command)

			require.True(t, ok)
			assert.Nil(t, frame.Marks[text.MarkModified])
		})
	}
}

func TestCommandsThatChangeTextModify(t *testing.T) {
	tests := []struct {
		command   commandIn
		line, col int
	}{
		{commandIn{"D", "DC"}, 1, 3},
		{commandIn{"-2D", "-2DC"}, 1, 9},
		{commandIn{"2A @1D", "2AL @1DC"}, 1, 3},
		{commandIn{"2J @1D", "2AC @1DC"}, 1, 3},
		{commandIn{"C", "CC"}, 1, 3},
		{commandIn{"YD", "DW"}, 1, 1},
		{commandIn{"", "DP"}, 1, 1},
		{commandIn{"ZZ", "KX"}, 1, 3},
		{commandIn{"ZZ", "KX"}, 1, 8},
		{commandIn{"SW", "TS"}, 1, 3},
		{commandIn{"2A @1SW", "2AL @1TS"}, 1, 3},
		{commandIn{"*U", "TCU"}, 1, 3},
		{commandIn{"\"", "\""}, 4, 1},
		{commandIn{"I'x\ny'", "TI'x\ny'"}, 1, 3},
		{commandIn{"YR", "TFR"}, 1, 3},
		{commandIn{"YC", "TFC"}, 1, 3},
		{commandIn{"2A YF", "2AL TFF"}, 1, 1},
		{commandIn{"SC'word'", "SC'word'"}, 1, 3},
		{commandIn{"ST'word'", "SM'word'"}, 1, 3},
		{commandIn{"SA'empty'x'", "SA'empty'x'"}, 1, 3},
		{commandIn{"SA'word''", "SA'word''"}, 1, 3},
		{commandIn{"R'o''", "R'o''"}, 1, 1},
	}
	for _, mode := range []keyboardMode{modeInsert, modeOvertype} {
		for _, tc := range tests {
			tc.command.forEachSet(t, func(t *testing.T, old bool, command string) {
				frame, ed, ft := unchangedFrame(t, old, mode, tc.line, tc.col)
				before := frameText(frame)

				_, ok := runLines(t, frame, ed, command)

				require.True(t, ok, "%q", ft.Shown())
				require.NotEqual(t, before, frameText(frame), "the command should change the text")
				assert.True(t, frame.TextModified)
				if !strings.HasPrefix(command, "SA") {
					assertMarkAt(t, frame.Marks[text.MarkModified], frame.Dot.Line, frame.Dot.Col)
				}
			})
		}
	}
}

func TestReplacingTextWithTheSameTextModifies(t *testing.T) {
	for _, command := range []commandIn{{"3*U", "3TCU"}, {"R'UP'UP'", "R'UP'UP'"}, {"O'UP'", "TO'UP'"}} {
		command.forEachSet(t, func(t *testing.T, old bool, command string) {
			frame, ed, _ := unchangedFrame(t, old, modeInsert, 3, 1)
			before := frameText(frame)

			_, ok := runLines(t, frame, ed, command)

			require.True(t, ok)
			assert.Equal(t, before, frameText(frame))
			assert.True(t, frame.TextModified)
		})
	}
}

func TestMultilineLayoutMarksWhereItEndsIfAnyLineChanges(t *testing.T) {
	frame, ed, _ := commandFrame(t, " one", "two", "three")
	frame.TextModified = false

	_, ok := runStep(t, frame, ed, "3YL")
	t.Cleanup(text.EndStep)

	require.True(t, ok)
	assert.Equal(t, []string{"one", "two", "three"}, frameText(frame))
	assert.True(t, frame.TextModified)
	assertMarkAt(t, frame.Marks[text.MarkModified], frame.LastLine(), 1)
}

func TestTypingACommandThatChangesNothing(t *testing.T) {
	for _, tc := range []struct {
		col      int
		modified bool
	}{{8, false}, {3, true}} {
		frame, _, ft := unchangedFrame(t, true, modeInsert, 1, tc.col)
		ft.TypeString("A")

		assert.True(t, charcmdDelete(frame, LeadParamNone, 1, false))

		assert.Equal(t, tc.modified, frame.TextModified)
	}
}
