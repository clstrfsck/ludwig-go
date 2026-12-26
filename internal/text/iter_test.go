package text

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// iterFrame builds a frame of n content lines plus the end-of-page sentinel,
// and returns every line including the sentinel.
func iterFrame(t *testing.T, n int) (*Frame, []*Line) {
	t.Helper()
	content := make([]string, n)
	for i := range content {
		content[i] = "line"
	}
	frame, lines := contentLinesFrame(content)
	all := append(append([]*Line(nil), lines...), frame.LastLine())
	require.Len(t, all, n+1)
	return frame, all
}

func collect(seq func(func(*Line) bool)) []*Line {
	var out []*Line
	for line := range seq {
		out = append(out, line)
	}
	return out
}

func TestFrameFirstAndLastLine(t *testing.T) {
	frame, all := iterFrame(t, 3)
	assert.Same(t, all[0], frame.FirstLine())
	assert.Same(t, all[len(all)-1], frame.LastLine())
	assert.Nil(t, frame.LastLine().Next(), "sentinel has no successor")
	assert.Nil(t, frame.FirstLine().Prev(), "first line has no predecessor")

	// A frame mid-destruction has no groups.
	assert.Nil(t, (&Frame{}).FirstLine())
	assert.Nil(t, (&Frame{}).LastLine())
}

func TestFrameLines(t *testing.T) {
	frame, all := iterFrame(t, 4)
	assert.Equal(t, all, collect(frame.Lines()), "walks content lines and the sentinel")
}

func TestFrameLinesBreak(t *testing.T) {
	frame, all := iterFrame(t, 4)
	var seen []*Line
	for line := range frame.Lines() {
		seen = append(seen, line)
		if len(seen) == 2 {
			break
		}
	}
	assert.Equal(t, all[:2], seen)
}

func TestFrameLinesUnlinkDuringWalk(t *testing.T) {
	frame, all := iterFrame(t, 4)
	// The successor is read before the body runs, so taking the current
	// line out of the frame does not cut the walk short.
	var seen []*Line
	for line := range frame.Lines() {
		seen = append(seen, line)
		if line != frame.LastLine() {
			LinesExtract(line, line)
		}
	}
	assert.Equal(t, all, seen)
}

func TestLinesFrom(t *testing.T) {
	_, all := iterFrame(t, 4)
	assert.Equal(t, all[2:], collect(LinesFrom(all[2])))
	assert.Equal(t, all[len(all)-1:], collect(LinesFrom(all[len(all)-1])))
	assert.Empty(t, collect(LinesFrom(nil)))
}

func TestLinesBetween(t *testing.T) {
	_, all := iterFrame(t, 5)

	assert.Equal(t, all[1:4], collect(LinesBetween(all[1], all[3])))
	assert.Equal(t, all[2:3], collect(LinesBetween(all[2], all[2])), "single line")
	assert.Equal(t, all, collect(LinesBetween(all[0], all[len(all)-1])))
	assert.Empty(t, collect(LinesBetween(nil, all[2])))

	// A last that does not follow first walks to the end of the frame rather
	// than running off it.
	assert.Equal(t, all[3:], collect(LinesBetween(all[3], all[1])))
}

// TestLinesBetweenAsNextWalks checks that the iterators, which take lines
// from their nodes' lists, visit what a walk by Next visits, however the
// body changes the frame: it takes out the line it is given or others, or
// puts new lines in. Two frames start alike, the same seed drives the body
// on each, and lines are told apart by their text.
func TestLinesBetweenAsNextWalks(t *testing.T) {
	type walker func(first, last *Line, body func(*Line)) []string
	byNext := func(first, last *Line, body func(*Line)) []string {
		var seen []string
		for line := first; line != nil; {
			next := line.Next()
			seen = append(seen, line.text())
			body(line)
			if line == last {
				break
			}
			line = next
		}
		return seen
	}
	byIterator := func(first, last *Line, body func(*Line)) []string {
		var seen []string
		for line := range LinesBetween(first, last) {
			seen = append(seen, line.text())
			body(line)
		}
		return seen
	}

	for _, fanout := range []int{2, 3, 4, 64} {
		t.Run(fmt.Sprintf("Fanout%d", fanout), func(t *testing.T) {
			old := indexFanout
			indexFanout = fanout
			t.Cleanup(func() { indexFanout = old })

			for seed := range uint64(50) {
				walk := func(w walker) []string {
					r := rand.New(rand.NewPCG(seed, uint64(fanout)))
					var blocks Blocks
					made := 0
					newLines := func(count int) []*Line {
						lines := LinesCreate(count)
						for _, line := range lines {
							made++
							name := fmt.Sprint("line ", made)
							line.LoadText(NewStrFrom(name), len(name), &blocks)
						}
						return lines
					}
					frame := newTestFrame(newLines(5 + r.IntN(60)))
					lineCount := func() int { return frame.LastLine().Number() }
					first := frame.LineFromNumber(1 + r.IntN(lineCount()))
					var last *Line
					if r.IntN(2) == 0 {
						last = frame.LineFromNumber(first.Number() + r.IntN(lineCount()-first.Number()+1))
					}
					body := func(line *Line) {
						if line.Frame() != frame {
							return
						}
						op := r.IntN(6)
						if lineCount() > 200 && (op == 1 || op == 2 || op == 4) {
							op = 3
						}
						switch op {
						case 0:
							if line != frame.LastLine() {
								LinesExtract(line, line)
							}
						case 1:
							LinesInject(newLines(1+r.IntN(3)), line)
						case 2:
							if next := line.Next(); next != nil {
								LinesInject(newLines(1+r.IntN(3)), next)
							}
						case 3:
							if n := lineCount(); n > 1 {
								from := 1 + r.IntN(n-1)
								to := from + r.IntN(min(3, n-from))
								LinesExtract(frame.LineFromNumber(from), frame.LineFromNumber(to))
							}
						case 4:
							LinesInject(newLines(1+r.IntN(fanout+2)), frame.LineFromNumber(1+r.IntN(lineCount())))
						}
						require.NoError(t, frame.Check())
					}
					return w(first, last, body)
				}
				require.Equal(t, walk(byNext), walk(byIterator), "seed %d", seed)
			}
		})
	}
}
