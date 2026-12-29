package ludwig

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ludwig-go/internal/text"
)

// TestLayingOutTextIgnoresTrailingBlanks runs the word and paragraph commands on
// text with blanks at the ends of its lines, and on the same text without. Dot
// and the visible text should end up the same.
func TestLayingOutTextIgnoresTrailingBlanks(t *testing.T) {
	lines := []string{
		"The first  line of the text", "is short", "", "", "   indented text that is a good", "deal longer than the others are", "x", "", "last one",
	}
	blanks := []string{"  ", "", "   ", "", " ", "    ", " ", " ", " "}
	oldCommands := []string{
		"yf", "2yf", ">yf", "yj", ">yj", "yc", ">yc", "yl", ">yl", "yr", ">yr", "ys", ">ys",
		"ya", "3ya", ">ya", "-ya", "-3ya", "<ya", "0ya",
	}
	newCommands := []string{
		"tff", "2tff", ">tff", "tfj", "tfs", "aw", "3aw", ">aw", "-aw", "-2aw", "<aw", "ap", "2ap", "-ap", ">ap", "<ap", "dp", "2dw",
	}
	for _, old := range []bool{true, false} {
		commands := newCommands
		if old {
			commands = oldCommands
		}
		for _, command := range commands {
			for nr := 1; nr <= len(lines); nr++ {
				for _, col := range []int{1, 7, 30} {
					run := func(ends []string) ([]string, int, int, bool) {
						content := make([]string, len(lines))
						for i, line := range lines {
							content[i] = line + ends[i]
						}
						frame, ed, _ := commandFrame(t, content...)
						FileData.OldCmds = old
						CmdTable.LoadKeysAndNames(old)
						frame.MarginLeft, frame.MarginRight = 1, 40
						frame.Dot = text.MarkCreate(frame.LineFromNumber(nr), col, frame.Dot)
						_, ok := runCommands(t, frame, ed, command)
						got := frameText(frame)
						for i := range got {
							got[i] = strings.TrimRight(got[i], " ")
						}
						return got, frame.Dot.Line.Number(), frame.Dot.Col, ok
					}
					wantText, wantLine, wantCol, wantOK := run(make([]string, len(lines)))
					gotText, gotLine, gotCol, gotOK := run(blanks)
					require.Equal(t, wantOK, gotOK, "%s at %d,%d", command, nr, col)
					require.Equal(t, wantText, gotText, "%s at %d,%d", command, nr, col)
					require.Equal(t, [2]int{wantLine, wantCol}, [2]int{gotLine, gotCol}, "%s at %d,%d", command, nr, col)
				}
			}
		}
	}
}

func TestLayingOutALineRemovesItsTrailingBlanks(t *testing.T) {
	for _, command := range []string{"yf", "yj", "yc", "yl", "yr", "ys"} {
		t.Run(command, func(t *testing.T) {
			frame, ed, _ := commandFrame(t, "some  text  ", "", "next  ")
			frame.MarginLeft, frame.MarginRight = 1, 40
			_, ok := runCommands(t, frame, ed, command)
			require.True(t, ok)
			got := frameText(frame)
			assert.Equal(t, strings.TrimRight(got[0], " "), got[0])
			assert.Equal(t, "next  ", got[2], "a line not laid out is left alone")
		})
	}
	t.Run("where fill breaks a line", func(t *testing.T) {
		frame, ed, _ := commandFrame(t, "one two three", "")
		frame.MarginLeft, frame.MarginRight = 1, 8
		_, ok := runCommands(t, frame, ed, "yf")
		require.True(t, ok)
		assert.Equal(t, []string{"one two", "three", ""}, frameText(frame))
	})
}

func TestRuboutInOvertypeModeAtTheEndOfALine(t *testing.T) {
	oldMode := editMode
	t.Cleanup(func() { editMode = oldMode })
	for _, tt := range []struct {
		col  int
		want string
	}{
		{5, "abc"}, {4, "ab d"}, {7, "abcd"}, {1, "abcd"},
	} {
		frame, _, _ := commandFrame(t, "abcd")
		editMode = modeOvertype
		frame.Dot.Col = tt.col
		charcmdRubout(frame, LeadParamNone, 1, true)
		assert.Equal(t, tt.want, frameText(frame)[0], "column %d", tt.col)
		assert.Equal(t, max(tt.col-1, 1), frame.Dot.Col)
	}
}
