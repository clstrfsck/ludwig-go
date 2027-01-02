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

// newDotMark creates and registers a Mark at the given line/col.
func newDotMark(line *text.Line, col int) *text.Mark {
	var m *text.Mark
	m = text.MarkCreate(line, col, m)
	return m
}

func TestCurrentWord(t *testing.T) {
	// "hello world foo"
	// h=1 e=2 l=3 l=4 o=5 _=6 w=7 o=8 r=9 l=10 d=11 _=12 f=13 o=14 o=15
	const line = "hello world foo"

	t.Run("DotInMiddleOfWord", func(t *testing.T) {
		_, lines := contentLinesInFrame([]string{line})
		dot := newDotMark(lines[0], 8) // 'o' in "world"
		defer func() { dot = text.MarkDestroy(dot) }()

		ok := currentWord(dot)

		assert.True(t, ok)
		assert.Equal(t, 7, dot.Col) // 'w' = start of "world"
	})

	t.Run("DotAtWordStart", func(t *testing.T) {
		_, lines := contentLinesInFrame([]string{line})
		dot := newDotMark(lines[0], 7) // 'w' start of "world"
		defer func() { dot = text.MarkDestroy(dot) }()

		ok := currentWord(dot)

		assert.True(t, ok)
		assert.Equal(t, 7, dot.Col) // unchanged
	})

	t.Run("DotAtFirstWordStart", func(t *testing.T) {
		_, lines := contentLinesInFrame([]string{line})
		dot := newDotMark(lines[0], 1)
		defer func() { dot = text.MarkDestroy(dot) }()

		ok := currentWord(dot)

		assert.True(t, ok)
		assert.Equal(t, 1, dot.Col)
	})

	t.Run("DotInSpaceBetweenWords", func(t *testing.T) {
		// col 6 is the space between "hello" and "world"
		// currentWord moves backward past the space and finds start of "hello"
		_, lines := contentLinesInFrame([]string{line})
		dot := newDotMark(lines[0], 6)
		defer func() { dot = text.MarkDestroy(dot) }()

		ok := currentWord(dot)

		assert.True(t, ok)
		assert.Equal(t, 1, dot.Col) // start of "hello"
	})

	t.Run("DotSlightlyPastEnd", func(t *testing.T) {
		// col = Used+1 → clamped to Used then word-start found
		_, lines := contentLinesInFrame([]string{"hello"})
		dot := newDotMark(lines[0], 6) // Used=5, col=6=Used+1
		defer func() { dot = text.MarkDestroy(dot) }()

		ok := currentWord(dot)

		assert.True(t, ok)
		assert.Equal(t, 1, dot.Col) // start of "hello"
	})

	t.Run("DotFarPastEndBlankFLink", func(t *testing.T) {
		// col > Used+1 and FLink (null line) has Used=0 → false
		_, lines := contentLinesInFrame([]string{"hello"})
		dot := newDotMark(lines[0], 8) // Used=5, col=8 > Used+2=7
		defer func() { dot = text.MarkDestroy(dot) }()

		ok := currentWord(dot)

		assert.False(t, ok)
	})

	t.Run("BlankLine", func(t *testing.T) {
		// Used=0 → dot.Col clamped to 0 → false
		_, lines := contentLinesInFrame([]string{""})
		dot := newDotMark(lines[0], 1)
		defer func() { dot = text.MarkDestroy(dot) }()

		ok := currentWord(dot)

		assert.False(t, ok)
	})

	t.Run("LeadingSpacesBLinkNil", func(t *testing.T) {
		// dot at col 1 which is a space, BLink is nil → false
		_, lines := contentLinesInFrame([]string{"  abc"})
		require.Nil(t, lines[0].Prev())
		dot := newDotMark(lines[0], 1) // col 1 = ' '
		defer func() { dot = text.MarkDestroy(dot) }()

		ok := currentWord(dot)

		assert.False(t, ok)
	})

	t.Run("LeadingSpacesBLinkBlank", func(t *testing.T) {
		// dot at col 1 (space), BLink exists but is blank → false
		_, lines := contentLinesInFrame([]string{"", "  abc"})
		// lines[1] has Used=5 and starts with spaces
		dot := newDotMark(lines[1], 1) // col 1 = ' '
		defer func() { dot = text.MarkDestroy(dot) }()

		ok := currentWord(dot)

		assert.False(t, ok)
	})

	t.Run("LineOfBlanksEndsAParagraph", func(t *testing.T) {
		_, lines := contentLinesInFrame([]string{"foo bar", "  "})

		dot := newDotMark(lines[1], 1)
		assert.False(t, currentWord(dot))
		text.MarkDestroy(dot)
	})

	t.Run("CrossesToPreviousLineWord", func(t *testing.T) {
		// currentWord crosses to line 0 and finds start of its last word.
		// "foo bar": f=1 o=2 o=3 _=4 b=5 a=6 r=7
		_, lines := contentLinesInFrame([]string{"foo bar  ", "  x"})
		dot := newDotMark(lines[1], 1) // col 1 = ' ' on line 1
		defer func() { dot = text.MarkDestroy(dot) }()

		ok := currentWord(dot)

		assert.True(t, ok)
		assert.Equal(t, lines[0], dot.Line)
		assert.Equal(t, 5, dot.Col) // 'b' = start of "bar"
	})
}

func TestNextWord(t *testing.T) {
	// "hello world": h=1 e=2 l=3 l=4 o=5 _=6 w=7 o=8 r=9 l=10 d=11

	t.Run("AdvancesFromStartOfWord", func(t *testing.T) {
		_, lines := contentLinesInFrame([]string{"hello world"})
		dot := newDotMark(lines[0], 1) // 'h'
		defer func() { dot = text.MarkDestroy(dot) }()

		ok := nextWord(dot)

		assert.True(t, ok)
		assert.Equal(t, 7, dot.Col) // start of "world"
	})

	t.Run("AdvancesFromMiddleOfWord", func(t *testing.T) {
		_, lines := contentLinesInFrame([]string{"hello world"})
		dot := newDotMark(lines[0], 3) // 'l' in "hello"
		defer func() { dot = text.MarkDestroy(dot) }()

		ok := nextWord(dot)

		assert.True(t, ok)
		assert.Equal(t, 7, dot.Col) // start of "world"
	})

	t.Run("AdvancesToWordOnNextLine", func(t *testing.T) {
		_, lines := contentLinesInFrame([]string{"hello", "world"})
		dot := newDotMark(lines[0], 3) // 'l' in "hello"
		defer func() { dot = text.MarkDestroy(dot) }()

		ok := nextWord(dot)

		assert.True(t, ok)
		assert.Equal(t, lines[1], dot.Line)
		assert.Equal(t, 1, dot.Col) // start of "world"
	})

	t.Run("FailsOnBlankLine", func(t *testing.T) {
		_, lines := contentLinesInFrame([]string{""})
		dot := newDotMark(lines[0], 1)
		defer func() { dot = text.MarkDestroy(dot) }()

		ok := nextWord(dot)

		assert.False(t, ok)
	})

	t.Run("FailsAtEndOfLastWordBlankFLink", func(t *testing.T) {
		// Single word; FLink is null (Used=0) → false
		_, lines := contentLinesInFrame([]string{"hello"})
		dot := newDotMark(lines[0], 3) // 'l'
		defer func() { dot = text.MarkDestroy(dot) }()

		ok := nextWord(dot)

		assert.False(t, ok)
	})

	t.Run("FailsAtEndOfParagraph", func(t *testing.T) {
		// Last word before blank line (paragraph end) → false
		_, lines := contentLinesInFrame([]string{"hello world", ""})
		dot := newDotMark(lines[0], 7) // 'w' start of "world"
		defer func() { dot = text.MarkDestroy(dot) }()

		ok := nextWord(dot)

		assert.False(t, ok) // FLink.Used == 0
	})

	t.Run("ColPastEndClampsToUsed", func(t *testing.T) {
		// dot.Col > Used → clamped to Used, then advance; FLink blank → false
		_, lines := contentLinesInFrame([]string{"hello world"})
		dot := newDotMark(lines[0], 20) // past end
		defer func() { dot = text.MarkDestroy(dot) }()

		ok := nextWord(dot)

		assert.False(t, ok)
	})
}

func TestPreviousWord(t *testing.T) {
	// "hello world foo": h=1…o=5 _=6 w=7…d=11 _=12 f=13 o=14 o=15

	t.Run("GoesToPreviousWordSameLine", func(t *testing.T) {
		_, lines := contentLinesInFrame([]string{"hello world foo"})
		dot := newDotMark(lines[0], 9) // 'r' in "world"
		defer func() { dot = text.MarkDestroy(dot) }()

		ok := previousWord(dot)

		assert.True(t, ok)
		assert.Equal(t, 1, dot.Col) // start of "hello"
	})

	t.Run("GoesToPreviousWordFromWordStart", func(t *testing.T) {
		// At start of "world"; previousWord → start of "hello"
		_, lines := contentLinesInFrame([]string{"hello world"})
		dot := newDotMark(lines[0], 7) // 'w'
		defer func() { dot = text.MarkDestroy(dot) }()

		ok := previousWord(dot)

		assert.True(t, ok)
		assert.Equal(t, 1, dot.Col) // start of "hello"
	})

	t.Run("FailsAtFirstWordNoBLink", func(t *testing.T) {
		// currentWord finds start of "hello", BLink is nil → false
		_, lines := contentLinesInFrame([]string{"hello world"})
		dot := newDotMark(lines[0], 3) // 'l' in "hello"
		defer func() { dot = text.MarkDestroy(dot) }()

		ok := previousWord(dot)

		assert.False(t, ok)
	})

	t.Run("FailsAtFirstWordBlankBLink", func(t *testing.T) {
		// Paragraph boundary: BLink.Used == 0 → false
		_, lines := contentLinesInFrame([]string{"", "hello world"})
		dot := newDotMark(lines[1], 3)
		defer func() { dot = text.MarkDestroy(dot) }()

		ok := previousWord(dot)

		assert.False(t, ok)
	})

	t.Run("CrossesToPreviousLine", func(t *testing.T) {
		// dot at start of "hello" on line 1; crosses to last word of line 0
		// "foo bar": f=1 o=2 o=3 _=4 b=5 a=6 r=7
		_, lines := contentLinesInFrame([]string{"foo bar", "hello"})
		dot := newDotMark(lines[1], 1) // 'h' at col 1
		defer func() { dot = text.MarkDestroy(dot) }()

		ok := previousWord(dot)

		assert.True(t, ok)
		assert.Equal(t, lines[0], dot.Line)
		assert.Equal(t, 5, dot.Col) // 'b' = start of "bar"
	})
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

func TestCurrentParagraph(t *testing.T) {
	// Structure: para1 (line0), blank (line1), para2 (line2)
	setup := func() (*Frame, []*text.Line) {
		return contentLinesInFrame([]string{"hello world", "", "foo bar"})
	}

	t.Run("AlreadyAtParaStart", func(t *testing.T) {
		_, lines := setup()
		dot := newDotMark(lines[0], 1)
		defer func() { dot = text.MarkDestroy(dot) }()

		ok := currentParagraph(dot)

		assert.True(t, ok)
		assert.Equal(t, lines[0], dot.Line)
		assert.Equal(t, 1, dot.Col)
	})

	t.Run("MiddleOfFirstParagraph", func(t *testing.T) {
		_, lines := setup()
		dot := newDotMark(lines[0], 5) // 'o' in "hello"
		defer func() { dot = text.MarkDestroy(dot) }()

		ok := currentParagraph(dot)

		assert.True(t, ok)
		assert.Equal(t, lines[0], dot.Line)
		assert.Equal(t, 1, dot.Col)
	})

	t.Run("SecondParagraphGoesToItsStart", func(t *testing.T) {
		_, lines := setup()
		dot := newDotMark(lines[2], 5) // 'b' in "foo bar"
		defer func() { dot = text.MarkDestroy(dot) }()

		ok := currentParagraph(dot)

		assert.True(t, ok)
		assert.Equal(t, lines[2], dot.Line)
		assert.Equal(t, 1, dot.Col)
	})

	t.Run("BlankSeparatorGoesToPrecedingParaStart", func(t *testing.T) {
		// A blank line between paragraphs is treated as part of the preceding
		// paragraph by currentParagraph
		_, lines := setup()
		dot := newDotMark(lines[1], 1) // blank separator line
		defer func() { dot = text.MarkDestroy(dot) }()

		ok := currentParagraph(dot)

		assert.True(t, ok)
		assert.Equal(t, lines[0], dot.Line) // preceding paragraph
		assert.Equal(t, 1, dot.Col)
	})

	t.Run("FailsOnBlankLineAtTopOfBuffer", func(t *testing.T) {
		// Blank line at very top (BLink is nil) → false
		_, lines := contentLinesInFrame([]string{"", "hello world"})
		dot := newDotMark(lines[0], 1)
		defer func() { dot = text.MarkDestroy(dot) }()

		ok := currentParagraph(dot)

		assert.False(t, ok)
	})
}

func TestCurrentParagraphInIndentation(t *testing.T) {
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
			frame, _, _ := commandFrame(t, make([]string, len(lines))...)
			fillLinesWithTabs(t, frame, lines)
			putDot(frame, tc.dot)

			require.True(t, currentParagraph(frame.Dot))

			assert.Equal(t, tc.want, placeOf(frame.Dot))
		})
	}
}

func TestNextParagraph(t *testing.T) {
	// Structure: para1 (line0), blank (line1), para2 (line2)
	setup := func() (*Frame, []*text.Line) {
		return contentLinesInFrame([]string{"hello world", "", "foo bar"})
	}

	t.Run("AdvancesToNextParagraph", func(t *testing.T) {
		_, lines := setup()
		dot := newDotMark(lines[0], 1)
		defer func() { dot = text.MarkDestroy(dot) }()

		ok := nextParagraph(dot)

		assert.True(t, ok)
		assert.Equal(t, lines[2], dot.Line) // "foo bar"
		assert.Equal(t, 1, dot.Col)
	})

	t.Run("AdvancesFromMiddleOfParagraph", func(t *testing.T) {
		_, lines := setup()
		dot := newDotMark(lines[0], 5) // 'o' in "hello"
		defer func() { dot = text.MarkDestroy(dot) }()

		ok := nextParagraph(dot)

		assert.True(t, ok)
		assert.Equal(t, lines[2], dot.Line)
		assert.Equal(t, 1, dot.Col)
	})

	t.Run("FailsWhenNoNextParagraph", func(t *testing.T) {
		// Already at the last paragraph → no next → false
		_, lines := setup()
		dot := newDotMark(lines[2], 1)
		defer func() { dot = text.MarkDestroy(dot) }()

		ok := nextParagraph(dot)

		assert.False(t, ok)
	})

	t.Run("FailsOnSingleParagraph", func(t *testing.T) {
		_, lines := contentLinesInFrame([]string{"hello world"})
		dot := newDotMark(lines[0], 1)
		defer func() { dot = text.MarkDestroy(dot) }()

		ok := nextParagraph(dot)

		assert.False(t, ok)
	})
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
			for cmd, move := range map[string]func(*text.Mark) bool{
				"current": currentWord, "next": nextWord, "previous": previousWord,
			} {
				_, lines := contentLinesInFrame([]string{"ab" + ch + "cd ef"})
				dot := text.MarkCreate(lines[0], 3, nil)
				finished := make(chan struct{})
				go func() {
					defer close(finished)
					move(dot)
				}()
				select {
				case <-finished:
				case <-time.After(2 * time.Second):
					t.Fatalf("%s word never returns with Dot on %q", cmd, ch)
				}
			}

			_, lines := contentLinesInFrame([]string{"ab" + ch + "cd ef"})
			dot := text.MarkCreate(lines[0], 3, nil)
			require.True(t, nextWord(dot))
			assert.Equal(t, 7, dot.Col, "the character is part of the word it sits in")
		})
	}
}

func TestWordsSeparatedByIdeographicSpace(t *testing.T) {
	_, lines := contentLinesInFrame([]string{"\u4e00\u4e8c\u3000\u4e09\u56db\u3000x"})

	dot := text.MarkCreate(lines[0], 1, nil)
	require.True(t, nextWord(dot))
	assert.Equal(t, 4, dot.Col, "the ideographic space should end the first word")

	dot = text.MarkCreate(lines[0], 5, nil)
	require.True(t, currentWord(dot))
	assert.Equal(t, 4, dot.Col, "the current word should start after the ideographic space")

	dot = text.MarkCreate(lines[0], 7, nil)
	require.True(t, previousWord(dot))
	assert.Equal(t, 4, dot.Col)
}
