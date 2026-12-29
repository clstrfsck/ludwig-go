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

func TestCharRange(t *testing.T) {
	tests := []struct {
		name         string
		rept         LeadParam
		count        int
		from, length int
		ok           bool
	}{
		{"None", LeadParamNone, 1, 5, 1, true},
		{"Plus", LeadParamPlus, 1, 5, 1, true},
		{"Count", LeadParamPInt, 3, 5, 3, true},
		{"CountToTheLimit", LeadParamPInt, text.MaxStrLenP - 5, 5, text.MaxStrLenP - 5, true},
		{"CountPastTheLimit", LeadParamPInt, text.MaxStrLenP - 4, 5, text.MaxStrLenP - 4, false},
		{"Minus", LeadParamMinus, -1, 4, 1, true},
		{"NegativeCount", LeadParamNInt, -3, 2, 3, true},
		{"NegativeCountToColumnOne", LeadParamNInt, -4, 1, 4, true},
		{"NegativeCountPastColumnOne", LeadParamNInt, -5, 0, 5, false},
		{"ToTheEnd", LeadParamPIndef, 0, 5, text.MaxStrLenP - 5, true},
		{"ToTheStart", LeadParamNIndef, 0, 1, 4, true},
		{"Marker", LeadParamMarker, 1, 5, 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			from, length, ok := charRange(5, tt.rept, tt.count)
			assert.Equal(t, tt.ok, ok)
			if ok {
				assert.Equal(t, tt.from, from, "from")
				assert.Equal(t, tt.length, length, "length")
			}
		})
	}
}

func TestLineText(t *testing.T) {
	_, line := contentLineInFrame("hello")
	assert.Equal(t, "ell", lineText(line, 2, 3))
	assert.Equal(t, "llo", lineText(line, 3, 10), "stops at the end of the text")
	assert.Equal(t, "", lineText(line, 6, 3), "past the end of the text")
	assert.Equal(t, "", lineText(line, 2, 0))
}

func TestLineTextWithTabs(t *testing.T) {
	_, line := contentLineInFrame("a   b   c")
	line.Str.SetTab(2, 3)
	line.Str.SetTab(6, 3)
	assert.Equal(t, "a\tb\tc", lineText(line, 1, line.Used))
	assert.Equal(t, "\tb", lineText(line, 2, 4))
	assert.Equal(t, "a  ", lineText(line, 1, 3), "a tab copied in part is spaces")
	assert.Equal(t, " b\t", lineText(line, 4, 5))
	assert.Equal(t, " ", lineText(line, 7, 1))
}

func TestTextBetween(t *testing.T) {
	frame, lines := contentLinesInFrame([]string{"first line", "", "middle", "last line"})
	at := func(line *text.Line, col int) *text.Mark { return text.MarkCreate(line, col, nil) }

	t.Run("OneLine", func(t *testing.T) {
		assert.Equal(t, "rst", textBetween(at(lines[0], 3), at(lines[0], 6)))
	})
	t.Run("EitherOrder", func(t *testing.T) {
		assert.Equal(t, "rst", textBetween(at(lines[0], 6), at(lines[0], 3)))
		assert.Equal(t, "line\n\nmid", textBetween(at(lines[2], 4), at(lines[0], 7)))
	})
	t.Run("SameColumn", func(t *testing.T) {
		assert.Equal(t, "", textBetween(at(lines[0], 3), at(lines[0], 3)))
	})
	t.Run("AcrossLines", func(t *testing.T) {
		assert.Equal(t, "line\n\nmiddle\nlast", textBetween(at(lines[0], 7), at(lines[3], 5)))
	})
	t.Run("ToTheStartOfALine", func(t *testing.T) {
		assert.Equal(t, "line\n", textBetween(at(lines[0], 7), at(lines[1], 1)))
	})
	t.Run("PastTheEndOfALine", func(t *testing.T) {
		assert.Equal(t, "\n\nmid", textBetween(at(lines[0], 20), at(lines[2], 4)))
		assert.Equal(t, "dle", textBetween(at(lines[2], 4), at(lines[2], 30)))
	})
	t.Run("ToTheEndOfThePage", func(t *testing.T) {
		assert.Equal(t, "line\n", textBetween(at(lines[3], 6), at(frame.LastLine(), 1)))
	})
	t.Run("WideCharacters", func(t *testing.T) {
		_, wide := contentLinesInFrame([]string{"αβγ δ", "ε"})
		assert.Equal(t, "γ δ\nε", textBetween(at(wide[0], 3), at(wide[1], 2)))
	})
}

func TestUserTerminalCopy(t *testing.T) {
	type state struct {
		lines    []string
		line     int
		col      int
		modified bool
	}
	stateOf := func(frame *Frame) state {
		return state{frameText(frame), frame.Dot.Line.Number(), frame.Dot.Col, frame.TextModified}
	}
	lines := []string{"first line", "second", "third line"}

	tests := []struct {
		name    string
		command string
		col     int
		mark    *[2]int
		want    string
	}{
		{"TheCharacterAtDot", "UT", 3, nil, "r"},
		{"Characters", "4UT", 3, nil, "rst "},
		{"CharactersPastTheEndOfTheText", "20UT", 7, nil, "line"},
		{"CharactersBeforeDot", "-3UT", 6, nil, "rst"},
		{"ToTheEndOfTheLine", ">UT", 7, nil, "line"},
		{"ToTheStartOfTheLine", "<UT", 7, nil, "first "},
		{"ToAMarkAfterDot", "@1UT", 7, &[2]int{3, 6}, "line\nsecond\nthird"},
		{"ToAMarkBeforeDot", "@1UT", 7, &[2]int{1, 3}, "rst "},
		{"ToTheEqualsMark", "=UT", 2, &[2]int{2, 4}, "irst line\nsec"},
	}
	for _, oldCmds := range []bool{true, false} {
		for _, tt := range tests {
			t.Run(fmt.Sprintf("%s/OldCommands=%t", tt.name, oldCmds), func(t *testing.T) {
				frame, ed, ft := commandFrame(t, lines...)
				FileData.OldCmds = oldCmds
				CmdTable.LoadKeysAndNames(oldCmds)
				frame.Dot.Col = tt.col
				if tt.mark != nil {
					mark := text.MarkCreate(frame.LineFromNumber(tt.mark[0]), tt.mark[1], nil)
					if tt.command[0] == '=' {
						frame.Marks[text.MarkEquals] = mark
					} else {
						frame.Marks[1] = mark
					}
				}
				before := stateOf(frame)

				_, ok := runCommands(t, frame, ed, tt.command)

				require.True(t, ok, ft.Messages())
				assert.Equal(t, []string{tt.want}, ft.clipboard)
				assert.Equal(t, before, stateOf(frame), "the frame should not change")
				assert.Contains(t, ft.Messages(), "to the terminal.")
			})
		}
	}

	t.Run("Report", func(t *testing.T) {
		frame, ed, ft := commandFrame(t, "αβγ", "δε")
		frame.Marks[1] = text.MarkCreate(frame.LineFromNumber(2), 2, nil)
		_, ok := runCommands(t, frame, ed, "@1UT")
		require.True(t, ok)
		assert.Equal(t, []string{"αβγ\nδ"}, ft.clipboard)
		assert.Equal(t, "Sent 2 lines (4 characters) to the terminal.", ft.Messages())
	})

	failures := []struct {
		name    string
		command string
		col     int
		message text.Error
	}{
		{"NothingAtDot", "UT", 20, MsgNothingToCopy},
		{"BeforeColumnOne", "-2UT", 2, ""},
	}
	for _, tt := range failures {
		t.Run(tt.name, func(t *testing.T) {
			frame, ed, ft := commandFrame(t, lines...)
			frame.Dot.Col = tt.col
			_, ok := runCommands(t, frame, ed, tt.command)
			assert.False(t, ok)
			assert.Empty(t, ft.clipboard)
			if tt.message != "" {
				assert.Contains(t, ft.Messages(), string(tt.message))
			}
		})
	}

	t.Run("TooMuch", func(t *testing.T) {
		long := strings.Repeat("x", 30000)
		frame, ed, ft := commandFrame(t, long, long, long)
		frame.Marks[1] = text.MarkCreate(frame.LastLine(), 1, nil)
		_, ok := runCommands(t, frame, ed, "@1UT")
		assert.False(t, ok)
		assert.Empty(t, ft.clipboard)
		assert.Contains(t, ft.Messages(), string(MsgTooMuchToCopy))
	})

	t.Run("JustUnderTheLimit", func(t *testing.T) {
		// Three lines and the two line breaks between them.
		long := strings.Repeat("x", (maxTerminalCopy-2)/3)
		last := long + strings.Repeat("x", (maxTerminalCopy-2)%3)
		frame, ed, ft := commandFrame(t, long, long, last)
		frame.Marks[1] = text.MarkCreate(frame.LineFromNumber(3), len(last)+1, nil)
		_, ok := runCommands(t, frame, ed, "@1UT")
		require.True(t, ok, ft.Messages())
		require.Len(t, ft.clipboard, 1)
		assert.Len(t, ft.clipboard[0], maxTerminalCopy)
	})

	t.Run("BatchMode", func(t *testing.T) {
		frame, ed, ft := commandFrame(t, lines...)
		terminal.LudwigMode = terminal.LudwigBatch
		_, ok := runCommands(t, frame, ed, "UT")
		assert.False(t, ok)
		assert.Empty(t, ft.clipboard)
	})
}
