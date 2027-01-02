package ludwig

import (
	"fmt"
	"slices"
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
		{"NoWordAfter", commandIn{"YD", "DW"}, false, []string{"hello"}, markPlace{1, 3}, ""},
		{"NoParagraphAfter", commandIn{"", "DP"}, false, []string{"hello world"}, markPlace{1, 3}, ""},
		{"TooManyWords", commandIn{"9YD", "9DW"}, false, []string{"one two"}, markPlace{1, 6}, ""},
		{"TooManyParagraphs", commandIn{"", "9DP"}, false, []string{"one", "", "two"}, markPlace{1, 2}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.command.forEachSet(t, func(t *testing.T, old bool, command string) {
				d := newDeletion(t, old, tc.inOops, command)
				d.fill(t, tc.lines, tc.dot)
				d.frame.Marks[1] = text.MarkCreate(d.frame.LineFromNumber(2), 1, d.frame.Marks[1])
				require.NoError(t, spans.create(d.ed.codeStore(), "S",
					text.MarkCreate(d.frame.FirstLine(), d.frame.FirstLine().Used+1, nil),
					text.MarkCreate(d.frame.LineFromNumber(2), 1, nil)))

				require.False(t, d.run(t))

				assert.Equal(t, tc.lines, frameText(d.frame))
				assert.Equal(t, tc.dot, placeOf(d.frame.Dot))
				assert.False(t, d.frame.TextModified)
				if tc.message != "" {
					assert.Contains(t, d.ft.Messages(), tc.message)
				}
				if !tc.inOops {
					assert.Empty(t, frameText(d.oops))
				}
				require.NoError(t, d.frame.Check())
			})
		})
	}
}

func TestDeletingWordsOverLinesTooLongToJoin(t *testing.T) {
	x, y := strings.Repeat("x", 20000), strings.Repeat("y", 20000)
	forDeletionsInEachFrame(t, commandIn{"3YD", "3DW"}, func(t *testing.T, d deletion) {
		lines := []string{x + " one", "middle", "two " + y, "end"}
		d.fill(t, lines, markPlace{1, 20003})
		d.frame.Marks[1] = text.MarkCreate(d.frame.LineFromNumber(1), 20001, nil)
		d.frame.Marks[2] = text.MarkCreate(d.frame.LineFromNumber(1), 20002, nil)
		d.frame.Marks[3] = text.MarkCreate(d.frame.LineFromNumber(2), 3, nil)
		d.frame.Marks[4] = text.MarkCreate(d.frame.LineFromNumber(3), 7, nil)
		want := []string{x + " ", "    " + y, "end"}

		require.True(t, d.run(t), d.ft.Messages())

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
	forDeletionsInEachFrame(t, commandIn{"-2YD", "-2DW"}, func(t *testing.T, d deletion) {
		lines := []string{x + " one", "two " + y}
		d.fill(t, lines, markPlace{2, 9})

		require.False(t, d.run(t))

		assert.Contains(t, d.ft.Messages(), string(text.MsgNoRoomOnLine))
		d.requireUntouched(t, lines, markPlace{2, 9})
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
		{"FromInsideALine", markPlace{3, 5}, []string{"one", "", "two "}, markPlace{4, 1}, []string{"three", "four"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			forDeletionsInEachFrame(t, commandIn{">YD", ""}, func(t *testing.T, d deletion) {
				lines := []string{"one", "", "two three", "four"}
				d.fill(t, lines, tc.dot)

				require.True(t, d.run(t), d.ft.Messages())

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

func TestDeletingToTheEndMovesTheMarksWithDot(t *testing.T) {
	forDeletionsInEachFrame(t, commandIn{">YD", ""}, func(t *testing.T, d deletion) {
		places := map[markPlace]markPlace{
			{1, 2}: {1, 2}, {1, 5}: {2, 1}, {1, 7}: {2, 1}, {2, 3}: {2, 1}, {3, 1}: {2, 1}, {3, 4}: {2, 4},
		}
		d.fill(t, []string{"two three", "four"}, markPlace{1, 7})
		marks := map[markPlace]*text.Mark{}
		for from := range places {
			marks[from] = text.MarkCreate(d.frame.LineFromNumber(from[0]), from[1], nil)
			d.frame.Marks[len(marks)] = marks[from]
		}

		require.True(t, d.run(t), d.ft.Messages())

		for from, want := range places {
			assert.Equal(t, want, placeOf(marks[from]), "the mark at %v", from)
		}
		assert.Equal(t, markPlace{2, 1}, placeOf(d.frame.Dot))
		assert.Equal(t, markPlace{2, 1}, placeOf(d.frame.Marks[text.MarkModified]))
		require.True(t, d.frame.Undo())
		for from := range places {
			assert.Equal(t, from, placeOf(marks[from]), "undone")
		}
	})
}

func TestTextInsertedAfterDeletingToTheEndGoesOnALineOfItsOwn(t *testing.T) {
	frame, ed, ft := commandFrame(t, "two three", "four")
	putDot(frame, markPlace{1, 5})

	_, ok := runCommands(t, frame, ed, ">YD I'X'")

	require.True(t, ok, ft.Messages())
	assert.Equal(t, []string{"two ", "X"}, frameText(frame))
	assert.Equal(t, markPlace{2, 2}, placeOf(frame.Dot))
}

func TestDeletingNoWordsGoesToTheStartOfTheWord(t *testing.T) {
	forDeletionsInEachFrame(t, commandIn{"0YD", "0DW"}, func(t *testing.T, d deletion) {
		lines := []string{"one two"}
		d.fill(t, lines, markPlace{1, 7})

		require.True(t, d.run(t), d.ft.Messages())

		d.requireUntouched(t, lines, markPlace{1, 5})
	})
}

func TestDeletingParagraphsFromTheIndentation(t *testing.T) {
	lines := []string{"  one", "  two", "", "   three", " four", "", "^five", "", "  x", "", "last"}
	for _, tc := range []struct {
		name      string
		command   string
		dot, mark markPlace
		from, to  int
	}{
		{"FirstInFrameColumnOne", "DP", markPlace{1, 1}, markPlace{}, 1, 4},
		{"FirstInFrameBeforeTheWord", "DP", markPlace{1, 2}, markPlace{}, 1, 4},
		{"ColumnOne", "DP", markPlace{4, 1}, markPlace{}, 4, 7},
		{"BeforeTheWord", "DP", markPlace{4, 3}, markPlace{}, 4, 7},
		{"LaterLine", "DP", markPlace{5, 1}, markPlace{}, 4, 7},
		{"TabColumnOne", "DP", markPlace{7, 1}, markPlace{}, 7, 9},
		{"TabBeforeTheWord", "DP", markPlace{7, 8}, markPlace{}, 7, 9},
		{"OneCharacterColumnOne", "DP", markPlace{9, 1}, markPlace{}, 9, 11},
		{"OneCharacterBeforeTheWord", "DP", markPlace{9, 2}, markPlace{}, 9, 11},
		{"BlankLine", "DP", markPlace{6, 1}, markPlace{}, 4, 7},
		{"Several", "2DP", markPlace{4, 1}, markPlace{}, 4, 9},
		{"Before", "-DP", markPlace{4, 1}, markPlace{}, 1, 4},
		{"ToTheEnd", ">DP", markPlace{9, 1}, markPlace{}, 9, 12},
		{"ToTheStart", "<DP", markPlace{7, 1}, markPlace{}, 1, 7},
		{"ToAMarkInIndentation", "@1DP", markPlace{9, 3}, markPlace{4, 1}, 4, 9},
		{"ToAMarkFurtherOnInIndentation", "@1DP", markPlace{4, 1}, markPlace{9, 2}, 4, 9},
	} {
		t.Run(tc.name, func(t *testing.T) {
			forDeletionsInEachFrame(t, commandIn{"", tc.command}, func(t *testing.T, d deletion) {
				d.fill(t, make([]string, len(lines)), tc.dot)
				fillLinesWithTabs(t, d.frame, lines)
				putDot(d.frame, tc.dot)
				d.frame.History = text.NewHistory()
				if tc.mark != (markPlace{}) {
					d.frame.Marks[1] = text.MarkCreate(d.frame.LineFromNumber(tc.mark[0]), tc.mark[1], nil)
				}
				before := frameText(d.frame)
				want := slices.Concat(before[:tc.from-1], before[tc.to-1:])

				require.True(t, d.run(t), d.ft.Messages())

				assert.Equal(t, want, frameText(d.frame))
				if d.frame != d.oops {
					assert.Equal(t, before[tc.from-1:tc.to-1], frameText(d.oops))
				}
				requireNoStrayMarks(t, d.frame)
				require.NoError(t, d.frame.Check())
				require.True(t, d.frame.Undo())
				assert.Equal(t, before, frameText(d.frame))
				assert.Equal(t, tc.dot, placeOf(d.frame.Dot))
				require.True(t, d.frame.Redo())
				assert.Equal(t, want, frameText(d.frame))
			})
		})
	}
}

func TestInterruptedCommandsThatMoveTextFinish(t *testing.T) {
	lines := []string{"one two", "three four", "", "five"}
	for _, command := range []commandIn{
		{"2YD", "2DW"}, {">YD", ">DW"}, {"", "DP"}, {"@1D", "@1DC"}, {"SA'S'new'", "SA'S'new'"},
		{"SC'S'", "SC'S'"}, {"ST'S'", "SM'S'"}, {"SW", ""}, {"YF", ""},
	} {
		command.forEachSet(t, func(t *testing.T, old bool, command string) {
			run := func(t *testing.T, interrupted bool) (view, oops frameView) {
				d := newDeletion(t, old, false, command)
				d.fill(t, lines, markPlace{1, 6})
				d.frame.Marks[1] = text.MarkCreate(d.frame.LineFromNumber(2), 3, nil)
				require.NoError(t, spans.create(d.ed.codeStore(), "S",
					text.MarkCreate(d.frame.LineFromNumber(2), 7, nil),
					text.MarkCreate(d.frame.LineFromNumber(4), 3, nil)))
				wasInterrupted := text.Interrupted
				defer func() { text.Interrupted = wasInterrupted }()
				text.Interrupted = func() bool { return interrupted }

				require.True(t, d.run(t), d.ft.Messages())

				view, oops = viewOf(d.frame), viewOf(d.oops)
				require.NotEqual(t, lines, view.lines)
				require.NoError(t, d.frame.Check())
				require.True(t, d.frame.Undo())
				require.Equal(t, lines, frameText(d.frame))
				return view, oops
			}
			var want, wantOops frameView
			t.Run("Uninterrupted", func(t *testing.T) { want, wantOops = run(t, false) })
			t.Run("Interrupted", func(t *testing.T) {
				view, oops := run(t, true)
				assert.Equal(t, want, view)
				assert.Equal(t, wantOops, oops)
			})
		})
	}
}

// deletion is a command that deletes text, and the frame to run it in, which may
// be OOPS.
type deletion struct {
	frame   *Frame
	oops    *Frame
	ed      *Editor
	ft      *fakeTerminal
	command string
}

func newDeletion(t *testing.T, old, inOops bool, command string) deletion {
	t.Helper()
	frame, ed, ft := commandFrame(t)
	loadCommands(old)
	oops := ed.oopsFrame()
	if inOops {
		frame = oops
	}
	return deletion{frame, oops, ed, ft, command}
}

func forDeletionsInEachFrame(t *testing.T, command commandIn, test func(t *testing.T, d deletion)) {
	t.Helper()
	for _, inOops := range []bool{false, true} {
		t.Run(fmt.Sprintf("InOops=%v", inOops), func(t *testing.T) {
			command.forEachSet(t, func(t *testing.T, old bool, command string) {
				test(t, newDeletion(t, old, inOops, command))
			})
		})
	}
}

func (d deletion) fill(t *testing.T, lines []string, dot markPlace) {
	t.Helper()
	var err error
	d.frame.Marks[text.MarkEquals], err = text.InsertTpar(linesTpar(lines), d.frame.Dot, d.frame.Marks[text.MarkEquals])
	require.NoError(t, err)
	d.frame.TextModified = false
	putDot(d.frame, dot)
	d.frame.History = text.NewHistory()
}

func (d deletion) run(t *testing.T) bool {
	t.Helper()
	text.BeginStep(d.frame.Frame)
	defer text.EndStep()
	_, ok := runCommands(t, d.frame, d.ed, d.command)
	return ok
}

func (d deletion) requireRestored(t *testing.T, lines []string, dot markPlace) {
	t.Helper()
	assert.Equal(t, lines, frameText(d.frame))
	assert.Equal(t, dot, placeOf(d.frame.Dot))
	assert.False(t, d.frame.TextModified)
	requireNoStrayMarks(t, d.frame)
	require.NoError(t, d.frame.Check())
}

func (d deletion) requireUntouched(t *testing.T, lines []string, dot markPlace) {
	t.Helper()
	d.requireRestored(t, lines, dot)
	if d.frame != d.oops {
		assert.Empty(t, frameText(d.oops))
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
