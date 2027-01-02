// Tests for the commands that insert, delete and change text.

package ludwig

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// markPlace is a mark's line number and column, or zero if there is no mark.
type markPlace = [2]int

func placeOf(mark *text.Mark) markPlace {
	if mark == nil {
		return markPlace{}
	}
	return markPlace{mark.Line.Number(), mark.Col}
}

// putDot puts Dot at at in frame, which is then as if just read from a file.
func putDot(frame *Frame, at markPlace) {
	frame.Dot = text.MarkCreate(frame.LineFromNumber(at[0]), at[1], frame.Dot)
	frame.Marks[text.MarkEquals] = text.MarkDestroy(frame.Marks[text.MarkEquals])
	frame.Marks[text.MarkModified] = text.MarkDestroy(frame.Marks[text.MarkModified])
	frame.TextModified = false
}

func TestEditingCommands(t *testing.T) {
	const before = "one two|three|four"
	for _, tc := range []struct {
		name, commands string
		at             markPlace
		want           string
		dot, equals    markPlace
	}{
		{"InsertALine", "L", markPlace{2, 3}, "one two||three|four", markPlace{2, 3}, markPlace{3, 3}},
		{"InsertLines", "2L", markPlace{2, 3}, "one two|||three|four", markPlace{2, 3}, markPlace{4, 3}},
		{"InsertLinesAbove", "-2L", markPlace{2, 3}, "one two|||three|four", markPlace{4, 3}, markPlace{2, 3}},
		{"InsertNoLines", "0L", markPlace{2, 3}, before, markPlace{2, 3}, markPlace{2, 3}},
		{"DeleteALine", "K", markPlace{2, 3}, "one two|four", markPlace{2, 3}, markPlace{}},
		{"DeleteNoLines", "0K", markPlace{2, 3}, before, markPlace{2, 3}, markPlace{}},
		{"InsertText", "I'ab'", markPlace{2, 3}, "one two|thabree|four", markPlace{2, 5}, markPlace{2, 3}},
		{"InsertTextRepeatedly", "3I'ab'", markPlace{2, 3}, "one two|thabababree|four", markPlace{2, 9}, markPlace{2, 3}},
		{"InsertNoText", "I''", markPlace{2, 3}, before, markPlace{2, 3}, markPlace{2, 3}},
		{"InsertTextNoTimes", "0I'ab'", markPlace{2, 3}, before, markPlace{2, 3}, markPlace{2, 3}},
		{"InsertTextOfLinesRepeatedly", "2I'a\nb'", markPlace{2, 3}, "one two|tha|ba|bree|four", markPlace{4, 2}, markPlace{2, 3}},
		{"Overtype", "O'ab'", markPlace{2, 3}, "one two|thabe|four", markPlace{2, 5}, markPlace{2, 3}},
		{"OvertypeRepeatedly", "3O'ab'", markPlace{2, 3}, "one two|thababab|four", markPlace{2, 9}, markPlace{2, 3}},
		{"OvertypeNothing", "O''", markPlace{2, 3}, before, markPlace{2, 3}, markPlace{2, 3}},
		{"OvertypeNoTimes", "0O'ab'", markPlace{2, 3}, before, markPlace{2, 3}, markPlace{2, 3}},
		{"Rubout", "ZZ", markPlace{2, 3}, "one two|tree|four", markPlace{2, 2}, markPlace{}},
		{"SplitALine", "SL", markPlace{2, 3}, "one two|th|ree|four", markPlace{3, 1}, markPlace{2, 3}},
		{"SplitTheNullLine", "SL", markPlace{4, 1}, before + "||", markPlace{5, 1}, markPlace{4, 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, ft := commandFrame(t, strings.Split(before, "|")...)
			putDot(frame, tc.at)

			_, ok := runCommands(t, frame, ed, strings.Split(tc.commands, "\n")...)

			require.True(t, ok, ft.Shown())
			assert.Equal(t, tc.want, strings.Join(frameText(frame), "|"))
			assert.Equal(t, tc.dot, placeOf(frame.Dot), "Dot")
			assert.Equal(t, tc.equals, placeOf(frame.Marks[text.MarkEquals]), "Equals")
			assert.Equal(t, tc.want != before, frame.TextModified)
			require.NoError(t, frame.Check())
		})
	}
}

func TestEditingCommandsThatFail(t *testing.T) {
	full := strings.Repeat("x", text.MaxStrLen)
	for _, tc := range []struct {
		name, commands string
		at             markPlace
	}{
		{"DeleteTheNullLine", "K", markPlace{3, 1}},
		{"DeleteTooManyLines", "3K", markPlace{1, 1}},
		{"InsertInAFullLine", "I'a'", markPlace{2, 1}},
		{"OvertypePastTheLongestLine", "O'ab'", markPlace{2, text.MaxStrLen}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, _ := commandFrame(t, "one", full)
			putDot(frame, tc.at)

			_, ok := runCommands(t, frame, ed, tc.commands)

			assert.False(t, ok)
			assert.Equal(t, []string{"one", full}, frameText(frame))
			assert.Equal(t, tc.at, placeOf(frame.Dot))
			assert.False(t, frame.TextModified)
			assert.Empty(t, frameText(ed.oopsFrame()))
		})
	}
}

// TestDeletedTextGoesToOops deletes twice, to show that the second lot follows
// the first, and that OOPS marks only what was deleted last.
func TestDeletedTextGoesToOops(t *testing.T) {
	for _, tc := range []struct {
		name, commands string
		dot, mark      markPlace
		want, oops     string
		endDot         markPlace
		oopsEquals     markPlace
		oopsDot        markPlace
	}{
		{"Lines", "2K", markPlace{2, 3}, markPlace{1, 1}, "one two|five", "first|three|four",
			markPlace{2, 3}, markPlace{2, 1}, markPlace{4, 1}},
		{"BackToAMark", "@1D", markPlace{2, 3}, markPlace{1, 4}, "oneree|four|five", "first| two|th",
			markPlace{1, 4}, markPlace{2, 1}, markPlace{3, 3}},
		{"OnToAMark", "@1D", markPlace{1, 4}, markPlace{2, 3}, "oneree|four|five", "first| two|th",
			markPlace{1, 4}, markPlace{2, 1}, markPlace{3, 3}},
		{"BackToAMarkOnTheLine", "@1D", markPlace{2, 4}, markPlace{2, 2}, "one two|tee|four|five", "first|hr",
			markPlace{2, 2}, markPlace{2, 1}, markPlace{2, 3}},
		{"OnToAMarkOnTheLine", "@1D", markPlace{2, 2}, markPlace{2, 4}, "one two|tee|four|five", "first|hr",
			markPlace{2, 2}, markPlace{2, 1}, markPlace{2, 3}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, ft := commandFrame(t, "first", "one two", "three", "four", "five")
			_, ok := runCommands(t, frame, ed, "K")
			require.True(t, ok)
			oops := ed.oopsFrame()
			oops.Dot = text.MarkCreate(oops.FirstLine(), 1, oops.Dot)
			oops.TextModified = false
			frame.Marks[1] = text.MarkCreate(frame.LineFromNumber(tc.mark[0]), tc.mark[1], frame.Marks[1])
			putDot(frame, tc.dot)

			_, ok = runCommands(t, frame, ed, tc.commands)

			require.True(t, ok, ft.Shown())
			assert.Equal(t, tc.want, strings.Join(frameText(frame), "|"))
			assert.Equal(t, tc.endDot, placeOf(frame.Dot))
			assert.True(t, frame.TextModified)
			assert.Equal(t, tc.oops, strings.Join(frameText(oops), "|"))
			assert.Equal(t, tc.oopsEquals, placeOf(oops.Marks[text.MarkEquals]))
			assert.Equal(t, tc.oopsDot, placeOf(oops.Dot))
			assert.True(t, oops.TextModified)
			require.NoError(t, oops.Check())
		})
	}
}

func TestTextDeletedInOopsIsGone(t *testing.T) {
	for _, tc := range []struct{ name, commands, want string }{
		{"Lines", "K", "ab"},
		{"ToAMark", "@1D", "abef"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, ed, ft := commandFrame(t)
			oops := ed.oopsFrame()
			_, ok := runCommands(t, oops, ed, "I'ab", "cdef'")
			require.True(t, ok)
			oops.Marks[1] = text.MarkCreate(oops.FirstLine(), 3, oops.Marks[1])
			putDot(oops, markPlace{2, 3})

			_, ok = runCommands(t, oops, ed, tc.commands)

			require.True(t, ok, ft.Shown())
			assert.Equal(t, tc.want, strings.Join(frameText(oops), "|"))
			assert.True(t, oops.TextModified)
			require.NoError(t, oops.Check())
		})
	}
}

// TestTypedTextCommands runs commands as if typed or pressed, rather than from a
// procedure.
func TestTypedTextCommands(t *testing.T) {
	const newCommands, oldCommands = false, true
	for _, tc := range []struct {
		name    string
		old     bool
		command Commands
		rept    LeadParam
		from    keyboardMode
		mode    keyboardMode
		want    string
		message text.Error
	}{
		{"OldInsertSwitchesMode", oldCommands, CmdInsertText, LeadParamNone, modeOvertype, modeInsert, "one", ""},
		{"OldInsertTakesNoCount", oldCommands, CmdInsertText, LeadParamPlus, modeOvertype, modeOvertype, "one", MsgSyntaxError},
		{"OldOvertypeSwitchesMode", oldCommands, CmdOvertypeText, LeadParamNone, modeInsert, modeOvertype, "one", ""},
		{"OldOvertypeTakesNoCount", oldCommands, CmdOvertypeText, LeadParamPlus, modeInsert, modeInsert, "one", MsgSyntaxError},
		{"NewInsertInserts", newCommands, CmdInsertText, LeadParamNone, modeOvertype, modeOvertype, "xone", ""},
		{"NewOvertypeOvertypes", newCommands, CmdOvertypeText, LeadParamNone, modeInsert, modeInsert, "xne", ""},
		{"InsertMode", newCommands, CmdInsertMode, LeadParamNone, modeOvertype, modeInsert, "one", ""},
		{"OvertypeMode", newCommands, CmdOvertypeMode, LeadParamNone, modeInsert, modeOvertype, "one", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, ft := commandFrame(t, "one")
			FileData.OldCmds = tc.old
			editMode = tc.from

			_, ok := ed.Execute(frame, tc.command, tc.rept, 1, literalTpar("x"), false)

			assert.Equal(t, tc.message == "", ok)
			assert.Equal(t, tc.message, ft.Shown())
			assert.Equal(t, tc.mode, editMode)
			assert.Equal(t, []string{tc.want}, frameText(frame))
		})
	}
}

// TestInsertInvisibleFillsTheLine asks for as many characters as fit, and for
// one more, which it refuses before reading any.
func TestInsertInvisibleFillsTheLine(t *testing.T) {
	for _, tc := range []struct {
		name string
		col  int
		room int
	}{
		{"InTheText", 2, text.MaxStrLen - 3},
		{"OnItsLastCharacter", 3, text.MaxStrLen - 3},
		{"AtItsEnd", 4, text.MaxStrLen - 3},
		{"PastItsEnd", text.MaxStrLen - 9, 10},
	} {
		for _, extra := range []int{0, 1} {
			t.Run(tc.name, func(t *testing.T) {
				frame, ed, ft := commandFrame(t, "xyz")
				putDot(frame, markPlace{1, tc.col})
				ft.Type('a', terminal.CR)

				_, ok := ed.Execute(frame, CmdInsertInvisible, LeadParamPInt, tc.room+extra, nil, true)

				assert.Equal(t, extra == 0, ok)
				assert.Equal(t, extra == 0, frame.TextModified)
				if extra == 0 {
					assert.Equal(t, 'a', frame.Dot.Line.Str.Get(tc.col))
					assert.Equal(t, tc.col+tc.room, frame.Dot.Col)
				} else {
					assert.Equal(t, []string{"xyz"}, frameText(frame))
					assert.Len(t, ft.keys, 2)
				}
			})
		}
	}
}

func TestInsertInvisibleKeys(t *testing.T) {
	for _, tc := range []struct {
		name     string
		commands string
		keys     string
		ok       bool
		want     string
		beeps    int
	}{
		{"AControlKeyBeeps", "2?", "a" + ctrlA + "b", true, "abxyz", 1},
		{"AnInterruptInsertsNothing", "2?", "a" + ctrlC, false, "xyz", 0},
		{"EnterAlone", ">?", "\r", true, "xyz", 0},
		{"EnterPadsToTheCount", "4?", "ab\r", true, "ab  xyz", 0},
		{"EnterEndsAnyNumber", ">?", "ab\r", true, "abxyz", 0},
		{"BeyondASCII", "3?", "a→c", true, "a→cxyz", 0},
		{"SpacesOfAnyKind", "3?", "\u00a0\u2009\u3000", true, "\u00a0\u2009\u3000xyz", 0},
		{"ASoftHyphen", "1?", "\u00ad", true, "\u00adxyz", 0},
		{"ACharacterWithNoGlyphBeeps", "1?", "\u200ba", true, "axyz", 1},
		{"TheIntroducer", "1?", `\`, true, `\xyz`, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, ft := commandFrame(t, "xyz")
			terminal.NewIntroducer(CommandIntroducer)
			putDot(frame, markPlace{1, 1})
			for _, key := range tc.keys {
				ft.Type(int(key))
			}

			_, ok := runCommands(t, frame, ed, tc.commands)

			assert.Equal(t, tc.ok, ok)
			assert.Equal(t, []string{tc.want}, frameText(frame))
			assert.Equal(t, tc.want != "xyz", frame.TextModified)
			assert.Equal(t, tc.beeps, ft.beeps)
		})
	}

	t.Run("NotInBatchMode", func(t *testing.T) {
		frame, ed, ft := commandFrame(t, "xyz")
		terminal.LudwigMode = terminal.LudwigBatch
		ft.TypeString("a")

		_, ok := runCommands(t, frame, ed, "1?")

		assert.False(t, ok)
		assert.Equal(t, []string{"xyz"}, frameText(frame))
		assert.Equal(t, []int{'a'}, ft.keys)
	})
}

func TestMarginCommands(t *testing.T) {
	type margins [2]int
	for _, tc := range []struct {
		name, commands string
		col            int
		want           margins
		ok             bool
	}{
		{"Left", "{", 9, margins{9, 60}, true},
		{"LeftJustBeforeRight", "{", 59, margins{59, 60}, true},
		{"LeftAtRight", "{", 60, margins{5, 60}, false},
		{"LeftDefault", "-{", 9, margins{2, 60}, true},
		{"Right", "}", 9, margins{5, 9}, true},
		{"RightJustAfterLeft", "}", 6, margins{5, 6}, true},
		{"RightAtLeft", "}", 5, margins{5, 60}, false},
		{"RightDefault", "-}", 9, margins{5, 70}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, ft := commandFrame(t, "text")
			Defaults.MarginLeft, Defaults.MarginRight = 2, 70
			frame.MarginLeft, frame.MarginRight = 5, 60
			frame.Dot.Col = tc.col

			_, ok := runCommands(t, frame, ed, tc.commands)

			assert.Equal(t, tc.ok, ok)
			assert.Equal(t, tc.want, margins{frame.MarginLeft, frame.MarginRight})
			message := MsgLeftMarginGeRight
			if tc.ok {
				message = ""
			}
			assert.Equal(t, message, ft.Shown())
		})
	}
}

// TestWordCommandsReportFailure checks that a word command does what its command
// set says, and fails when there is nowhere to go.
func TestWordCommandsReportFailure(t *testing.T) {
	const words = "one two|three||four"
	for _, tc := range []struct {
		old      bool
		commands string
		ok       bool
		want     string
		dot      markPlace
	}{
		{true, "YA", true, words, markPlace{1, 5}},
		{true, "9YA", false, words, markPlace{1, 1}},
		{true, "YD", true, "two|three||four", markPlace{1, 1}},
		{true, "9YD", false, words, markPlace{1, 1}},
		{false, "AW", true, words, markPlace{1, 5}},
		{false, "9AW", false, words, markPlace{1, 1}},
		{false, "DW", true, "two|three||four", markPlace{1, 1}},
		{false, "9DW", false, words, markPlace{1, 1}},
		{false, "AP", true, words, markPlace{4, 1}},
		{false, "9AP", false, words, markPlace{1, 1}},
		{false, "DP", true, "four", markPlace{1, 1}},
		{false, "9DP", false, words, markPlace{1, 1}},
	} {
		t.Run(tc.commands, func(t *testing.T) {
			frame, ed, _ := commandFrame(t, strings.Split(words, "|")...)
			loadCommands(tc.old)

			_, ok := runCommands(t, frame, ed, tc.commands)

			assert.Equal(t, tc.ok, ok)
			assert.Equal(t, tc.want, strings.Join(frameText(frame), "|"))
			assert.Equal(t, tc.dot, placeOf(frame.Dot))
		})
	}
}
