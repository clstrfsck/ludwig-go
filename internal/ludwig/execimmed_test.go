// Tests for the loops that read commands from the keyboard and, in batch mode,
// from standard input.

package ludwig

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/files"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// Keys to type. ctrlA does nothing but end a run of typing, and beep, and
// ctrlUnderscore undoes.
const (
	ctrlA          = "\x01"
	ctrlC          = "\x03"
	ctrlUnderscore = "\x1f"
)

// Characters that are text to type, though unicode.IsPrint says they are not
// printable.
const (
	noBreakSpace     = 0xA0
	softHyphen       = 0xAD
	ideographicSpace = 0x3000
)

// outOfKeys is what stops the editor once it has no more keys to read.
type outOfKeys struct{}

// typeKeys runs the editor on frame until it has read keys, each of which is
// typed only once the editor waits for it. A key is a string of characters, or
// the code of one key. A function among them is called when its turn comes.
func typeKeys(t *testing.T, frame *Frame, ed *Editor, ft *fakeTerminal, keys ...any) {
	t.Helper()
	terminal.NewIntroducer(CommandIntroducer)
	t.Cleanup(text.EndStep)
	ft.idle = func() {
		for len(ft.keys) == 0 {
			if len(keys) == 0 {
				panic(outOfKeys{})
			}
			switch key := keys[0].(type) {
			case string:
				ft.TypeString(key)
			case int:
				ft.Type(key)
			case func():
				key()
			}
			keys = keys[1:]
		}
	}
	defer func() {
		if r := recover(); r != nil {
			if _, ok := r.(outOfKeys); !ok {
				panic(r)
			}
		}
	}()
	ExecuteImmed(frame, ed)
}

// assertShown checks that the screen shows the text of frame, with the cursor
// at Dot.
func assertShown(t *testing.T, ft *fakeTerminal, frame *Frame) {
	t.Helper()
	assert.Same(t, frame, Screen.Frame)
	for i, line := range frameText(frame) {
		shown := []rune(line)
		shown = shown[min(frame.ScrOffset, len(shown)):]
		shown = shown[:min(ft.width, len(shown))]
		assert.Equal(t, strings.TrimRight(string(shown), " "), ft.Row(i+1), "row %d", i+1)
	}
	assert.Equal(t, [2]int{dotScreenCol(frame), frame.Dot.Line.ScrRowNr()}, [2]int{ft.x, ft.y}, "the cursor")
}

// waysToType says whether typing edits the line key by key, as it does to follow
// brackets, rather than once a run of it ends.
var waysToType = map[string]bool{"Echoed": false, "Live": true}

func TestTyping(t *testing.T) {
	wrap := func(f *Frame) { f.Options.Set(text.OptAutoWrap) }
	wrapIndented := func(f *Frame) {
		wrap(f)
		f.MarginLeft = 3
	}
	autoIndent := func(setUp func(*Frame)) func(*Frame) {
		return func(f *Frame) {
			setUp(f)
			f.Options.Set(text.OptAutoIndent)
		}
	}
	readOnly := func(f *Frame) { f.Options.Set(text.OptReadOnly) }
	for _, tc := range []struct {
		name        string
		mode        keyboardMode
		setUp       func(*Frame)
		at          markPlace
		keys        []any
		want        string
		dot, equals markPlace
		beeps       int
	}{
		{"Inserts", modeInsert, nil, markPlace{1, 2}, []any{"ab", ctrlA}, "oabne|two", markPlace{1, 4}, markPlace{1, 2}, 1},
		{"Overtypes", modeOvertype, nil, markPlace{1, 2}, []any{"ab", ctrlA}, "oab|two", markPlace{1, 4}, markPlace{1, 2}, 1},
		{"OnTheNullLine", modeInsert, nil, markPlace{3, 1}, []any{"ab", ctrlA}, "one|two|ab", markPlace{3, 3}, markPlace{3, 1}, 1},
		{"ACommandOnTheNullLine", modeInsert, nil, markPlace{3, 1}, []any{ctrlA}, "one|two", markPlace{3, 1}, markPlace{}, 1},
		{"ACommandLineOnTheNullLine", modeInsert, nil, markPlace{3, 1}, []any{`\a`}, "one|two", markPlace{3, 1}, markPlace{}, 1},
		{"Interrupted", modeInsert, nil, markPlace{1, 2}, []any{"ab", ctrlC, "c", ctrlA}, "ocne|two", markPlace{1, 3}, markPlace{1, 2}, 1},
		{"InterruptedOnTheNullLine", modeInsert, nil, markPlace{3, 1}, []any{ctrlC, "c", ctrlA}, "one|two|c", markPlace{3, 2}, markPlace{3, 1}, 1},
		{"UpToTheMargin", modeInsert, nil, markPlace{1, 7}, []any{"abcd", ctrlA}, "one   abcd|two", markPlace{1, 10}, markPlace{1, 7}, 2},
		{"PastTheMargin", modeInsert, nil, markPlace{1, 7}, []any{"abcd", "e", "f"}, "one   abcd|two", markPlace{1, 10}, markPlace{1, 7}, 3},
		{"AfterAMoveFromTheMargin", modeInsert, nil, markPlace{1, 7}, []any{"abcd", "e", `\2zl`, "f", ctrlA}, "one   afbcd|two", markPlace{1, 9}, markPlace{1, 8}, 3},
		{"UpToTheMarginAndWaits", modeInsert, nil, markPlace{1, 7}, []any{"abcd"}, "one   abcd|two", markPlace{1, 10}, markPlace{1, 7}, 1},
		{"OnTheMargin", modeInsert, nil, markPlace{1, 10}, []any{"ab"}, "one      a|two", markPlace{1, 10}, markPlace{1, 10}, 2},
		{"PastTheMarginForLong", modeInsert, nil, markPlace{1, 7}, []any{"abcd", "e", "f", "g", "h"}, "one   abcd|two", markPlace{1, 10}, markPlace{1, 7}, 5},
		{"PastTheMarginAfterAnInterrupt", modeInsert, nil, markPlace{1, 7}, []any{"abcd", ctrlC, "e"}, "one   abcd|two", markPlace{1, 10}, markPlace{1, 7}, 2},
		{"PastTheMarginAfterACommandThatFails", modeInsert, nil, markPlace{1, 7}, []any{"abcd", ctrlA, "e"}, "one   abcd|two", markPlace{1, 10}, markPlace{1, 7}, 3},
		{"BeyondTheMargin", modeInsert, nil, markPlace{1, 12}, []any{"abc", ctrlA}, "one        abc|two", markPlace{1, 15}, markPlace{1, 12}, 1},
		{"BeyondTheLongestLine", modeInsert, nil, markPlace{1, text.MaxStrLenP}, []any{"A"}, "one|two", markPlace{1, text.MaxStrLenP}, markPlace{}, 1},
		{"InAReadOnlyFrame", modeInsert, readOnly, markPlace{1, 2}, []any{"a"}, "one|two", markPlace{1, 2}, markPlace{}, 1},
		{"InterruptedInAReadOnlyFrame", modeInsert, readOnly, markPlace{1, 2}, []any{ctrlC}, "one|two", markPlace{1, 2}, markPlace{}, 0},

		{"WrapsAWord", modeInsert, wrap, markPlace{2, 4}, []any{" threes", "x", ctrlA}, "one|two|threesx", markPlace{3, 8}, markPlace{3, 7}, 1},
		{"WrapsAtASpace", modeInsert, wrap, markPlace{2, 4}, []any{" threes", " ", "x", ctrlA}, "one|two threes|x", markPlace{3, 2}, markPlace{3, 1}, 1},
		{"WrapsAfterASpace", modeInsert, wrap, markPlace{2, 4}, []any{" three ", "x", ctrlA}, "one|two three|x", markPlace{3, 2}, markPlace{3, 1}, 1},
		{"WrapsAWordAsLongAsTheLine", modeInsert, wrap, markPlace{3, 1}, []any{"abcdefghij", "k", ctrlA}, "one|two|abcdefghij|k", markPlace{4, 2}, markPlace{4, 1}, 1},
		{"WrapsAtTheLastOfSeveralSpaces", modeInsert, wrap, markPlace{2, 4}, []any{"   abc", "d", "e", ctrlA}, "one|two|abcde", markPlace{3, 6}, markPlace{3, 5}, 1},
		{"WrapsAfterAnIndentedWord", modeInsert, wrap, markPlace{3, 1}, []any{"   abcdefg", "h", ctrlA}, "one|two|   abcdefg|h", markPlace{4, 2}, markPlace{4, 1}, 1},
		{"WrapsAfterAWordOfOneLetter", modeInsert, wrap, markPlace{3, 1}, []any{"a longword", "s", ctrlA}, "one|two|a|longwords", markPlace{4, 10}, markPlace{4, 9}, 1},
		{"WrapsAfterAnIndentedWordOfOneLetter", modeInsert, wrap, markPlace{3, 1}, []any{" a longwor", "d", ctrlA}, "one|two| a|longword", markPlace{4, 9}, markPlace{4, 8}, 1},
		{"WrapsAfterAWordOfOneLetterAtAnIndentedMargin", modeInsert, wrapIndented, markPlace{3, 3}, []any{"a longwo", "r", ctrlA}, "one|two|  a|  longwor", markPlace{4, 10}, markPlace{4, 9}, 1},
		{"WrapsAfterAWordBeforeTheLeftMargin", modeInsert, wrapIndented, markPlace{3, 1}, []any{"a  longwor", "d", ctrlA}, "one|two|a|  longword", markPlace{4, 11}, markPlace{4, 10}, 1},
		{"WrapsAWordThatStartsAtTheLeftMargin", modeInsert, wrapIndented, markPlace{3, 1}, []any{"a longword", "s", ctrlA}, "one|two|a longword|  s", markPlace{4, 4}, markPlace{4, 3}, 1},
		{"WrapsAfterOnlySpaces", modeInsert, wrap, markPlace{3, 1}, []any{"          ", "x", ctrlA}, "one|two||x", markPlace{4, 2}, markPlace{4, 1}, 1},
		{"WrapsAfterAWordOfOneLetterWithAutoIndent", modeInsert, autoIndent(wrap), markPlace{3, 1}, []any{" a longwor", "d", ctrlA}, "one|two| a| longword", markPlace{4, 10}, markPlace{4, 9}, 1},
		{"WrapsAWordThatAutoIndentWouldNotMove", modeInsert, autoIndent(wrapIndented), markPlace{3, 1}, []any{"a  longwor", "d", ctrlA}, "one|two|a  longwor|   d", markPlace{4, 5}, markPlace{4, 4}, 1},
		{"WrapsAfterAWordOfOneLetterInOvertype", modeOvertype, wrap, markPlace{3, 1}, []any{"a longword", "s", ctrlA}, "one|two|a|longwords", markPlace{4, 10}, markPlace{4, 9}, 1},
		{"WrapsAWordBeforeANoBreakSpace", modeInsert, wrap, markPlace{2, 4}, []any{" threes", noBreakSpace, "xyz", ctrlA}, "one|two|threes\u00a0xyz", markPlace{3, 11}, markPlace{3, 7}, 1},
		{"WrapsAWordBeforeANoBreakSpaceInOvertype", modeOvertype, wrap, markPlace{2, 4}, []any{" threes", noBreakSpace, "x", ctrlA}, "one|two|threes\u00a0x", markPlace{3, 9}, markPlace{3, 7}, 1},
		{"WrapsAWordWithANoBreakSpaceInIt", modeInsert, wrap, markPlace{2, 4}, []any{" ab", noBreakSpace, "cde", "f", ctrlA}, "one|two|ab\u00a0cdef", markPlace{3, 8}, markPlace{3, 7}, 1},
		{"WrapsAtASpaceAfterANoBreakSpace", modeInsert, wrap, markPlace{2, 4}, []any{" three", noBreakSpace, " ", "x", ctrlA}, "one|two three\u00a0|x", markPlace{3, 2}, markPlace{3, 1}, 1},
		{"WrapsANoBreakSpaceAfterASpace", modeInsert, wrap, markPlace{2, 4}, []any{" three ", noBreakSpace, "x", ctrlA}, "one|two three|\u00a0x", markPlace{3, 3}, markPlace{3, 1}, 1},
		{"WrapsAfterANoBreakSpaceThatStartsTheLine", modeInsert, wrap, markPlace{3, 1}, []any{noBreakSpace, "a longwor", "d", ctrlA}, "one|two|\u00a0a|longword", markPlace{4, 9}, markPlace{4, 8}, 1},
		{"WrapsAWordAfterOnlyANoBreakSpace", modeInsert, wrap, markPlace{3, 1}, []any{noBreakSpace, " abcdefgh", "i", ctrlA}, "one|two|\u00a0 abcdefgh|i", markPlace{4, 2}, markPlace{4, 1}, 1},
		{"WrapsANoBreakSpaceWithNowhereToSplit", modeInsert, wrap, markPlace{3, 1}, []any{"abcdefghij", noBreakSpace, "k", ctrlA}, "one|two|abcdefghij|\u00a0k", markPlace{4, 3}, markPlace{4, 1}, 1},
		{"WrapsANoBreakSpaceAfterOnlyBlanks", modeInsert, wrap, markPlace{3, 1}, []any{"         ", noBreakSpace, noBreakSpace, ctrlA}, "one|two|         \u00a0|\u00a0", markPlace{4, 2}, markPlace{4, 1}, 1},
		{"AWideSpace", modeInsert, nil, markPlace{1, 2}, []any{ideographicSpace, ctrlA}, "o\u3000ne|two", markPlace{1, 3}, markPlace{1, 2}, 1},
		{"OvertypesWithAWideSpace", modeOvertype, nil, markPlace{1, 2}, []any{ideographicSpace, ctrlA}, "o\u3000e|two", markPlace{1, 3}, markPlace{1, 2}, 1},
		{"WrapsAWordBeforeAWideSpace", modeInsert, wrap, markPlace{2, 4}, []any{" threes", ideographicSpace, ctrlA}, "one|two|threes\u3000", markPlace{3, 8}, markPlace{3, 7}, 1},
		{"AWideSpacePastTheMargin", modeInsert, nil, markPlace{1, 7}, []any{"abcd", "e", ideographicSpace}, "one   abcd|two", markPlace{1, 10}, markPlace{1, 7}, 3},
		{"ANoBreakSpacePastTheMargin", modeInsert, nil, markPlace{1, 7}, []any{"abcd", noBreakSpace}, "one   abcd|two", markPlace{1, 10}, markPlace{1, 7}, 2},
		{"ANoBreakSpacePastTheMarginForLong", modeInsert, nil, markPlace{1, 7}, []any{"abcd", "e", noBreakSpace, "f", noBreakSpace}, "one   abcd|two", markPlace{1, 10}, markPlace{1, 7}, 5},
		{"ANoBreakSpaceOnTheMargin", modeInsert, nil, markPlace{1, 10}, []any{noBreakSpace, "b"}, "one      \u00a0|two", markPlace{1, 10}, markPlace{1, 10}, 2},
		{"ASoftHyphenPastTheMargin", modeInsert, nil, markPlace{1, 7}, []any{"abcd", "e", softHyphen}, "one   abcd|two", markPlace{1, 10}, markPlace{1, 7}, 3},
		{"ANoBreakSpaceOnTheNullLine", modeInsert, nil, markPlace{3, 1}, []any{noBreakSpace, ctrlA}, "one|two|\u00a0", markPlace{3, 2}, markPlace{3, 1}, 1},
		{"DoesNotWrapForACommandLine", modeInsert, wrap, markPlace{2, 4}, []any{" threes", `\zc`, ctrlA}, "one|two threes", markPlace{3, 1}, markPlace{2, 11}, 1},
		{"DoesNotWrapForACommand", modeInsert, wrap, markPlace{2, 4}, []any{" threes", ctrlA}, "one|two threes", markPlace{2, 11}, markPlace{2, 4}, 1},
		{"InterruptedAfterAWrap", modeInsert, wrap, markPlace{2, 4}, []any{" threes", "x", ctrlC, "y", ctrlA}, "one|two|threesy", markPlace{3, 8}, markPlace{3, 7}, 1},
		{"InterruptedAtTheMargin", modeInsert, wrap, markPlace{2, 4}, []any{" threes", ctrlC}, "one|two threes", markPlace{2, 11}, markPlace{2, 4}, 0},

		{"IsUndoneApartFromACommand", modeInsert, nil, markPlace{1, 1}, []any{"ab", `\d`, ctrlUnderscore}, "abone|two", markPlace{1, 3}, markPlace{}, 0},
		{"IsUndoneAsOne", modeInsert, nil, markPlace{1, 1}, []any{"ab", ctrlUnderscore}, "one|two", markPlace{1, 1}, markPlace{1, 1}, 0},
		{"IsUndoneApartFromAnEarlierWrap", modeInsert, wrap, markPlace{2, 4}, []any{" threes", "x", ctrlA, "y", ctrlUnderscore}, "one|two|threesx", markPlace{3, 8}, markPlace{3, 8}, 1},
		{"IsUndoneWithItsWrap", modeInsert, wrap, markPlace{2, 4}, []any{" threes", "x", ctrlUnderscore}, "one|two", markPlace{2, 4}, markPlace{3, 1}, 0},
		{"IsUndoneWithBothItsWraps", modeInsert, wrap, markPlace{2, 4}, []any{" threes", "x four", "s", ctrlUnderscore}, "one|two", markPlace{2, 4}, markPlace{3, 1}, 0},
		{"IsUndoneApartFromWhatIsTypedAfterAnInterrupt", modeInsert, wrap, markPlace{2, 4}, []any{" threes", "x", ctrlC, "y", ctrlUnderscore}, "one|two|threes", markPlace{3, 7}, markPlace{3, 7}, 0},
	} {
		for how, live := range waysToType {
			t.Run(tc.name+how, func(t *testing.T) {
				frame, ed, ft := commandFrame(t, "one", "two")
				editMode = tc.mode
				frame.MarginLeft, frame.MarginRight = 1, 10
				if live {
					frame.Options.Set(text.OptBracketMatch)
				}
				if tc.setUp != nil {
					tc.setUp(frame)
				}
				frame.ClearHistory()
				putDot(frame, tc.at)

				typeKeys(t, frame, ed, ft, tc.keys...)

				assert.Equal(t, tc.want, strings.Join(frameText(frame), "|"))
				assert.Equal(t, tc.dot, placeOf(frame.Dot), "Dot")
				assert.Equal(t, tc.equals, placeOf(frame.Marks[text.MarkEquals]), "Equals")
				assert.Equal(t, tc.want != "one|two", frame.TextModified)
				assert.Equal(t, tc.beeps, ft.beeps, "beeps")
				require.NoError(t, frame.Check())
				if tc.at[1] < text.MaxStrLen && !frame.Options.Has(text.OptReadOnly) {
					assertShown(t, ft, frame)
				}
			})
		}
	}
}

// TestWrappingAWordBeforeASoftHyphen is apart from TestTyping because a soft
// hyphen is drawn as a stand-in, so the screen does not show the text as it is.
func TestWrappingAWordBeforeASoftHyphen(t *testing.T) {
	for how, live := range waysToType {
		t.Run(how, func(t *testing.T) {
			frame, ed, ft := commandFrame(t, "two")
			frame.MarginRight = 10
			frame.Options.Set(text.OptAutoWrap)
			if live {
				frame.Options.Set(text.OptBracketMatch)
			}
			putDot(frame, markPlace{1, 4})

			typeKeys(t, frame, ed, ft, " threes", softHyphen, "x", ctrlA)

			assert.Equal(t, []string{"two", "threes\u00adx"}, frameText(frame))
			assert.Equal(t, markPlace{2, 9}, placeOf(frame.Dot), "Dot")
			assert.Equal(t, [2]int{9, 2}, [2]int{ft.x, ft.y}, "the cursor")
		})
	}
}

// TestWrappingALineOfText types past the right margin of a line that has text
// after Dot, or tabs, each written as ^.
func TestWrappingALineOfText(t *testing.T) {
	for _, tc := range []struct {
		name        string
		mode        keyboardMode
		autoIndent  bool
		line        string
		col         int
		keys        []any
		want        string
		dot, equals markPlace
	}{
		{"BeforeAWord", modeInsert, false, "one three four", 10, []any{"s", "x", ctrlA}, "one|threesx four", markPlace{2, 8}, markPlace{2, 7}},
		{"InAWord", modeInsert, false, "one threefour", 10, []any{"s", "x", ctrlA}, "one|threesxfour", markPlace{2, 8}, markPlace{2, 7}},
		{"AtASpaceInAWord", modeInsert, false, "one threefour", 10, []any{"s", " ", "x", ctrlA}, "one threes|xfour", markPlace{2, 2}, markPlace{2, 1}},
		{"WithNowhereToSplit", modeInsert, false, "abcdefghijkl", 10, []any{"x", "y", ctrlA}, "abcdefghix|yjkl", markPlace{2, 2}, markPlace{2, 1}},
		{"WithAutoIndent", modeInsert, true, "  a bcdef gh", 10, []any{"x", "y", ctrlA}, "  a|  bcdefxy gh", markPlace{2, 10}, markPlace{2, 9}},
		{"AtASpaceWithAutoIndentBeforeBlanks", modeInsert, true, "            four", 10, []any{" ", "x", ctrlA}, "|             x   four", markPlace{2, 15}, markPlace{2, 14}},
		{"OvertypingAWord", modeOvertype, false, "one threefour", 10, []any{"s", "x", ctrlA}, "one|threesxur", markPlace{2, 8}, markPlace{2, 7}},
		{"AtATab", modeInsert, false, "a^b", 10, []any{"c", "d", ctrlA}, "a|bcd", markPlace{2, 4}, markPlace{2, 3}},
		{"AfterATab", modeInsert, false, "^b", 10, []any{"c", "d", ctrlA}, "        bc|d", markPlace{2, 2}, markPlace{2, 1}},
		{"BeforeATab", modeInsert, false, "one three^four", 10, []any{"s", "x", ctrlA}, "one|threesx four", markPlace{2, 8}, markPlace{2, 7}},
		{"InATab", modeInsert, false, "one three^four", 10, []any{"s", " ", "x", ctrlA}, "one threes|x       four", markPlace{2, 2}, markPlace{2, 1}},
	} {
		for how, live := range waysToType {
			t.Run(tc.name+how, func(t *testing.T) {
				frame, ed, ft := commandFrame(t, "")
				insertWithTabs(t, frame.Dot, tc.line)
				before := frameText(frame)
				editMode = tc.mode
				frame.MarginLeft, frame.MarginRight = 1, 10
				frame.Options.Set(text.OptAutoWrap)
				if tc.autoIndent {
					frame.Options.Set(text.OptAutoIndent)
				}
				if live {
					frame.Options.Set(text.OptBracketMatch)
				}
				frame.ClearHistory()
				putDot(frame, markPlace{1, tc.col})

				typeKeys(t, frame, ed, ft, tc.keys...)

				assert.Equal(t, tc.want, strings.Join(frameText(frame), "|"))
				assert.Equal(t, tc.dot, placeOf(frame.Dot), "Dot")
				assert.Equal(t, tc.equals, placeOf(frame.Marks[text.MarkEquals]), "Equals")
				require.NoError(t, frame.Check())
				assertShown(t, ft, frame)

				typeKeys(t, frame, ed, ft, ctrlUnderscore)

				assert.Equal(t, before, frameText(frame), "undone")
				assert.Equal(t, markPlace{1, tc.col}, placeOf(frame.Dot), "Dot, undone")
			})
		}
	}
}

func TestWrappingFitsTabsAtOnce(t *testing.T) {
	frame, ed, ft := commandFrame(t, "")
	insertWithTabs(t, frame.Dot, "one three^four")
	frame.MarginRight = 10
	frame.Options.Set(text.OptAutoWrap)
	putDot(frame, markPlace{1, 10})

	typeKeys(t, frame, ed, ft, "s", " ")

	assert.Equal(t, "        four", ft.Row(2))
}

// TestTypingAtTheEdgeOfTheScreen types up to the last column, and past it, and
// looks while the editor waits for more.
func TestTypingAtTheEdgeOfTheScreen(t *testing.T) {
	for _, tc := range []struct {
		name string
		live bool
		col  int
		keys []any
		want string
	}{
		{"Echoed", false, 79, []any{"ab"}, "ab"},
		{"EchoedOn", false, 79, []any{"abc", ctrlA}, "abc"},
		{"Live", true, 79, []any{"a", "b"}, "ab"},
		{"LiveOn", true, 79, []any{"abc"}, "abc"},
		{"LiveAwayFromIt", true, 40, []any{"abc"}, "abc"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, ft := commandFrame(t, "one", "two")
			frame.MarginRight = 10
			if tc.live {
				frame.Options.Set(text.OptBracketMatch)
			}
			putDot(frame, markPlace{1, tc.col})

			typeKeys(t, frame, ed, ft, tc.keys...)

			assert.Equal(t, []string{"one" + strings.Repeat(" ", tc.col-4) + tc.want, "two"}, frameText(frame))
			assertShown(t, ft, frame)
		})
	}
}

func TestTypingInTheLongestLine(t *testing.T) {
	for how, live := range waysToType {
		for _, tc := range []struct {
			name  string
			used  int
			col   int
			keys  string
			typed int
			beeps int
		}{
			{"UpToTheEnd", text.MaxStrLen - 2, text.MaxStrLen - 1, "abA", 2, 1},
			{"WithRoomForOnlySome", text.MaxStrLen - 1, 2, "ab", 0, 1},
			{"WithNoRoom", text.MaxStrLen, 2, "a", 0, 1},
		} {
			t.Run(tc.name+how, func(t *testing.T) {
				line := strings.Repeat("x", tc.used)
				frame, ed, ft := commandFrame(t, line)
				if live {
					frame.Options.Set(text.OptBracketMatch)
				}
				putDot(frame, markPlace{1, tc.col})

				typeKeys(t, frame, ed, ft, tc.keys, ctrlA)

				assert.Equal(t, line+tc.keys[:tc.typed], frameText(frame)[0])
				assert.Equal(t, tc.col+tc.typed, frame.Dot.Col)
				assert.Equal(t, tc.beeps+1, ft.beeps)
				assertShown(t, ft, frame)
			})
		}
	}
}

// TestWrappingTheLongestLine wraps a line with no room for the blanks that
// auto-indent puts before the text that moves.
func TestWrappingTheLongestLine(t *testing.T) {
	line := strings.Repeat(" ", 12) + strings.Repeat("x", text.MaxStrLen-12)
	for how, live := range waysToType {
		for name, key := range map[string]string{"ForASpace": " ", "ForAWord": "a"} {
			t.Run(name+how, func(t *testing.T) {
				frame, ed, ft := commandFrame(t, line)
				editMode = modeOvertype
				frame.MarginRight = 10
				frame.Options.Set(text.OptAutoWrap)
				frame.Options.Set(text.OptAutoIndent)
				if live {
					frame.Options.Set(text.OptBracketMatch)
				}
				putDot(frame, markPlace{1, 10})

				typeKeys(t, frame, ed, ft, " ", key, "b", "c")

				assert.Equal(t, []string{line}, frameText(frame))
				assert.Equal(t, markPlace{1, 11}, placeOf(frame.Dot), "Dot")
				assert.Equal(t, markPlace{1, 10}, placeOf(frame.Marks[text.MarkEquals]), "Equals")
				assert.Equal(t, 3, ft.beeps)
				require.NoError(t, frame.Check())
				assertShown(t, ft, frame)
			})
		}
	}
}

func TestTypingBeforeATabNarrowsIt(t *testing.T) {
	frame, ed, ft := commandFrame(t, "")
	insertWithTabs(t, frame.Dot, "ab^c")
	putDot(frame, markPlace{1, 1})

	typeKeys(t, frame, ed, ft, "x")

	assert.Equal(t, "xab     c", ft.Row(1))
	assert.Equal(t, [2]int{2, 1}, [2]int{ft.x, ft.y}, "the cursor")
}

func TestTypingABracketShowsItsMatch(t *testing.T) {
	frame, ed, ft := commandFrame(t, "(a")
	withoutTheme(t)
	frame.Options.Set(text.OptBracketMatch)
	putDot(frame, markPlace{1, 3})

	typeKeys(t, frame, ed, ft, ")")

	assert.Contains(t, markedText(ft, frame), [2]int{1, 1})
}

func TestTypingInAReadOnlyFrameSaysSo(t *testing.T) {
	for _, key := range []int{'a', noBreakSpace, softHyphen} {
		t.Run(fmt.Sprintf("%q", rune(key)), func(t *testing.T) {
			frame, ed, ft := commandFrame(t, "one")
			frame.Options.Set(text.OptReadOnly)

			typeKeys(t, frame, ed, ft, key)

			assert.Equal(t, readOnlyError(frame).Error(), string(ft.Shown()))
		})
	}
}

func TestAnInterruptDrawsTheScreenAgain(t *testing.T) {
	frame, ed, ft := commandFrame(t, "one", "two")

	typeKeys(t, frame, ed, ft, ft.ClearScreen, ctrlC)

	assertShown(t, ft, frame)
}

func TestAnInterruptWithDotOffTheScreenCentresIt(t *testing.T) {
	frame, ed, ft := commandFrame(t, strings.Split(strings.Repeat("x\n", 99)+"last", "\n")...)

	typeKeys(t, frame, ed, ft, func() { putDot(frame, markPlace{30, 1}) }, ctrlC)

	assert.Equal(t, ft.height/2, frame.Dot.Line.ScrRowNr(), "Dot is in the middle of the screen")
}

// interruptedTerminal is interrupted, as by a signal, as the turn-th key is read.
type interruptedTerminal struct {
	*fakeTerminal
	turn int
}

func (t *interruptedTerminal) ReadKey() int {
	key := t.fakeTerminal.ReadKey()
	t.turn--
	if t.turn == 0 {
		terminal.Interrupt()
	}
	return key
}

// TestAnInterruptAsACommandIsRead interrupts the editor each time it reads a
// command's key, as it looks at the key and puts it back before running it.
func TestAnInterruptAsACommandIsRead(t *testing.T) {
	const reads = 3
	for how, live := range waysToType {
		for turn := 1; turn <= reads; turn++ {
			t.Run(fmt.Sprint(how, turn), func(t *testing.T) {
				frame, ed, ft := commandFrame(t, "one", "two")
				if live {
					frame.Options.Set(text.OptBracketMatch)
				}
				terminal.Use(&interruptedTerminal{ft, turn})

				typeKeys(t, frame, ed, ft, "\x0b")

				assert.Equal(t, []string{"one", "two"}, frameText(frame))
				assert.Zero(t, ft.beeps)
				assertShown(t, ft, frame)
			})
		}
	}
}

func TestKeysInTheEditor(t *testing.T) {
	const before = "one two|three|four"
	commandMode := func(*Frame) { editMode = modeCommand }
	for _, tc := range []struct {
		name  string
		setUp func(*Frame)
		keys  []any
		want  string
		dot   markPlace
		mode  keyboardMode
		beeps int
	}{
		{"ACommand", nil, []any{`\a`}, before, markPlace{2, 1}, modeInsert, 0},
		{"ACommandThatFails", nil, []any{`\9a`, `\a`}, before, markPlace{2, 1}, modeInsert, 1},
		{"ACommandThatDoesNotCompile", nil, []any{`\$`, `\a`}, before, markPlace{2, 1}, modeInsert, 1},
		{"AnAbortedCommand", nil, []any{`\(xa)`, `\a`}, before, markPlace{2, 1}, modeInsert, 1},
		{"AnInterruptedCommand", nil, []any{`\`, ctrlC, `\a`}, before, markPlace{2, 1}, modeInsert, 0},
		{"AKeyWithACommand", nil, []any{"\x0b"}, "three|four", markPlace{1, 1}, modeInsert, 0},
		{"IntoCommandMode", nil, []any{`\-\`, "a"}, before, markPlace{2, 1}, modeCommand, 0},
		{"OutOfCommandMode", commandMode, []any{"a", `\`, "x", ctrlA}, "one two|xthree|four", markPlace{2, 2}, modeInsert, 1},
		{"AnInterruptInCommandMode", commandMode, []any{ctrlC, "a"}, before, markPlace{2, 1}, modeCommand, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, ft := commandFrame(t, strings.Split(before, "|")...)
			previousMode = modeInsert
			if tc.setUp != nil {
				tc.setUp(frame)
			}

			typeKeys(t, frame, ed, ft, tc.keys...)

			assert.Equal(t, tc.want, strings.Join(frameText(frame), "|"))
			assert.Equal(t, tc.dot, placeOf(frame.Dot))
			assert.Equal(t, tc.mode, editMode)
			assert.Equal(t, tc.beeps, ft.beeps, "beeps")
			assertShown(t, ft, frame)
		})
	}
}

// TestWindowKeys presses what only a window, or a terminal's mouse and paste
// reports, send, in both insert and command mode.
func TestWindowKeys(t *testing.T) {
	for _, mode := range []keyboardMode{modeInsert, modeCommand} {
		setUp := func(t *testing.T, line string) (*Frame, *Editor, *fakeTerminal) {
			frame, ed, ft := selectionFrameOf(t, markPlace{2, 1}, markPlace{4, 1}, line)
			require.True(t, Screen.hasSelection(frame))
			frame.TextModified = false
			editMode, previousMode = mode, modeInsert
			closeFilesAfter(t, ed.Files())
			return frame, ed, ft
		}
		name := map[keyboardMode]string{modeInsert: "InInsertMode", modeCommand: "InCommandMode"}[mode]

		t.Run("PasteReplacesTheSelection"+name, func(t *testing.T) {
			frame, ed, ft := setUp(t, "abcdef")
			ft.Paste("K\nk")

			typeKeys(t, frame, ed, ft)

			assert.Equal(t, []string{"aK", "kdef"}, frameText(frame))
			assertShown(t, ft, frame)
		})

		t.Run("CutTakesTheSelection"+name, func(t *testing.T) {
			frame, ed, ft := setUp(t, "abcdef")

			typeKeys(t, frame, ed, ft, terminal.CutKey)

			assert.Equal(t, []string{"adef"}, frameText(frame))
			assert.Equal(t, []string{"bc"}, ft.clipboard)
		})

		t.Run("OpenShowsTheFile"+name, func(t *testing.T) {
			frame, ed, ft := setUp(t, "abcdef")
			path := filepath.Join(t.TempDir(), "new.txt")
			writeFile(t, path, "text\n")
			ft.filesToOpen = []string{path}

			typeKeys(t, frame, ed, ft, terminal.OpenKey)

			assert.Nil(t, Screen.selectionFrame)
			require.NotSame(t, frame, Screen.Frame)
			assert.Equal(t, []string{"text"}, frameText(Screen.Frame))
		})

		t.Run("CloseAsksAboutEdits"+name, func(t *testing.T) {
			frame, ed, ft := setUp(t, "abcdef")
			frame.ModifiedAtDot()

			typeKeys(t, frame, ed, ft, terminal.CloseKey,
				func() { assert.Contains(t, ft.Messages(), "has no output file") }, "c")

			assert.Nil(t, Screen.selectionFrame)
			assert.True(t, frame.TextModified)
			assert.Same(t, frame, Screen.Frame)
		})
	}
}

func TestTypingHidesMatchesAndTheSelection(t *testing.T) {
	const hidden = true
	for _, tc := range []struct {
		name string
		keys []any
		want bool
		row  string
	}{
		{"Typing", []any{"x"}, hidden, "abxcabc"},
		{"TypingANoBreakSpace", []any{noBreakSpace}, hidden, "ab\u00a0cabc"},
		{"TheTabKey", []any{"\t"}, hidden, "ab      cabc"},
		{"AnInterrupt", []any{ctrlC}, !hidden, "abcabc"},
	} {
		t.Run("Matches"+tc.name, func(t *testing.T) {
			frame, ed, ft := searchCommandFrame(t, "abcabc")
			frame, ok := runCommands(t, frame, ed, "G'b'")
			require.True(t, ok)
			require.NotNil(t, Screen.searchFrame)
			frame.Options.Set(text.OptTabKeyInserts)
			frame.TabStops = regularTabStops(8)

			typeKeys(t, frame, ed, ft, tc.keys...)

			assert.Equal(t, tc.row, ft.Row(1))
			assert.Equal(t, tc.want, Screen.searchFrame == nil)
			if tc.want {
				assert.Empty(t, markedText(ft, frame))
			}
		})
		t.Run("Selection"+tc.name, func(t *testing.T) {
			frame, ed, ft := selectionFrameOf(t, markPlace{2, 1}, markPlace{4, 1}, "abcdef")
			frame.Options.Set(text.OptTabKeyInserts)
			frame.TabStops = regularTabStops(8)

			typeKeys(t, frame, ed, ft, tc.keys...)

			assert.Equal(t, tc.want, Screen.selectionFrame == nil)
		})
	}
}

func TestAKeyOfAListing(t *testing.T) {
	for _, mode := range []keyboardMode{modeInsert, modeCommand} {
		frame, ed, dir, ft := directoryTest(t)
		listing, ok := runCommands(t, frame, ed, "FD'"+dir+"'")
		require.True(t, ok)
		listing.Options.Set(text.OptSearchMatches)
		listing, ok = runCommands(t, listing, ed, "G'txt'")
		require.True(t, ok)
		Screen.Fixup(listing)
		drag(listing, 24, 2, [2]int{26, 2})
		require.NotNil(t, Screen.searchFrame)
		require.NotNil(t, Screen.selectionFrame)
		editMode = mode

		typeKeys(t, listing, ed, ft, ".", func() {
			assert.Nil(t, Screen.searchFrame)
			assert.Nil(t, Screen.selectionFrame)
			_, names := listed(t, listing)
			assert.Contains(t, names, ".hidden")
			goTo(t, listing, "a.txt")
		}, "\r")

		assert.Equal(t, []string{"x"}, frameText(Screen.Frame))
	}
}

// TestAListingIsReadAgainWhenShown removes files while the listing is shown,
// which leaves it alone, and while another frame is.
func TestAListingIsReadAgainWhenShown(t *testing.T) {
	frame, ed, dir, ft := directoryTest(t)
	listing, ok := runCommands(t, frame, ed, "FD'"+dir+"'")
	require.True(t, ok)
	remove := func(name string) func() {
		return func() { require.NoError(t, os.Remove(filepath.Join(dir, name))) }
	}
	var before []string

	typeKeys(t, listing, ed, ft, remove("a.txt"), ctrlA, func() { _, before = listed(t, listing) },
		`\er`, remove("b.txt"), `\ed`+DirectoryFrameName+"\r")

	assert.Equal(t, []string{"..", "sub", "a.txt", "b.txt"}, before)
	_, after := listed(t, Screen.Frame)
	assert.Equal(t, []string{"..", "sub"}, after)
}

func TestWarningsAreGivenBetweenCommands(t *testing.T) {
	setUp := func(t *testing.T) (frame *Frame, ed *Editor, ft *fakeTerminal, want []string, shown *[]string) {
		frame, ed, ft = commandFrame(t)
		closeFilesAfter(t, ed.Files())
		path := filepath.Join(t.TempDir(), "f.txt")
		writeFile(t, path, "one\n")
		require.True(t, ed.Files().command(frame, CmdFileInput, LeadParamNone, 0, nil, literalTpar(path), true))
		frame.inputFile.FirstSplitLine = 1
		frame.tooLargeToHighlight = true
		return frame, ed, ft, []string{files.SplitMessage(frame.inputFile), string(MsgTooLargeToHighlight)}, shownMessages(t)
	}

	t.Run("InScreenMode", func(t *testing.T) {
		frame, ed, ft, want, shown := setUp(t)
		frame.SpaceLimit = 1

		typeKeys(t, frame, ed, ft, func() { assert.Equal(t, want, *shown) }, `\i/x/`, ctrlA)

		assert.Equal(t, append(want, string(MsgTooLargeToUndo)), *shown)
	})

	t.Run("InBatchMode", func(t *testing.T) {
		frame, ed, _, want, shown := setUp(t)

		batchSession(t, frame, ed, "i/x/\n")

		assert.Subset(t, *shown, want)
	})
}

// batchSession runs commands on frame in batch mode, and returns what the
// session writes to standard output.
func batchSession(t *testing.T, frame *Frame, ed *Editor, commands string) string {
	t.Helper()
	keepWindupState(t)
	t.Cleanup(text.EndStep)
	batchInput(t, commands)
	LudwigAborted, vduFreeFlag = true, true
	return output(t, func() { ExecuteImmed(frame, ed) })
}

func TestBatchMode(t *testing.T) {
	const failed = "\aCOMMAND FAILED\n"
	for _, tc := range []struct {
		name, commands string
		want           string
		out            string
		steps          int
	}{
		{"Commands", "i/x/\na i/y/\n", "xone|ytwo", "", 1},
		{"ACommandOverTwoLines", "i/x\ny/\n", "x|yone|two", "", 1},
		{"NoCommands", "", "one|two", "", 0},
		{"Failure", "i/x/ 9a i/y/\n", "xone|two", failed, 1},
		{"DoesNotCompile", "i/x\n", "one|two", string(MsgSyntaxError) + "\n", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, _ := commandFrame(t, "one", "two")
			frame.ClearHistory()

			out := batchSession(t, frame, ed, tc.commands)

			assert.Equal(t, tc.out, out)
			assert.Equal(t, tc.want, strings.Join(frameText(frame), "|"))
			assert.Equal(t, tc.steps, frame.History.Steps())
			assert.False(t, LudwigAborted)
			assert.False(t, ExitAbort)
			assert.False(t, terminal.Interrupted())
		})
	}

	t.Run("SavesTheFile", func(t *testing.T) {
		frame, ed, _ := commandFrame(t)
		path := filepath.Join(t.TempDir(), "f.txt")
		writeFile(t, path, "a\n")
		require.True(t, ed.Files().command(frame, CmdFileEdit, LeadParamNone, 0, nil, literalTpar(path), true))

		batchSession(t, frame, ed, "i/x/\n")

		assert.Equal(t, "xa\n", readFile(t, path))
	})
}
