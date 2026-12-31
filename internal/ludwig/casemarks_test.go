// Tests for changing the case of the text between Dot and a mark.

package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/text"
)

func TestCaseChangeToAMark(t *testing.T) {
	tests := []struct {
		name     string
		lines    []string
		commands string
		want     []string
		line     int
		col      int
	}{
		{"BackToEquals", []string{"one two"}, "J 3J =*U", []string{"oNE two"}, 1, 2},
		{"OnToAUserMark", []string{"one two"}, "3J 2M <J @2*U", []string{"ONE two"}, 1, 4},
		{"AMarkOnAnotherLine", []string{"one", "two", "", "three", "four"}, "J 1M 3A J @1*U", []string{"oNE", "TWO", "", "Three", "four"}, 1, 2},
		{"Lower", []string{"ONE", "TWO"}, "J 1M A J @1*L", []string{"One", "tWO"}, 1, 2},
		{"EditStartsAWordOnEachLine", []string{"one TWO", "three"}, "1M A >J @1*E", []string{"One Two", "Three"}, 1, 1},
		{"EditGoesOnWithTheWordBefore", []string{"oNE TWO"}, "J 6J =*E", []string{"one Two"}, 1, 2},
		{"TheBracketedGroup", []string{"f(a, b) x"}, "J @)*U", []string{"f(A, B) x"}, 1, 8},
		{"TheModifiedMark", []string{"one two"}, "3J I'x' <J %*U", []string{"ONEX two"}, 1, 5},
		{"EqualsIsWhereDotWas", []string{"one two"}, "J 3J =*U =*L", []string{"one two"}, 1, 5},
		{"BothEndsPastTheText", []string{"one", "two"}, "8J 1M A 8J @1*U", []string{"one", "TWO"}, 1, 9},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, ft := commandFrame(t, tc.lines...)

			frame, ok := runCommands(t, frame, ed, tc.commands)

			require.True(t, ok, "message: %q", ft.Shown())
			assert.Equal(t, tc.want, frameText(frame))
			assert.Equal(t, tc.line, frame.Dot.Line.Number(), "Dot's line")
			assert.Equal(t, tc.col, frame.Dot.Col, "Dot's column")
			assert.True(t, frame.TextModified)
			assertMarkAt(t, frame.Marks[text.MarkModified], frame.Dot.Line, tc.col)
			assert.Zero(t, strayMarks(frame))
		})
	}
}

func TestCaseChangeFromTheNullLine(t *testing.T) {
	frame, ed, ft := commandFrame(t, "one", "two")
	frame.Dot = text.MarkCreate(frame.LastLine(), 5, frame.Dot)
	frame.Marks[1] = text.MarkCreate(frame.FirstLine(), 1, frame.Marks[1])

	frame, ok := runCommands(t, frame, ed, "@1*U =*L")

	require.True(t, ok, "message: %q", ft.Shown())
	assert.Equal(t, []string{"one", "two"}, frameText(frame))
	assert.Same(t, frame.LastLine(), frame.Dot.Line, "no line is added")
	assert.Equal(t, 5, frame.Dot.Col)
}

func TestCaseChangeToAMarkAtDotChangesNothing(t *testing.T) {
	frame, ed, ft := commandFrame(t, "one")
	frame.TextModified = false

	frame, ok := runCommands(t, frame, ed, "1M @1*U")

	require.True(t, ok, "message: %q", ft.Shown())
	assert.Equal(t, []string{"one"}, frameText(frame))
	assert.False(t, frame.TextModified)
}

func TestCaseChangeToAMarkThatIsNotSet(t *testing.T) {
	frame, ed, ft := commandFrame(t, "one")

	_, ok := runCommands(t, frame, ed, "@3*U")

	assert.False(t, ok)
	assert.Equal(t, MsgMarkNotDefined, ft.Shown())
}

func TestCaseChangeToAMarkIsUndoneInOneStep(t *testing.T) {
	frame, ed, _ := commandFrame(t, "one", "two")
	frame, ok := runStep(t, frame, ed, "1M A 3J @1*U")
	require.True(t, ok)
	require.Equal(t, []string{"ONE", "TWO"}, frameText(frame))

	assert.True(t, userUndo(frame, LeadParamNone, 1))

	assert.Equal(t, []string{"one", "two"}, frameText(frame))
}

func TestCaseChangeOfTheSelection(t *testing.T) {
	frame, ed, ft := selectionFrameOf(t, [2]int{2, 1}, [2]int{3, 2}, "one", "two")

	ft.keys = []int{'L'}
	frame, ok := ed.Execute(frame, CmdCaseUp, LeadParamMarker, text.MarkEquals, nil, false)

	require.True(t, ok)
	assert.Len(t, ft.keys, 1, "it does not wait for another U, L or E")
	assert.Equal(t, []string{"oNE", "TWo"}, frameText(frame))
}

func TestDittoTakesNoMark(t *testing.T) {
	frame, ed, _ := commandFrame(t, "one", "two")

	_, ok := runCommands(t, frame, ed, "A =\"")

	assert.False(t, ok)
	assert.Equal(t, []string{"one", "two"}, frameText(frame))
}
