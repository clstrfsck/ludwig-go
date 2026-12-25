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
	// The successor is read before the body runs, so unlinking the current
	// line does not cut the walk short.
	var seen []*Line
	for line := range frame.Lines() {
		seen = append(seen, line)
		line.flink, line.blink = nil, nil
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

func TestFrameGroups(t *testing.T) {
	frame, _ := iterFrame(t, 3)
	groups := []*lineGroup{}
	for g := range frame.groups() {
		groups = append(groups, g)
	}
	require.Len(t, groups, 1)
	assert.Same(t, frame.firstGroup, groups[0])
	assert.Nil(t, groups[0].Next())
	assert.Nil(t, groups[0].Prev())
}

func TestFrameGroupsMultiple(t *testing.T) {
	// LinesCreate plus LinesInject splits lines into groups once there are
	// more than MaxGroupLines of them.
	frame, _ := iterFrame(t, 1)
	first, last := LinesCreate(MaxGroupLines * 3)
	for line := range LinesBetween(first, last) {
		line.ChangeLength(1)
	}
	LinesInject(first, last, frame.LastLine())

	var groups []*lineGroup
	total := 0
	for g := range frame.groups() {
		groups = append(groups, g)
		total += g.nrLines
	}
	require.Greater(t, len(groups), 1, "expected the lines to span several groups")
	assert.Equal(t, MaxGroupLines*3+2, total, "injected lines, the original and the sentinel")

	for i, g := range groups {
		if i == 0 {
			assert.Nil(t, g.Prev())
		} else {
			assert.Same(t, groups[i-1], g.Prev(), "group %d links back", i)
		}
	}
	assert.Nil(t, groups[len(groups)-1].Next())

	// The line walk agrees with the group metadata.
	assert.Len(t, collect(frame.Lines()), total)
}
