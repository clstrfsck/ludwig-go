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

// ---- WordLeft -----------------------------------------------------------

func TestWordLeft(t *testing.T) {
	setup := func(content ...string) (*Frame, []*text.Line) {
		frame, lines := contentLinesInFrame(content)
		frame.MarginLeft = 3
		frame.MarginRight = 20
		return frame, lines
	}

	t.Run("AddSpacesToReachMargin", func(t *testing.T) {
		// "hello": startChar=1 < MarginLeft=3, insert 2 spaces → "  hello"
		frame, lines := setup("hello")

		ok := wordLeft(frame, LeadParamNone, 1)

		assert.True(t, ok)
		assert.Equal(t, "  hello", getLineContent(lines[0]))
	})

	t.Run("NoChangeWhenAlreadyAtMargin", func(t *testing.T) {
		// "  hello": startChar=3 == MarginLeft=3, no change
		frame, lines := setup("  hello")

		ok := wordLeft(frame, LeadParamNone, 1)

		assert.True(t, ok)
		assert.Equal(t, "  hello", getLineContent(lines[0]))
	})

	t.Run("RemoveExcessLeadingSpaces", func(t *testing.T) {
		// "    hello": startChar=5 > MarginLeft=3, remove 2 spaces → "  hello"
		frame, lines := setup("    hello")

		ok := wordLeft(frame, LeadParamNone, 1)

		assert.True(t, ok)
		assert.Equal(t, "  hello", getLineContent(lines[0]))
	})

	t.Run("UsedLessThanMarginLeftReturnsFalse", func(t *testing.T) {
		// "ab": Used=2 < MarginLeft=3 → main loop returns false
		frame, _ := setup("ab")

		ok := wordLeft(frame, LeadParamNone, 1)

		assert.False(t, ok)
	})

	t.Run("UsedGreaterThanMarginRightReturnsFalse", func(t *testing.T) {
		// 21-char string exceeds MarginRight=20
		frame, _ := setup("  hello world foo bar!")

		ok := wordLeft(frame, LeadParamNone, 1)

		assert.False(t, ok)
	})
}

// ---- WordRight ----------------------------------------------------------

func TestWordRight(t *testing.T) {
	setup := func(content ...string) (*Frame, []*text.Line) {
		frame, lines := contentLinesInFrame(content)
		frame.MarginLeft = 3
		frame.MarginRight = 10
		return frame, lines
	}

	t.Run("AddSpacesToReachMarginRight", func(t *testing.T) {
		// "  hello": Used=7, MarginRight=10, spaceToAdd=3 → "     hello"
		frame, lines := setup("  hello")

		ok := wordRight(frame, LeadParamNone, 1)

		assert.True(t, ok)
		assert.Equal(t, "     hello", getLineContent(lines[0]))
	})

	t.Run("NoChangeWhenAlreadyAtMarginRight", func(t *testing.T) {
		// "     hello": Used=10 == MarginRight=10, spaceToAdd=0
		frame, lines := setup("     hello")

		ok := wordRight(frame, LeadParamNone, 1)

		assert.True(t, ok)
		assert.Equal(t, "     hello", getLineContent(lines[0]))
	})

	t.Run("StartCharBelowMarginLeftReturnsFalse", func(t *testing.T) {
		// " hello": startChar=2 < MarginLeft=3 → false
		frame, _ := setup(" hello")

		ok := wordRight(frame, LeadParamNone, 1)

		assert.False(t, ok)
	})

	t.Run("UsedBelowMarginLeftReturnsFalse", func(t *testing.T) {
		// "ab": Used=2 < MarginLeft=3 → false
		frame, _ := setup("ab")

		ok := wordRight(frame, LeadParamNone, 1)

		assert.False(t, ok)
	})

	t.Run("UsedAboveMarginRightReturnsFalse", func(t *testing.T) {
		// "  hello world!" Used=14 > MarginRight=10 → false
		frame, _ := setup("  hello world!")

		ok := wordRight(frame, LeadParamNone, 1)

		assert.False(t, ok)
	})
}

// ---- WordCentre ---------------------------------------------------------

func TestWordCentre(t *testing.T) {
	// MarginLeft=3, MarginRight=11
	// formula: spaceToAdd = (11-3-(Used-startChar))/2 - (startChar-3)
	setup := func(content ...string) (*Frame, []*text.Line) {
		frame, lines := contentLinesInFrame(content)
		frame.MarginLeft = 3
		frame.MarginRight = 11
		return frame, lines
	}

	t.Run("AddSpacesToCentre", func(t *testing.T) {
		// "  hello": Used=7, startChar=3; spaceToAdd=(8-4)/2-0=2 → "    hello"
		frame, lines := setup("  hello")

		ok := wordCentre(frame, LeadParamNone, 1)

		assert.True(t, ok)
		assert.Equal(t, "    hello", getLineContent(lines[0]))
	})

	t.Run("NoChangeWhenAlreadyCentred", func(t *testing.T) {
		// "    hello": Used=9, startChar=5; spaceToAdd=(8-4)/2-2=0
		frame, lines := setup("    hello")

		ok := wordCentre(frame, LeadParamNone, 1)

		assert.True(t, ok)
		assert.Equal(t, "    hello", getLineContent(lines[0]))
	})

	t.Run("RemoveExcessLeadingSpaces", func(t *testing.T) {
		// "      hello": Used=11, startChar=7; spaceToAdd=(8-4)/2-4=-2 → "    hello"
		frame, lines := setup("      hello")

		ok := wordCentre(frame, LeadParamNone, 1)

		assert.True(t, ok)
		assert.Equal(t, "    hello", getLineContent(lines[0]))
	})

	t.Run("UsedAboveMarginRightReturnsFalse", func(t *testing.T) {
		// "  hello world": Used=13 > MarginRight=11 → false
		frame, _ := setup("  hello world")

		ok := wordCentre(frame, LeadParamNone, 1)

		assert.False(t, ok)
	})

	t.Run("UsedBelowMarginLeftReturnsFalse", func(t *testing.T) {
		// "ab": Used=2 < MarginLeft=3 → false
		frame, _ := setup("ab")

		ok := wordCentre(frame, LeadParamNone, 1)

		assert.False(t, ok)
	})

	t.Run("StartCharBelowMarginLeftReturnsFalse", func(t *testing.T) {
		// " hello": startChar=2 < MarginLeft=3 → false
		frame, _ := setup(" hello")

		ok := wordCentre(frame, LeadParamNone, 1)

		assert.False(t, ok)
	})
}

// ---- WordJustify --------------------------------------------------------

func TestWordJustify(t *testing.T) {
	setup := func(content ...string) (*Frame, []*text.Line) {
		frame, lines := contentLinesInFrame(content)
		frame.MarginLeft = 3
		frame.MarginRight = 20
		return frame, lines
	}

	t.Run("JustifiesWhenNextLineNonBlank", func(t *testing.T) {
		// "  hello world" Used=13 + non-blank FLink → add 7 spaces → Used=20
		frame, lines := setup("  hello world", "next line")

		ok := wordJustify(frame, LeadParamNone, 1)

		assert.True(t, ok)
		assert.Equal(t, 20, lines[0].Used)
	})

	t.Run("SkipsLastLineOfParagraph", func(t *testing.T) {
		// FLink (EOP) Used=0: skip justification, advance dot, return true
		frame, lines := setup("  hello world")
		before := getLineContent(lines[0])

		ok := wordJustify(frame, LeadParamNone, 1)

		assert.True(t, ok)
		assert.Equal(t, before, getLineContent(lines[0]))
	})

	t.Run("UsedAboveMarginRightReturnsFalse", func(t *testing.T) {
		// Used=22 > MarginRight=20 with non-blank FLink → false
		frame, _ := setup("  hello world foo bar!", "next line")

		ok := wordJustify(frame, LeadParamNone, 1)

		assert.False(t, ok)
	})

	t.Run("SingleWordNoChange", func(t *testing.T) {
		// 1 word → holes=0, fillRatio=0, no insertion; still advances dot
		frame, lines := setup("  hello", "next line")
		before := getLineContent(lines[0])

		ok := wordJustify(frame, LeadParamNone, 1)

		assert.True(t, ok)
		assert.Equal(t, before, getLineContent(lines[0]))
	})

	t.Run("TwoLinesWithCount2", func(t *testing.T) {
		// Process 2 lines; first line justified, second line is last of para (skipped)
		frame, lines := setup("  hello world", "  foo bar")

		ok := wordJustify(frame, LeadParamPInt, 2)

		assert.True(t, ok)
		assert.Equal(t, 20, lines[0].Used)
	})

	t.Run("WidensGapBeforeOneLetterLastWord", func(t *testing.T) {
		for _, test := range []struct{ line, want string }{
			{"  hello a", "  hello            a"},
			{"  hello world a", "  hello    world   a"},
			{"  a b", "  a                b"},
			{"  a", "  a"},
			{"a", "a"},
		} {
			frame, lines := setup(test.line, "next line")

			assert.True(t, wordJustify(frame, LeadParamNone, 1))
			assert.Equal(t, test.want, getLineContent(lines[0]))
		}
	})
}

// ---- WordSqueeze --------------------------------------------------------

func TestWordSqueeze(t *testing.T) {
	t.Run("CollapsesMultipleSpaces", func(t *testing.T) {
		// "hello   world" (3 spaces) → "hello world"
		frame, lines := contentLinesInFrame([]string{"hello   world"})

		ok := wordSqueeze(frame, LeadParamNone, 1)

		assert.True(t, ok)
		assert.Equal(t, "hello world", getLineContent(lines[0]))
	})

	t.Run("NoChangeWithSingleSpaces", func(t *testing.T) {
		frame, lines := contentLinesInFrame([]string{"hello world"})

		ok := wordSqueeze(frame, LeadParamNone, 1)

		assert.True(t, ok)
		assert.Equal(t, "hello world", getLineContent(lines[0]))
	})

	t.Run("PreservesLeadingSpaces", func(t *testing.T) {
		// "  hello   world" → "  hello world" (leading spaces preserved)
		frame, lines := contentLinesInFrame([]string{"  hello   world"})

		ok := wordSqueeze(frame, LeadParamNone, 1)

		assert.True(t, ok)
		assert.Equal(t, "  hello world", getLineContent(lines[0]))
	})

	t.Run("CollapsesTwoGaps", func(t *testing.T) {
		// "a   b   c" → "a b c"
		frame, lines := contentLinesInFrame([]string{"a   b   c"})

		ok := wordSqueeze(frame, LeadParamNone, 1)

		assert.True(t, ok)
		assert.Equal(t, "a b c", getLineContent(lines[0]))
	})
}

// ---- WordFill -----------------------------------------------------------

func TestWordFill(t *testing.T) {
	t.Run("SplitsLineThatExceedsMarginRight", func(t *testing.T) {
		// "hello world" Used=11 > MarginRight=10 → split at space → "hello" + "world"
		frame, lines := contentLinesInFrame([]string{"hello world"})
		frame.MarginRight = 10

		err := wordFill(frame, LeadParamNone, 1)

		assert.NoError(t, err)
		assert.Equal(t, "hello", getLineContent(lines[0]))
		assert.Equal(t, "world", getLineContent(lines[0].Next()))
	})

	t.Run("PullsWordFromNextLineWhenSpaceAvailable", func(t *testing.T) {
		// "hello" (5) + "hi" (2): spaceToAdd=4, word fits → "hello hi"; FLink deleted
		frame, lines := contentLinesInFrame([]string{"hello", "hi"})
		frame.MarginRight = 10

		err := wordFill(frame, LeadParamNone, 1)

		assert.NoError(t, err)
		assert.Equal(t, "hello hi", getLineContent(lines[0]))
	})

	t.Run("NoSplitNoPullWhenNextLineBlank", func(t *testing.T) {
		// "hello" (5 <= 10), FLink is blank → no change, returns true
		frame, lines := contentLinesInFrame([]string{"hello"})
		frame.MarginRight = 10

		err := wordFill(frame, LeadParamNone, 1)

		assert.NoError(t, err)
		assert.Equal(t, "hello", getLineContent(lines[0]))
	})

	t.Run("BlankLineReturnsFalse", func(t *testing.T) {
		frame, _ := contentLinesInFrame([]string{""})
		frame.MarginRight = 10

		err := wordFill(frame, LeadParamNone, 1)

		assert.Error(t, err)
	})

	t.Run("CannotSplitSingleLongWordReturnsFalse", func(t *testing.T) {
		// Single word longer than MarginRight with no space to split at
		frame, _ := contentLinesInFrame([]string{"helloworld"})
		frame.MarginRight = 5

		err := wordFill(frame, LeadParamNone, 1)

		assert.Error(t, err)
	})

	t.Run("PIndef_ProcessesUntilBlankLine", func(t *testing.T) {
		// With PIndef, processes both lines; "hello world" split gives count++
		frame, lines := contentLinesInFrame([]string{"hello world", "foo"})
		frame.MarginRight = 10

		err := wordFill(frame, LeadParamPIndef, 0)

		assert.NoError(t, err)
		assert.Equal(t, "hello", getLineContent(lines[0]))
	})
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

// ---- WordAdvanceWord ----------------------------------------------------

func TestWordAdvanceWord(t *testing.T) {
	// "hello world": h=1,e=2,l=3,l=4,o=5,' '=6,w=7,o=8,r=9,l=10,d=11

	t.Run("MarkerReturnsFalse", func(t *testing.T) {
		frame, lines := contentLinesInFrame([]string{"hello world"})
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 1

		err := wordAdvanceWord(frame, LeadParamMarker, 1)

		assert.Error(t, err)
	})

	t.Run("ForwardOneWord_NoneParam", func(t *testing.T) {
		// "hello world": dot at col 1 → col 7 (start of "world")
		frame, lines := contentLinesInFrame([]string{"hello world"})
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 1

		err := wordAdvanceWord(frame, LeadParamNone, 1)

		assert.NoError(t, err)
		assert.Equal(t, lines[0], frame.Dot.Line)
		assert.Equal(t, 7, frame.Dot.Col)
	})

	t.Run("ForwardTwoWords_PIntParam", func(t *testing.T) {
		// "hello world foo": dot at col 1, count=2 → col 13 (start of "foo")
		frame, lines := contentLinesInFrame([]string{"hello world foo"})
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 1

		err := wordAdvanceWord(frame, LeadParamPInt, 2)

		assert.NoError(t, err)
		assert.Equal(t, 13, frame.Dot.Col)
	})

	t.Run("PIndef_AdvancesToEOPLine", func(t *testing.T) {
		// PIndef: scans to blank line then advances to EOP
		frame, lines := contentLinesInFrame([]string{"hello world"})
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 1
		eop := lines[0].Next() // EOP line (Used=0)

		err := wordAdvanceWord(frame, LeadParamPIndef, 0)

		assert.NoError(t, err)
		assert.Equal(t, eop, frame.Dot.Line)
	})

	t.Run("NIndef_GoesToParagraphStart", func(t *testing.T) {
		// NIndef: from col 8, finds paragraph start at col 1
		frame, lines := contentLinesInFrame([]string{"hello world"})
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 8

		err := wordAdvanceWord(frame, LeadParamNIndef, 0)

		assert.NoError(t, err)
		assert.Equal(t, lines[0], frame.Dot.Line)
		assert.Equal(t, 1, frame.Dot.Col)
	})

	t.Run("BackwardOneWord_LandsAtPreviousWordStart", func(t *testing.T) {
		// "hello world", dot at col 8 (in "world"), NInt -1 → col 1 ("hello")
		frame, lines := contentLinesInFrame([]string{"hello world"})
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 8

		err := wordAdvanceWord(frame, LeadParamNInt, -1)

		assert.NoError(t, err)
		assert.Equal(t, 1, frame.Dot.Col)
	})

	t.Run("BackwardZeroCount_LandsAtCurrentWordStart", func(t *testing.T) {
		// PInt count=0 → backward mode with count=0 → start of current word
		frame, lines := contentLinesInFrame([]string{"hello world"})
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 8 // in "world"

		err := wordAdvanceWord(frame, LeadParamPInt, 0)

		assert.NoError(t, err)
		assert.Equal(t, 7, frame.Dot.Col) // start of "world"
	})

	t.Run("ForwardFails_WhenNoNextWord", func(t *testing.T) {
		// "hello" single word, FLink=EOP → no next word → false
		frame, lines := contentLinesInFrame([]string{"hello"})
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 1

		err := wordAdvanceWord(frame, LeadParamNone, 1)

		assert.Error(t, err)
	})

	t.Run("BackwardFails_AtFirstWordWithNoBLink", func(t *testing.T) {
		// "hello world", col 1, NInt -1: reaches col 0, BLink=nil → false
		frame, lines := contentLinesInFrame([]string{"hello world"})
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 1

		err := wordAdvanceWord(frame, LeadParamNInt, -1)

		assert.Error(t, err)
	})

	t.Run("ForwardAcrossLines", func(t *testing.T) {
		// "hello" on line0, "world" on line1; dot at col 1 → moves to line1 col 1
		frame, lines := contentLinesInFrame([]string{"hello", "world"})
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 1

		err := wordAdvanceWord(frame, LeadParamNone, 1)

		assert.NoError(t, err)
		assert.Equal(t, lines[1], frame.Dot.Line)
		assert.Equal(t, 1, frame.Dot.Col)
	})
}

func TestAdvanceWordCommand(t *testing.T) {
	// The frame is lines 1 to 8, with the null line after them.
	const before = "|  one two|three||  |  four|five six|"
	const nullLine = 9
	for _, space := range []string{" ", "\f", "\u00a0", "\u3000"} {
		for _, tc := range []struct {
			command   string
			dot, want markPlace
		}{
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
		} {
			t.Run(fmt.Sprintf("%q%s%v", space, tc.command, tc.dot), func(t *testing.T) {
				frame, ed, _ := commandFrame(t, strings.Split(strings.ReplaceAll(before, " ", space), "|")...)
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

func TestStartOfParagraphFailsInAFrameWithNone(t *testing.T) {
	frame, ed, _ := commandFrame(t, "", " ", "")
	putDot(frame, markPlace{2, 1})

	_, ok := runCommands(t, frame, ed, "<YA")

	assert.False(t, ok)
	assert.Equal(t, markPlace{2, 1}, placeOf(frame.Dot))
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

// ---- WordDeleteWord -----------------------------------------------------

func TestWordDeleteWord(t *testing.T) {

	t.Run("MarkerReturnsFalse", func(t *testing.T) {
		frame, lines := contentLinesInFrame([]string{"hello world"})
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 1

		err := wordDeleteWord(frame, frame, LeadParamMarker, 1)

		assert.Error(t, err)
	})

	t.Run("DeleteOneWordForward", func(t *testing.T) {
		// "hello world", dot at col 1, NoneCount=1 → deletes "hello " → "world"
		frame, lines := contentLinesInFrame([]string{"hello world"})
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 1

		err := wordDeleteWord(frame, frame, LeadParamNone, 1)

		assert.NoError(t, err)
		assert.Equal(t, "world", getLineContent(lines[0]))
	})

	t.Run("FailsWhenNoNextWord_DotRestored", func(t *testing.T) {
		// "hello" single word: second advance fails → dot restored → false
		frame, lines := contentLinesInFrame([]string{"hello"})
		frame.Dot.Line = lines[0]
		frame.Dot.Col = 3

		err := wordDeleteWord(frame, frame, LeadParamNone, 1)

		assert.Error(t, err)
		assert.Equal(t, 3, frame.Dot.Col) // dot restored
	})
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
