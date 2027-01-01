package text

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// at is the place of a mark on a real line.
func at(line, col int) position {
	return position{line: line, col: col}
}

func positionsOf(frame *Frame, marks []*Mark) []position {
	places := make([]position, len(marks))
	for i, m := range marks {
		places[i] = frame.positionOf(m)
	}
	return places
}

// inStep runs edit as a step of its own.
func inStep(frame *Frame, edit func()) {
	BeginStep(frame)
	edit()
	EndStep()
}

// insertAt inserts s, as typing it at a place does.
func insertAt(t *testing.T, frame *Frame, line, col int, s string) {
	t.Helper()
	require.True(t, Insert(true, 1, NewStrFrom(s), len(s), &Mark{Line: frame.LineFromNumber(line), Col: col}))
}

func TestUndoPutsMarksBack(t *testing.T) {
	t.Cleanup(EndStep)
	// remove removes the text between two places.
	remove := func(line1, col1, line2, col2 int) func(*testing.T, *Frame) {
		return func(t *testing.T, frame *Frame) {
			on := marksOn(frame)
			from, to := on(line1, col1), on(line2, col2)
			require.True(t, Remove(from, to))
			MarkDestroy(from)
			MarkDestroy(to)
		}
	}
	insert := func(line, col int, s string) func(*testing.T, *Frame) {
		return func(t *testing.T, frame *Frame) { insertAt(t, frame, line, col, s) }
	}
	split := func(line, col, newCol int) func(*testing.T, *Frame) {
		return func(t *testing.T, frame *Frame) {
			mark := marksOn(frame)(line, col)
			equals, err := SplitLine(mark, newCol, nil)
			require.NoError(t, err)
			MarkDestroy(equals)
			MarkDestroy(mark)
		}
	}
	move := func(copying bool, line1, col1, line2, col2, toLine, toCol int) func(*testing.T, *Frame) {
		return func(t *testing.T, frame *Frame) {
			on := marksOn(frame)
			marks := []*Mark{on(line1, col1), on(line2, col2), on(toLine, toCol)}
			start, end, err := Move(copying, 1, marks[0], marks[1], marks[2], nil, nil)
			require.NoError(t, err)
			for _, m := range append(marks, start, end) {
				MarkDestroy(m)
			}
		}
	}
	kill := func(first, last int) func(*testing.T, *Frame) {
		return func(_ *testing.T, frame *Frame) {
			from, to := frame.LineFromNumber(first), frame.LineFromNumber(last)
			MarksSqueeze(from, 1, to.Next(), 1)
			LinesExtract(from, to)
		}
	}
	null := position{line: 5, col: 3, atEOP: true}

	for _, tc := range []struct {
		name  string
		marks []position
		edit  func(*testing.T, *Frame)
		want  []position
	}{
		{"Insert", []position{at(1, 2), at(1, 3), at(1, 6), at(1, 40)}, insert(1, 3, "ab"),
			[]position{at(1, 2), at(1, 5), at(1, 8), at(1, 42)}},
		{"Delete", []position{at(1, 2), at(1, 3), at(1, 4), at(1, 5), at(1, 7)}, remove(1, 3, 1, 5),
			[]position{at(1, 2), at(1, 3), at(1, 3), at(1, 3), at(1, 5)}},
		{"Overtype", []position{at(1, 2), at(1, 3), at(1, 4), at(1, 9)}, func(t *testing.T, frame *Frame) {
			require.True(t, Overtype(true, 1, NewStrFrom("xy"), 2, &Mark{Line: frame.FirstLine(), Col: 3}))
		}, []position{at(1, 2), at(1, 3), at(1, 4), at(1, 9)}},
		{"KillLines", []position{at(1, 2), at(2, 4), at(3, 1), at(4, 3)}, kill(2, 3),
			[]position{at(1, 2), at(2, 1), at(2, 1), at(2, 3)}},
		{"KillTheLastLine", []position{at(4, 4), null}, kill(4, 4),
			[]position{{line: 4, col: 1, atEOP: true}, {line: 4, col: 3, atEOP: true}}},
		{"SplitMovingTheEndDown", []position{at(2, 2), at(2, 5), at(2, 8), at(3, 1)}, split(2, 5, 3),
			[]position{at(2, 2), at(3, 3), at(3, 6), at(4, 1)}},
		{"Join", []position{at(1, 9), at(2, 1), at(2, 3), at(3, 2)}, remove(1, 8, 2, 1),
			[]position{at(1, 8), at(1, 8), at(1, 10), at(2, 2)}},
		{"RemoveAcrossLines", []position{at(1, 2), at(1, 5), at(2, 2), at(3, 4), at(3, 8)}, remove(1, 3, 3, 5),
			[]position{at(1, 2), at(1, 3), at(1, 3), at(1, 3), at(1, 6)}},
		{"MoveAcrossLines", []position{at(1, 5), at(2, 2), at(3, 2), at(4, 7)}, move(false, 1, 3, 3, 2, 4, 5),
			nil},
		{"CopyAcrossLines", []position{at(1, 5), at(2, 2), at(4, 7)}, move(true, 1, 3, 3, 2, 4, 5),
			[]position{at(1, 5), at(2, 2), at(6, 4)}},
		{"RealizeNull", []position{null}, func(_ *testing.T, frame *Frame) { frame.LastLine().RealizeNull() },
			[]position{at(5, 3)}},
		{"InsertOnTheNullLine", []position{null}, insert(5, 1, "new"), []position{at(5, 6)}},
		{"AfterLinesAreAddedAbove", []position{at(3, 4)}, func(t *testing.T, frame *Frame) {
			LinesInject(LinesCreate(2), frame.FirstLine())
			insertAt(t, frame, 5, 1, "ab")
		}, []position{at(5, 6)}},
		{"AfterLinesAreTakenOutAbove", []position{at(4, 4)}, func(t *testing.T, frame *Frame) {
			kill(1, 2)(t, frame)
			insertAt(t, frame, 2, 1, "ab")
		}, []position{at(2, 6)}},
		{"ToALineTheStepAdded", []position{at(2, 6)}, func(t *testing.T, frame *Frame) {
			split(2, 5, 1)(t, frame)
			kill(3, 3)(t, frame)
		}, []position{at(3, 1)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame := loadedFrame("a foo b", "foo foo c", "third line", "last foo")
			var marks []*Mark
			for _, p := range tc.marks {
				marks = append(marks, SetMark(frame.LineFromNumber(p.line), p.col, nil))
			}
			inStep(frame, func() { tc.edit(t, frame) })
			after := positionsOf(frame, marks)
			if tc.want != nil {
				require.Equal(t, tc.want, after)
			}
			for range 2 {
				require.True(t, frame.Undo())
				assert.Equal(t, tc.marks, positionsOf(frame, marks), "after undo")
				require.True(t, frame.Redo())
				assert.Equal(t, after, positionsOf(frame, marks), "after redo")
			}
		})
	}

	t.Run("SplitMovingTheFrontUp", func(t *testing.T) {
		frame := loadedFrame("first", "ab"+strings.Repeat(" word", 20))
		frame.LineFromNumber(2).SetScrRowNr(1)
		before := []position{at(2, 1), at(2, 2), at(2, 3), at(2, 30)}
		var marks []*Mark
		for _, p := range before {
			marks = append(marks, SetMark(frame.LineFromNumber(p.line), p.col, nil))
		}
		inStep(frame, func() {
			_, err := SplitLine(marks[2], 1, nil)
			require.NoError(t, err)
		})
		after := positionsOf(frame, marks)
		require.Equal(t, []position{at(2, 1), at(2, 2), at(3, 1), at(3, 28)}, after)
		for range 2 {
			require.True(t, frame.Undo())
			assert.Equal(t, before, positionsOf(frame, marks), "after undo")
			require.True(t, frame.Redo())
			assert.Equal(t, after, positionsOf(frame, marks), "after redo")
		}
	})

	t.Run("FittingTabs", func(t *testing.T) {
		frame := loadedFrame("a\tb")
		mark := SetMark(frame.FirstLine(), 5, nil)
		inStep(frame, func() { insertAt(t, frame, 1, 1, "x") })
		require.Equal(t, at(1, 5), frame.positionOf(mark), "the tab takes up what was inserted")
		inStep(frame, func() { insertAt(t, frame, 1, 1, "yyy") })
		after := frame.positionOf(mark)
		require.Equal(t, at(1, 9), after)
		require.True(t, frame.Undo())
		assert.Equal(t, at(1, 5), frame.positionOf(mark))
		require.True(t, frame.Undo())
		assert.Equal(t, at(1, 5), frame.positionOf(mark))
		require.True(t, frame.Redo())
		require.True(t, frame.Redo())
		assert.Equal(t, after, frame.positionOf(mark))
	})
}

func TestUndoAndMarksSetSince(t *testing.T) {
	t.Cleanup(EndStep)
	marked := func() (*Frame, *Mark) {
		frame := loadedFrame("a foo b", "foo foo c", "third line", "last foo")
		return frame, SetMark(frame.FirstLine(), 4, nil)
	}
	typeAB := func(t *testing.T, frame *Frame) {
		inStep(frame, func() { insertAt(t, frame, 1, 1, "ab") })
	}

	t.Run("SetSomewhereElse", func(t *testing.T) {
		frame, mark := marked()
		typeAB(t, frame)
		mark = SetMark(frame.LineFromNumber(3), 2, mark)
		require.True(t, frame.Undo())
		assert.Equal(t, at(3, 2), frame.positionOf(mark))
		require.True(t, frame.Redo())
		assert.Equal(t, at(3, 2), frame.positionOf(mark))
	})

	t.Run("SetBetweenUndoAndRedo", func(t *testing.T) {
		frame, mark := marked()
		typeAB(t, frame)
		require.True(t, frame.Undo())
		mark = SetMark(frame.LineFromNumber(3), 2, mark)
		require.True(t, frame.Redo())
		assert.Equal(t, at(3, 2), frame.positionOf(mark))
	})

	t.Run("Removed", func(t *testing.T) {
		frame, mark := marked()
		typeAB(t, frame)
		MarkDestroy(mark)
		require.True(t, frame.Undo())
		assert.NotContains(t, frame.FirstLine().Marks(), mark)
		require.True(t, frame.Redo())
		assert.NotContains(t, frame.FirstLine().Marks(), mark)
	})

	t.Run("FirstSetByTheStep", func(t *testing.T) {
		frame, _ := marked()
		var mark *Mark
		inStep(frame, func() {
			LinesInject(LinesCreate(1), frame.FirstLine())
			mark = SetMark(frame.LineFromNumber(3), 2, nil)
			insertAt(t, frame, 3, 1, "x")
		})
		require.Equal(t, at(3, 3), frame.positionOf(mark))
		require.True(t, frame.Undo())
		assert.Equal(t, at(2, 2), frame.positionOf(mark), "where the step set it")
		require.True(t, frame.Redo())
		assert.Equal(t, at(3, 3), frame.positionOf(mark))
	})

	t.Run("FirstSetByTheStepOnALineItAdded", func(t *testing.T) {
		frame, _ := marked()
		var mark *Mark
		inStep(frame, func() {
			LinesInject(LinesCreate(2), frame.LineFromNumber(2))
			mark = SetMark(frame.LineFromNumber(3), 5, nil)
			insertAt(t, frame, 3, 1, "x")
		})
		for range 2 {
			require.Equal(t, at(3, 6), frame.positionOf(mark))
			require.True(t, frame.Undo())
			assert.Equal(t, at(2, 1), frame.positionOf(mark), "the line after those the step added")
			require.True(t, frame.Redo())
		}
	})

	t.Run("MovedThenSetByTheStep", func(t *testing.T) {
		frame, mark := marked()
		inStep(frame, func() {
			insertAt(t, frame, 1, 1, "x")
			mark = SetMark(frame.LineFromNumber(3), 2, mark)
		})
		require.True(t, frame.Undo())
		assert.Equal(t, at(3, 2), frame.positionOf(mark))
	})

	t.Run("MovedSinceByAStepThatChangedNoText", func(t *testing.T) {
		frame := loadedFrame("abc")
		mark := SetMark(frame.FirstLine(), 20, nil)
		typeAB(t, frame)
		inStep(frame, func() {
			Remove(&Mark{Line: frame.FirstLine(), Col: 10}, &Mark{Line: frame.FirstLine(), Col: 13})
		})
		require.Equal(t, 1, frame.History.Steps())
		require.Equal(t, at(1, 19), frame.positionOf(mark))
		require.True(t, frame.Undo())
		assert.Equal(t, at(1, 20), frame.positionOf(mark))
	})

	t.Run("SeveralSteps", func(t *testing.T) {
		frame, mark := marked()
		typeAB(t, frame)
		inStep(frame, func() {
			MarksSqueeze(frame.FirstLine(), 1, frame.LineFromNumber(2), 1)
			LinesExtract(frame.FirstLine(), frame.FirstLine())
		})
		typeAB(t, frame)
		require.Equal(t, at(1, 3), frame.positionOf(mark))
		for range 3 {
			require.True(t, frame.Undo())
		}
		assert.Equal(t, at(1, 4), frame.positionOf(mark))
		for range 3 {
			require.True(t, frame.Redo())
		}
		assert.Equal(t, at(1, 3), frame.positionOf(mark))
	})

	t.Run("TheEqualsMarkIsLeft", func(t *testing.T) {
		frame, mark := marked()
		frame.Marks[MarkEquals] = mark
		typeAB(t, frame)
		require.True(t, frame.Undo())
		assert.Equal(t, at(1, 6), frame.positionOf(mark))
	})

	t.Run("AnEqualsMarkMadeByTheStepIsLeft", func(t *testing.T) {
		frame, _ := marked()
		inStep(frame, func() {
			dot := &Mark{Line: frame.LineFromNumber(2), Col: 3}
			var err error
			frame.Marks[MarkEquals], err = InsertTpar(tparOf("ab", "cd"), dot, nil)
			require.NoError(t, err)
			insertAt(t, frame, 2, 1, "x")
		})
		require.Equal(t, at(2, 6), frame.positionOf(frame.Marks[MarkEquals]))
		require.True(t, frame.Undo())
		assert.Equal(t, at(2, 6), frame.positionOf(frame.Marks[MarkEquals]))
	})
}

// TestRedoPutsBackMarksThatUndoPushed sets marks on lines that a step put in,
// which are pushed off them when undoing it takes the lines out.
func TestRedoPutsBackMarksThatUndoPushed(t *testing.T) {
	t.Cleanup(EndStep)
	// inserted returns a frame with two lines put in before its second, by a
	// step that then put in another at the top, and marks on and after them.
	inserted := func() (*Frame, []*Mark) {
		frame := loadedFrame("one", "two")
		inStep(frame, func() {
			LinesInject(LinesCreate(2), frame.LineFromNumber(2))
			LinesInject(LinesCreate(1), frame.FirstLine())
		})
		on := marksOn(frame)
		return frame, []*Mark{on(1, 4), on(3, 2), on(4, 5), on(5, 3)}
	}
	set := []position{at(1, 4), at(3, 2), at(4, 5), at(5, 3)}
	pushed := []position{at(1, 1), at(2, 1), at(2, 1), at(2, 3)}

	t.Run("LeftAlone", func(t *testing.T) {
		frame, marks := inserted()
		for range 3 {
			require.True(t, frame.Undo())
			assert.Equal(t, pushed, positionsOf(frame, marks))
			assert.Equal(t, heldText(frame.History), frame.History.size)
			require.True(t, frame.Redo())
			assert.Equal(t, set, positionsOf(frame, marks))
			assert.Equal(t, heldText(frame.History), frame.History.size)
		}
	})

	t.Run("OnlyThoseOnTheLinesTakenOut", func(t *testing.T) {
		frame, _ := inserted()
		for range 3 {
			require.True(t, frame.Undo())
			assert.Len(t, frame.History.undone[0].moves, 3, "all but the mark on a line that stays")
			require.True(t, frame.Redo())
			assert.Len(t, frame.History.done[0].moves, 3)
		}
	})

	t.Run("SetOrRemovedInBetween", func(t *testing.T) {
		frame, marks := inserted()
		require.True(t, frame.Undo())
		marks[1] = SetMark(frame.FirstLine(), 2, marks[1])
		MarkDestroy(marks[2])
		require.True(t, frame.Redo())
		assert.Equal(t, at(2, 2), frame.positionOf(marks[1]))
		for line := range frame.Lines() {
			assert.NotContains(t, line.Marks(), marks[2])
		}
	})

	t.Run("SetAgainOnALineThatTheStepPutIn", func(t *testing.T) {
		frame, marks := inserted()
		require.True(t, frame.Undo())
		require.True(t, frame.Redo())
		marks[1] = SetMark(frame.LineFromNumber(4), 7, marks[1])
		require.True(t, frame.Undo())
		require.True(t, frame.Redo())
		assert.Equal(t, at(4, 7), frame.positionOf(marks[1]))
	})

	t.Run("BetweenSeveralSteps", func(t *testing.T) {
		frame, marks := inserted()
		inStep(frame, func() { insertAt(t, frame, 3, 1, "ab") })
		require.Equal(t, at(3, 4), frame.positionOf(marks[1]))
		for range 2 {
			require.True(t, frame.Undo())
			require.True(t, frame.Undo())
			require.True(t, frame.Redo())
			assert.Equal(t, set, positionsOf(frame, marks))
			require.True(t, frame.Redo())
			assert.Equal(t, at(3, 4), frame.positionOf(marks[1]))
		}
	})

	t.Run("SetBeforeARedoThatTakesTheLineOut", func(t *testing.T) {
		frame := loadedFrame("one", "two", "three")
		inStep(frame, func() {
			MarksSqueeze(frame.FirstLine(), 1, frame.LineFromNumber(3), 1)
			LinesExtract(frame.FirstLine(), frame.LineFromNumber(2))
		})
		require.True(t, frame.Undo())
		mark := SetMark(frame.LineFromNumber(2), 3, nil)
		require.True(t, frame.Redo())
		assert.Equal(t, at(1, 1), frame.positionOf(mark))
		require.True(t, frame.Undo())
		assert.Equal(t, at(2, 3), frame.positionOf(mark))
	})

	t.Run("TheEqualsMarkIsLeft", func(t *testing.T) {
		frame, marks := inserted()
		frame.Marks[MarkEquals] = marks[1]
		require.True(t, frame.Undo())
		require.True(t, frame.Redo())
		assert.Equal(t, at(5, 1), frame.positionOf(marks[1]))
	})
}

// TestUndoOfAMoveBetweenFrames moves text and the marks around it from one frame
// to another, as ST does a span, which is a step in each.
func TestUndoOfAMoveBetweenFrames(t *testing.T) {
	t.Cleanup(EndStep)
	moved := func(t *testing.T) (from, to *Frame, marks []*Mark) {
		from = loadedFrame("one", "two", "three")
		to = loadedFrame("target")
		marks = []*Mark{SetMark(from.FirstLine(), 2, nil), SetMark(from.LineFromNumber(2), 2, nil)}
		inStep(to, func() {
			start, end, err := Move(false, 1, marks[0], marks[1], to.Dot, nil, to.Dot)
			require.NoError(t, err)
			marks[0] = MarkCreate(start.Line, start.Col, marks[0])
			marks[1] = MarkCreate(end.Line, end.Col, marks[1])
			MarkDestroy(start)
		})
		require.Equal(t, []string{"owo", "three", ""}, lineTexts(from))
		require.Equal(t, []string{"ne", "ttarget", ""}, lineTexts(to))
		require.Equal(t, []position{at(1, 1), at(2, 2)}, positionsOf(to, marks))
		return from, to, marks
	}
	there, back := []position{at(1, 1), at(2, 2)}, []position{at(1, 2), at(2, 2)}

	t.Run("TheFrameItWentToFirst", func(t *testing.T) {
		from, to, marks := moved(t)
		for range 2 {
			require.True(t, to.Undo())
			require.True(t, from.Undo())
			assert.Equal(t, back, positionsOf(from, marks))
			require.True(t, to.Redo())
			assert.Equal(t, there, positionsOf(to, marks))
			require.True(t, from.Redo())
			assert.Equal(t, there, positionsOf(to, marks))
		}
	})

	t.Run("TheFrameItCameFromFirst", func(t *testing.T) {
		from, to, marks := moved(t)
		inStep(to, func() { insertAt(t, to, 1, 1, "x") })
		require.True(t, from.Undo())
		assert.Equal(t, back, positionsOf(from, marks))
		require.True(t, to.Undo())
		require.True(t, to.Undo())
		assert.Equal(t, back, positionsOf(from, marks), "undoing in one frame leaves marks in another")
	})
}

func TestMarksMovedCountTowardsTheLimit(t *testing.T) {
	t.Cleanup(EndStep)
	frame := loadedFrame("abc")
	for range 10 {
		SetMark(frame.FirstLine(), 2, nil)
	}
	frame.SpaceLimit = 15 * changeCost
	inStep(frame, func() { insertAt(t, frame, 1, 1, "x") })
	assert.Equal(t, 1, frame.History.Steps())
	assert.Equal(t, 11*changeCost, frame.History.size)
	inStep(frame, func() { insertAt(t, frame, 1, 1, "x") })
	assert.Equal(t, 1, frame.History.Steps(), "there is room for only one")
	assert.False(t, frame.History.TakeStepLost())
	require.True(t, frame.Undo())
	assert.Equal(t, 11*changeCost+len("x"), frame.History.size)

	frame.SpaceLimit = 5 * changeCost
	inStep(frame, func() { insertAt(t, frame, 1, 1, "x") })
	assert.Zero(t, frame.History.Steps())
	assert.Zero(t, frame.History.size)
	assert.True(t, frame.History.TakeStepLost())
}
