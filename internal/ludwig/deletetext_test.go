package ludwig

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ludwig-go/internal/text"
)

func TestDeletingWordsAndParagraphs(t *testing.T) {
	const before = "one two|three four||five six"
	for _, tc := range []struct {
		name       string
		command    commandIn
		dot        markPlace
		want       string
		endDot     markPlace
		oops       string
		oopsEquals markPlace
		oopsDot    markPlace
	}{
		{"Word", commandIn{"YD", "DW"}, markPlace{1, 2}, "two|three four||five six", markPlace{1, 1},
			"old|one", markPlace{2, 1}, markPlace{2, 5}},
		{"WordBefore", commandIn{"-YD", "-DW"}, markPlace{1, 6}, "two|three four||five six", markPlace{1, 1},
			"old|one", markPlace{2, 1}, markPlace{2, 5}},
		{"WordsOnTwoLines", commandIn{"2YD", "2DW"}, markPlace{1, 5}, "one|      four||five six", markPlace{2, 7},
			"old|two|three", markPlace{2, 1}, markPlace{3, 7}},
		{"Paragraph", commandIn{"", "DP"}, markPlace{2, 3}, "five six", markPlace{1, 1},
			"old|one two|three four|", markPlace{2, 1}, markPlace{5, 1}},
		{"ParagraphBefore", commandIn{"", "-DP"}, markPlace{4, 3}, "five six", markPlace{1, 1},
			"old|one two|three four|", markPlace{2, 1}, markPlace{5, 1}},
	} {
		tc.command.forEachSet(t, func(t *testing.T, old bool, command string) {
			frame, ed, ft := commandFrame(t, append([]string{"old"}, strings.Split(before, "|")...)...)
			_, ok := runCommands(t, frame, ed, "K")
			require.True(t, ok)
			loadCommands(old)
			oops := ed.oopsFrame()
			oops.Dot = text.MarkCreate(oops.FirstLine(), 1, oops.Dot)
			oops.TextModified = false
			putDot(frame, tc.dot)

			_, ok = runCommands(t, frame, ed, command)

			require.True(t, ok, ft.Shown())
			assert.Equal(t, tc.want, trimmedText(frame), tc.name)
			assert.Equal(t, tc.endDot, placeOf(frame.Dot))
			assert.True(t, frame.TextModified)
			assert.Equal(t, tc.oops, trimmedText(oops))
			assert.Equal(t, tc.oopsEquals, placeOf(oops.Marks[text.MarkEquals]))
			assert.Equal(t, tc.oopsDot, placeOf(oops.Dot))
			assert.True(t, oops.TextModified)
			require.NoError(t, frame.Check())
			require.NoError(t, oops.Check())
		})
	}
}

func TestDeletingWordsAndParagraphsInOops(t *testing.T) {
	for _, tc := range []struct {
		command  commandIn
		want     string
		modified markPlace
	}{
		{commandIn{"YD", "DW"}, "two|three||four", markPlace{1, 1}},
		{commandIn{"2YD", "2DW"}, "|three||four", markPlace{2, 1}},
		{commandIn{"", "DP"}, "four", markPlace{1, 1}},
		{commandIn{"0YD", "0DW"}, "one two|three||four", markPlace{}},
		{commandIn{"", "0DP"}, "one two|three||four", markPlace{}},
	} {
		tc.command.forEachSet(t, func(t *testing.T, old bool, command string) {
			_, ed, ft := commandFrame(t)
			oops := ed.oopsFrame()
			_, ok := runCommands(t, oops, ed, "I'one two", "three", "", "four'")
			require.True(t, ok)
			loadCommands(old)
			putDot(oops, markPlace{1, 1})

			_, ok = runCommands(t, oops, ed, command)

			require.True(t, ok, ft.Shown())
			assert.Equal(t, tc.want, trimmedText(oops))
			assert.Equal(t, tc.modified != markPlace{}, oops.TextModified)
			assert.Equal(t, tc.modified, placeOf(oops.Marks[text.MarkModified]))
			require.NoError(t, oops.Check())
		})
	}
}

// trimmedText returns frame's lines, without the blanks at their ends.
func trimmedText(frame *Frame) string {
	lines := frameText(frame)
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " ")
	}
	return strings.Join(lines, "|")
}
