package text

import (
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
