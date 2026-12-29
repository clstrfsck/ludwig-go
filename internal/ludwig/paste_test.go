package ludwig

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// pasteFrame loads lines onto a fake terminal with Dot at col of the first
// line, and queues paste as the paste GetKey returns next.
func pasteFrame(t *testing.T, lines []string, col int, paste string) (*Frame, []*text.Line, *fakeTerminal) {
	t.Helper()
	return pasteFrameOf(t, lines, col, terminal.Paste{Text: paste})
}

// pasteFrameOf is pasteFrame for any paste, stalled or not.
func pasteFrameOf(t *testing.T, lines []string, col int, paste terminal.Paste) (*Frame, []*text.Line, *fakeTerminal) {
	t.Helper()
	ft := useFakeTerminal(t, 40, 8)
	frame, textLines := screenFrame(t, 40, 8, lines)
	frame.Dot.Col = col
	Screen.load(textLines[0])
	oldTabWidth := FileData.TabWidth
	FileData.TabWidth = 8
	t.Cleanup(func() { FileData.TabWidth = oldTabWidth })

	ft.QueuePaste(paste)
	require.Equal(t, terminal.PasteKey, terminal.GetKey())
	return frame, textLines, ft
}

// wholeText returns the text of frame as it is copied.
func wholeText(frame *Frame) string {
	last := frame.LastLine().Prev()
	return textBetween(&text.Mark{Line: frame.FirstLine(), Col: 1}, &text.Mark{Line: last, Col: last.Used + 1})
}

func TestInsertPaste(t *testing.T) {
	t.Run("OneLine", func(t *testing.T) {
		frame, lines, ft := pasteFrame(t, []string{"held", "two"}, 3, "llo wor")

		require.NoError(t, insertPaste(frame, terminal.Pasted()))

		assert.Equal(t, []string{"hello world", "two"}, frameText(frame))
		assert.Equal(t, lines[0], frame.Dot.Line)
		assert.Equal(t, 10, frame.Dot.Col, "Dot should be left after the paste")
		assert.Equal(t, 3, frame.Marks[text.MarkEquals].Col, "Equals should mark its start")
		assert.True(t, frame.TextModified)
		assert.NotNil(t, frame.Marks[text.MarkModified])
		assert.Equal(t, "hello world", ft.Row(1))
	})

	t.Run("SeveralLines", func(t *testing.T) {
		frame, lines, ft := pasteFrame(t, []string{"ab", "end"}, 2, "1\r\n  2\r3")

		require.NoError(t, insertPaste(frame, terminal.Pasted()))

		assert.Equal(t, []string{"a1", "  2", "3b", "end"}, frameText(frame))
		assert.Equal(t, lines[0], frame.Marks[text.MarkEquals].Line, "Equals should mark its start")
		assert.Equal(t, 2, frame.Marks[text.MarkEquals].Col)
		assert.Equal(t, "3b", frame.Dot.Line.Str.Slice(1, frame.Dot.Line.Used))
		assert.Equal(t, 2, frame.Dot.Col, "Dot should be left after the paste")
		assert.Equal(t, []string{"a1", "  2", "3b", "end"}, ft.Rows()[:4])
	})

	t.Run("EndingWithALineBreak", func(t *testing.T) {
		frame, _, _ := pasteFrame(t, []string{"text"}, 1, "new\n")

		require.NoError(t, insertPaste(frame, terminal.Pasted()))

		assert.Equal(t, []string{"new", "text"}, frameText(frame))
		assert.Equal(t, 1, frame.Dot.Col)
	})

	t.Run("IgnoresOptionsThatShapeTyping", func(t *testing.T) {
		frame, _, _ := pasteFrame(t, []string{"    x"}, 6, "\nindented?\nno")
		frame.Options.Set(text.OptAutoIndent)
		frame.Options.Set(text.OptAutoWrap)
		frame.MarginRight = 6

		require.NoError(t, insertPaste(frame, terminal.Pasted()))

		assert.Equal(t, []string{"    x", "indented?", "no"}, frameText(frame))
	})

	t.Run("InsertsInOvertypeMode", func(t *testing.T) {
		oldMode := editMode
		editMode = modeOvertype
		t.Cleanup(func() { editMode = oldMode })
		frame, _, _ := pasteFrame(t, []string{"abcd"}, 2, "XY")

		require.NoError(t, insertPaste(frame, terminal.Pasted()))

		assert.Equal(t, []string{"aXYbcd"}, frameText(frame))
	})

	t.Run("KeepsTabs", func(t *testing.T) {
		frame, _, _ := pasteFrame(t, []string{"ab"}, 3, "\tc\n\td\te")

		require.NoError(t, insertPaste(frame, terminal.Pasted()))

		assert.Equal(t, []string{"ab      c", "        d       e"}, frameText(frame),
			"tabs should reach the tab stops of the columns they land in")
		assert.Equal(t, "ab\tc\n\td\te", wholeText(frame))
	})

	t.Run("MovesTheTabsAfterIt", func(t *testing.T) {
		frame, lines, ft := pasteFrame(t, []string{"a       b"}, 1, "\t12")
		lines[0].Str.SetTab(2, 7)

		require.NoError(t, insertPaste(frame, terminal.Pasted()))

		assert.Equal(t, "\t12a\tb", wholeText(frame))
		assert.Equal(t, "        12a     b", ft.Row(1))
		assert.Equal(t, 11, frame.Dot.Col)
	})

	t.Run("AtTheEndOfTheFrame", func(t *testing.T) {
		frame, lines, _ := pasteFrame(t, []string{"one"}, 1, "two\nthree")
		frame.Dot = text.MarkCreate(lines[0].Next(), 1, frame.Dot)

		require.NoError(t, insertPaste(frame, terminal.Pasted()))

		assert.Equal(t, []string{"one", "two", "three"}, frameText(frame))
	})

	t.Run("Empty", func(t *testing.T) {
		frame, _, ft := pasteFrame(t, []string{"text"}, 2, "")

		require.NoError(t, insertPaste(frame, terminal.Pasted()))

		assert.Equal(t, []string{"text"}, frameText(frame))
		assert.False(t, frame.TextModified)
		assert.Empty(t, ft.Shown(), "an empty paste should not be reported")
	})

	t.Run("LineTooLong", func(t *testing.T) {
		long := strings.Repeat("x", text.MaxStrLen+1)
		frame, _, ft := pasteFrame(t, []string{"abc"}, 2, "ok\n"+long+"\nok")

		assert.Equal(t, text.MsgNoRoomOnLine, insertPaste(frame, terminal.Pasted()))

		assert.Equal(t, []string{"abc"}, frameText(frame), "nothing should be inserted")
		assert.False(t, frame.TextModified)
		assert.Empty(t, ft.Shown(), "only the error should be shown, by the caller")
	})
}

func TestPasteReport(t *testing.T) {
	for _, tc := range []struct {
		name  string
		paste terminal.Paste
		want  string
	}{
		{"OneLine", terminal.Paste{Text: "hello"}, "Pasted 1 line (5 characters)."},
		{"OneCharacter", terminal.Paste{Text: "x"}, "Pasted 1 line (1 character)."},
		{"SeveralLines", terminal.Paste{Text: "ab\r\ncd\re"}, "Pasted 3 lines (5 characters)."},
		{"EndingWithALineBreak", terminal.Paste{Text: "ab\ncd\n"}, "Pasted 2 lines (4 characters)."},
		{"OnlyALineBreak", terminal.Paste{Text: "\n"}, "Pasted 1 line (0 characters)."},
		{"TabsCountAsOne", terminal.Paste{Text: "\tx"}, "Pasted 1 line (2 characters)."},
		{"Stalled", terminal.Paste{Text: "ab\ncd", Stalled: true}, "Paste stalled after 2 lines (4 characters)."},
		{"StalledEmpty", terminal.Paste{Stalled: true}, "Paste stalled after 0 lines (0 characters)."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, _, ft := pasteFrameOf(t, []string{"text"}, 1, tc.paste)

			require.NoError(t, insertPaste(frame, terminal.Pasted()))

			assert.Contains(t, ft.Messages(), tc.want)
		})
	}
}

func TestPasteReportWaitsForTheScreen(t *testing.T) {
	// Lines inserted at the top of the screen go in above it, so the
	// screen must move to show them; were the report up by then, the move
	// would pause for RETURN.
	frame, _, ft := pasteFrame(t, []string{"alpha", "beta"}, 2, "one\ntwo\n")
	frame.MarginTop = 2

	require.NoError(t, insertPaste(frame, terminal.Pasted()))

	assert.Equal(t, []string{"aone", "two", "lpha", "beta"}, ft.Rows()[:4])
	assert.Equal(t, text.Error("Pasted 2 lines (6 characters)."), ft.Shown())
	assert.NotContains(t, ft.Messages(), "Pausing")
	assert.False(t, terminal.Interrupted(), "no key should have been waited for")
}

func TestPasteWithinCommand(t *testing.T) {
	ft := useFakeTerminal(t, 40, 8)
	ft.Type('F', '/')
	ft.Paste("a\rb")
	ft.Type('/')

	var keys []int
	ps := &parseState{}
	for range 6 {
		require.True(t, nextKey(ps))
		keys = append(keys, ps.key)
	}

	assert.Equal(t, []int{'F', '/', 'a', terminal.CR, 'b', '/'}, keys,
		"a paste should be typed into a command")
}

func TestAPasteIsCopiedAsItWas(t *testing.T) {
	for _, table := range []string{
		"name\tqty\tprice\nnuts\t12\t1.50\nlonger name\t\t3",
		"\t\tindented\n",
		"\u4e2d\t\u6587\r\n\u00e9\tx",
		"a \t b",
	} {
		frame, _, _ := pasteFrame(t, []string{""}, 1, table)

		require.NoError(t, insertPaste(frame, terminal.Pasted()))

		assert.Equal(t, strings.ReplaceAll(table, "\r\n", "\n"), wholeText(frame))
	}
}
