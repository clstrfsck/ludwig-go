package ludwig

import (
	"fmt"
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

func TestDeletingWordsOverLinesTooLongToJoin(t *testing.T) {
	x, y := strings.Repeat("x", 20000), strings.Repeat("y", 20000)
	forWordDeletionsInEachFrame(t, commandIn{"3YD", "3DW"}, func(t *testing.T, d wordDeletion) {
		lines := []string{x + " one", "middle", "two " + y, "end"}
		d.fill(lines, markPlace{1, 20003})
		d.frame.Marks[1] = text.MarkCreate(d.frame.LineFromNumber(1), 20001, nil)
		d.frame.Marks[2] = text.MarkCreate(d.frame.LineFromNumber(1), 20002, nil)
		d.frame.Marks[3] = text.MarkCreate(d.frame.LineFromNumber(2), 3, nil)
		d.frame.Marks[4] = text.MarkCreate(d.frame.LineFromNumber(3), 7, nil)
		want := []string{x + " ", "    " + y, "end"}

		require.True(t, d.run(d.command), d.ft.Messages())

		assert.Equal(t, want, frameText(d.frame))
		assert.Equal(t, markPlace{2, 5}, placeOf(d.frame.Dot))
		assert.Equal(t, markPlace{1, 20001}, placeOf(d.frame.Marks[1]))
		assert.Equal(t, markPlace{2, 5}, placeOf(d.frame.Marks[2]))
		assert.Equal(t, markPlace{2, 5}, placeOf(d.frame.Marks[3]))
		assert.Equal(t, markPlace{2, 7}, placeOf(d.frame.Marks[4]))
		assert.Equal(t, markPlace{2, 5}, placeOf(d.frame.Marks[text.MarkModified]))
		assert.True(t, d.frame.TextModified)
		requireNoStrayMarks(t, d.frame)
		require.NoError(t, d.frame.Check())
		if d.frame != d.oops {
			assert.Equal(t, []string{"one", "middle", "two "}, frameText(d.oops))
		}

		require.True(t, d.frame.Undo())
		assert.Equal(t, lines, frameText(d.frame))
		assert.Equal(t, markPlace{1, 20003}, placeOf(d.frame.Dot))
		assert.Equal(t, markPlace{1, 20002}, placeOf(d.frame.Marks[2]))
		assert.Equal(t, markPlace{2, 3}, placeOf(d.frame.Marks[3]))
		assert.Equal(t, markPlace{3, 7}, placeOf(d.frame.Marks[4]))
		require.True(t, d.frame.Redo())
		assert.Equal(t, want, frameText(d.frame))
	})
}

// Going backwards, the text after the words goes to the column that they start in,
// where it may not fit.
func TestDeletingWordsFailsIfTheTextAfterThemDoesNotFit(t *testing.T) {
	x, y := strings.Repeat("x", 20000), strings.Repeat("y", 20000)
	forWordDeletionsInEachFrame(t, commandIn{"-2YD", "-2DW"}, func(t *testing.T, d wordDeletion) {
		lines := []string{x + " one", "two " + y}
		d.fill(lines, markPlace{2, 9})

		require.False(t, d.run(d.command))

		assert.Contains(t, d.ft.Messages(), string(text.MsgNoRoomOnLine))
		d.requireUntouched(lines, markPlace{2, 9})
	})
}

func TestDeletingToTheEndOfTheLastParagraph(t *testing.T) {
	for _, tc := range []struct {
		name    string
		dot     markPlace
		want    []string
		wantDot markPlace
		oops    []string
	}{
		{"FromTheStartOfALine", markPlace{3, 2}, []string{"one", ""}, markPlace{3, 1}, []string{"two three", "four"}},
		{"FromInsideALine", markPlace{3, 5}, []string{"one", "", "two ", ""}, markPlace{4, 1}, []string{"three", "four"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			forWordDeletionsInEachFrame(t, commandIn{">YD", ""}, func(t *testing.T, d wordDeletion) {
				lines := []string{"one", "", "two three", "four"}
				d.fill(lines, tc.dot)

				require.True(t, d.run(d.command), d.ft.Messages())

				assert.Empty(t, d.ft.Messages())
				assert.Equal(t, tc.want, frameText(d.frame))
				assert.Equal(t, tc.wantDot, placeOf(d.frame.Dot))
				assert.True(t, d.frame.TextModified)
				if d.frame != d.oops {
					assert.Equal(t, tc.oops, frameText(d.oops))
				}
				requireNoStrayMarks(t, d.frame)
				require.True(t, d.frame.Undo())
				assert.Equal(t, lines, frameText(d.frame))
				assert.Equal(t, tc.dot, placeOf(d.frame.Dot))
			})
		})
	}
}

func TestInterruptingADeletionOfWords(t *testing.T) {
	lines := []string{"one two", "three four"}
	for _, tc := range []struct {
		name    string
		calls   int
		deleted bool
	}{
		{"BeforeItDeletes", 0, false},
		{"OnceItHasDeleted", 1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			commandIn{"2YD", "2DW"}.forEachSet(t, func(t *testing.T, old bool, command string) {
				d := newWordDeletion(t, old, false, command)
				d.fill(lines, markPlace{1, 6})
				d.frame.Marks[1] = text.MarkCreate(d.frame.LineFromNumber(2), 9, nil)
				interrupted, calls := text.Interrupted, 0
				text.Interrupted = func() bool { calls++; return calls > tc.calls }
				t.Cleanup(func() { text.Interrupted = interrupted })

				require.False(t, d.run(command))

				if !tc.deleted {
					d.requireUntouched(lines, markPlace{1, 6})
					assert.Equal(t, markPlace{2, 9}, placeOf(d.frame.Marks[1]))
					return
				}
				assert.Equal(t, []string{"one ", "      four"}, frameText(d.frame))
				assert.Equal(t, markPlace{2, 7}, placeOf(d.frame.Dot))
				assert.Equal(t, []string{"two", "three "}, frameText(d.oops))
			})
		})
	}
}

func TestInterruptingADeletionToTheEndOfAParagraph(t *testing.T) {
	commandIn{">YD", ">DW"}.forEachSet(t, func(t *testing.T, old bool, command string) {
		lines := []string{"one two", "three four"}
		d := newWordDeletion(t, old, false, command)
		d.fill(lines, markPlace{1, 6})
		d.frame.LineFromNumber(2).SetBreak(text.BreakCRLF)
		interrupted := text.Interrupted
		text.Interrupted = func() bool { return true }
		t.Cleanup(func() { text.Interrupted = interrupted })

		require.False(t, d.run(command))

		d.requireUntouched(lines, markPlace{1, 6})
		assert.Equal(t, text.BreakCRLF, d.frame.LineFromNumber(2).Break())
	})
}

// wordDeletion is a command that deletes words, and the frame to run it in, which
// may be OOPS.
type wordDeletion struct {
	t       *testing.T
	frame   *Frame
	oops    *Frame
	ed      *Editor
	ft      *fakeTerminal
	command string
}

func newWordDeletion(t *testing.T, old, inOops bool, command string) wordDeletion {
	frame, ed, ft := commandFrame(t)
	loadCommands(old)
	oops := ed.oopsFrame()
	if inOops {
		frame = oops
	}
	return wordDeletion{t, frame, oops, ed, ft, command}
}

func forWordDeletionsInEachFrame(t *testing.T, command commandIn, test func(t *testing.T, d wordDeletion)) {
	for _, inOops := range []bool{false, true} {
		t.Run(fmt.Sprintf("InOops=%v", inOops), func(t *testing.T) {
			command.forEachSet(t, func(t *testing.T, old bool, command string) {
				test(t, newWordDeletion(t, old, inOops, command))
			})
		})
	}
}

func (d wordDeletion) fill(lines []string, dot markPlace) {
	d.t.Helper()
	var err error
	d.frame.Marks[text.MarkEquals], err = text.InsertTpar(linesTpar(lines), d.frame.Dot, d.frame.Marks[text.MarkEquals])
	require.NoError(d.t, err)
	d.frame.TextModified = false
	putDot(d.frame, dot)
	d.frame.History = text.NewHistory()
}

func (d wordDeletion) run(command string) bool {
	d.t.Helper()
	text.BeginStep(d.frame.Frame)
	defer text.EndStep()
	_, ok := runCommands(d.t, d.frame, d.ed, command)
	return ok
}

func (d wordDeletion) requireUntouched(lines []string, dot markPlace) {
	d.t.Helper()
	assert.Equal(d.t, lines, frameText(d.frame))
	assert.Equal(d.t, dot, placeOf(d.frame.Dot))
	assert.False(d.t, d.frame.TextModified)
	if d.frame != d.oops {
		assert.Empty(d.t, frameText(d.oops))
	}
	requireNoStrayMarks(d.t, d.frame)
	require.NoError(d.t, d.frame.Check())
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
