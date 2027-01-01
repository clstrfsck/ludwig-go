// Tests that what the mouse does is recorded as commands that do the same.

package ludwig

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

func withClipboard(copied string) frameSetUp {
	return func(_ *testing.T, _ *Frame, _ *Editor, ft *fakeTerminal) { ft.SetClipboard(copied) }
}

// shortText has more lines than shortWindow shows.
const shortText = "one|two|three|four|five|six|seven|eight"

// shortWindow makes the screen four rows high.
func shortWindow(_ *testing.T, frame *Frame, _ *Editor, ft *fakeTerminal) {
	const rows = 4
	ft.height = rows
	terminal.TerminalInfo.Height = rows
	Screen = ScreenState{MsgRow: rows + 1}
	frame.ScrHeight = rows
	frame.MarginTop, frame.MarginBottom = 0, 0
}

func TestRecordingClicks(t *testing.T) {
	checkRecordings(t, recordedText, []recordable{
		{name: "WhileTyping", keys: []any{"ab", click(5, 3), "cd"},
			want: []string{"I/ab/", "UM/+2,5/ ! click", "I/cd/"},
			text: "aba foo b|foo foo c|thircdd line|last foo"},
		{name: "WhileOvertyping", setUp: withMode(modeOvertype), keys: []any{"ab", click(5, 3), "cd"},
			want: []string{"O/ab/", "UM/+2,5/ ! click", "O/cd/"},
			text: "abfoo b|foo foo c|thircdline|last foo"},
		{name: "InCommandMode", setUp: withMode(modeCommand), keys: []any{"a", click(5, 3), "d", "a"},
			want: []string{"A", "UM/+1,5/ ! click", "D", "A"},
			text: "a foo b|foo foo c|thir line|last foo"},
		{name: "DuringAHeldCursorKey", keys: []any{downKey, downKey, click(5, 1), downKey, downKey, "x"},
			want: []string{"2ZD", "UM/-2,5/ ! click", "2ZD", "I/x/"},
			text: "a foo b|foo foo c|thirxd line|last foo"},
		{name: "AtTheMargin", setUp: wrapAt(9), at: markPlace{1, 8}, keys: []any{"cd", click(1, 2), "x"},
			want: []string{"I/cd/", "UM/+1,1/ ! click", "I/x/"},
			text: "a foo bcd|xfoo foo c|third line|last foo"},
		{name: "PastTheEndOfALine", keys: []any{click(12, 2), "x"},
			want: []string{"UM/+1,12/ ! click", "I/x/"},
			text: "a foo b|foo foo c  x|third line|last foo"},
		{name: "ThatMovesNothing", at: markPlace{2, 3}, keys: []any{ctrlD, click(3, 2), ctrlD, "x"},
			want: []string{"2D", "I/x/"},
			text: "a foo b|foxfoo c|third line|last foo"},
		{name: "ThatMovesNothingButEquals", keys: []any{downKey, click(1, 2), `\=d`, "x"},
			want: []string{"ZD", "UM/+0,1/ ! click", "=D", "I/x/"},
			text: "a foo b|xfoo foo c|third line|last foo"},
		{name: "BelowTheText", keys: []any{"a", click(3, 5), click(3, 9), "b"},
			want: []string{"I/ab/"},
			text: "aba foo b|foo foo c|third line|last foo"},
		{name: "InTheGutter", setUp: withOption(text.OptLineNumbers), keys: []any{click(1, 2), "x"},
			want: []string{"UM/+1,1/ ! click", "I/x/"},
			text: "a foo b|xfoo foo c|third line|last foo"},
		{name: "SeveralInARow", keys: []any{click(3, 2), click(5, 4), click(2, 3), "x"},
			want: []string{"UM/+2,2/ ! click", "I/x/"},
			text: "a foo b|foo foo c|txhird line|last foo"},
		{name: "ThereAndBack", keys: []any{ctrlD, click(3, 2), click(1, 1), ctrlD},
			want: []string{"2D"},
			text: "foo b|foo foo c|third line|last foo"},
		{name: "SeveralBeforeEquals", keys: []any{click(3, 2), click(5, 4), click(2, 3), `\=d`},
			want: []string{"UM/+3,5/", "UM/-1,2/ ! click", "=D"},
			text: "a foo b|foo foo c|t foo"},
		{name: "BeforeEqualsIsUsedLater", keys: []any{click(3, 1), click(3, 2), `\m`, `\=d`},
			want: []string{"UM/+0,3/", "UM/+1,3/ ! click", "M", "=D"},
			text: "a o foo c|third line|last foo"},
		{name: "CountsAfterIt", keys: []any{click(3, 2), ctrlD, ctrlD, `\a`, `\a`},
			want: []string{"UM/+1,3/ ! click", "2D", "2A"},
			text: "a foo b|fofoo c|third line|last foo"},
		{name: "AProcedureAfterIt", setUp: withProcedure("2D A"), keys: []any{click(3, 2), `\~`},
			want: []string{"UM/+1,3/ ! click", "(2D A)"},
			text: "a foo b|fofoo c|third line|last foo"},
		{name: "WithAProcedureOfItsOwn", setUp: func(t *testing.T, frame *Frame, ed *Editor, _ *fakeTerminal) {
			_, err := userKey(frame, ed.codeStore(), ed.heapFrame(), literalTpar("MOUSE"), linesTpar([]string{"A 2D"}))
			assert.NoError(t, err)
		}, keys: []any{click(3, 3), click(3, 3)},
			want: []string{"2(A 2D)"},
			text: "a foo b|o foo c|ird line|last foo"},
		{name: "InTheNewCommandSet", setUp: func(*testing.T, *Frame, *Editor, *fakeTerminal) { loadCommands(false) },
			keys: []any{click(3, 2), "x", dragFrom(1, 1), dragTo(3, 1), rubKey},
			want: []string{"UM/+1,3/ ! click", "TI/x/", "UM/-1,1/", "UM/+0,3/ ! drag", "=DC"},
			text: "foo b|foxo foo c|third line|last foo"},
	})
}

func TestRecordingDrags(t *testing.T) {
	checkRecordings(t, recordedText, []recordable{
		{name: "Deleted", keys: []any{dragFrom(5, 1), dragTo(6, 1), dragTo(2, 3), dragTo(5, 2), rubKey, "x"},
			want: []string{"UM/+0,5/", "UM/+1,5/ ! drag", "=D", "I/x/"},
			text: "a foxfoo c|third line|last foo"},
		{name: "DeletedBackwards", keys: []any{dragFrom(5, 2), dragTo(4, 2), dragTo(3, 1), `\=d`},
			want: []string{"UM/+1,5/", "UM/-1,3/ ! drag", "=D"},
			text: "a foo c|third line|last foo"},
		{name: "FromDot", at: markPlace{1, 3}, keys: []any{dragFrom(3, 1), dragTo(6, 1), rubKey},
			want: []string{"UM/+0,6/ ! drag", "=D"},
			text: "a  b|foo foo c|third line|last foo"},
		{name: "ThatSelectsNothing", keys: []any{dragFrom(5, 2), dragTo(6, 2), dragTo(5, 2), "x"},
			want: []string{"UM/+1,5/ ! drag", "I/x/"},
			text: "a foo b|foo xfoo c|third line|last foo"},
		{name: "ThatSelectsNothingBeforeEquals", keys: []any{dragFrom(5, 2), dragTo(6, 2), dragTo(5, 2), `\=d`, "x"},
			want: []string{"UM/+1,5/", "UM/+0,5/ ! drag", "=D", "I/x/"},
			text: "a foo b|foo xfoo c|third line|last foo"},
		{name: "OnlyBegun", keys: []any{dragFrom(3, 2), `\=d`, "x"},
			want: []string{"UM/+1,3/", "UM/+0,3/ ! drag", "=D", "I/x/"},
			text: "a foo b|foxo foo c|third line|last foo"},
		{name: "FromOutsideTheWindow", setUp: func(_ *testing.T, frame *Frame, _ *Editor, _ *fakeTerminal) { frame.ScrWidth = 20 }, keys: []any{dragFrom(30, 2), dragTo(3, 2), "x"},
			want: []string{"I/x/"},
			text: "xa foo b|foo foo c|third line|last foo"},
		{name: "ThenAClick", keys: []any{dragFrom(3, 2), dragTo(5, 2), click(2, 1), "x"},
			want: []string{"UM/+0,2/ ! click", "I/x/"},
			text: "ax foo b|foo foo c|third line|last foo"},
		{name: "AfterAClick", keys: []any{click(3, 4), dragFrom(3, 2), dragTo(5, 2), `\=*u`},
			want: []string{"UM/+1,3/", "UM/+0,5/ ! drag", "=*U"},
			text: "a foo b|foO foo c|third line|last foo"},
		{name: "TypingKeepsTheText", keys: []any{dragFrom(3, 2), dragTo(5, 2), "x"},
			want: []string{"UM/+1,3/", "UM/+0,5/ ! drag", "I/x/"},
			text: "a foo b|foo xfoo c|third line|last foo"},
		{name: "APasteReplacesTheText", keys: []any{dragFrom(3, 2), dragTo(5, 2), terminal.Paste{Text: "xyz"}},
			want: []string{"UM/+1,3/", "UM/+0,5/ ! drag", "=D", "I/xyz/"},
			text: "a foo b|foxyzfoo c|third line|last foo"},
		{name: "AnEmptyPaste", keys: []any{dragFrom(3, 2), dragTo(5, 2), terminal.Paste{}},
			want: []string{"UM/+1,3/", "UM/+0,5/ ! drag"},
			text: "a foo b|foo foo c|third line|last foo"},
		{name: "Copied", keys: []any{dragFrom(3, 2), dragTo(5, 2), terminal.CopyKey, "x"},
			want: []string{"UM/+1,3/", "UM/+0,5/ ! drag", "=UT", "I/x/"},
			text: "a foo b|foo xfoo c|third line|last foo"},
		{name: "Cut", keys: []any{dragFrom(3, 2), dragTo(5, 2), terminal.CutKey, "x"},
			want: []string{"UM/+1,3/", "UM/+0,5/ ! drag", "=UT", "=D", "I/x/"},
			text: "a foo b|foxfoo c|third line|last foo"},
		{name: "NothingToCopy", keys: []any{terminal.CopyKey, "x"},
			want: []string{"I/x/"},
			text: "xa foo b|foo foo c|third line|last foo"},
	})
}

func TestRecordingSecondaryClicks(t *testing.T) {
	checkRecordings(t, recordedText, []recordable{
		{name: "OnASelection", keys: []any{dragFrom(3, 2), dragTo(5, 2), secondaryClickAt(1, 1), "x"},
			want: []string{"UM/+1,3/", "UM/+0,5/ ! drag", "=UT", "I/x/"},
			text: "a foo b|foo xfoo c|third line|last foo"},
		{name: "ThenOnNone", keys: []any{dragFrom(3, 2), dragTo(5, 2), secondaryClickAt(1, 1), secondaryClickAt(1, 3), "x"},
			want: []string{"UM/+1,3/", "UM/+0,5/ ! drag", "=UT", "UM/+1,1/ ! click", "I/o /", "I/x/"},
			text: "a foo b|foo foo c|o xthird line|last foo"},
		{name: "SeveralLines", setUp: withClipboard("one\ntwo"), keys: []any{secondaryClickAt(3, 2), "x"},
			want: []string{"UM/+1,3/ ! click", "I/one", "two/", "I/x/"},
			text: "a foo b|foone|twoxo foo c|third line|last foo"},
		{name: "AtDot", setUp: withClipboard("one"), keys: []any{secondaryClickAt(1, 1)},
			want: []string{"I/one/"},
			text: "onea foo b|foo foo c|third line|last foo"},
		{name: "BelowTheText", setUp: withClipboard("one"), keys: []any{secondaryClickAt(3, 9), "x"},
			want: []string{"UM/+4,1/ ! click", "I/one/", "I/x/"},
			text: "a foo b|foo foo c|third line|last foo|onex"},
		{name: "SeveralLinesBelowTheText", setUp: withClipboard("one\ntwo\n"), keys: []any{secondaryClickAt(3, 9), "x"},
			want: []string{"UM/+4,1/ ! click", "I/one", "two", "/", "I/x/"},
			text: "a foo b|foo foo c|third line|last foo|one|two|x"},
		{name: "WithNothingToPaste", keys: []any{secondaryClickAt(3, 2), "x"},
			want: []string{"I/x/"},
			text: "xa foo b|foo foo c|third line|last foo"},
		{name: "AfterAnotherClick", setUp: withClipboard("one"), keys: []any{click(3, 4), secondaryClickAt(1, 2)},
			want: []string{"UM/+1,1/ ! click", "I/one/"},
			text: "a foo b|onefoo foo c|third line|last foo"},
	})
}

func TestRecordingWhatScrolls(t *testing.T) {
	checkRecordings(t, shortText, []recordable{
		{name: "AHeldDrag", setUp: shortWindow, keys: []any{dragFrom(3, 2), dragTo(3, 4), dragHeld(3, 4), dragHeld(3, 4), rubKey},
			want: []string{"UM/+1,3/", "UM/+4,3/ ! drag", "=D"},
			text: "one|twx|seven|eight"},
		{name: "AClickAfterAHeldDrag", setUp: shortWindow, keys: []any{dragFrom(3, 2), dragTo(3, 4), dragHeld(3, 4), click(1, 1), "x"},
			want: []string{"UM/+1,1/ ! click", "I/x/"},
			text: "one|xtwo|three|four|five|six|seven|eight"},
		{name: "TheWheelLeavingDot", setUp: shortWindow, keys: []any{downKey, downKey, ctrlD, wheelDown, wheelUp, ctrlD},
			want: []string{"2ZD", "2D"},
			text: "one|two|ree|four|five|six|seven|eight"},
		{name: "TheWheelMovingDot", setUp: shortWindow, at: markPlace{1, 3}, keys: []any{wheelDown, wheelDown, "x"},
			want: []string{"UM/+2,3/ ! click", "I/x/"},
			text: "one|two|thxree|four|five|six|seven|eight"},
		{name: "TheWheelBeforeEquals", setUp: shortWindow, keys: []any{"abc", wheelDown, `\=d`},
			want: []string{"I/abc/", "UM/+0,1/", "UM/+1,4/ ! click", "=D"},
			text: "|three|four|five|six|seven|eight"},
		{name: "TheWheelWithNoEqualsMark", setUp: both(shortWindow, withProcedure("A =D")), keys: []any{wheelDown, `\~`},
			want: []string{"UM/+1,1/ ! click", "(A =D)"},
			text: "one|three|four|five|six|seven|eight"},
		{name: "TheWheelAfterAClick", setUp: shortWindow, keys: []any{click(3, 1), wheelDown, `\=d`},
			want: []string{"UM/+1,3/ ! click", "=D"},
			text: "o|three|four|five|six|seven|eight"},
		{name: "TheWheelAfterADrag", setUp: shortWindow, keys: []any{dragFrom(3, 1), dragTo(2, 1), wheelDown, `\=d`},
			want: []string{"UM/+0,3/", "UM/+1,2/ ! drag", "=D"},
			text: "onwo|three|four|five|six|seven|eight"},
		{name: "TheWheelAndUndoing", setUp: shortWindow, keys: []any{"ab", wheelDown, wheelDown, ctrlUnderscore, "x"},
			want: []string{"I/x/"},
			text: "xone|two|three|four|five|six|seven|eight"},
	})
}

func TestRecordingACopyThatIsTooLongForUT(t *testing.T) {
	line := strings.Repeat("x", maxTerminalCopy/3) + "|"
	checkRecordings(t, strings.Repeat(line, 4)+"last", []recordable{
		{name: "Copied", keys: []any{dragFrom(1, 1), dragTo(1, 5), terminal.CopyKey, "y"},
			want: []string{"UM/+4,1/ ! drag", "=UT[]", "I/y/"},
			text: strings.Repeat(line, 4) + "ylast"},
	})
}

// TestRecordingWhereTheEqualsMarkIs checks that a script puts the Equals mark where
// typing left it, if it is used and the commands alone would not.
func TestRecordingWhereTheEqualsMarkIs(t *testing.T) {
	checkRecordings(t, recordedText, []recordable{
		{name: "AfterAPasteOfSeveralLines", at: markPlace{1, 3}, keys: []any{terminal.Paste{Text: "one\ntwo"}, `\=d`, "x"},
			want: []string{"I/one", "two/", "UM/-1,3/", "UM/+1,4/", "=D", "I/x/"},
			text: "a xfoo b|foo foo c|third line|last foo"},
		{name: "AfterAPasteOfOneLine", at: markPlace{1, 3}, keys: []any{terminal.Paste{Text: "one"}, `\=d`},
			want: []string{"I/one/", "=D"},
			text: "a foo b|foo foo c|third line|last foo"},
		{name: "AfterASecondaryClick", setUp: withClipboard("one"), at: markPlace{1, 3}, keys: []any{secondaryClickAt(4, 2), `\=d`, "x"},
			want: []string{"UM/+1,4/ ! click", "I/one/", "UM/-1,3/", "UM/+1,7/", "=D", "I/x/"},
			text: "a x foo c|third line|last foo"},
		{name: "AfterTypingOnTheNullLine", at: markPlace{5, 1}, keys: []any{"ab", `\=*u`},
			want: []string{"I/ab/", "UM/+0,1/", "UM/+0,3/", "=*U"},
			text: "a foo b|foo foo c|third line|last foo|AB"},
		{name: "AfterATabPutIn", setUp: withOption(text.OptTabKeyInserts), keys: []any{`\a`, tab, `\=d`},
			want: []string{"A", "I/        /", "UM/-1,1/", "UM/+1,9/", "=D"},
			text: "foo foo c|third line|last foo"},
		{name: "BeforeAnExecutedString", keys: []any{click(3, 1), click(3, 2), `\^=d`, enter},
			want: []string{"UM/+0,3/", "UM/+1,3/ ! click", "^/=d/"},
			text: "a o foo c|third line|last foo"},
		{name: "BeforeAPatternThatUsesIt", keys: []any{click(3, 1), click(3, 2), click(1, 1), "\\g`=`", enter, "y", "x"},
			want: []string{"UM/+1,3/", "UM/-1,1/ ! click", "G/`=`/", "I/x/"},
			text: "a foo b|foxo foo c|third line|last foo"},
		{name: "AfterInsertMode", at: markPlace{3, 1}, keys: []any{`\a`, `\-a`, `\a`, `\i`, `\=d`, "x"},
			want: []string{"A", "-A", "A", "EP/K=I/", "UM/+0,1/", "=D", "I/x/"},
			text: "a foo b|foo foo c|third line|xlast foo"},
		{name: "AfterOvertypeMode", at: markPlace{1, 3}, keys: []any{"ab", ctrlA, `\o`, `\2a`, `\=d`},
			want: []string{"I/ab/", "EP/K=O/", "2A", "=D"},
			text: "a abthird line|last foo"},
		{name: "AfterTheIntroducerIsTyped", keys: []any{"abc", `\\`, `\=d`},
			want: []string{`I/abc\/`, "UM/+0,1/", "UM/+0,5/", "=D"},
			text: "a foo b|foo foo c|third line|last foo"},
		{name: "AfterTheIntroducerIsOvertyped", setUp: withMode(modeOvertype), keys: []any{"abc", `\\`, `\=d`},
			want: []string{`O/abc\/`, "UM/+0,1/", "UM/+0,5/", "=D"},
			text: "o b|foo foo c|third line|last foo"},
		{name: "AfterTheIntroducerByAKey", keys: []any{"abc", ctrlP, `\=d`},
			want: []string{"I/abc/", `I/\/`, "=D"},
			text: "abca foo b|foo foo c|third line|last foo"},
		{name: "AfterTypingUpToTheMargin", at: markPlace{1, 38}, keys: []any{"abc", `\=d`},
			want: []string{"I/abc/", "ZL", "UM/+0,38/", "UM/+0,40/", "=D"},
			text: "a foo b                              c|foo foo c|third line|last foo"},
		{name: "AfterAHeldDitto", at: markPlace{2, 1}, keys: []any{`\"`, `""`, `\=d`},
			want: []string{"EP/K=I/", "3\"", "UM/+0,1/", "UM/+0,4/", "=D"},
			text: "a foo b|foo foo c|third line|last foo"},
		{name: "AfterAHeldCaseChange", at: markPlace{1, 3}, keys: []any{`\*u`, "uul", `\=d`},
			want: []string{"3*U", "*L", "UM/+0,3/", "UM/+0,7/", "=D"},
			text: "a b|foo foo c|third line|last foo"},
		{name: "AfterOneDitto", at: markPlace{2, 3}, keys: []any{`\"`, `\=d`},
			want: []string{"EP/K=I/", "\"", "=D"},
			text: "a foo b|foo foo c|third line|last foo"},
		{name: "AfterACursorKeyThatStuck", at: markPlace{1, 3}, keys: []any{enter, leftKey, `\=d`, "x"},
			want: []string{"ZC", "UM/+0,1/", "=D", "I/x/"},
			text: "a foo b|xfoo foo c|third line|last foo"},
	})
}

// withSpan defines a span called name that holds contents, in a frame of its own.
func withSpan(name, contents string) frameSetUp {
	return func(t *testing.T, frame *Frame, ed *Editor, _ *fakeTerminal) {
		t.Helper()
		_, ok := runCommands(t, frame, ed, fmt.Sprintf("ED/spans/ I/x%s/ -%dJ =SD/%s/ ER", contents, len(contents), name))
		assert.True(t, ok)
		editMode = modeInsert
	}
}

// TestRecordingUsesOfTheEqualsMarkInAProcedure checks that the moves before a procedure
// are kept apart if it uses the Equals mark, though it may not say so itself.
func TestRecordingUsesOfTheEqualsMarkInAProcedure(t *testing.T) {
	deletes := withSpan("foo", "=D")
	checkRecordings(t, recordedText, []recordable{
		{name: "ThroughASpan", setUp: deletes, at: markPlace{2, 1}, keys: []any{`\a`, `\a`, `\(ex/foo/ a)`},
			want: []string{"A", "A", "(ex/foo/ a)[]"},
			text: "a foo b|foo foo c|last foo"},
		{name: "ThroughASpanInAnExecutedString", setUp: deletes, at: markPlace{2, 1}, keys: []any{`\a`, `\a`, `\^ex/foo/ a`, enter},
			want: []string{"A", "A", "^|ex/foo/ a|[]"},
			text: "a foo b|foo foo c|last foo"},
		{name: "ThroughAKeysProcedure", setUp: both(deletes, withProcedure("EX/foo/ A")), at: markPlace{2, 1}, keys: []any{`\a`, `\a`, `\~`},
			want: []string{"A", "A", "(EX/foo/ A)[]"},
			text: "a foo b|foo foo c|last foo"},
		{name: "ThroughAKeyThatIsACharacter", setUp: withProcedure("=D A"), at: markPlace{2, 1}, keys: []any{`\a`, `\a`, `\(~ -a)`},
			want: []string{"A", "A", "(~ -a)"},
			text: "a foo b|foo foo c|last foo"},
		{name: "ThroughAPatternInASpan", setUp: withSpan("foo", "="), at: markPlace{1, 3}, keys: []any{downKey, downKey, "\\-g`$foo$`", enter, "y", "x"},
			want: []string{"ZD", "ZD", "-G/`$foo$`/", "I/x/"},
			text: "a foo b|foxo foo c|third line|last foo"},
		{name: "NotUsed", setUp: withSpan("foo", "D"), at: markPlace{1, 1}, keys: []any{`\a`, `\a`, `\(ex/foo/ a)`},
			want: []string{"2A", "(ex/foo/ a)"},
			text: "a foo b|foo foo c|hird line|last foo"},
	})
}

// TestRecordingTheEqualsMarkOfEachFrame checks that what is done in one frame is not
// taken to set the Equals mark of another.
func TestRecordingTheEqualsMarkOfEachFrame(t *testing.T) {
	checkRecordings(t, recordedText, []recordable{
		{name: "AfterTypingInAnother", at: markPlace{2, 1}, keys: []any{`\a`, `\a`, `\edb`, enter, "x", ctrlA, `\er`, `\=d`},
			want: []string{"A", "A", "ED/b/", "I/x/", "ER", "=D"},
			text: "a foo b|foo foo c|last foo"},
		{name: "AfterMovingInAnother", at: markPlace{2, 1}, keys: []any{`\a`, `\a`, `\edb`, enter, enter, `\er`, `\=d`},
			want: []string{"A", "A", "ED/b/", "ZC", "ER", "=D"},
			text: "a foo b|foo foo c|last foo"},
		{name: "AfterUndoing", keys: []any{"x", ctrlUnderscore, `\edb`, enter, enter, `\er`, `\=d`, "y"},
			want: []string{"UM/+0,1/", "ED/b/", "ZC", "ER", "=D", "I/y/"},
			text: "ya foo b|foo foo c|third line|last foo"},
		{name: "AfterAClick", keys: []any{click(3, 1), click(3, 2), `\edb`, enter, "x", ctrlA, `\er`, `\=d`},
			want: []string{"UM/+0,3/", "UM/+1,3/ ! click", "ED/b/", "I/x/", "ER", "=D"},
			text: "a o foo c|third line|last foo"},
		{name: "UsedInTheOther", keys: []any{`\a`, `\a`, `\edb`, enter, "xy", ctrlA, "z", `\=d`, `\er`, "x"},
			want: []string{"2A", "ED/b/", "I/xy/", "I/z/", "=D", "ER", "I/x/"},
			text: "a foo b|foo foo c|xthird line|last foo"},
		{name: "UsedByAProcedureFromTheOther", at: markPlace{2, 1}, keys: []any{`\a`, `\a`, `\edb`, enter, `\(i/x/ ed/ludwig/ =d)`},
			want: []string{"A", "A", "ED/b/", "(i/x/ ed/ludwig/ =d)"},
			text: "a foo b|foo foo c|last foo"},
	})
}

func TestRecordingUndoAndRedoOfTheMouse(t *testing.T) {
	checkRecordings(t, recordedText, []recordable{
		{name: "AClickBeforeWhatIsUndone", keys: []any{click(3, 2), "ab", ctrlUnderscore, "x"},
			want: []string{"UM/+1,3/ ! click", "I/x/"},
			text: "a foo b|foxo foo c|third line|last foo"},
		{name: "AClickAfterWhatIsUndone", keys: []any{"ab", click(3, 2), click(1, 3), ctrlUnderscore, "x"},
			want: []string{"I/x/"},
			text: "xa foo b|foo foo c|third line|last foo"},
		{name: "AClickAfterWhatIsRedone", keys: []any{"ab", click(3, 2), `\k`, ctrlUnderscore, ctrlUnderscore, click(5, 4), ctrlY, ctrlY, "x"},
			want: []string{"I/ab/", "UM/+1,3/ ! click", "K", "I/x/"},
			text: "aba foo b|thxird line|last foo"},
		{name: "ADeletedSelection", keys: []any{dragFrom(3, 2), dragTo(5, 2), rubKey, ctrlUnderscore, "x"},
			want: []string{"UM/+1,3/", "UM/+0,5/ ! drag", "I/x/"},
			text: "a foo b|foo xfoo c|third line|last foo"},
		{name: "ADeletedSelectionRedone", keys: []any{dragFrom(3, 2), dragTo(5, 2), rubKey, ctrlUnderscore, click(1, 1), ctrlY, "x"},
			want: []string{"UM/+1,3/", "UM/+0,5/ ! drag", "=D", "I/x/"},
			text: "a foo b|foxfoo c|third line|last foo"},
		{name: "BeforeEqualsIsUsed", keys: []any{click(3, 2), "ab", ctrlUnderscore, `\=d`, "x"},
			want: []string{"UM/+1,3/", "UM/+0,3/ ! click", "=D", "I/x/"},
			text: "a foo b|foxo foo c|third line|last foo"},
		{name: "APasteOnASelection", keys: []any{dragFrom(3, 2), dragTo(5, 2), terminal.Paste{Text: "xyz"}, ctrlUnderscore, ctrlY, ctrlUnderscore, "x"},
			want: []string{"UM/+1,3/", "UM/+0,5/ ! drag", "I/x/"},
			text: "a foo b|foo xfoo c|third line|last foo"},
		{name: "ASecondaryClickThatPastes", setUp: withClipboard("one"), at: markPlace{3, 2}, keys: []any{secondaryClickAt(3, 2), ctrlUnderscore, "x"},
			want: []string{"I/x/"},
			text: "a foo b|foo foo c|txhird line|last foo"},
		{name: "ASecondaryClickThatPastesRedone", setUp: withClipboard("one"), at: markPlace{3, 2}, keys: []any{secondaryClickAt(3, 9), ctrlUnderscore, click(1, 1), ctrlY, "x"},
			want: []string{"UM/+2,1/ ! click", "I/one/", "I/x/"},
			text: "a foo b|foo foo c|third line|last foo|onex"},
	})
}

func TestTheCommentOnAClickIsNotACommand(t *testing.T) {
	commandFrame(t)
	click := written([]action{moveCommand(recordedPlace{1, 1}, recordedPlace{2, 3}, "click")})
	assert.Equal(t, script{"UM/+1,3/ ! click"}, click)
	assert.Equal(t, 1, click.commandCount())
}
