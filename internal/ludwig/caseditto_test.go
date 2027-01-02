// Tests for caseditto.go functions

package ludwig

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/text"
)

// TestDittoBackwardsIsRefusedInInsertMode starts where there is text to copy, so
// that only insert mode can be the reason for refusing it.
func TestDittoBackwardsIsRefusedInInsertMode(t *testing.T) {
	keepKeyboardMode(t)

	const above, current, below = "abcdefghij", "ABCDEFGHIJ", "klmnopqrst"
	modes := []struct {
		name           string
		edit, previous keyboardMode
		insert         bool
	}{
		{"Insert", modeInsert, modeCommand, true},
		{"CommandFromInsert", modeCommand, modeInsert, true},
		{"Overtype", modeOvertype, modeCommand, false},
		{"OvertypeFromInsert", modeOvertype, modeInsert, false},
		{"CommandFromOvertype", modeCommand, modeOvertype, false},
	}
	tests := []struct {
		name     string
		command  Commands
		rept     LeadParam
		count    int
		overtype string
		col      int
	}{
		{"UpMinus", CmdDittoUp, LeadParamMinus, -1, "ABCDeFGHIJ", 5},
		{"UpNInt", CmdDittoUp, LeadParamNInt, -3, "ABcdeFGHIJ", 3},
		{"UpNIndef", CmdDittoUp, LeadParamNIndef, 0, "abcdeFGHIJ", 1},
		{"DownMinus", CmdDittoDown, LeadParamMinus, -1, "ABCDoFGHIJ", 5},
		{"DownNInt", CmdDittoDown, LeadParamNInt, -3, "ABmnoFGHIJ", 3},
		{"DownNIndef", CmdDittoDown, LeadParamNIndef, 0, "klmnoFGHIJ", 1},
	}
	for _, mode := range modes {
		for _, tc := range tests {
			t.Run(mode.name+"/"+tc.name, func(t *testing.T) {
				ft := useFakeTerminal(t, 40, 5)
				frame, lines := contentLinesInFrame([]string{above, current, below})
				frame.Dot = text.MarkCreate(lines[1], 6, frame.Dot)
				editMode, previousMode = mode.edit, mode.previous

				ok := caseDittoCommand(frame, tc.command, tc.rept, tc.count, true)

				wantText, wantCol, wantMessage := tc.overtype, tc.col, text.Error("")
				if mode.insert {
					wantText, wantCol, wantMessage = current, 6, MsgNotAllowedInInsertMode
				}
				assert.Equal(t, !mode.insert, ok)
				assert.Equal(t, wantText, getLineContent(lines[1]))
				assert.Equal(t, wantCol, frame.Dot.Col, "Dot's column")
				assert.Equal(t, wantMessage, ft.Shown())
			})
		}
	}
}

func TestDittoForwardsInsertsInInsertMode(t *testing.T) {
	keepKeyboardMode(t)

	for _, mode := range [][2]keyboardMode{{modeInsert, modeCommand}, {modeCommand, modeInsert}} {
		useFakeTerminal(t, 40, 5)
		frame, lines := contentLinesInFrame([]string{"abcdefghij", "ABCDEFGHIJ"})
		frame.Dot = text.MarkCreate(lines[1], 6, frame.Dot)
		editMode, previousMode = mode[0], mode[1]

		assert.True(t, caseDittoCommand(frame, CmdDittoUp, LeadParamPInt, 2, true))

		assert.Equal(t, "ABCDEfgFGHIJ", getLineContent(lines[1]))
		assert.Equal(t, 8, frame.Dot.Col)
	}
}

func TestDittoInAFullLineInsertsNothing(t *testing.T) {
	keepKeyboardMode(t)
	useFakeTerminal(t, 40, 5)
	full := strings.Repeat("x", text.MaxStrLen)
	frame, lines := contentLinesInFrame([]string{"abc", full})
	frame.Dot = text.MarkCreate(lines[1], 1, frame.Dot)
	editMode = modeInsert

	assert.False(t, caseDittoCommand(frame, CmdDittoUp, LeadParamPInt, 1, true))

	assert.Equal(t, full, getLineContent(lines[1]))
	assert.Equal(t, 1, frame.Dot.Col)
}

// TestCaseAndDittoCommands runs each command as a procedure does, so that it
// does not wait for a key.
func TestCaseAndDittoCommands(t *testing.T) {
	keepKeyboardMode(t)
	editMode = modeOvertype
	const refused = ""

	for _, tc := range []struct {
		name    string
		command Commands
		rept    LeadParam
		count   int
		// source is the line the command copies from, for a ditto.
		source, line string
		col          int
		want         string // refused, for a command that is not allowed
		wantCol      int
	}{
		{"Up", CmdCaseUp, LeadParamNone, 1, "", "hello", 1, "Hello", 2},
		{"UpPlus", CmdCaseUp, LeadParamPlus, 1, "", "hello", 2, "hEllo", 3},
		{"UpCount", CmdCaseUp, LeadParamPInt, 5, "", "hello world", 1, "HELLO world", 6},
		{"UpToTheLastCharacter", CmdCaseUp, LeadParamPInt, 5, "", "hello", 1, "HELLO", 6},
		{"UpTooFar", CmdCaseUp, LeadParamPInt, 6, "", "hello", 1, refused, 0},
		{"UpToTheEnd", CmdCaseUp, LeadParamPIndef, 0, "", "hello", 3, "heLLO", 6},
		{"UpToTheEndFromTheEnd", CmdCaseUp, LeadParamPIndef, 0, "", "hello", 6, "hello", 6},
		{"UpToTheEndFromPastIt", CmdCaseUp, LeadParamPIndef, 0, "", "hello", 7, refused, 0},
		{"UpMinus", CmdCaseUp, LeadParamMinus, -1, "", "hello", 3, "hEllo", 2},
		{"UpBackToTheStart", CmdCaseUp, LeadParamNInt, -2, "", "hello", 3, "HEllo", 1},
		{"UpBackTooFar", CmdCaseUp, LeadParamNInt, -3, "", "hello", 3, refused, 0},
		{"UpToTheStart", CmdCaseUp, LeadParamNIndef, 0, "", "hello", 4, "HELlo", 1},
		{"UpToTheStartFromPastTheEnd", CmdCaseUp, LeadParamNIndef, 0, "", "hello", 10, "HELLO", 1},
		{"UpBackFromPastTheEnd", CmdCaseUp, LeadParamNInt, -6, "", "hello", 10, "helLO", 4},
		{"UpBackToTheEnd", CmdCaseUp, LeadParamNInt, -4, "", "hello", 10, "hello", 6},
		{"UpBackAllPastTheEnd", CmdCaseUp, LeadParamNInt, -2, "", "hello", 10, "hello", 8},
		{"LowBackAllPastTheEnd", CmdCaseLow, LeadParamNInt, -2, "", "HELLO", 10, "HELLO", 8},
		{"EditBackFromPastTheEnd", CmdCaseEdit, LeadParamNInt, -9, "", "hello", 10, "Hello", 1},
		{"Low", CmdCaseLow, LeadParamPInt, 4, "", "UPPERCASE TEXT", 5, "UPPErcasE TEXT", 9},
		{"Edit", CmdCaseEdit, LeadParamPInt, 9, "", "HeLLo WoRLd", 1, "Hello WorLd", 10},
		{"EditAfterALetter", CmdCaseEdit, LeadParamPInt, 2, "", "oNE", 2, "one", 4},
		{"EditTheLastCharacter", CmdCaseEdit, LeadParamPInt, 1, "", "oNE", 3, "oNe", 4},
		{"EditAfterASpace", CmdCaseEdit, LeadParamPInt, 1, "", "a bc", 3, "a Bc", 4},
		{"EditMinus", CmdCaseEdit, LeadParamNInt, -3, "", "one tWO", 8, "one Two", 5},
		{"EditOtherScripts", CmdCaseEdit, LeadParamPIndef, 0, "", "жУК ΣΟΦΙΑ éCLAIR", 1, "Жук Σοφια Éclair", 17},
		{"DittoUp", CmdDittoUp, LeadParamNone, 1, "ABCDE", "12345", 1, "A2345", 2},
		{"DittoUpPlus", CmdDittoUp, LeadParamPlus, 1, "ABCDE", "12345", 5, "1234E", 6},
		{"DittoUpCount", CmdDittoUp, LeadParamPInt, 4, "ABCDEFGHIJ", "1234567890", 3, "12CDEF7890", 7},
		{"DittoUpAll", CmdDittoUp, LeadParamPInt, 3, "ABC", "12345", 1, "ABC45", 4},
		{"DittoUpTooFar", CmdDittoUp, LeadParamPInt, 4, "ABC", "12345", 1, refused, 0},
		{"DittoUpNothingThere", CmdDittoUp, LeadParamPInt, 1, "", "12345", 1, refused, 0},
		{"DittoUpNoneOfIt", CmdDittoUp, LeadParamPInt, 0, "AB", "12345", 5, "12345", 5},
		{"DittoUpPastTheLinesEnd", CmdDittoUp, LeadParamPInt, 1, "ABCDE", "12", 4, "12 D", 5},
		{"DittoUpToTheEnd", CmdDittoUp, LeadParamPIndef, 0, "COMPLETE LINE", "short", 3, "shMPLETE LINE", 14},
		{"DittoUpBack", CmdDittoUp, LeadParamNInt, -3, "ABCDE", "12345", 5, "1BCD5", 2},
		{"DittoUpBackFromPastBothEnds", CmdDittoUp, LeadParamNInt, -9, "AB", "1", 10, "AB", 1},
		{"DittoUpBackFromPastTheOtherLinesEnd", CmdDittoUp, LeadParamNInt, -4, "ABC", "12345678", 6, "1BC45678", 2},
		{"DittoUpBackAllPastTheOtherLinesEnd", CmdDittoUp, LeadParamNInt, -2, "AB", "12", 10, "12", 8},
		{"DittoUpToTheStartFromPastTheOtherLinesEnd", CmdDittoUp, LeadParamNIndef, 0, "AB", "12345", 5, "AB345", 1},
		{"DittoDownBackFromPastTheOtherLinesEnd", CmdDittoDown, LeadParamNInt, -9, "AB", "1", 10, "AB", 1},
		{"DittoDown", CmdDittoDown, LeadParamNone, 1, "ABCDE", "12345", 1, "A2345", 2},
		{"DittoDownCount", CmdDittoDown, LeadParamPInt, 3, "ABCDEFGHIJ", "1234567890", 5, "1234EFG890", 8},
		{"DittoDownLongerThanTheLine", CmdDittoDown, LeadParamPInt, 7, "BELOW LINE", "123", 1, "BELOW L", 8},
		{"DittoDownMinus", CmdDittoDown, LeadParamNInt, -4, "ABCDE", "12345", 4, refused, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			contents := []string{"", tc.line, ""}
			switch tc.command {
			case CmdDittoUp:
				contents[0] = tc.source
			case CmdDittoDown:
				contents[2] = tc.source
			}
			frame, lines := contentLinesInFrame(contents)
			frame.Dot = text.MarkCreate(lines[1], tc.col, frame.Dot)

			ok := caseDittoCommand(frame, tc.command, tc.rept, tc.count, true)

			allowed := tc.want != refused
			wantCol := tc.col
			if allowed {
				contents[1], wantCol = tc.want, tc.wantCol
			}
			assert.Equal(t, allowed, ok)
			assert.Equal(t, contents, frameText(frame))
			assert.Equal(t, wantCol, frame.Dot.Col)
			assertCaseDittoMarks(t, frame, allowed, allowed && tc.want != tc.line, lines[1], tc.col, wantCol)
		})
	}
}

// assertCaseDittoMarks checks what a command that started in column from and
// ended in column to of line did to the marks of frame, which had no Equals mark
// and had not been modified. One that was refused leaves them alone, and one that
// changed no text leaves the frame unmodified.
func assertCaseDittoMarks(t *testing.T, frame *Frame, did, changed bool, line *text.Line, from, to int) {
	t.Helper()
	assert.Equal(t, changed, frame.TextModified)
	if !did {
		assert.Nil(t, frame.Marks[text.MarkEquals])
		return
	}
	assertMarkAt(t, frame.Marks[text.MarkEquals], line, from)
	if changed {
		assertMarkAt(t, frame.Marks[text.MarkModified], line, to)
	} else {
		assert.Nil(t, frame.Marks[text.MarkModified])
	}
}

func TestDittoWithNoLineToCopyFrom(t *testing.T) {
	keepKeyboardMode(t)
	editMode = modeOvertype
	frame, _ := contentLinesInFrame([]string{"abc"})

	assert.False(t, caseDittoCommand(frame, CmdDittoUp, LeadParamPInt, 1, true))
	frame.Dot = text.MarkCreate(frame.LastLine(), 1, frame.Dot)
	assert.False(t, caseDittoCommand(frame, CmdDittoDown, LeadParamPInt, 1, true))

	assert.Equal(t, []string{"abc"}, frameText(frame))
}

func TestDittoOfPartOfATabCopiesSpaces(t *testing.T) {
	keepKeyboardMode(t)
	editMode = modeOvertype
	frame, lines := contentLinesInFrame([]string{"ab      c", "123456789"})
	lines[0].Str.SetTab(3, 6)
	frame.Dot = text.MarkCreate(lines[1], 5, frame.Dot)

	require.True(t, caseDittoCommand(frame, CmdDittoUp, LeadParamPIndef, 0, true))

	assert.Equal(t, "1234    c", tabbedText(lines[1]))
}

// TestKeysThatGoOnWithCaseAndDitto types keys while a command waits to see
// whether to go on. The one that ends it must be left for the editor.
func TestKeysThatGoOnWithCaseAndDitto(t *testing.T) {
	const above, current, below = "12345", "abCDe", "ABCDE"
	for _, tc := range []struct {
		name    string
		command Commands
		rept    LeadParam
		count   int
		col     int
		keys    string
		want    string
		wantCol int
		beeps   int
	}{
		{"AnyCaseCommand", CmdCaseUp, LeadParamNone, 1, 1, "EuLx", "AbCde", 5, 0},
		{"OneMoreAfterACount", CmdCaseUp, LeadParamPInt, 2, 1, "Ux", "ABCDe", 4, 0},
		{"UpToTheEnd", CmdCaseUp, LeadParamPInt, 1, 5, "UUx", "abCDE", 6, 2},
		{"AfterAllOfTheLine", CmdCaseUp, LeadParamPIndef, 0, 1, "Lx", "ABCDE", 6, 1},
		{"Backwards", CmdCaseUp, LeadParamMinus, -1, 6, "ULx", "abcDE", 3, 0},
		{"BackwardsAfterACount", CmdCaseUp, LeadParamNInt, -2, 6, "Lx", "abcDE", 3, 0},
		{"BackToTheStart", CmdCaseUp, LeadParamNIndef, 0, 3, "Ux", "ABCDe", 1, 1},
		{"NothingToDo", CmdCaseUp, LeadParamPInt, 9, 1, "x", current, 1, 1},
		{"NotADitto", CmdCaseUp, LeadParamNone, 1, 1, "\"", "AbCDe", 2, 0},
		{"EitherDitto", CmdDittoUp, LeadParamNone, 1, 1, "'\"'x", "1B3De", 5, 0},
		{"DittoBackwards", CmdDittoDown, LeadParamMinus, -1, 4, "'\"x", "1BCDe", 1, 0},
		{"NotACaseChange", CmdDittoUp, LeadParamNone, 1, 1, "U", "1bCDe", 2, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, _, ft := commandFrame(t, above, current, below)
			editMode = modeOvertype
			line := frame.LineFromNumber(2)
			frame.Dot = text.MarkCreate(line, tc.col, frame.Dot)
			frame.Marks[text.MarkEquals] = text.MarkDestroy(frame.Marks[text.MarkEquals])
			frame.TextModified = false
			ft.TypeString(tc.keys)

			assert.True(t, caseDittoCommand(frame, tc.command, tc.rept, tc.count, false))

			assert.Equal(t, []string{above, tc.want, below}, frameText(frame))
			assert.Equal(t, tc.wantCol, frame.Dot.Col)
			assert.Equal(t, []int{int(tc.keys[len(tc.keys)-1])}, ft.keys, "the keys left")
			assert.Equal(t, tc.beeps, ft.beeps)
			did := tc.want != current
			assertCaseDittoMarks(t, frame, did, did, line, tc.col, tc.wantCol)
			if did {
				assert.Contains(t, ft.Rows(), tc.want)
			}
		})
	}
}
