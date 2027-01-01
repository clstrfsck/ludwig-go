package ludwig

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

func TestMoveDotByLineAndColumn(t *testing.T) {
	for _, tc := range []struct {
		position string
		want     [2]int
	}{
		{"+2,5", [2]int{5, 5}},
		{"-2,5", [2]int{1, 5}},
		{"+0,5", [2]int{3, 5}},
		{"-0,5", [2]int{3, 5}},
		{"2,5", [2]int{2, 5}},
		{"+1,+5", [2]int{4, 9}},
		{"+1,-3", [2]int{4, 1}},
		{"+1,+0", [2]int{4, 4}},
		{"1,1", [2]int{1, 1}},
		{" +1 , 5 ", [2]int{4, 5}},
		{"+3,1", [2]int{6, 1}},
		{"6,7", [2]int{6, 7}},
		{fmt.Sprintf("+0,%d", text.MaxStrLenP), [2]int{3, text.MaxStrLenP}},
	} {
		t.Run(tc.position, func(t *testing.T) {
			frame, ed, ft := commandFrame(t, "one", "two", "three", "four", "five")
			frame.Dot = text.MarkCreate(frame.LineFromNumber(3), 4, frame.Dot)

			frame, ok := runCommands(t, frame, ed, "UM/"+tc.position+"/")

			assert.True(t, ok)
			assertMarkAt(t, frame.Dot, frame.LineFromNumber(tc.want[0]), tc.want[1])
			assertMarkAt(t, frame.Marks[text.MarkEquals], frame.LineFromNumber(3), 4)
			assert.Equal(t, []string{"one", "two", "three", "four", "five"}, frameText(frame))
			assert.Empty(t, ft.Shown())
		})
	}
}

func TestMoveDotThatFailsMovesNothing(t *testing.T) {
	for _, tc := range []struct {
		command string
		message text.Error
	}{
		{"UM/+4,1/", ""},
		{"UM/-3,1/", ""},
		{"UM/0,1/", ""},
		{"UM/7,1/", ""},
		{"UM/+1,0/", ""},
		{"UM/+1,-4/", ""},
		{fmt.Sprintf("UM/+1,%d/", text.MaxStrLenP+1), ""},
		{fmt.Sprintf("UM/+%d,1/", maxInt), ""},
		{fmt.Sprintf("UM/1,+%d/", maxInt), ""},
		{"UM//", MsgInvalidPosition},
		{"UM/2/", MsgInvalidPosition},
		{"UM/2,/", MsgInvalidPosition},
		{"UM/,2/", MsgInvalidPosition},
		{"UM/+,2/", MsgInvalidPosition},
		{"UM/1,2,3/", MsgInvalidPosition},
		{"UM/one,2/", MsgInvalidPosition},
		{"UM$nosuch$", MsgNoSuchSpan},
	} {
		t.Run(tc.command, func(t *testing.T) {
			frame, ed, ft := commandFrame(t, "one", "two", "three", "four", "five")
			frame.Dot = text.MarkCreate(frame.LineFromNumber(3), 4, frame.Dot)
			equals := text.MarkCreate(frame.LineFromNumber(2), 2, frame.Marks[text.MarkEquals])
			frame.Marks[text.MarkEquals] = equals

			frame, ok := runCommands(t, frame, ed, tc.command)

			assert.False(t, ok)
			assertMarkAt(t, frame.Dot, frame.LineFromNumber(3), 4)
			assertMarkAt(t, frame.Marks[text.MarkEquals], frame.LineFromNumber(2), 2)
			assert.Equal(t, tc.message, ft.Shown())
		})
	}
}

func TestMoveDotTakesNoLeadingParameter(t *testing.T) {
	for _, lead := range []string{"+", "-", "2", "-2", ">", "<", "="} {
		frame, ed, _ := commandFrame(t, "one", "two")

		frame, ok := runCommands(t, frame, ed, lead+"UM/2,1/")

		assert.False(t, ok, lead)
		assert.Equal(t, 1, frame.Dot.Line.Number(), lead)
	}
}

func TestDeletingToWhereDotWasMovedFrom(t *testing.T) {
	for _, set := range []struct {
		name, commands string
		old            bool
	}{
		{"old", "UM/+2,3/ =D", true},
		{"current", "UM/+2,3/ =DC", false},
	} {
		t.Run(set.name, func(t *testing.T) {
			frame, ed, _ := commandFrame(t, "one", "two", "three")
			loadCommands(set.old)
			frame.Dot.Col = 2

			frame, ok := runCommands(t, frame, ed, set.commands)

			assert.True(t, ok)
			assert.Equal(t, []string{"oree"}, frameText(frame))
		})
	}
}

func TestMoveDotAsksForThePosition(t *testing.T) {
	frame, ed, ft := commandFrame(t, "one", "two", "three")
	CmdTable.Prompts[PositionPrompt] = "Pos    :"

	screens, frame, ok := runAnswering(t, frame, ed, ft, "UM&&", "+2,4\r")

	assert.True(t, ok)
	require.NotEmpty(t, screens)
	assert.Contains(t, screens[0], "Pos    :")
	assertMarkAt(t, frame.Dot, frame.LineFromNumber(3), 4)
}

func TestMoveDotDoesAsAClickDoes(t *testing.T) {
	clicked, _, ft := commandFrame(t, "one", "two", "three")
	clicked.Dot.Col = 2
	Screen.Fixup(clicked)
	row := clicked.LineFromNumber(3).ScrRowNr()
	require.NoError(t, mouseCommand(clicked, terminal.Mouse{X: 9, Y: row}))
	require.Zero(t, ft.beeps)
	dot, equals := *clicked.Dot, *clicked.Marks[text.MarkEquals]
	want := [4]int{dot.Line.Number(), dot.Col, equals.Line.Number(), equals.Col}

	moved, ed, _ := commandFrame(t, "one", "two", "three")
	moved.Dot.Col = 2
	moved, ok := runCommands(t, moved, ed, "UM/+2,9/")

	assert.True(t, ok)
	dot, equals = *moved.Dot, *moved.Marks[text.MarkEquals]
	assert.Equal(t, want, [4]int{dot.Line.Number(), dot.Col, equals.Line.Number(), equals.Col})
}
