package ludwig

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/text"
)

// placeInFrame gives a mark's frame, line and column.
func placeInFrame(m *text.Mark) string {
	if m == nil {
		return "unset"
	}
	return fmt.Sprintf("%s %d,%d", frameOf(m.Line.Frame()).Span.Name, m.Line.Number(), m.Col)
}

// markPlaces gives the places of the ends of span S, if there is one, and of
// mark 2.
func markPlaces(frame *Frame) []string {
	places := []string{placeInFrame(frame.Marks[2])}
	if span, ok := spans.find("S"); ok {
		places = append(places, placeInFrame(span.MarkOne), placeInFrame(span.MarkTwo))
	}
	return places
}

func runUndoStep(t *testing.T, frame *Frame, ed *Editor, commands string) *Frame {
	t.Helper()
	text.BeginStep(frame.Frame)
	frame, ok := runCommands(t, frame, ed, commands)
	text.EndStep()
	require.True(t, ok, "%q", commands)
	return frame
}

func TestUndoPutsMarksAndSpansBack(t *testing.T) {
	const inALine, overLines = "2J M 3J SD's'", "2J M A 2J SD's'"
	for _, tc := range []struct {
		name     string
		setup    string
		commands string
	}{
		{"TypingBeforeAMark", "3J 2M -3J", "I'ab'"},
		{"DeletingBeforeAMark", "3J 2M -3J", "2D"},
		{"KillingAMarksLine", "A 3J 2M", "K"},
		{"SplittingAMarksLine", "A 3J 2M -J", "SL"},
		{"FillingAMarksLine", "A 2J 2M -A", "EP'M=(1,5)' YF"},
		{"SwappingAMarksLine", "A 3J 2M", "SW"},
		{"TypingBeforeASpan", inALine + " -5J", "I'ab'"},
		{"DeletingASpansText", inALine + " -3J", "3D"},
		{"KillingASpansLine", inALine, "K"},
		{"KillingASpansLines", overLines + " -A", "3K"},
		{"KillingASpansFirstLine", overLines + " -A", "K"},
		{"ReplacingInASpan", overLines + " -A 0J", ">R'foo'longer'"},
		{"TransferringASpan", inALine + " 2A", "ST's'"},
		{"TransferringASpanOverLines", overLines + " 2A", "ST's'"},
		{"TransferringASpanOfWholeLines", "M 2A SD's' A", "ST's'"},
		{"AssigningToASpan", inALine + " 2A", "SA's'hello'"},
		{"AssigningToASpanOverLines", overLines + " 2A", "SA's'hello'"},
		{"TransferringAfterAddingLines", overLines + " -A", "2L 4A ST's' I'x'"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Cleanup(text.EndStep)
			frame, ed, ft := commandFrame(t, "a foo b", "foo foo c", "third line", "last foo", "fifth")
			frame, ok := runCommands(t, frame, ed, tc.setup)
			require.True(t, ok, "setup %q: %q", tc.setup, ft.Shown())
			before := markPlaces(frame)
			frame = runUndoStep(t, frame, ed, tc.commands)
			after := markPlaces(frame)
			require.NotEqual(t, before, after)

			for range 2 {
				require.True(t, frame.Undo())
				assert.Equal(t, before, markPlaces(frame), "after undo")
				require.True(t, frame.Redo())
				assert.Equal(t, after, markPlaces(frame), "after redo")
			}
		})
	}
}

func TestUndoLeavesMarksThatAStepSet(t *testing.T) {
	for _, tc := range []struct {
		name     string
		commands string
		want     []string
	}{
		{"AMark", "2M I'x'", []string{"LUDWIG 1,1", "LUDWIG 2,2", "LUDWIG 2,5"}},
		{"AMarkMovedFirst", "I'x' 2A 2M", []string{"LUDWIG 3,1", "LUDWIG 2,2", "LUDWIG 2,5"}},
		{"AMarkRemoved", "I'x' -2M", []string{"unset", "LUDWIG 2,2", "LUDWIG 2,5"}},
		{"ASpan", "A I'x' M 2J SD's'", []string{"LUDWIG 1,4", "LUDWIG 2,2", "LUDWIG 2,4"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Cleanup(text.EndStep)
			frame, ed, _ := commandFrame(t, "a foo b", "foo foo c", "third line")
			frame, ok := runCommands(t, frame, ed, "3J 2M A J M 3J SD's' -A")
			require.True(t, ok)
			require.Equal(t, []string{"LUDWIG 1,4", "LUDWIG 2,2", "LUDWIG 2,5"}, markPlaces(frame))
			frame = runUndoStep(t, frame, ed, tc.commands)
			require.True(t, frame.Undo())
			assert.Equal(t, tc.want, markPlaces(frame))
		})
	}
}

// TestNamingAFrameMovesNoMarks checks that a frame's own two marks, which are put
// at its ends whenever it is named, take up none of its history.
func TestNamingAFrameMovesNoMarks(t *testing.T) {
	t.Cleanup(text.EndStep)
	frame, ed, _ := commandFrame(t, "one", "two")
	frame, ok := runCommands(t, frame, ed, "A ED'other' ER")
	require.True(t, ok)
	// Room for the change, but not for a mark as well.
	frame.SpaceLimit = 150
	frame = runUndoStep(t, frame, ed, "I'x' ED'LUDWIG' ED'other' ED'LUDWIG'")
	assert.Equal(t, []string{"one", "xtwo"}, frameText(frame))
	assert.Equal(t, 1, frame.History.Steps())
}

func TestASpanRunsAfterUndo(t *testing.T) {
	t.Cleanup(text.EndStep)
	frame, ed, _ := commandFrame(t, "target", "I'one'", "A I'two'", "end")
	frame, ok := runCommands(t, frame, ed, "A M 2A SD's' -2A")
	require.True(t, ok)
	frame = runUndoStep(t, frame, ed, "2K")
	require.Equal(t, []string{"target", "end"}, frameText(frame))
	require.True(t, frame.Undo())

	frame = runUndoStep(t, frame, ed, "-A EX's'")
	assert.Equal(t, []string{"onetarget", "twoI'one'", "A I'two'", "end"}, frameText(frame))
}

// TestUndoOfATransferBetweenFrames undoes ST in the frame that the span went to
// and the one it came from, in either order.
func TestUndoOfATransferBetweenFrames(t *testing.T) {
	for _, sourceFirst := range []bool{false, true} {
		t.Run(fmt.Sprintf("SourceFirst=%v", sourceFirst), func(t *testing.T) {
			t.Cleanup(text.EndStep)
			from, ed, _ := commandFrame(t, "a foo b", "foo foo c", "third line")
			to, ok := runCommands(t, from, ed, "2J M A 2J SD's' ED'other' I'target'")
			require.True(t, ok)
			require.NotSame(t, from, to)
			before := markPlaces(from)
			require.Equal(t, []string{"unset", "LUDWIG 1,3", "LUDWIG 2,3"}, before)
			runUndoStep(t, to, ed, "ST's'")
			require.Equal(t, []string{"unset", "OTHER 1,7", "OTHER 2,3"}, markPlaces(from))

			frames := []*Frame{to, from}
			if sourceFirst {
				frames = []*Frame{from, to}
			}
			for _, f := range frames {
				require.True(t, f.Undo())
			}
			assert.Equal(t, before, markPlaces(from))
			assert.Equal(t, []string{"a foo b", "foo foo c", "third line"}, frameText(from))
		})
	}
}
