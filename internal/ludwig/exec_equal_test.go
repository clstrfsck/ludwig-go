// Tests for the commands that test the text without changing it.

package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/files"
	"ludwig-go/internal/text"
)

// runAt runs command with Dot at at, a line number and a column, and returns
// whether it succeeded, checking that it left the text and Dot alone.
func runAt(t *testing.T, frame *Frame, ed *Editor, command string, at [2]int) bool {
	t.Helper()
	before := frameText(frame)
	frame.Dot = text.MarkCreate(frame.LineFromNumber(at[0]), at[1], frame.Dot)

	_, ok := runCommands(t, frame, ed, command)

	assert.Equal(t, before, frameText(frame), command)
	assert.Equal(t, at, [2]int{frame.Dot.Line.Number(), frame.Dot.Col}, "%s moves Dot", command)
	return ok
}

// TestComparisonsWithDot runs each command with Dot before, at and after what it
// compares it with.
func TestComparisonsWithDot(t *testing.T) {
	places := []struct {
		name              string
		command           string
		before, at, after [2]int
	}{
		{"Column", "eqc'3'", [2]int{1, 2}, [2]int{1, 3}, [2]int{1, 4}},
		{"EndOfLine", "eol", [2]int{2, 4}, [2]int{2, 5}, [2]int{2, 6}},
		{"MarkOnTheSameLine", "eqm'1'", [2]int{2, 2}, [2]int{2, 3}, [2]int{2, 4}},
		{"MarkOnAnotherLine", "eqm'1'", [2]int{1, 3}, [2]int{2, 3}, [2]int{3, 3}},
		{"EqualsMark", "eqm'='", [2]int{2, 1}, [2]int{2, 2}, [2]int{2, 3}},
		{"ModifiedMark", "eqm'%'", [2]int{1, 1}, [2]int{1, 2}, [2]int{1, 3}},
	}
	succeeds := []struct {
		prefix            string
		before, at, after bool
	}{
		{"", false, true, false},
		{"+", false, true, false},
		{"-", true, false, true},
		{">", false, true, true},
		{"<", true, true, false},
	}
	for _, place := range places {
		for _, want := range succeeds {
			command := want.prefix + place.command
			t.Run(place.name+"/"+command, func(t *testing.T) {
				frame, ed, ft := commandFrame(t, "abcdefgh", "abcd", "abcdefgh")
				for mark, at := range map[int][2]int{1: {2, 3}, text.MarkEquals: {2, 2}, text.MarkModified: {1, 2}} {
					frame.Marks[mark] = text.MarkCreate(frame.LineFromNumber(at[0]), at[1], frame.Marks[mark])
				}

				assert.Equal(t, want.before, runAt(t, frame, ed, command, place.before), "before")
				assert.Equal(t, want.at, runAt(t, frame, ed, command, place.at), "at")
				assert.Equal(t, want.after, runAt(t, frame, ed, command, place.after), "after")
				assert.Empty(t, ft.Shown())
			})
		}
	}
}

func TestComparisonsThatCannotSucceed(t *testing.T) {
	for _, tc := range []struct {
		command string
		message text.Error
	}{
		{"eqm'2'", ""},
		{"-eqm'2'", ""},
		{"eqm'x'", MsgIllegalMarkNumber},
		{"-eqm'x'", MsgIllegalMarkNumber},
		{"eqm$nosuch$", MsgNoSuchSpan},
		{"eqc'abc'", MsgInvalidInteger},
		{"-eqc'abc'", MsgInvalidInteger},
		{"eqc$nosuch$", MsgNoSuchSpan},
		{"eqs$nosuch$", MsgNoSuchSpan},
		{"-eqs$other$", MsgNoSuchSpan},
	} {
		frame, ed, ft := commandFrame(t, "nosuch text")

		assert.False(t, runAt(t, frame, ed, tc.command, [2]int{1, 1}), tc.command)
		assert.Equal(t, tc.message, ft.Shown(), tc.command)
	}
}

func TestEndOfPageAndFile(t *testing.T) {
	lastLine, nullLine := [2]int{2, 1}, [2]int{3, 1}
	for _, tc := range []struct {
		name     string
		hasInput bool
		allRead  bool
		eofAtEnd bool
	}{
		{"NoInputFile", false, false, true},
		{"InputAllRead", true, true, true},
		{"InputNotAllRead", true, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, _ := commandFrame(t, "one", "two")
			if tc.hasInput {
				frame.InputFile, frame.inputFile = 1, &files.File{EOF: tc.allRead}
			}

			assert.False(t, runAt(t, frame, ed, "eop", lastLine))
			assert.True(t, runAt(t, frame, ed, "-eop", lastLine))
			assert.True(t, runAt(t, frame, ed, "eop", nullLine))
			assert.False(t, runAt(t, frame, ed, "-eop", nullLine))
			assert.False(t, runAt(t, frame, ed, "eof", lastLine))
			assert.True(t, runAt(t, frame, ed, "-eof", lastLine))
			assert.Equal(t, tc.eofAtEnd, runAt(t, frame, ed, "eof", nullLine))
			assert.Equal(t, !tc.eofAtEnd, runAt(t, frame, ed, "-eof", nullLine))
		})
	}
}

func TestEqualStringUsesTheLastStringGiven(t *testing.T) {
	frame, ed, ft := commandFrame(t, "cat dog")
	cat, dog := [2]int{1, 1}, [2]int{1, 5}

	require.False(t, runAt(t, frame, ed, "eqs//", cat))
	assert.Equal(t, MsgNoDefaultStr, ft.Shown())

	assert.True(t, runAt(t, frame, ed, "eqs/dog/", dog))
	assert.True(t, runAt(t, frame, ed, "eqs//", dog))
	assert.False(t, runAt(t, frame, ed, "eqs//", cat))
	assert.True(t, runAt(t, frame, ed, "-eqs//", cat))

	assert.False(t, runAt(t, frame, ed, "eqs/cat/", dog))
	assert.True(t, runAt(t, frame, ed, "eqs//", cat), "it is kept even when it does not match")
}
