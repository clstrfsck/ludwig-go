package text

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// historyFrame returns a frame of the given lines that keeps a history.
func historyFrame(lines ...string) (*Frame, []*Line) {
	frame, ls := contentLinesFrame(lines)
	frame.History = NewHistory()
	frame.Dot = MarkCreate(ls[0], 1, nil)
	return frame, ls
}

// kinds returns the kinds of the changes in the step open in frame.
func kinds(t *testing.T, frame *Frame) []changeKind {
	t.Helper()
	require.NotNil(t, frame.History.open, "a step should be open")
	var got []changeKind
	for _, c := range frame.History.open.changes {
		got = append(got, c.kind)
	}
	return got
}

func TestHistoryRecords(t *testing.T) {
	t.Cleanup(EndStep)

	t.Run("ARunOfInsertsOnOneLine", func(t *testing.T) {
		frame, lines := historyFrame("abc")
		BeginStep(frame)
		for range 3 {
			require.True(t, Insert(false, 1, NewStrFrom("x"), 1, &Mark{Line: lines[0], Col: 2}))
		}
		assert.Equal(t, []changeKind{lineChanged}, kinds(t, frame))
		assert.Equal(t, []string{"abc"}, frame.History.open.changes[0].texts)
	})

	t.Run("ASplit", func(t *testing.T) {
		frame, lines := historyFrame("abcdef")
		BeginStep(frame)
		_, err := SplitLine(&Mark{Line: lines[0], Col: 4}, 1, nil)
		require.NoError(t, err)
		assert.Equal(t, []changeKind{lineChanged, linesInjected}, kinds(t, frame))
	})

	t.Run("ARemoveAcrossLines", func(t *testing.T) {
		frame, lines := historyFrame("one", "two", "three")
		BeginStep(frame)
		require.True(t, Remove(&Mark{Line: lines[0], Col: 2}, &Mark{Line: lines[2], Col: 3}))
		got := kinds(t, frame)
		assert.Contains(t, got, linesExtracted)
		extracted := frame.History.open.changes[len(got)-1]
		assert.Equal(t, 1, extracted.line)
		assert.Equal(t, []string{"one", "two"}, extracted.texts)
	})

	t.Run("DeletingCharacters", func(t *testing.T) {
		frame, lines := historyFrame("abcdef")
		BeginStep(frame)
		DeleteChars(&Mark{Line: lines[0], Col: 2}, 2)
		DeleteChars(&Mark{Line: lines[0], Col: 20}, 2)
		assert.Equal(t, []changeKind{lineChanged}, kinds(t, frame))
	})

	t.Run("EachStepIsKept", func(t *testing.T) {
		frame, lines := historyFrame("abc")
		for range 2 {
			BeginStep(frame)
			require.True(t, Insert(false, 1, NewStrFrom("x"), 1, &Mark{Line: lines[0], Col: 1}))
		}
		BeginStep(frame)
		EndStep()
		assert.Equal(t, 2, frame.History.Steps(), "a step with no changes is not kept")
	})

	t.Run("TheStartingFramesDotIsFromTheStart", func(t *testing.T) {
		frame, lines := historyFrame("abc", "def")
		BeginStep(frame)
		frame.Dot = MarkCreate(lines[1], 3, frame.Dot)
		require.True(t, Insert(false, 1, NewStrFrom("x"), 1, frame.Dot))
		assert.Equal(t, position{line: 1, col: 1}, frame.History.open.before.dot)
	})

	t.Run("AChangeOutsideAStepClearsTheHistory", func(t *testing.T) {
		frame, lines := historyFrame("abc")
		BeginStep(frame)
		require.True(t, Insert(false, 1, NewStrFrom("x"), 1, &Mark{Line: lines[0], Col: 1}))
		EndStep()
		require.Equal(t, 1, frame.History.Steps())

		require.True(t, Insert(false, 1, NewStrFrom("x"), 1, &Mark{Line: lines[0], Col: 1}))
		assert.Zero(t, frame.History.Steps())
	})

	t.Run("NothingWithoutHistory", func(t *testing.T) {
		frame, lines := historyFrame("abc")
		BeginStep(frame)
		WithoutHistory(func() {
			first, last := LinesCreate(2)
			LinesInject(first, last, lines[0])
		})
		EndStep()
		assert.Zero(t, frame.History.Steps())
	})

	t.Run("NothingForAFrameWithNoHistory", func(t *testing.T) {
		frame, lines := contentLinesFrame([]string{"abc"})
		BeginStep(frame)
		require.True(t, Insert(false, 1, NewStrFrom("x"), 1, &Mark{Line: lines[0], Col: 1}))
		EndStep()
		assert.Nil(t, frame.History)
	})
}
