package text

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// requireTrimmed checks that frame's space adds up to space, and that no
// line but Dot's and the null line has notable slack.
func requireTrimmed(t *testing.T, frame *Frame, space int) {
	t.Helper()
	require.Equal(t, space, spaceInUse(frame), "space should stay accounted for")
	for line := range frame.Lines() {
		if line != frame.Dot.Line && line != frame.LastLine() {
			require.LessOrEqual(t, line.Len()-line.Used, max(10, line.Used/8), "line %d", line.Number())
		}
	}
}

// insertStep inserts s at the start of line in a step of its own.
func insertStep(t *testing.T, line *Line, s string) {
	t.Helper()
	BeginStep(line.Frame())
	require.True(t, Insert(false, 1, NewStrFrom(s), len(s), &Mark{Line: line, Col: 1}))
	EndStep()
}

func TestTrimSlack(t *testing.T) {
	t.Cleanup(EndStep)
	long := strings.Repeat("x", 1000)

	t.Run("LinesAwayFromDot", func(t *testing.T) {
		frame := loadedFrame("one", "two")
		space := spaceInUse(frame)
		two := frame.LineFromNumber(2)

		insertStep(t, two, long)

		assert.Equal(t, 1003, two.Len())
		assert.Equal(t, long+"two", two.text())
		assert.Equal(t, space, spaceInUse(frame))
		assert.Empty(t, frame.slack)
		assert.NotContains(t, slackFrames, frame)
	})

	t.Run("DotsLineOnceDotLeavesIt", func(t *testing.T) {
		frame := loadedFrame("one", "two")
		space := spaceInUse(frame)
		one, two := frame.LineFromNumber(1), frame.LineFromNumber(2)

		insertStep(t, one, long)
		grown := one.Len()
		require.Greater(t, grown, one.Used)

		BeginStep(frame)
		frame.Dot = MarkCreate(two, 1, frame.Dot)
		frame.Dot = MarkCreate(one, 1, frame.Dot)
		EndStep()
		assert.Equal(t, grown, one.Len(), "Dot came back before the step ended")

		BeginStep(frame)
		frame.Dot = MarkCreate(two, 1, frame.Dot)
		assert.Equal(t, grown, one.Len(), "the step has not ended")
		EndStep()
		assert.Equal(t, one.Used, one.Len())
		assert.Equal(t, space, spaceInUse(frame))
	})

	t.Run("AfterDeleting", func(t *testing.T) {
		for name, remove := range map[string]func(line *Line){
			"Remove": func(line *Line) {
				Remove(&Mark{Line: line, Col: 11}, &Mark{Line: line, Col: 1001})
			},
			"DeleteChars": func(line *Line) {
				DeleteChars(&Mark{Line: line, Col: 11}, 990)
			},
			"Overtype": func(line *Line) {
				Overtype(false, 990, NewStrFrom(" "), 1, &Mark{Line: line, Col: 11})
			},
			"SplitLine": func(line *Line) {
				_, err := SplitLine(&Mark{Line: line, Col: 11}, 1, nil)
				require.NoError(t, err)
			},
		} {
			t.Run(name, func(t *testing.T) {
				frame := loadedFrame("one", long)
				space := spaceInUse(frame)
				line := frame.LineFromNumber(2)

				BeginStep(frame)
				remove(line)
				assert.Equal(t, 1000, line.Len())
				EndStep()

				assert.Equal(t, long[:10], frame.LineFromNumber(2).text())
				requireTrimmed(t, frame, space)
			})
		}
	})

	t.Run("ASmallDeletionKeepsTheBuffer", func(t *testing.T) {
		frame := loadedFrame("one", long)
		line := frame.LineFromNumber(2)
		BeginStep(frame)
		DeleteChars(&Mark{Line: line, Col: 1}, 5)
		EndStep()
		assert.Equal(t, 1000, line.Len(), "it is still a piece of its block")
	})

	t.Run("NotALineThatLeftTheFrame", func(t *testing.T) {
		frame, other := loadedFrame("one", "two", "three"), loadedFrame("other")
		space, otherSpace := spaceInUse(frame), spaceInUse(other)
		gone, moved := frame.LineFromNumber(2), frame.LineFromNumber(3)

		BeginStep(frame)
		for _, line := range []*Line{gone, moved} {
			require.True(t, Insert(false, 1, NewStrFrom(long), len(long), &Mark{Line: line, Col: 1}))
		}
		grown := gone.Len()
		LinesExtract(gone, moved)
		LinesInject([]*Line{moved}, other.LastLine())
		EndStep()

		assert.Equal(t, grown, gone.Len(), "a line in no frame is left alone")
		assert.Equal(t, space, spaceInUse(frame))
		assert.Empty(t, frame.slack)
		assert.Equal(t, moved.Used, moved.Len(), "its new frame trims it")
		assert.Equal(t, otherSpace, spaceInUse(other))
	})

	t.Run("AfterUndoAndRedo", func(t *testing.T) {
		frame := loadedFrame("one", "two")
		space := spaceInUse(frame)
		insertStep(t, frame.LineFromNumber(2), long)
		for _, step := range []func() bool{frame.Undo, frame.Redo} {
			BeginStep(frame)
			require.True(t, step())
			EndStep()
			requireTrimmed(t, frame, space)
		}
	})

	t.Run("AWideLineNarrowsAgain", func(t *testing.T) {
		frame := loadedFrame("one", "ж"+long)
		line := frame.LineFromNumber(2)
		BeginStep(frame)
		DeleteChars(&Mark{Line: line, Col: 1}, 900)
		EndStep()
		assert.False(t, line.Str.isWide())
		assert.Equal(t, long[:101], line.text())
	})

	t.Run("NotTheNullLine", func(t *testing.T) {
		frame := loadedFrame("one")
		eop := frame.LastLine()
		eop.ChangeLength(40)
		eop.Str.Assign("<End of File>")
		BeginStep(frame)
		eop.noteSlack()
		eop.listSlack()
		EndStep()
		assert.Equal(t, 50, eop.Len())
	})

	t.Run("WithNoHistory", func(t *testing.T) {
		frame := loadedFrame("one", "two")
		frame.History = nil
		insertStep(t, frame.LineFromNumber(2), long)
		assert.Equal(t, 1003, frame.LineFromNumber(2).Len())
	})
}
