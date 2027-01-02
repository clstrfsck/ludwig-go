// Tests for word.go

package ludwig

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/text"
)

func TestLayingOutALine(t *testing.T) {
	for _, tc := range []struct {
		name, command string
		left, right   int
		before, after string
	}{
		{"LeftAddsSpaces", "YL", 3, 20, "hello", "  hello"},
		{"LeftAtTheMargin", "YL", 3, 20, "  hello", "  hello"},
		{"LeftRemovesSpaces", "YL", 3, 20, "    hello", "  hello"},
		{"LeftOfALineThatEndsAtTheLeftMargin", "YL", 3, 20, "  a", "  a"},
		{"LeftRefusesALineThatEndsBeforeTheMargin", "YL", 3, 20, "ab", ""},
		{"LeftRefusesALineThatEndsPastTheMargin", "YL", 3, 20, "  hello world foo bar!", ""},

		{"RightAddsSpaces", "YR", 3, 10, "  hello", "     hello"},
		{"RightAtTheMargin", "YR", 3, 10, "     hello", "     hello"},
		{"RightOfALineThatEndsAtTheLeftMargin", "YR", 3, 10, "  a", "         a"},
		{"RightRefusesALineThatStartsBeforeTheMargin", "YR", 3, 10, " hello", ""},
		{"RightRefusesALineThatEndsBeforeTheMargin", "YR", 3, 10, "ab", ""},
		{"RightRefusesALineThatEndsPastTheMargin", "YR", 3, 10, "  hello world!", ""},

		{"CentreAddsSpaces", "YC", 3, 11, "  hello", "    hello"},
		{"CentreInTheMiddle", "YC", 3, 11, "    hello", "    hello"},
		{"CentreRemovesSpaces", "YC", 3, 11, "      hello", "    hello"},
		{"CentreOfALineThatEndsAtTheLeftMargin", "YC", 3, 11, "  a", "      a"},
		{"CentreRefusesALineThatStartsBeforeTheMargin", "YC", 3, 11, " hello", ""},
		{"CentreRefusesALineThatEndsBeforeTheMargin", "YC", 3, 11, "ab", ""},
		{"CentreRefusesALineThatEndsPastTheMargin", "YC", 3, 11, "  hello world", ""},

		{"JustifyWidensTheGap", "YJ", 3, 20, "  hello world|next line", "  hello        world|next line"},
		{"JustifyLeavesTheLastLine", "YJ", 3, 20, "  hello world", "  hello world"},
		{"JustifyLeavesTheLastLineOfSeveral", "2YJ", 3, 20, "  hello world|  foo bar", "  hello        world|  foo bar"},
		{"JustifyLeavesOneWord", "YJ", 3, 20, "  hello|next line", "  hello|next line"},
		{"JustifyRefusesALineThatEndsPastTheMargin", "YJ", 3, 20, "  hello world foo bar!|next line", ""},
		{"JustifyBeforeALastWordOfOneLetter", "YJ", 3, 20, "  hello a|next line", "  hello            a|next line"},
		{"JustifyTwoGaps", "YJ", 3, 20, "  hello world a|next line", "  hello    world   a|next line"},
		{"JustifyWordsOfOneLetter", "YJ", 3, 20, "  a b|next line", "  a                b|next line"},
		{"JustifyLeavesOneLetter", "YJ", 3, 20, "  a|next line", "  a|next line"},
		{"JustifyLeavesOneLetterBeforeTheMargin", "YJ", 3, 20, "a|next line", "a|next line"},
		{"JustifyLeavesALineThatEndsAtTheRightMargin", "YJ", 3, 13, "  hello world|next line", "  hello world|next line"},
		{"JustifyLeavesAGapAtTheLeftMargin", "YJ", 3, 13, "ab cdef|next line", "ab cdef|next line"},

		{"SqueezeAGap", "YS", 1, 20, "hello   world", "hello world"},
		{"SqueezeLeavesOneSpace", "YS", 1, 20, "hello world", "hello world"},
		{"SqueezeLeavesTheIndentation", "YS", 1, 20, "  hello   world", "  hello world"},
		{"SqueezeTwoGaps", "YS", 1, 20, "a   b   c", "a b c"},

		{"FillSplitsALine", "YF", 1, 10, "hello world", "hello|world"},
		{"FillPullsAWordUp", "YF", 1, 10, "hello|hi", "hello hi"},
		{"FillLeavesALineThatFits", "YF", 1, 10, "hello", "hello"},
		{"FillRefusesABlankLine", "YF", 1, 10, "|hello", ""},
		{"FillRefusesAWordThatIsTooLong", "YF", 1, 5, "helloworld", ""},
		{"FillSplitsAfterOneLetterAtTheMargin", "YF", 1, 10, "a longwords", "a|longwords"},
		{"FillSplitsAfterOneLetterAtAMarginAboveOne", "YF", 3, 12, "  a longwords", "  a|  longwords"},
		{"FillRemovesAllTheBlanksAfterOneLetter", "YF", 1, 10, "a   longword", "a|longword"},
		{"FillSplitsAfterAWordThatEndsAtTheMargin", "YF", 3, 9, "abc longwor", "abc|  longwor"},
		{"FillSplitsAfterOneLetterInALaterLine", "2YF", 1, 10, "abcdefghi|b longwords", "abcdefghi|b|longwords"},
		{"FillSplitsAfterEachOfSeveralLetters", "YF", 1, 10, "a longwords b longwords", "a|longwords|b|longwords"},
		{"FillSplitsAfterOneLetterAndThenPullsUp", ">YF", 1, 10, "a longwords|foo bar", "a|longwords|foo bar"},
		{"FillSplitsAtAGapAtTheMargin", "YF", 3, 10, "a  longword", "a|  longword"},
		{"FillSplitsAtAGapAcrossTheMargin", "YF", 3, 10, "a    longword", "a|  longword"},
		{"FillRefusesToSplitBeforeTheMargin", "YF", 3, 9, "a longwords", ""},
		{"FillRefusesToSplitBeforeTheFirstWord", "YF", 3, 9, "     longword", ""},
		{"FillLeavesTheLineAfterAFullOne", "YF", 1, 10, "abcdefghi|   longword", "abcdefghi|   longword"},
		{"FillLeavesALineAtTheMarginThatDoesNotFit", "YF", 3, 7, "  abc|  longword", "  abc|  longword"},
		{"FillSplitsAndThenPullsUp", ">YF", 1, 10, "hello world|foo", "hello|world foo"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, ft := commandFrame(t, strings.Split(tc.before, "|")...)
			frame.MarginLeft, frame.MarginRight = tc.left, tc.right
			putDot(frame, markPlace{1, 1})

			_, ok := runCommands(t, frame, ed, tc.command)

			after := tc.after
			if after == "" {
				after = tc.before
			}
			assert.Equal(t, tc.after != "", ok)
			assert.Equal(t, after, strings.Join(frameText(frame), "|"))
			assert.Equal(t, after != tc.before, frame.TextModified)
			assert.Empty(t, ft.Messages())
		})
	}
}

func TestWordFillLinesAndDot(t *testing.T) {
	const left, right = 3, 20
	tests := []struct {
		name    string
		content []string
		start   int
		rept    LeadParam
		count   int
		want    []string
		ok      bool
		line    int
		col     int
	}{
		{"SplitIsStillToFill", []string{"  aaaa bbbb cccc dddd eeee", ""}, 1, LeadParamNone, 1,
			[]string{"  aaaa bbbb cccc", "  dddd eeee", ""}, true, 3, left},
		{"SplitTwice", []string{"  aaaaaaaa bbbbbbbb cccccccc dddddddd eeeeeeee", ""}, 1, LeadParamPlus, 1,
			[]string{"  aaaaaaaa bbbbbbbb", "  cccccccc dddddddd", "  eeeeeeee", ""}, true, 4, left},
		{"SplitAfterOneLetterAtTheMargin", []string{"  a bbbbbbbbbbbbbbbbb", ""}, 1, LeadParamNone, 1,
			[]string{"  a", "  bbbbbbbbbbbbbbbbb", ""}, true, 3, left},
		{"SplitAfterOneLetterInALaterLine", []string{"  aaaa cccccccccccc", "b bbbbbbbbbbbbbbbbb", ""}, 2, LeadParamNone, 1,
			[]string{"  aaaa cccccccccccc", "  b", "  bbbbbbbbbbbbbbbbb", ""}, true, 4, left},
		{"SplitAfterOneLetterIsStillToFill", []string{"  a bbbbbbbbbbbbbbbbb", "cc", "dd", ""}, 1, LeadParamPInt, 2,
			[]string{"  a", "  bbbbbbbbbbbbbbbbb", "  cc dd", ""}, true, 3, 8},
		{"IndefiniteGoesOnAfterASplitAfterOneLetter", []string{"  a bbbbbbbbbbbbbbbbb", "cc", "dd", "", "ee"}, 1, LeadParamPIndef, 0,
			[]string{"  a", "  bbbbbbbbbbbbbbbbb", "  cc dd", "", "ee"}, true, 4, left},
		{"SplitAfterOneLetterBeforeAWordThatIsTooLong", []string{"  a bbbbbbbbbbbbbbbbbbb", ""}, 1, LeadParamNone, 1,
			[]string{"  a", "  bbbbbbbbbbbbbbbbbbb", ""}, false, 2, left},
		{"WordsThatFitMoveUp", []string{"  aaaa bbbb", "cc dd eeeeeeee", ""}, 1, LeadParamNone, 1,
			[]string{"  aaaa bbbb cc dd", "  eeeeeeee", ""}, true, 2, left},
		{"NextLineGoesToTheMarginIfNothingFits", []string{"  aaaa bbbb cccc", "      dddddddd", ""}, 1, LeadParamNone, 1,
			[]string{"  aaaa bbbb cccc", "  dddddddd", ""}, true, 2, left},
		{"DotStaysAtTheEndOfTheLastLineJoined", []string{"  aaaa", "bb", "cc", ""}, 1, LeadParamNone, 1,
			[]string{"  aaaa bb", "cc", ""}, true, 1, 10},
		{"JoinedLinesCount", []string{"  aaaa", "bb", "cc", "dd", ""}, 1, LeadParamPInt, 2,
			[]string{"  aaaa bb cc", "dd", ""}, true, 1, 13},
		{"CountEndsWithTheParagraphAfterAJoin", []string{"  aaaa", "bb", "", "cc"}, 1, LeadParamPInt, 2,
			[]string{"  aaaa bb", "", "cc"}, true, 2, left},
		{"JoinedAndThenNothingFits", []string{"  aaaa", "bb", "cccccccccccccc", "", "dd"}, 1, LeadParamPInt, 3,
			[]string{"  aaaa bb", "  cccccccccccccc", "", "dd"}, true, 3, left},
		{"DotPassesLinesJoinedBeforeTheLast", []string{"  aaaa", "bb", "cccccccccccccc", "dd", ""}, 1, LeadParamPInt, 2,
			[]string{"  aaaa bb", "  cccccccccccccc", "dd", ""}, true, 2, left},
		{"IndefiniteStopsAtTheEndOfTheParagraph", []string{"  aaaa", "bb", "cc", "", "dd", "ee", ""}, 1, LeadParamPIndef, 0,
			[]string{"  aaaa bb cc", "", "dd", "ee", ""}, true, 2, left},
		{"IndefiniteSucceedsWithNothingToDo", []string{"", "aa", ""}, 1, LeadParamPIndef, 0,
			[]string{"", "aa", ""}, true, 1, 1},
		{"CountOfZeroDoesNothing", []string{"aa", "bb", ""}, 1, LeadParamPInt, 0,
			[]string{"aa", "bb", ""}, true, 1, 1},
		{"CountPastTheParagraphDoesNothing", []string{"aa", "bb", "", "cc", ""}, 1, LeadParamPInt, 3,
			[]string{"aa", "bb", "", "cc", ""}, false, 1, 1},
		{"FirstLineOfAParagraphKeepsItsIndentation", []string{"      aaaa bbbb", ""}, 1, LeadParamNone, 1,
			[]string{"      aaaa bbbb", ""}, true, 2, left},
		{"LaterLineIsIndentedToTheMargin", []string{"  aaaa", "bbbb", ""}, 2, LeadParamNone, 1,
			[]string{"  aaaa", "  bbbb", ""}, true, 3, left},
		{"LaterLineLosesExtraIndentation", []string{"  aaaa", "      bbbb", ""}, 2, LeadParamNone, 1,
			[]string{"  aaaa", "  bbbb", ""}, true, 3, left},
		{"LaterLineOfOneCharacterMovesToTheMargin", []string{"  aaaa", "b", ""}, 2, LeadParamNone, 1,
			[]string{"  aaaa", "  b", ""}, true, 3, left},
		{"LineOfOneCharacterThatDoesNotFitMovesToTheMargin", []string{"  aaaa bbbbbbbbbbbbb", "c", ""}, 1, LeadParamPInt, 2,
			[]string{"  aaaa bbbbbbbbbbbbb", "  c", ""}, true, 3, left},
		{"LaterLineOfOneCharacterPastTheMarginMovesBack", []string{"  aaaa", "      b", ""}, 2, LeadParamNone, 1,
			[]string{"  aaaa", "  b", ""}, true, 3, left},
		{"FirstLineOfALaterParagraphKeepsItsIndentation", []string{"  aaaa", "", "      bbbb cccc", ""}, 3, LeadParamNone, 1,
			[]string{"  aaaa", "", "      bbbb cccc", ""}, true, 4, left},
		{"LineThatEndsAtTheRightMarginIsNotSplit", []string{"  aaaa bbbbbbbbbbbbb", "cc", ""}, 1, LeadParamNone, 1,
			[]string{"  aaaa bbbbbbbbbbbbb", "cc", ""}, true, 2, left},
		{"WordThatJustFitsMovesUp", []string{"  aaaa bbbb", "cccccccc dd", ""}, 1, LeadParamNone, 1,
			[]string{"  aaaa bbbb cccccccc", "  dd", ""}, true, 2, left},
		{"WordOneCharacterTooLongStays", []string{"  aaaa bbbb", "ccccccccc dd", ""}, 1, LeadParamNone, 1,
			[]string{"  aaaa bbbb", "  ccccccccc dd", ""}, true, 2, left},
		{"RefusedLineKeepsDotAndTheLinesBeforeIt", []string{"  aaaa bbbb cccc", "dddddddddddddddddddddddd", ""}, 1, LeadParamPInt, 2,
			[]string{"  aaaa bbbb cccc", "  dddddddddddddddddddddddd", ""}, false, 2, left},
	}
	for _, tc := range tests {
		for _, shown := range []bool{false, true} {
			name := tc.name
			if shown {
				name += "OnScreen"
			}
			t.Run(name, func(t *testing.T) {
				frame, _, _ := commandFrame(t, tc.content...)
				frame.MarginLeft, frame.MarginRight = left, right
				frame.Dot = text.MarkCreate(frame.LineFromNumber(tc.start), 1, frame.Dot)
				if shown {
					Screen.Fixup(frame)
					require.NotZero(t, frame.Dot.Line.ScrRowNr())
				}
				before := frameText(frame)

				err := wordFill(frame, tc.rept, tc.count)

				assert.Equal(t, tc.ok, err == nil, "error: %v", err)
				want := tc.want[:len(tc.want)-(len(tc.content)-len(before))]
				assert.Equal(t, want, frameText(frame))
				assert.Equal(t, tc.line, frame.Dot.Line.Number(), "Dot's line")
				assert.Equal(t, tc.col, frame.Dot.Col, "Dot's column")
				assert.Zero(t, strayMarks(frame), "marks left behind")
			})
		}
	}
}

func TestWordFillFromPastTheSplit(t *testing.T) {
	frame, _, _ := commandFrame(t, "  aaaa bbbb cccc dddd eeee", "  ffff", "", "gg")
	frame.MarginLeft, frame.MarginRight = 3, 20
	frame.Dot = text.MarkCreate(frame.FirstLine(), 24, frame.Dot)

	require.NoError(t, wordFill(frame, LeadParamPInt, 1))

	assert.Equal(t, []string{"  aaaa bbbb cccc", "  dddd eeee ffff", "", "gg"}, frameText(frame))
}

func TestWordFillMovesMarksWithTheirWords(t *testing.T) {
	for _, tc := range []struct {
		name      string
		content   []string
		line, col int
		wantLine  int
		wantCol   int
	}{
		{"Up", []string{"  aaaa", "bb cc", ""}, 2, 4, 1, 11},
		{"UpButNotThoseOfWordsThatStay", []string{"  aaaa bbbb", "cccc dddddddd", ""}, 2, 7, 2, 4},
		{"Down", []string{"  aaaa bbbb cccc dddd", ""}, 1, 19, 2, 4},
		{"DownFromAfterOneLetter", []string{"  a bbbbbbbbbbbbbbbbb", ""}, 1, 6, 2, 4},
		{"NotOnTheOneLetterBeforeTheSplit", []string{"  a bbbbbbbbbbbbbbbbb", ""}, 1, 3, 1, 3},
		{"PastTheEndOfALineJoined", []string{"  aaaa", "bb", ""}, 2, 10, 2, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, _, _ := commandFrame(t, tc.content...)
			frame.MarginLeft, frame.MarginRight = 3, 20
			frame.Marks[1] = text.MarkCreate(frame.LineFromNumber(tc.line), tc.col, frame.Marks[1])

			require.NoError(t, wordFill(frame, LeadParamNone, 1))

			assert.Equal(t, tc.wantLine, frame.Marks[1].Line.Number(), "the mark's line")
			assert.Equal(t, tc.wantCol, frame.Marks[1].Col, "the mark's column")
		})
	}
}

func TestOldWordCommandsRefuseAMark(t *testing.T) {
	frame, _, _ := commandFrame(t, "hello world")

	assert.Equal(t, MsgSyntaxError, wordAdvanceWord(frame, LeadParamMarker, 1))
	assert.Equal(t, MsgSyntaxError, wordDeleteWord(frame, frame, LeadParamMarker, 1))
	assert.Equal(t, []string{"hello world"}, frameText(frame))
}

func TestAdvanceWordInAFrameOfOneLine(t *testing.T) {
	checkOldDotMoves(t, []string{"hello world foo"}, []dotMove{
		{"YA", markPlace{1, 1}, markPlace{1, 7}},
		{"2YA", markPlace{1, 1}, markPlace{1, 13}},
		{"YA", markPlace{1, 13}, markPlace{}},
		{"0YA", markPlace{1, 8}, markPlace{1, 7}},
		{"-1YA", markPlace{1, 8}, markPlace{1, 1}},
		{"-1YA", markPlace{1, 1}, markPlace{}},
		{">YA", markPlace{1, 1}, markPlace{2, 1}},
		{"<YA", markPlace{1, 8}, markPlace{1, 1}},
	})
}

func TestAdvanceWordCommand(t *testing.T) {
	// The frame is lines 1 to 8, with the null line after them.
	const before = "|  one two|three||  |  four|five six|"
	const nullLine = 9
	for _, space := range []string{" ", "\f", "\u00a0", "\u3000"} {
		t.Run(fmt.Sprintf("%q", space), func(t *testing.T) {
			lines := strings.Split(strings.ReplaceAll(before, " ", space), "|")
			checkOldDotMoves(t, lines, []dotMove{
				{"YA", markPlace{2, 1}, markPlace{2, 3}},
				{"YA", markPlace{2, 4}, markPlace{2, 7}},
				{"YA", markPlace{2, 6}, markPlace{2, 7}},
				{"YA", markPlace{2, 9}, markPlace{3, 1}},
				{"YA", markPlace{2, 20}, markPlace{3, 1}},
				{"YA", markPlace{3, 2}, markPlace{6, 3}},
				{"YA", markPlace{5, 1}, markPlace{6, 3}},
				{"4YA", markPlace{1, 1}, markPlace{6, 3}},
				{"YA", markPlace{7, 6}, markPlace{}},
				{"9YA", markPlace{2, 4}, markPlace{}},
				{"YA", markPlace{nullLine, 1}, markPlace{}},
				{"0YA", markPlace{2, 8}, markPlace{2, 7}},
				{"0YA", markPlace{2, 6}, markPlace{2, 3}},
				{"0YA", markPlace{2, 2}, markPlace{}},
				{"0YA", markPlace{6, 1}, markPlace{3, 1}},
				{"0YA", markPlace{5, 2}, markPlace{3, 1}},
				{"0YA", markPlace{7, 20}, markPlace{7, 6}},
				{"0YA", markPlace{nullLine, 5}, markPlace{7, 6}},
				{"-YA", markPlace{2, 8}, markPlace{2, 3}},
				{"-YA", markPlace{2, 4}, markPlace{}},
				{"-YA", markPlace{7, 1}, markPlace{6, 3}},
				{"-2YA", markPlace{7, 2}, markPlace{3, 1}},
				{">YA", markPlace{2, 4}, markPlace{6, 3}},
				{">YA", markPlace{4, 1}, markPlace{6, 3}},
				{">YA", markPlace{6, 1}, markPlace{nullLine, 1}},
				{">YA", markPlace{nullLine, 5}, markPlace{nullLine, 1}},
				{"<YA", markPlace{3, 2}, markPlace{2, 3}},
				{"<YA", markPlace{5, 1}, markPlace{2, 3}},
				{"<YA", markPlace{6, 1}, markPlace{6, 3}},
				{"<YA", markPlace{1, 1}, markPlace{2, 3}},
				{"<YA", markPlace{nullLine, 1}, markPlace{6, 3}},
			})
		})
	}
}

func TestStartOfParagraphFailsInAFrameWithNone(t *testing.T) {
	checkOldDotMoves(t, []string{"", " ", ""}, []dotMove{{"<YA", markPlace{2, 1}, markPlace{}}})
}

func TestDeletingWordsSeparatedByWhiteSpace(t *testing.T) {
	for _, space := range []string{" ", "\f", "\u00a0", "\u3000"} {
		for _, tc := range []struct {
			command       string
			before        string
			dot           markPlace
			want, deleted string
		}{
			{"YD", "10_km_far", markPlace{1, 2}, "km_far", "10_"},
			{"YD", "one_two_three|_four", markPlace{1, 4}, "two_three|_four", "one_"},
			{"-YD", "one_two_three|_four", markPlace{1, 10}, "one_three|_four", "two_"},
			{"2YD", "one_two_three|_four", markPlace{1, 5}, "one_| four", "two_three|_"},
			{"YD", "one_|_|_two", markPlace{1, 1}, "| two", "one_|_|_"},
			{">YD", "one_two|_|three", markPlace{1, 5}, "one_|three", "two|_|"},
			{"<YD", "one_two_three|_four", markPlace{1, 9}, "three|_four", "one_two_"},
		} {
			t.Run(fmt.Sprintf("%q%s%s", space, tc.command, tc.before), func(t *testing.T) {
				lines := func(s string) []string { return strings.Split(strings.ReplaceAll(s, "_", space), "|") }
				frame, ed, _ := commandFrame(t, lines(tc.before)...)
				putDot(frame, tc.dot)

				_, ok := runCommands(t, frame, ed, tc.command)

				assert.True(t, ok)
				assert.Equal(t, lines(tc.want), frameText(frame))
				assert.Equal(t, strings.TrimSuffix(strings.Join(lines(tc.deleted), "|"), "|"), strings.Join(frameText(ed.oopsFrame()), "|"))
			})
		}
	}
}

func TestLayingOutTextKeepsWhiteSpaceThatIsNotBlank(t *testing.T) {
	for _, tc := range []struct{ name, command, before, after string }{
		{"FillDoesNotBreakAtIt", ">YF", "one two|3_km four", "one two|3_km four"},
		{"FillBreaksAfterIt", ">YF", "one|two _ six", "one two _|six"},
		{"FillStopsAtALineOfIt", ">YF", "one|two|_|six", "one two|_|six"},
		{"FillLeavesALineOfItAlone", ">YF", "_|one", "_|one"},
		{"FillMovesItWithTheWordBefore", ">YF", "one|two34 _|six|seven", "one two34 _|six seven"},
		{"FillMovesItOnTheEndOfAWord", ">YF", "one|two34_|six|seven", "one two34_|six seven"},
		{"FillLeavesItWithAWordThatDoesNotFit", ">YF", "one|two345 _|six|seven", "one|two345 _|six seven"},
		{"FillLeavesItPastTheMargin", ">YF", "one two34 _|six|seven", "one two34 _|six seven"},
		{"FillSplitsBeforeTheWordItIsAfter", ">YF", "one two345 _|six|seven", "one|two345 _|six seven"},
		{"FillJoinsWordsAfterIt", ">YF", "a _|b|ccc", "a _ b ccc"},
		{"FillLeavesRoomForItBetweenWords", ">YF", "a _|b23456|c", "a _|b23456 c"},
		{"FillCountsLinesThatEndInIt", "4YF", "one|two34 _|six|seven", "one two34 _|six seven"},
		{"JustifyLeavesItPastTheMargin", "YJ", "one two _|six", "one   two _|six"},
		{"RightLeavesItPastTheMargin", "YR", "one _", "      one _"},
		{"CentreTakesNoNoticeOfIt", "YC", "one _", "   one _"},
		{"LeftTakesNoNoticeOfIt", "YL", " two34678 _", "two34678 _"},
		{"JustifyDoesNotWidenIt", "YJ", "a 1_km|b", "a    1_km|b"},
		{"SqueezeKeepsItBetweenWords", "YS", "a  1__km  b", "a 1__km b"},
		{"SqueezeKeepsIt", "YS", "one  two  _", "one two _"},
	} {
		for _, space := range []string{"\f", "\u00a0", "\u3000"} {
			t.Run(fmt.Sprintf("%s%q", tc.name, space), func(t *testing.T) {
				frame, ed, _ := commandFrame(t, strings.Split(strings.ReplaceAll(tc.before, "_", space), "|")...)
				frame.MarginLeft, frame.MarginRight = 1, 9

				_, ok := runCommands(t, frame, ed, tc.command)

				assert.True(t, ok)
				assert.Equal(t, strings.ReplaceAll(tc.after, "_", space), strings.Join(frameText(frame), "|"))
			})
		}
	}
}

func TestFillDoesNotBreakBeforeTheFirstWord(t *testing.T) {
	for _, space := range []string{"\f", "\u00a0", "\u3000"} {
		t.Run(fmt.Sprintf("%q", space), func(t *testing.T) {
			lines := []string{space + " " + space + " abcdef", "two"}
			frame, ed, _ := commandFrame(t, lines...)
			frame.MarginLeft, frame.MarginRight = 1, 9

			_, ok := runCommands(t, frame, ed, ">YF")

			assert.False(t, ok)
			assert.Equal(t, lines, frameText(frame))
		})
	}
}
