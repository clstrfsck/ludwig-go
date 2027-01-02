// Tests for newword.go

package ludwig

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/text"
)

// placeSearch is a search from a place in lines, and the place it should find, or
// none if it should fail.
type placeSearch struct {
	name       string
	lines      []string
	from, want markPlace
}

func (ps placeSearch) run(t *testing.T, search func(line *text.Line, col int) (*text.Line, int)) {
	t.Helper()
	frame, _ := contentLinesInFrame(ps.lines)
	line, col := search(frame.LineFromNumber(ps.from[0]), ps.from[1])
	if ps.want == (markPlace{}) {
		assert.Nil(t, line)
		return
	}
	require.NotNil(t, line)
	assert.Equal(t, ps.want, markPlace{line.Number(), col})
}

func TestCurrentWord(t *testing.T) {
	for _, tc := range []placeSearch{
		{"InMiddleOfWord", []string{"hello world foo"}, markPlace{1, 8}, markPlace{1, 7}},
		{"AtWordStart", []string{"hello world foo"}, markPlace{1, 7}, markPlace{1, 7}},
		{"AtFirstWordStart", []string{"hello world foo"}, markPlace{1, 1}, markPlace{1, 1}},
		{"InSpaceBetweenWords", []string{"hello world foo"}, markPlace{1, 6}, markPlace{1, 1}},
		{"SlightlyPastEnd", []string{"hello"}, markPlace{1, 6}, markPlace{1, 1}},
		{"FarPastEndOfParagraph", []string{"hello"}, markPlace{1, 8}, markPlace{}},
		{"BlankLine", []string{""}, markPlace{1, 1}, markPlace{}},
		{"IndentationOfFirstLine", []string{"  abc"}, markPlace{1, 1}, markPlace{}},
		{"IndentationAfterBlankLine", []string{"", "  abc"}, markPlace{2, 1}, markPlace{}},
		{"LineOfBlanksEndsAParagraph", []string{"foo bar", "  "}, markPlace{2, 1}, markPlace{}},
		{"CrossesToPreviousLine", []string{"foo bar  ", "  x"}, markPlace{2, 1}, markPlace{1, 5}},
	} {
		t.Run(tc.name, func(t *testing.T) { tc.run(t, currentWord) })
	}
}

func TestNextWord(t *testing.T) {
	for _, tc := range []placeSearch{
		{"FromStartOfWord", []string{"hello world"}, markPlace{1, 1}, markPlace{1, 7}},
		{"FromMiddleOfWord", []string{"hello world"}, markPlace{1, 3}, markPlace{1, 7}},
		{"ToWordOnNextLine", []string{"hello", "world"}, markPlace{1, 3}, markPlace{2, 1}},
		{"BlankLine", []string{""}, markPlace{1, 1}, markPlace{}},
		{"LastWordInFrame", []string{"hello"}, markPlace{1, 3}, markPlace{}},
		{"LastWordOfParagraph", []string{"hello world", ""}, markPlace{1, 7}, markPlace{}},
		{"LastWordBeforeAnotherParagraph", []string{"hello", "", "world"}, markPlace{1, 1}, markPlace{}},
		{"PastTheEnd", []string{"hello world"}, markPlace{1, 20}, markPlace{}},
	} {
		t.Run(tc.name, func(t *testing.T) { tc.run(t, nextWord) })
	}
}

func TestPreviousWord(t *testing.T) {
	for _, tc := range []placeSearch{
		{"FromWordStart", []string{"hello world"}, markPlace{1, 7}, markPlace{1, 1}},
		{"FirstWordInFrame", []string{"hello world"}, markPlace{1, 1}, markPlace{}},
		{"FirstWordAfterBlankLine", []string{"", "hello world"}, markPlace{2, 1}, markPlace{}},
		{"FirstWordAfterAnotherParagraph", []string{"foo", "", "bar"}, markPlace{3, 1}, markPlace{}},
		{"CrossesToPreviousLine", []string{"foo bar", "hello"}, markPlace{2, 1}, markPlace{1, 5}},
	} {
		t.Run(tc.name, func(t *testing.T) { tc.run(t, previousWord) })
	}
}

func TestNewwordAdvanceWord(t *testing.T) {
	// "hello world foo": h=1…o=5 _=6 w=7…d=11 _=12 f=13 o=14 o=15

	t.Run("ForwardOneWord", func(t *testing.T) {
		frame, lines := contentLinesInFrame([]string{"hello world foo"})
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 1

		err := newwordAdvanceWord(frame, LeadParamNone, 1, nil)

		assert.NoError(t, err)
		assert.Equal(t, 7, frame.Dot.Col) // start of "world"
	})

	t.Run("ForwardTwoWords", func(t *testing.T) {
		frame, lines := contentLinesInFrame([]string{"hello world foo"})
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 1

		err := newwordAdvanceWord(frame, LeadParamPInt, 2, nil)

		assert.NoError(t, err)
		assert.Equal(t, 13, frame.Dot.Col) // start of "foo"
	})

	t.Run("ZeroCountGoesToCurrentWord", func(t *testing.T) {
		// LeadParamPInt count=0 is treated as NInt: go to start of current word
		frame, lines := contentLinesInFrame([]string{"hello world"})
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 9 // 'r' in "world"

		err := newwordAdvanceWord(frame, LeadParamPInt, 0, nil)

		assert.NoError(t, err)
		assert.Equal(t, 7, frame.Dot.Col) // start of "world"
	})

	t.Run("BackwardOneWordNInt", func(t *testing.T) {
		frame, lines := contentLinesInFrame([]string{"hello world"})
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 9 // 'r' in "world"

		err := newwordAdvanceWord(frame, LeadParamNInt, -1, nil)

		assert.NoError(t, err)
		assert.Equal(t, 1, frame.Dot.Col) // start of "hello"
	})

	t.Run("BackwardOneWordMinus", func(t *testing.T) {
		frame, lines := contentLinesInFrame([]string{"hello world foo"})
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 13 // start of "foo"

		err := newwordAdvanceWord(frame, LeadParamMinus, -1, nil)

		assert.NoError(t, err)
		assert.Equal(t, 7, frame.Dot.Col) // start of "world"
	})

	t.Run("ForwardToEndOfParagraph", func(t *testing.T) {
		// LeadParamPIndef advances through all words then positions at Used+2
		frame, lines := contentLinesInFrame([]string{"hello world"})
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 1

		err := newwordAdvanceWord(frame, LeadParamPIndef, 0, nil)

		assert.NoError(t, err)
		assert.Equal(t, lines[0], frame.Dot.Line)
		assert.Equal(t, lines[0].Used+2, frame.Dot.Col) // 11+2=13
	})

	t.Run("ParagraphEndFailsOnBlankLine", func(t *testing.T) {
		frame, lines := contentLinesInFrame([]string{""})
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 1

		err := newwordAdvanceWord(frame, LeadParamPIndef, 0, nil)

		assert.ErrorIs(t, err, text.ErrQuiet)
	})

	t.Run("BackwardToStartOfParagraph", func(t *testing.T) {
		// LeadParamNIndef advances backward to first word in paragraph
		frame, lines := contentLinesInFrame([]string{"hello world"})
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 11 // 'd' end of "world"

		err := newwordAdvanceWord(frame, LeadParamNIndef, 0, nil)

		assert.NoError(t, err)
		assert.Equal(t, 1, frame.Dot.Col) // start of "hello"
	})

	t.Run("MarkerUsesMarkPosition", func(t *testing.T) {
		// LeadParamMarker: starting position taken from frame.Marks[1],
		// then acts as NInt count=0 → currentWord from that position
		frame, lines := contentLinesInFrame([]string{"hello world"})
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 1
		frame.Marks[1] = text.MarkCreate(lines[0], 9, frame.Marks[1]) // mark 1 at 'r' in "world"
		defer func() { frame.Marks[1] = text.MarkDestroy(frame.Marks[1]) }()

		err := newwordAdvanceWord(frame, LeadParamMarker, 1, frame.Marks[1])

		assert.NoError(t, err)
		assert.Equal(t, 7, frame.Dot.Col) // start of "world"
	})

	t.Run("FailsWhenNoNextWord", func(t *testing.T) {
		// Single word with null FLink → nextWord returns false
		frame, lines := contentLinesInFrame([]string{"hello"})
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 1

		err := newwordAdvanceWord(frame, LeadParamNone, 1, nil)

		assert.ErrorIs(t, err, text.ErrQuiet)
	})

	t.Run("FailsWhenNoPreviousWord", func(t *testing.T) {
		// At first word with no BLink → previousWord returns false
		frame, lines := contentLinesInFrame([]string{"hello"})
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 1

		err := newwordAdvanceWord(frame, LeadParamNInt, -1, nil)

		assert.ErrorIs(t, err, text.ErrQuiet)
	})
}

func TestAdvanceFromPastTheEndOfALine(t *testing.T) {
	for _, tc := range []struct {
		command   string
		dot, want markPlace
	}{
		{"0AW", markPlace{1, 12}, markPlace{1, 1}},
		{"0AW", markPlace{2, 7}, markPlace{2, 3}},
		{"0AW", markPlace{2, 8}, markPlace{}},
		{"0AW", markPlace{5, 5}, markPlace{}},
		{">AW", markPlace{1, 12}, markPlace{2, 7}},
		{">AW", markPlace{2, 7}, markPlace{2, 7}},
		{">AW", markPlace{2, 8}, markPlace{}},
		{">AW", markPlace{5, 5}, markPlace{}},
		{"<AW", markPlace{2, 7}, markPlace{1, 1}},
		{"<AW", markPlace{2, 8}, markPlace{}},
		{">AP", markPlace{2, 8}, markPlace{5, 4}},
	} {
		t.Run(fmt.Sprint(tc.command, tc.dot), func(t *testing.T) {
			frame, ed, _ := commandFrame(t, "one", "  two", "", "three")
			loadCommands(false)
			frame.MarginLeft = 4
			putDot(frame, tc.dot)

			_, ok := runCommands(t, frame, ed, tc.command)

			if tc.want == (markPlace{}) {
				assert.False(t, ok)
				assert.Equal(t, tc.dot, placeOf(frame.Dot))
				return
			}
			assert.True(t, ok)
			assert.Equal(t, tc.want, placeOf(frame.Dot))
		})
	}
}

func TestAdvanceToEndOfParagraphStopsAtTheLineLimit(t *testing.T) {
	frame, ed, _ := commandFrame(t, strings.Repeat("x", text.MaxStrLenP-1))
	loadCommands(false)

	_, ok := runCommands(t, frame, ed, ">AW")

	assert.True(t, ok)
	assert.Equal(t, markPlace{1, text.MaxStrLenP}, placeOf(frame.Dot))
}

func TestWordsAndParagraphsAroundWhiteSpace(t *testing.T) {
	for name, space := range map[string]string{
		"FormFeed": "\f", "VerticalTab": "\v", "NoBreakSpace": "\u00a0", "IdeographicSpace": "\u3000",
		"LineSeparator": "\u2028", "NextLine": "\u0085",
	} {
		lines := []string{"one" + space, space + "two", space + space, space + " three", "four" + space + "five"}
		for _, tc := range []struct {
			command   string
			dot, want markPlace
		}{
			{"AW", markPlace{1, 2}, markPlace{2, 2}},
			{"AW", markPlace{1, 4}, markPlace{2, 2}},
			{"AW", markPlace{4, 4}, markPlace{5, 1}},
			{"AW", markPlace{5, 1}, markPlace{5, 6}},
			{"AW", markPlace{2, 2}, markPlace{}},
			{"AW", markPlace{3, 1}, markPlace{}},
			{"0AW", markPlace{1, 4}, markPlace{1, 1}},
			{"0AW", markPlace{2, 1}, markPlace{1, 1}},
			{"0AW", markPlace{3, 2}, markPlace{}},
			{"0AW", markPlace{4, 1}, markPlace{}},
			{"-AW", markPlace{2, 3}, markPlace{1, 1}},
			{"-AW", markPlace{5, 7}, markPlace{5, 1}},
			{"-AW", markPlace{4, 4}, markPlace{}},
			{">AW", markPlace{1, 2}, markPlace{2, 6}},
			{"<AW", markPlace{5, 7}, markPlace{4, 3}},
			{"AP", markPlace{1, 2}, markPlace{4, 3}},
			{"AP", markPlace{3, 1}, markPlace{4, 3}},
			{"AP", markPlace{4, 1}, markPlace{4, 3}},
			{"0AP", markPlace{2, 1}, markPlace{1, 1}},
			{"0AP", markPlace{3, 2}, markPlace{1, 1}},
			{"0AP", markPlace{4, 1}, markPlace{4, 3}},
			{"-AP", markPlace{5, 2}, markPlace{1, 1}},
			{"<AP", markPlace{5, 2}, markPlace{1, 1}},
		} {
			t.Run(fmt.Sprint(name, tc.command, tc.dot), func(t *testing.T) {
				frame, ed, _ := commandFrame(t, lines...)
				loadCommands(false)
				putDot(frame, tc.dot)

				_, ok := runCommands(t, frame, ed, tc.command)

				if tc.want == (markPlace{}) {
					assert.False(t, ok)
					assert.Equal(t, tc.dot, placeOf(frame.Dot))
					return
				}
				assert.True(t, ok)
				assert.Equal(t, tc.want, placeOf(frame.Dot))
			})
		}
	}
}

func TestDeletingWordsAndParagraphsAroundWhiteSpace(t *testing.T) {
	for _, space := range []string{"\f", "\v", "\u00a0", "\u3000"} {
		lines := []string{"one" + space, "two", space, "three"}
		for _, tc := range []struct {
			command string
			dot     markPlace
			want    []string
		}{
			{"DW", markPlace{1, 2}, []string{"", "two", space, "three"}},
			{"DP", markPlace{1, 2}, []string{"three"}},
			{"DP", markPlace{3, 1}, []string{"three"}},
			{"-DP", markPlace{4, 1}, []string{"three"}},
		} {
			t.Run(fmt.Sprintf("%q%s%v", space, tc.command, tc.dot), func(t *testing.T) {
				frame, ed, _ := commandFrame(t, lines...)
				loadCommands(false)
				putDot(frame, tc.dot)

				_, ok := runCommands(t, frame, ed, tc.command)

				assert.True(t, ok)
				assert.Equal(t, tc.want, frameText(frame))
			})
		}
	}
}

func TestToStartOfParagraphFromIndentation(t *testing.T) {
	lines := []string{"  one", "  two", "", "   three", " four", "", "^five", "", "  x", "", "y"}
	for _, tc := range []struct {
		name      string
		dot, want markPlace
	}{
		{"FirstInFrameColumnOne", markPlace{1, 1}, markPlace{1, 3}},
		{"FirstInFrameBeforeTheWord", markPlace{1, 2}, markPlace{1, 3}},
		{"ColumnOne", markPlace{4, 1}, markPlace{4, 4}},
		{"BeforeTheWord", markPlace{4, 3}, markPlace{4, 4}},
		{"LaterLineColumnOne", markPlace{5, 1}, markPlace{4, 4}},
		{"LaterLineOfFirstInFrame", markPlace{2, 2}, markPlace{1, 3}},
		{"TabColumnOne", markPlace{7, 1}, markPlace{7, 9}},
		{"InsideTab", markPlace{7, 5}, markPlace{7, 9}},
		{"TabBeforeTheWord", markPlace{7, 8}, markPlace{7, 9}},
		{"OneCharacterColumnOne", markPlace{9, 1}, markPlace{9, 3}},
		{"OneCharacterBeforeTheWord", markPlace{9, 2}, markPlace{9, 3}},
		{"OneCharacterNotIndented", markPlace{11, 1}, markPlace{11, 1}},
		{"BlankLine", markPlace{3, 1}, markPlace{1, 3}},
		{"PastTheEndOfABlankLine", markPlace{6, 9}, markPlace{4, 4}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, _ := commandFrame(t, make([]string, len(lines))...)
			loadCommands(false)
			fillLinesWithTabs(t, frame, lines)
			putDot(frame, tc.dot)

			_, ok := runCommands(t, frame, ed, "0AP")

			require.True(t, ok)
			assert.Equal(t, tc.want, placeOf(frame.Dot))
		})
	}
}

func TestNextParagraph(t *testing.T) {
	paragraphs := []string{"hello world", "", "foo bar"}
	for _, tc := range []placeSearch{
		{"FromItsStart", paragraphs, markPlace{1, 1}, markPlace{3, 1}},
		{"FromItsMiddle", paragraphs, markPlace{1, 5}, markPlace{3, 1}},
		{"FromTheLast", paragraphs, markPlace{3, 1}, markPlace{}},
		{"FromTheOnlyOne", []string{"hello world"}, markPlace{1, 1}, markPlace{}},
	} {
		t.Run(tc.name, func(t *testing.T) { tc.run(t, nextParagraph) })
	}
}

func TestNewwordAdvanceParagraph(t *testing.T) {
	// Structure: para1 (line0), blank (line1), para2 (line2)
	setup := func() (*Frame, []*text.Line) {
		return contentLinesInFrame([]string{"hello world", "", "foo bar"})
	}

	t.Run("ForwardOneParagraph", func(t *testing.T) {
		frame, lines := setup()
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 1

		err := newwordAdvanceParagraph(frame, LeadParamNone, 1, nil)

		assert.NoError(t, err)
		assert.Equal(t, lines[2], frame.Dot.Line)
		assert.Equal(t, 1, frame.Dot.Col)
	})

	t.Run("ForwardWithPInt", func(t *testing.T) {
		frame, lines := setup()
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 3

		err := newwordAdvanceParagraph(frame, LeadParamPInt, 1, nil)

		assert.NoError(t, err)
		assert.Equal(t, lines[2], frame.Dot.Line)
		assert.Equal(t, 1, frame.Dot.Col)
	})

	t.Run("ZeroCountGoesToCurrentParagraphStart", func(t *testing.T) {
		// LeadParamPInt count=0 → treated as NInt → currentParagraph
		frame, lines := setup()
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 5 // middle of "hello world"

		err := newwordAdvanceParagraph(frame, LeadParamPInt, 0, nil)

		assert.NoError(t, err)
		assert.Equal(t, lines[0], frame.Dot.Line)
		assert.Equal(t, 1, frame.Dot.Col) // start of paragraph
	})

	t.Run("BackwardOneParagraph", func(t *testing.T) {
		// From para2 → go back one paragraph → para1 start
		frame, lines := setup()
		frame.Dot.Line = lines[2]
		frame.Dot.Col = 3

		err := newwordAdvanceParagraph(frame, LeadParamNInt, -1, nil)

		assert.NoError(t, err)
		assert.Equal(t, lines[0], frame.Dot.Line)
		assert.Equal(t, 1, frame.Dot.Col)
	})

	t.Run("BackwardWithMinus", func(t *testing.T) {
		frame, lines := setup()
		frame.Dot.Line = lines[2]
		frame.Dot.Col = 1

		err := newwordAdvanceParagraph(frame, LeadParamMinus, -1, nil)

		assert.NoError(t, err)
		assert.Equal(t, lines[0], frame.Dot.Line)
	})

	t.Run("PIndefMovesToLastLine", func(t *testing.T) {
		// LeadParamPIndef → frame.LastLine() at MarginLeft
		frame, _ := setup()
		lastLine := frame.LastLine()
		frame.Dot.Line = frame.FirstLine()
		frame.Dot.Col = 1

		err := newwordAdvanceParagraph(frame, LeadParamPIndef, 0, nil)

		assert.NoError(t, err)
		assert.Equal(t, lastLine, frame.Dot.Line)
		assert.Equal(t, frame.MarginLeft, frame.Dot.Col)
	})

	t.Run("NIndefMovesToFirstParagraph", func(t *testing.T) {
		// LeadParamNIndef → go to first non-blank line in frame
		frame, lines := setup()
		frame.Dot.Line = lines[2]
		frame.Dot.Col = 3

		err := newwordAdvanceParagraph(frame, LeadParamNIndef, 0, nil)

		assert.NoError(t, err)
		assert.Equal(t, lines[0], frame.Dot.Line)
		assert.Equal(t, 1, frame.Dot.Col)
	})

	t.Run("NIndefFailsWhenNoPrecedingParagraph", func(t *testing.T) {
		// Blank lines at top of buffer with no paragraph behind → false
		frame, lines := contentLinesInFrame([]string{"", "", "foo bar"})
		frame.Dot.Line = lines[0] // blank line at top
		frame.Dot.Col = 1

		err := newwordAdvanceParagraph(frame, LeadParamNIndef, 0, nil)

		assert.ErrorIs(t, err, text.ErrQuiet)
	})

	t.Run("FailsForwardWhenNoNextParagraph", func(t *testing.T) {
		// Already at last paragraph → forward fails
		frame, lines := setup()
		frame.Dot.Line = lines[2]
		frame.Dot.Col = 1

		err := newwordAdvanceParagraph(frame, LeadParamNone, 1, nil)

		assert.ErrorIs(t, err, text.ErrQuiet)
	})

	t.Run("MarkerUsesMarkPosition", func(t *testing.T) {
		// LeadParamMarker: use mark position, then NInt count=0 = currentParagraph
		frame, lines := setup()
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 1
		frame.Marks[1] = text.MarkCreate(lines[2], 3, frame.Marks[1]) // mark 1 in para2
		defer func() { frame.Marks[1] = text.MarkDestroy(frame.Marks[1]) }()

		err := newwordAdvanceParagraph(frame, LeadParamMarker, 1, frame.Marks[1])

		assert.NoError(t, err)
		// currentParagraph from lines[2] col 3 → lines[2] col 1
		assert.Equal(t, lines[2], frame.Dot.Line)
		assert.Equal(t, 1, frame.Dot.Col)
	})
}

func TestAdvanceParagraphCommandInIndentation(t *testing.T) {
	first, second := markPlace{1, 2}, markPlace{3, 2}
	for _, tc := range []struct {
		command         string
		dot, mark, want markPlace
	}{
		{"AP", second, first, markPlace{3, 3}},
		{"0AP", second, first, markPlace{3, 3}},
		{"-AP", second, first, markPlace{1, 3}},
		{"-2AP", markPlace{6, 1}, first, markPlace{1, 3}},
		{"@1AP", markPlace{6, 1}, second, markPlace{3, 3}},
		{"@1AP", markPlace{6, 1}, first, markPlace{1, 3}},
		{"AP", first, second, markPlace{1, 3}},
		{"0AP", first, second, markPlace{1, 3}},
		{"-AP", first, second, markPlace{}},
		{"<AP", markPlace{6, 1}, second, markPlace{1, 3}},
		{"<AP", first, second, markPlace{1, 3}},
		{"AP", markPlace{4, 1}, first, markPlace{6, 3}},
		{"AP", markPlace{2, 1}, first, markPlace{3, 3}},
		{"AP", markPlace{8, 1}, first, markPlace{9, 3}},
	} {
		t.Run(fmt.Sprint(tc.command, tc.dot, tc.mark), func(t *testing.T) {
			frame, ed, _ := commandFrame(t, "  one", "", "  two", "  more", "", "  three", "", "", "  four")
			loadCommands(false)
			putDot(frame, tc.dot)
			frame.Marks[1] = text.MarkCreate(frame.LineFromNumber(tc.mark[0]), tc.mark[1], nil)

			_, ok := runCommands(t, frame, ed, tc.command)

			if tc.want == (markPlace{}) {
				assert.False(t, ok)
				assert.Equal(t, tc.dot, placeOf(frame.Dot))
				return
			}
			assert.True(t, ok)
			assert.Equal(t, tc.want, placeOf(frame.Dot))
		})
	}
}

func TestNewwordDeleteWord(t *testing.T) {

	t.Run("DeleteOneWordForward", func(t *testing.T) {
		// "hello world" → delete from "hello" to "world" → "world" remains
		frame, lines := contentLinesInFrame([]string{"hello world"})
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 1

		err := newwordDeleteWord(frame, frame, LeadParamNone, 1, nil)

		assert.NoError(t, err)
		assert.Equal(t, "world", getLineContent(lines[0]))
	})

	t.Run("DeleteOnlyWordFails", func(t *testing.T) {
		// Single word with no next word → second advance fails → false
		frame, lines := contentLinesInFrame([]string{"hello"})
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 1

		err := newwordDeleteWord(frame, frame, LeadParamNone, 1, nil)

		assert.Error(t, err)
		// Dot restored to original position
		assert.Equal(t, 1, frame.Dot.Col)
	})
}

func TestNewwordDeleteParagraph(t *testing.T) {

	t.Run("DeleteFirstParagraph", func(t *testing.T) {
		// para1 (line0), blank (line1), para2 (line2)
		// Delete para1 → para2 remains as first content
		frame, lines := contentLinesInFrame([]string{"hello world", "", "foo bar"})
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 1

		err := newwordDeleteParagraph(frame, frame, LeadParamNone, 1, nil)

		assert.NoError(t, err)
		assert.Equal(t, []string{"foo bar"}, frameText(frame))
	})

	t.Run("DeleteFailsWhenNoNextParagraph", func(t *testing.T) {
		// Single paragraph, no next → forward advance fails → false, dot restored
		frame, lines := contentLinesInFrame([]string{"hello world"})
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 3

		err := newwordDeleteParagraph(frame, frame, LeadParamNone, 1, nil)

		assert.Error(t, err)
		assert.Equal(t, 3, frame.Dot.Col) // dot restored
	})
}

func TestDeleteParagraphCommand(t *testing.T) {
	for _, tc := range []struct {
		command       string
		ok            bool
		left, deleted []string
	}{
		{"dp", true, []string{"one", "", "four"}, []string{"two", "three", ""}},
		{"9dp", false, []string{"one", "", "two", "three", "", "four"}, nil},
	} {
		t.Run(tc.command, func(t *testing.T) {
			frame, ed, _ := commandFrame(t, "one", "", "two", "three", "", "four")
			loadCommands(false)
			frame.Dot = text.MarkCreate(frame.LineFromNumber(4), 2, frame.Dot)

			_, ok := runCommands(t, frame, ed, tc.command)

			assert.Equal(t, tc.ok, ok)
			assert.Equal(t, tc.left, frameText(frame))
			assert.Equal(t, tc.deleted, frameText(ed.oopsFrame()))
		})
	}
}

// TestWordsAroundUndrawableCharacters checks the word commands on characters
// that are neither space nor printable, such as a control character or a
// zero-width space, which a line can hold now that files keep them.
func TestWordsAroundUndrawableCharacters(t *testing.T) {
	for name, ch := range map[string]string{"Control": "\x01", "ZeroWidthSpace": "\u200b"} {
		t.Run(name, func(t *testing.T) {
			for cmd, move := range map[string]func(*text.Line, int) (*text.Line, int){
				"current": currentWord, "next": nextWord, "previous": previousWord,
			} {
				_, lines := contentLinesInFrame([]string{"ab" + ch + "cd ef"})
				finished := make(chan struct{})
				go func() {
					defer close(finished)
					move(lines[0], 3)
				}()
				select {
				case <-finished:
				case <-time.After(2 * time.Second):
					t.Fatalf("%s word never returns with Dot on %q", cmd, ch)
				}
			}

			_, lines := contentLinesInFrame([]string{"ab" + ch + "cd ef"})
			_, col := nextWord(lines[0], 3)
			assert.Equal(t, 7, col, "the character is part of the word it sits in")
		})
	}
}

func TestWordsSeparatedByIdeographicSpace(t *testing.T) {
	_, lines := contentLinesInFrame([]string{"\u4e00\u4e8c\u3000\u4e09\u56db\u3000x"})

	_, col := nextWord(lines[0], 1)
	assert.Equal(t, 4, col, "the ideographic space should end the first word")

	_, col = currentWord(lines[0], 5)
	assert.Equal(t, 4, col, "the current word should start after the ideographic space")

	_, col = previousWord(lines[0], 7)
	assert.Equal(t, 4, col)
}
