package text

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// historyFrame returns a frame of the given lines that keeps a history.
// historyBlocks holds the text of lines loadText makes, so that the lines
// the random edits work on sit next to one another, as lines read from a
// file do, and an edit that wrote past its line would show.
var historyBlocks Blocks

func loadText(line *Line, text string) {
	str, _ := tabbedStr(text)
	line.LoadText(str, str.Len(), &historyBlocks)
}

// loadedFrame returns a frame of lines whose text is loaded as from a file.
func loadedFrame(texts ...string) *Frame {
	lines := make([]*Line, len(texts))
	for i, text := range texts {
		lines[i] = &Line{}
		loadText(lines[i], text)
	}
	frame := newTestFrame(lines)
	frame.History = NewHistory()
	frame.Dot = MarkCreate(lines[0], 1, nil)
	return frame
}

func historyFrame(lines ...string) (*Frame, []*Line) {
	frame, ls := contentLinesFrame(lines)
	frame.History = NewHistory()
	frame.Dot = MarkCreate(ls[0], 1, frame.Dot)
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
		assert.Equal(t, lineEdit{col: 2, old: []byte{}, added: 3, used: 3}, *frame.History.open.changes[0].edit)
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
			LinesInject(LinesCreate(2), lines[0])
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

// snapshot is a frame's text and the state undo puts back.
type snapshot struct {
	lines        []string
	dot          position
	textModified bool
}

func lineTexts(frame *Frame) []string {
	var texts []string
	for line := range frame.Lines() {
		texts = append(texts, line.text())
	}
	return texts
}

func snap(frame *Frame) snapshot {
	var lines []string
	for line := range frame.Lines() {
		lines = append(lines, fmt.Sprintf("%s %+v", line.text(), line.Break()))
	}
	return snapshot{lines: lines, dot: frame.positionOf(frame.Dot), textModified: frame.TextModified}
}

// spaceInUse is what a frame's space accounts for: what it has left and
// what its lines hold.
func spaceInUse(frame *Frame) int {
	total := frame.SpaceLeft
	for line := range frame.Lines() {
		total += line.Len()
	}
	return total
}

var historyWords = []string{"a", "bc", "def", "é", "жук", " ", "xy z", "  q", "r  ", "\t", "a\tb", "\tж\t\tq", "a longer run of text, to leave slack"}

var historyBreaks = []LineBreak{
	BreakDefault,
	BreakCRLF,
	BreakCR,
	BreakNone,
}

// randomEdit makes one random edit to frame, reporting it for failure
// messages.
func randomEdit(r *rand.Rand, frame *Frame) string {
	lineCount := frame.LastLine().Number()
	pick := func() *Line { return frame.LineFromNumber(1 + r.IntN(lineCount)) }
	realLine := func() *Line {
		if lineCount == 1 {
			return nil
		}
		return frame.LineFromNumber(1 + r.IntN(lineCount-1))
	}
	col := func(line *Line) int { return 1 + r.IntN(line.Used+3) }
	word := func() *Str {
		str, _ := tabbedStr(historyWords[r.IntN(len(historyWords))])
		if r.IntN(8) == 0 {
			str.Set(1, 0xDC80+rune(r.IntN(0x80)))
		}
		return str
	}
	// ordered returns two places with the first before the second.
	ordered := func() (*Mark, *Mark) {
		a, b := pick(), pick()
		if a.Number() > b.Number() {
			a, b = b, a
		}
		ca, cb := col(a), col(b)
		if a == b && ca > cb {
			ca, cb = cb, ca
		}
		return &Mark{Line: a, Col: ca}, &Mark{Line: b, Col: cb}
	}

	switch op := r.IntN(10); op {
	case 0:
		line, w := pick(), word()
		Insert(true, 1+r.IntN(2), w, w.Len(), &Mark{Line: line, Col: col(line)})
		return "insert"
	case 1:
		line, w := pick(), word()
		Overtype(true, 1, w, w.Len(), &Mark{Line: line, Col: col(line)})
		return "overtype"
	case 2:
		one, two := ordered()
		if two.Line.Next() != nil || one.Col == 1 {
			Remove(one, two)
		}
		return "remove"
	case 3:
		one, two := ordered()
		dst := pick()
		dstNr := dst.Number()
		dstMark := &Mark{Line: dst, Col: col(dst)}
		inside := dstNr > one.Line.Number() && dstNr < two.Line.Number() ||
			dst == one.Line && dstMark.Col >= one.Col && (dst != two.Line || dstMark.Col <= two.Col) ||
			dst == two.Line && dst != one.Line && dstMark.Col <= two.Col
		copying := r.IntN(2) == 0
		// The editor moves only one copy: SC takes a count, ST does not.
		count := 1
		if copying {
			count += r.IntN(2)
		}
		if (copying || !inside) && (two.Line.Next() != nil || one.Col == 1) {
			// Move keeps marks in place only if they are on their lines, as
			// the editor's always are.
			marks := []*Mark{
				MarkCreate(one.Line, one.Col, nil),
				MarkCreate(two.Line, two.Col, nil),
				MarkCreate(dstMark.Line, dstMark.Col, nil),
			}
			Move(copying, count, marks[0], marks[1], marks[2], nil, nil)
			for _, m := range marks {
				MarkDestroy(m)
			}
		}
		return "move"
	case 4:
		if line := realLine(); line != nil {
			SplitLine(&Mark{Line: line, Col: col(line)}, r.IntN(3), nil)
		}
		return "split"
	case 5:
		line := pick()
		InsertTpar(tparOf("ab", "жук", "z"), &Mark{Line: line, Col: col(line)}, nil)
		return "insert tpar"
	case 6:
		if line := realLine(); line != nil {
			DeleteChars(&Mark{Line: line, Col: col(line)}, 1+r.IntN(3))
		}
		return "delete chars"
	case 7:
		lines := LinesCreate(1 + r.IntN(3))
		// Used never counts trailing spaces, as every edit trims them.
		for _, line := range lines {
			loadText(line, strings.TrimRight(historyWords[r.IntN(len(historyWords))], " \t"))
			line.SetBreak(historyBreaks[r.IntN(len(historyBreaks))])
		}
		LinesInject(lines, pick())
		return "inject"
	case 8:
		if lineCount > 1 {
			from := 1 + r.IntN(lineCount-1)
			to := from + r.IntN(min(3, lineCount-from))
			first, last := frame.LineFromNumber(from), frame.LineFromNumber(to)
			MarksSqueeze(first, 1, last.Next(), 1)
			LinesExtract(first, last)
		}
		return "extract"
	default:
		frame.LastLine().RealizeNull()
		return "realize null"
	}
}

// randomMarks are marks set at random as a frame is edited. setAt is the step
// that each was last set before.
type randomMarks struct {
	marks [6]*Mark
	setAt [6]int
}

// setSome sets or removes some of the marks before step i, and sets again those
// that the step before moved though it changed no text, as it cannot be undone.
func (m *randomMarks) setSome(r *rand.Rand, frame *Frame, i int, movedWithoutText []bool) {
	for n := range m.marks {
		switch {
		case i == 0 || r.IntN(25) == 0:
			line := frame.LineFromNumber(1 + r.IntN(frame.LastLine().Number()))
			m.marks[n] = SetMark(line, 1+r.IntN(line.Used+4), m.marks[n])
		case m.marks[n] != nil && r.IntN(60) == 0:
			m.marks[n] = MarkDestroy(m.marks[n])
		case m.marks[n] != nil && movedWithoutText != nil && movedWithoutText[n]:
			m.marks[n] = SetMark(m.marks[n].Line, m.marks[n].Col, m.marks[n])
		default:
			continue
		}
		m.setAt[n] = i
	}
}

// requireAt checks that the marks last set before step i or earlier are at want.
func (m *randomMarks) requireAt(t *testing.T, frame *Frame, i int, want []position, msg string, args ...any) {
	t.Helper()
	got := positionsOf(frame, m.marks[:])
	for n := range want {
		if m.setAt[n] <= i {
			require.Equal(t, want[n], got[n], "mark %d %s", n, fmt.Sprintf(msg, args...))
		}
	}
}

// TestUndoRedoAgainstSnapshots makes random steps of random edits, then
// undoes them one at a time, checking after each that the frame is as it
// was before the step, then redoes them, checking it is as it was after.
// Marks that were not set since are checked too.
func TestUndoRedoAgainstSnapshots(t *testing.T) {
	t.Cleanup(EndStep)
	for seed := range uint64(40) {
		r := rand.New(rand.NewPCG(seed, 7))
		frame := loadedFrame("one", "two", "three")
		for line := range frame.Lines() {
			if line.Next() != nil {
				line.SetBreak(historyBreaks[r.IntN(len(historyBreaks))])
			}
		}
		space := spaceInUse(frame)

		var before, after []snapshot
		var edits [][]string
		var kept []int
		var marks randomMarks
		var marksBefore, marksAfter [][]position
		var movedWithoutText []bool
		for i := range 30 {
			// Dot moves before a step, as a command moves it before editing.
			line := frame.LineFromNumber(1 + r.IntN(frame.LastLine().Number()))
			frame.Dot = MarkCreate(line, 1+r.IntN(line.Used+2), frame.Dot)
			before = append(before, snap(frame))
			marks.setSome(r, frame, i, movedWithoutText)
			marksBefore = append(marksBefore, positionsOf(frame, marks.marks[:]))
			BeginStep(frame)
			var names []string
			for range 1 + r.IntN(4) {
				names = append(names, randomEdit(r, frame))
				require.NoError(t, frame.Check(), "seed %d after %v", seed, names)
				requireWholeTabs(t, frame, "seed %d after %v", seed, names)
			}
			require.Equal(t, space, spaceInUse(frame), "seed %d after %v", seed, names)
			EndStep()
			requireTrimmed(t, frame, space)
			requireTabsFit(t, frame, "seed %d", seed)
			require.Equal(t, heldText(frame.History), frame.History.size, "seed %d", seed)
			edits = append(edits, names)
			after = append(after, snap(frame))
			marksAfter = append(marksAfter, positionsOf(frame, marks.marks[:]))
			movedWithoutText = nil
			// A step that made no change is not kept, so undo skips it.
			if frame.History.Steps() > len(kept) {
				kept = append(kept, i)
			} else {
				require.Equal(t, before[i].lines, after[i].lines, "seed %d: a step not kept changed the text", seed)
				for n, place := range marksAfter[i] {
					movedWithoutText = append(movedWithoutText, place != marksBefore[i][n])
				}
			}
		}

		for _, i := range slices.Backward(kept) {
			BeginStep(frame)
			require.True(t, frame.Undo(), "seed %d", seed)
			EndStep()
			requireTrimmed(t, frame, space)
			requireTabsFit(t, frame, "seed %d", seed)
			require.NoError(t, frame.Check(), "seed %d undoing %v", seed, edits[i])
			requireWholeTabs(t, frame, "seed %d undoing %v", seed, edits[i])
			require.Equal(t, before[i].lines, snap(frame).lines, "seed %d undoing step %d %v", seed, i, edits[i])
			require.Equal(t, before[i].dot, snap(frame).dot, "seed %d undoing step %d %v", seed, i, edits[i])
			marks.requireAt(t, frame, i, marksBefore[i], "seed %d undoing step %d %v", seed, i, edits[i])
			require.True(t, frame.Redo(), "seed %d", seed)
			marks.requireAt(t, frame, i, marksAfter[i], "seed %d redoing step %d %v", seed, i, edits[i])
			require.True(t, frame.Undo(), "seed %d", seed)
			marks.requireAt(t, frame, i, marksBefore[i], "seed %d undoing step %d %v again", seed, i, edits[i])
			require.Equal(t, before[i].textModified, frame.TextModified, "seed %d step %d", seed, i)
			require.Equal(t, heldText(frame.History), frame.History.size, "seed %d", seed)
		}
		require.False(t, frame.Undo(), "seed %d: nothing should be left to undo", seed)

		for _, i := range kept {
			BeginStep(frame)
			require.True(t, frame.Redo(), "seed %d", seed)
			EndStep()
			requireTrimmed(t, frame, space)
			requireTabsFit(t, frame, "seed %d", seed)
			require.NoError(t, frame.Check(), "seed %d redoing %v", seed, edits[i])
			require.Equal(t, after[i].lines, snap(frame).lines, "seed %d redoing step %d %v", seed, i, edits[i])
			require.Equal(t, after[i].dot, snap(frame).dot, "seed %d redoing step %d %v", seed, i, edits[i])
			// A mark set later was moved by undoing the steps before that.
			marks.requireAt(t, frame, 0, marksAfter[i], "seed %d redoing step %d %v", seed, i, edits[i])
			require.Equal(t, heldText(frame.History), frame.History.size, "seed %d", seed)
		}
		require.False(t, frame.Redo(), "seed %d: nothing should be left to redo", seed)
	}
}

func TestUndo(t *testing.T) {
	t.Cleanup(EndStep)

	t.Run("ANewChangeDropsWhatCouldBeRedone", func(t *testing.T) {
		frame, lines := historyFrame("abc")
		for range 2 {
			BeginStep(frame)
			require.True(t, Insert(false, 1, NewStrFrom("x"), 1, &Mark{Line: lines[0], Col: 1}))
		}
		EndStep()
		require.True(t, frame.Undo())
		require.Equal(t, 1, frame.History.RedoSteps())

		BeginStep(frame)
		require.True(t, Insert(false, 1, NewStrFrom("y"), 1, &Mark{Line: frame.FirstLine(), Col: 1}))
		EndStep()
		assert.Zero(t, frame.History.RedoSteps())
		assert.False(t, frame.Redo())
	})

	t.Run("UndoingAStepStillOpen", func(t *testing.T) {
		frame, lines := historyFrame("abc")
		BeginStep(frame)
		require.True(t, Insert(false, 1, NewStrFrom("x"), 1, &Mark{Line: lines[0], Col: 1}))
		require.True(t, frame.Undo())
		EndStep()
		assert.Equal(t, "abc", frame.FirstLine().text())
		assert.Zero(t, frame.History.Steps())
	})

	t.Run("AMoveBetweenFramesUndoesInEachSeparately", func(t *testing.T) {
		from, fromLines := historyFrame("source text")
		to, toLines := historyFrame("target")
		BeginStep(from)
		_, _, err := Move(false, 1, &Mark{Line: fromLines[0], Col: 1}, &Mark{Line: fromLines[0], Col: 8},
			&Mark{Line: toLines[0], Col: 1}, nil, nil)
		require.NoError(t, err)
		EndStep()
		require.Equal(t, "text", from.FirstLine().text())
		require.Equal(t, "source target", to.FirstLine().text())

		require.True(t, to.Undo())
		assert.Equal(t, "target", to.FirstLine().text())
		assert.Equal(t, "text", from.FirstLine().text(), "undo acts on one frame")
		require.True(t, from.Undo())
		assert.Equal(t, "source text", from.FirstLine().text())
	})

	t.Run("TheModifiedMarkComesBack", func(t *testing.T) {
		frame, lines := historyFrame("abc", "def")
		require.Nil(t, frame.Marks[MarkModified])
		BeginStep(frame)
		_, err := SplitLine(&Mark{Line: lines[1], Col: 2}, 1, nil)
		require.NoError(t, err)
		EndStep()
		require.NotNil(t, frame.Marks[MarkModified])
		require.True(t, frame.TextModified)

		require.True(t, frame.Undo())
		assert.Nil(t, frame.Marks[MarkModified])
		assert.False(t, frame.TextModified)
	})

	t.Run("AFrameLeftModifiedHasAModifiedMark", func(t *testing.T) {
		frame, lines := historyFrame("abc", "def")
		frame.Dot = MarkCreate(lines[1], 2, frame.Dot)
		BeginStep(frame)
		require.True(t, InsertSpaces(1, frame.Dot))
		frame.ModifiedAtDot()
		EndStep()
		frame.MarkSaved()

		require.True(t, frame.Undo())
		require.True(t, frame.TextModified)
		mark := frame.Marks[MarkModified]
		require.NotNil(t, mark)
		assert.Same(t, frame.Dot.Line, mark.Line)
		assert.Equal(t, 2, mark.Col)

		require.True(t, frame.Redo())
		assert.False(t, frame.TextModified)
		assert.Equal(t, 3, frame.Marks[MarkModified].Col)
	})

	t.Run("NoHistory", func(t *testing.T) {
		frame, _ := contentLinesFrame([]string{"abc"})
		assert.False(t, frame.Undo())
		assert.False(t, frame.Redo())
	})
}

func TestEditsKeptAsOne(t *testing.T) {
	t.Cleanup(EndStep)
	long := strings.Repeat("abcdefghij", 50)
	insert := func(col int, s string) func(*Line) {
		return func(line *Line) { Insert(false, 1, NewStrFrom(s), len(s), &Mark{Line: line, Col: col}) }
	}
	overtype := func(col int, s string) func(*Line) {
		return func(line *Line) { Overtype(false, 1, NewStrFrom(s), len(s), &Mark{Line: line, Col: col}) }
	}
	remove := func(col, count int) func(*Line) {
		return func(line *Line) { DeleteChars(&Mark{Line: line, Col: col}, count) }
	}
	for _, tc := range []struct {
		name  string
		edits []func(*Line)
		want  []string
	}{
		{"Typing", []func(*Line){insert(5, "x"), insert(6, "y"), insert(7, "z")}, []string{""}},
		{"Backspacing", []func(*Line){remove(7, 1), remove(6, 1), remove(5, 1)}, []string{"efg"}},
		{"DeletingForwards", []func(*Line){remove(5, 1), remove(5, 1), remove(5, 1)}, []string{"efg"}},
		{"Overlapping", []func(*Line){overtype(3, "XXXX"), overtype(5, "YYYY")}, []string{"cdefgh"}},
		{"DeletingWhatWasTyped", []func(*Line){insert(5, "xyz"), remove(5, 3)}, []string{""}},
		{"AShortGap", []func(*Line){overtype(1, "X"), overtype(5, "Y")}, []string{"abcde"}},
		{"AShortGapBackwards", []func(*Line){overtype(5, "Y"), overtype(1, "X")}, []string{"abcde"}},
		{"TheLongestGap", []func(*Line){overtype(1, "X"), overtype(2+changeCost, "Y")}, []string{long[:2+changeCost]}},
		{"TooLongAGap", []func(*Line){overtype(1, "X"), overtype(3+changeCost, "Y")}, []string{"a", "c"}},
		{"TooLongAGapBackwards", []func(*Line){overtype(3+changeCost, "Y"), overtype(1, "X")}, []string{"c", "a"}},
		{"PastTheEnd", []func(*Line){overtype(510, "X"), overtype(505, "Y")}, []string{"     "}},
		{"BeforeADeletedEnd", []func(*Line){remove(498, 10), overtype(500, "Y"), remove(496, 1)}, []string{"fghij  "}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame := loadedFrame(long)
			line := frame.FirstLine()
			BeginStep(frame)
			for _, edit := range tc.edits {
				edit(line)
			}
			after := line.text()
			var got []string
			for _, c := range frame.History.open.changes {
				got = append(got, string(c.edit.old))
			}
			EndStep()
			assert.Equal(t, tc.want, got)

			require.True(t, frame.Undo())
			assert.Equal(t, long, line.text())
			require.True(t, frame.Redo())
			assert.Equal(t, after, line.text())
		})
	}
}

// TestLineEditsAgainstSnapshots makes steps of random edits to one long line,
// near and far from one another, and checks the line after each is undone and
// redone. The line starts with trailing spaces, as shell output can.
func TestLineEditsAgainstSnapshots(t *testing.T) {
	t.Cleanup(EndStep)
	type state struct {
		text string
		used int
	}
	pieces := []string{"a", "bc", "é", "жук", " ", "    ", "x  y", "\t", "a\t\tb", strings.Repeat("long ", 30)}
	for seed := range uint64(150) {
		r := rand.New(rand.NewPCG(seed, 5))
		frame := loadedFrame(strings.Repeat("some\twords ", 60) + "   ")
		line := frame.FirstLine()
		space := spaceInUse(frame)
		now := func() state { return state{line.text(), line.Used} }
		requireBlankBeyond := func() {
			require.LessOrEqual(t, line.Str.TrimmedLen(' ', line.Len()), line.Used, "seed %d", seed)
			requireWholeTabs(t, frame, "seed %d", seed)
		}
		states := []state{now()}
		for len(states) < 25 {
			BeginStep(frame)
			for range 1 + r.IntN(8) {
				mark := &Mark{Line: line, Col: 1 + r.IntN(line.Used+150)}
				piece, _ := tabbedStr(pieces[r.IntN(len(pieces))])
				if r.IntN(8) == 0 {
					piece.Set(1, 0xDC80+rune(r.IntN(0x80)))
				}
				switch r.IntN(4) {
				case 0:
					Insert(false, 1+r.IntN(2), piece, piece.Len(), mark)
				case 1:
					Overtype(false, 1, piece, piece.Len(), mark)
				default:
					DeleteChars(mark, r.IntN(1+r.IntN(250)))
				}
			}
			EndStep()
			requireTabsFit(t, frame, "seed %d", seed)
			if frame.History.Steps() == len(states) {
				states = append(states, now())
			}
		}
		for range 2 {
			for i := len(states) - 2; i >= 0; i-- {
				require.True(t, frame.Undo())
				require.Equal(t, states[i], now(), "seed %d undoing step %d", seed, i)
				requireBlankBeyond()
			}
			for i := 1; i < len(states); i++ {
				require.True(t, frame.Redo())
				require.Equal(t, states[i], now(), "seed %d redoing step %d", seed, i)
				requireBlankBeyond()
			}
		}
		require.Equal(t, space, spaceInUse(frame), "seed %d", seed)
		require.Equal(t, heldText(frame.History), frame.History.size, "seed %d", seed)
	}
}

func TestUndoOnAFullLine(t *testing.T) {
	t.Cleanup(EndStep)
	full := strings.Repeat("x", MaxStrLen)
	frame := loadedFrame(full)
	line := frame.FirstLine()
	BeginStep(frame)
	DeleteChars(&Mark{Line: line, Col: MaxStrLen - 120}, 100)
	Overtype(false, 1, NewStrFrom("y"), 1, &Mark{Line: line, Col: MaxStrLen - 40})
	EndStep()
	after := line.text()

	require.True(t, frame.Undo())
	assert.Equal(t, full, line.text())
	require.True(t, frame.Redo())
	assert.Equal(t, after, line.text())
}

// heldText recounts what a history's steps hold.
func heldText(h *History) int {
	size := 0
	steps := append(append([]*step{}, h.done...), h.undone...)
	if h.open != nil {
		steps = append(steps, h.open)
	}
	for _, s := range steps {
		size += len(s.moves) * changeCost
		for _, c := range s.changes {
			size += c.size()
		}
	}
	return size
}

func TestHistoryLimit(t *testing.T) {
	t.Cleanup(EndStep)
	// typeOver puts text in a step of its own, keeping as much old text.
	typeOver := func(t *testing.T, frame *Frame, s string) {
		t.Helper()
		BeginStep(frame)
		mark := MarkCreate(frame.FirstLine(), 1, nil)
		require.True(t, Overtype(false, 1, NewStrFrom(s), len(s), mark))
		MarkDestroy(mark)
		EndStep()
	}

	t.Run("TheOldestStepsGo", func(t *testing.T) {
		frame, _ := historyFrame("abc")
		frame.SpaceLimit = 2 * (changeCost + 1)
		for _, s := range []string{"x", "y", "z"} {
			typeOver(t, frame, s)
		}
		assert.Equal(t, 2, frame.History.Steps())
		assert.Equal(t, heldText(frame.History), frame.History.size)
		require.True(t, frame.Undo())
		require.True(t, frame.Undo())
		assert.False(t, frame.Undo())
		assert.Equal(t, "xbc", frame.FirstLine().text(), "the first step should be gone")
		assert.False(t, frame.History.TakeStepLost(), "dropping old steps loses no change just made")
	})

	t.Run("ChangesThatHoldNoTextCount", func(t *testing.T) {
		frame, lines := historyFrame("abc")
		frame.SpaceLimit = 3 * changeCost
		for range 5 {
			BeginStep(frame)
			require.True(t, Insert(false, 1, NewStrFrom("x"), 1, &Mark{Line: lines[0], Col: 1}))
			EndStep()
		}
		assert.Equal(t, 3, frame.History.Steps())
	})

	t.Run("AStepTooLargeLeavesNothing", func(t *testing.T) {
		frame, _ := historyFrame("abc", "def", "ghi")
		frame.SpaceLimit = 2 * (changeCost + 1)
		typeOver(t, frame, "x")
		BeginStep(frame)
		for line := range frame.Lines() {
			if line.Next() != nil {
				require.True(t, Overtype(false, 1, NewStrFrom("Q"), 1, &Mark{Line: line, Col: 1}))
			}
		}
		assert.Zero(t, frame.History.Steps(), "the step outgrew the history")
		require.True(t, Overtype(false, 1, NewStrFrom("R"), 1, &Mark{Line: frame.FirstLine(), Col: 1}))
		EndStep()
		assert.Zero(t, frame.History.Steps(), "the rest of the step is not recorded")
		assert.Zero(t, frame.History.size)
		assert.True(t, frame.History.TakeStepLost())
		assert.False(t, frame.History.TakeStepLost(), "it is reported once")

		typeOver(t, frame, "y")
		assert.False(t, frame.History.TakeStepLost())
		assert.Equal(t, 1, frame.History.Steps(), "the next step is recorded")
	})

	t.Run("WhatCouldBeRedoneStopsCounting", func(t *testing.T) {
		frame, _ := historyFrame("abc")
		typeOver(t, frame, "x")
		typeOver(t, frame, "y")
		require.True(t, frame.Undo())
		typeOver(t, frame, "z")
		assert.Equal(t, heldText(frame.History), frame.History.size)
	})

	t.Run("ClearingRestartsTheStep", func(t *testing.T) {
		frame, lines := historyFrame("abc", "def")
		BeginStep(frame)
		require.True(t, Overtype(false, 1, NewStrFrom("x"), 1, &Mark{Line: lines[0], Col: 1}))
		frame.Dot = MarkCreate(lines[1], 2, frame.Dot)
		frame.ClearHistory()
		frame.Dot = MarkCreate(lines[1], 3, frame.Dot)
		require.True(t, Overtype(false, 1, NewStrFrom("y"), 1, &Mark{Line: lines[1], Col: 1}))
		EndStep()
		assert.Equal(t, 1, frame.History.Steps())
		require.True(t, frame.Undo())
		assert.Equal(t, []string{"xbc", "def", ""}, lineTexts(frame))
		assert.Equal(t, position{line: 2, col: 2}, snap(frame).dot, "Dot goes back to where it was when the history was cleared")
	})
}

// TestAFrameIsModifiedUnlessItIsAsSaved makes, undoes and redoes random steps,
// saving now and then, in the middle of a step too.
func TestAFrameIsModifiedUnlessItIsAsSaved(t *testing.T) {
	t.Cleanup(EndStep)
	for seed := range uint64(200) {
		r := rand.New(rand.NewPCG(seed, 13))
		frame := loadedFrame("one", "two", "three")
		frame.Dot = MarkCreate(frame.FirstLine(), 1, frame.Dot)
		saved := lineTexts(frame)
		for range 40 {
			switch r.IntN(8) {
			case 0:
				frame.MarkSaved()
				saved = lineTexts(frame)
				if frame.Undo() {
					require.True(t, frame.TextModified, "seed %d: undone", seed)
					require.True(t, frame.Redo())
					require.False(t, frame.TextModified, "seed %d: undone and redone", seed)
				}
				if frame.Redo() {
					require.True(t, frame.TextModified, "seed %d: redone", seed)
					require.True(t, frame.Undo())
					require.False(t, frame.TextModified, "seed %d: redone and undone", seed)
				}
			case 1, 2, 3:
				frame.Undo()
			case 4:
				frame.Redo()
			case 5:
				BeginStep(frame)
				randomEdit(r, frame)
				FitTabs()
				frame.MarkSaved()
				saved = lineTexts(frame)
				randomEdit(r, frame)
				frame.TextModified = true
				EndStep()
			default:
				BeginStep(frame)
				randomEdit(r, frame)
				frame.TextModified = true
				EndStep()
			}
			if !frame.TextModified {
				require.Equal(t, saved, lineTexts(frame), "seed %d: unmodified, but not as saved", seed)
			}
		}
	}
}
