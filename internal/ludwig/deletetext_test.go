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
			"old|one ", markPlace{2, 1}, markPlace{2, 5}},
		{"WordBefore", commandIn{"-YD", "-DW"}, markPlace{1, 6}, "two|three four||five six", markPlace{1, 1},
			"old|one ", markPlace{2, 1}, markPlace{2, 5}},
		{"WordsOnTwoLines", commandIn{"2YD", "2DW"}, markPlace{1, 5}, "one |      four||five six", markPlace{2, 7},
			"old|two|three ", markPlace{2, 1}, markPlace{3, 7}},
		{"Paragraph", commandIn{"", "DP"}, markPlace{2, 3}, "five six", markPlace{1, 1},
			"old|one two|three four|", markPlace{2, 1}, markPlace{5, 1}},
		{"ParagraphBefore", commandIn{"", "-DP"}, markPlace{4, 3}, "five six", markPlace{1, 1},
			"old|one two|three four|", markPlace{2, 1}, markPlace{5, 1}},
		{"WordsToAMark", commandIn{"", "@1DW"}, markPlace{1, 6}, "one |      four||five six", markPlace{2, 7},
			"old|two|three ", markPlace{2, 1}, markPlace{3, 7}},
		{"ParagraphsToAMark", commandIn{"", "@1DP"}, markPlace{4, 3}, "five six", markPlace{1, 1},
			"old|one two|three four|", markPlace{2, 1}, markPlace{5, 1}},
	} {
		tc.command.forEachSet(t, func(t *testing.T, old bool, command string) {
			frame, ed, ft := commandFrame(t, append([]string{"old"}, strings.Split(before, "|")...)...)
			_, ok := runCommands(t, frame, ed, "K")
			require.True(t, ok)
			loadCommands(old)
			oops := ed.oopsFrame()
			oops.Dot = text.MarkCreate(oops.FirstLine(), 1, oops.Dot)
			oops.Span.MarkTwo = text.MarkCreate(oops.FirstLine(), 1, oops.Span.MarkTwo)
			oops.TextModified = false
			frame.Marks[1] = text.MarkCreate(frame.LineFromNumber(2), 7, frame.Marks[1])
			putDot(frame, tc.dot)

			_, ok = runCommands(t, frame, ed, command)

			require.True(t, ok, ft.Shown())
			assert.Equal(t, tc.want, strings.Join(frameText(frame), "|"), tc.name)
			assert.Equal(t, tc.endDot, placeOf(frame.Dot))
			assert.True(t, frame.TextModified)
			assert.Equal(t, tc.oops, strings.Join(frameText(oops), "|"))
			assert.Equal(t, tc.oopsEquals, placeOf(oops.Marks[text.MarkEquals]))
			assert.Equal(t, tc.oopsDot, placeOf(oops.Dot))
			assert.True(t, oops.TextModified)
			for _, f := range []*Frame{frame, oops} {
				require.NoError(t, f.Check())
				requireNoStrayMarks(t, f)
			}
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
			assert.Equal(t, tc.want, strings.Join(frameText(oops), "|"))
			assert.Equal(t, tc.modified != markPlace{}, oops.TextModified)
			assert.Equal(t, tc.modified, placeOf(oops.Marks[text.MarkModified]))
			require.NoError(t, oops.Check())
		})
	}
}

func TestDeletionsThatFail(t *testing.T) {
	x, y := strings.Repeat("x", 20000), strings.Repeat("y", 20000)
	tooLong := string(text.MsgNoRoomOnLine)
	for _, tc := range []struct {
		name    string
		command commandIn
		inOops  bool
		lines   []string
		dot     markPlace
		message string
	}{
		{"JoinsTooLongALine", commandIn{"@1D", "@1DC"}, false, []string{x, y}, markPlace{1, 20001}, tooLong},
		{"JoinsTooLongALineInOops", commandIn{"@1D", "@1DC"}, true, []string{x, y}, markPlace{1, 20001}, ""},
		{"AssignsToASpanThatJoinsTooLongALine", commandIn{"SA'S'new'", "SA'S'new'"}, false, []string{x, y},
			markPlace{1, 1}, tooLong},
		{"NoWordBeforeDot", commandIn{">YD", ">DW"}, false, []string{"", "one", "", "two"}, markPlace{1, 1}, ""},
		{"NoParagraphBeforeDot", commandIn{"", "DP"}, false, []string{"", "one", "", "two"}, markPlace{1, 1}, ""},
		{"TooManyWords", commandIn{"9YD", "9DW"}, false, []string{"one two"}, markPlace{1, 6}, ""},
		{"TooManyParagraphs", commandIn{"", "9DP"}, false, []string{"one", "", "two"}, markPlace{1, 2}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.command.forEachSet(t, func(t *testing.T, old bool, command string) {
				frame, ed, ft := commandFrame(t)
				oops := ed.oopsFrame()
				if tc.inOops {
					frame = oops
				}
				var err error
				frame.Marks[text.MarkEquals], err = text.InsertTpar(linesTpar(tc.lines), frame.Dot, frame.Marks[text.MarkEquals])
				require.NoError(t, err)
				loadCommands(old)
				frame.Marks[1] = text.MarkCreate(frame.LineFromNumber(2), 1, frame.Marks[1])
				require.NoError(t, spans.create(ed.codeStore(), "S",
					text.MarkCreate(frame.FirstLine(), frame.FirstLine().Used+1, nil),
					text.MarkCreate(frame.LineFromNumber(2), 1, nil)))
				putDot(frame, tc.dot)

				_, ok := runCommands(t, frame, ed, command)

				assert.False(t, ok)
				assert.Equal(t, tc.lines, frameText(frame))
				assert.Equal(t, tc.dot, placeOf(frame.Dot))
				assert.False(t, frame.TextModified)
				if tc.message != "" {
					assert.Contains(t, ft.Messages(), tc.message)
				}
				if !tc.inOops {
					assert.Empty(t, frameText(oops))
				}
				require.NoError(t, frame.Check())
			})
		})
	}
}

// requireNoStrayMarks checks that the only marks on frame's lines are the frame's
// own and its span's.
func requireNoStrayMarks(t *testing.T, frame *Frame) {
	t.Helper()
	known := append(frame.Marks[:], frame.Dot, frame.Span.MarkOne, frame.Span.MarkTwo)
	for line := range frame.Lines() {
		for _, mark := range line.Marks() {
			require.Contains(t, known, mark, "stray mark at %v", placeOf(mark))
		}
	}
}
