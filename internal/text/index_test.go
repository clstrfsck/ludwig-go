package text

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

func indexDepth(frame *Frame) int {
	depth := 1
	for n := frame.index; !n.isBottom(); n = n.children[0] {
		depth++
	}
	return depth
}

// requireMerged checks that the bottom nodes either side of a cut just
// before line, if it is in a different node from the line before it, could
// not have been one.
func requireMerged(t *testing.T, line *Line) {
	t.Helper()
	before := line.Prev()
	if before == nil || before.node == line.node {
		return
	}
	require.Greater(t, len(before.node.leaf)+len(line.node.leaf), indexFanout,
		"the nodes either side of a cut should merge when their lines fit in one")
}

// TestIndexAgainstAList makes random inserts, removals and moves of runs of
// lines, and after each checks the frame, every line's number and the line
// with every number against a plain list of the lines.
func TestIndexAgainstAList(t *testing.T) {
	for _, fanout := range []int{2, 3, 4, 64} {
		t.Run(fmt.Sprintf("Fanout%d", fanout), func(t *testing.T) {
			old := indexFanout
			indexFanout = fanout
			t.Cleanup(func() { indexFanout = old })

			r := rand.New(rand.NewPCG(1, uint64(fanout)))
			frame := newTestFrame(nil)
			eop := frame.LastLine()
			var lines []*Line
			deepest := 0

			pick := func() int { return r.IntN(len(lines) + 1) }
			run := func(at int) int { return at + r.IntN(min(len(lines)-at, 200)) }
			lineAt := func(i int) *Line {
				if i == len(lines) {
					return eop
				}
				return lines[i]
			}

			for step := range 600 {
				switch op := r.IntN(10); {
				case op < 5 || len(lines) == 0:
					at := pick()
					first, last := LinesCreate(1 + r.IntN(300))
					LinesInject(first, last, lineAt(at))
					lines = slices.Insert(lines, at, collect(LinesBetween(first, last))...)
				case op < 8:
					from := r.IntN(len(lines))
					to := run(from)
					LinesExtract(lines[from], lines[to])
					lines = slices.Delete(lines, from, to+1)
					requireMerged(t, lineAt(from))
				default:
					from := r.IntN(len(lines))
					to := run(from)
					moved := slices.Clone(lines[from : to+1])
					LinesExtract(moved[0], moved[len(moved)-1])
					lines = slices.Delete(lines, from, to+1)
					requireMerged(t, lineAt(from))
					at := pick()
					LinesInject(moved[0], moved[len(moved)-1], lineAt(at))
					lines = slices.Insert(lines, at, moved...)
				}

				require.NoError(t, frame.Check(), "step %d", step)
				all := append(slices.Clone(lines), eop)
				nr := 0
				for line := range frame.Lines() {
					if nr >= len(all) || line != all[nr] {
						t.Fatalf("step %d: line %d is not the one expected", step, nr+1)
					}
					nr++
					if line.Number() != nr {
						t.Fatalf("step %d: line %d is numbered %d", step, nr, line.Number())
					}
					if frame.LineFromNumber(nr) != line {
						t.Fatalf("step %d: LineFromNumber(%d) is the wrong line", step, nr)
					}
				}
				require.Len(t, all, nr, "step %d", step)
				for line := eop; line != nil; line = line.Prev() {
					nr--
					if nr < 0 || line != all[nr] {
						t.Fatalf("step %d: walking back, line %d is not the one expected", step, nr+1)
					}
				}
				require.Zero(t, nr, "step %d: walking back should reach the first line", step)
				require.Nil(t, frame.LineFromNumber(0))
				require.Nil(t, frame.LineFromNumber(len(all)+1))
				deepest = max(deepest, indexDepth(frame))
			}

			if fanout < 64 {
				require.Greater(t, deepest, 3, "the tree should have grown several levels")
			}
			LinesExtract(frame.FirstLine(), eop.Prev())
			require.NoError(t, frame.Check())
			require.Equal(t, 1, indexDepth(frame), "an emptied frame's index shrinks back to one node")
		})
	}
}
