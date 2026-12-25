// Tests for the bracket marks, @( and @).

package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

func TestBracketMarks(t *testing.T) {
	tests := []struct {
		name     string
		lines    []string
		commands string
		want     []string
		line     int
		col      int
	}{
		{"JumpToTheEndOfTheGroup", []string{"f(a, b) x"}, "J @)J", []string{"f(a, b) x"}, 1, 8},
		{"JumpBackToItsStart", []string{"f(a, b) x"}, "J @)J @(J", []string{"f(a, b) x"}, 1, 2},
		{"EqualsLeadsBack", []string{"f(a, b) x"}, "J @)J =J", []string{"f(a, b) x"}, 1, 2},
		{"JumpAcrossLines", []string{"if x {", "  y", "}"}, "5J @)J", []string{"if x {", "  y", "}"}, 3, 2},
		{"NestedGroupsAreSkipped", []string{"((a)(b)) c"}, "@)J", []string{"((a)(b)) c"}, 1, 9},
		{"DeleteTheGroupFromItsStart", []string{"f(a, b) x"}, "J @)D", []string{"f x"}, 1, 2},
		{"DeleteTheGroupFromItsEnd", []string{"f(a, b) x"}, "7J @(D", []string{"f x"}, 1, 2},
		{"DeleteAGroupOfLines", []string{"a {", "  b", "} c"}, "2J @)D", []string{"a  c"}, 1, 3},
		{"CopyTheGroupAsASpan", []string{"f(a, b) x"}, "J @)SD'g' >J SC'g'", []string{"f(a, b) x(a, b)"}, 1, 16},
		{"OtherKindsCount", []string{"a[1] {}"}, "J @)J", []string{"a[1] {}"}, 1, 5},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, ft := commandFrame(t, tc.lines...)

			frame, ok := runCommands(t, frame, ed, tc.commands)

			require.True(t, ok, "message: %q", ft.Shown())
			assert.Equal(t, tc.want, frameText(frame))
			assert.Equal(t, tc.line, frame.Dot.Line.Number(), "Dot's line")
			assert.Equal(t, tc.col, frame.Dot.Col, "Dot's column")
			assert.Zero(t, strayMarks(frame), "the mark is gone after the command")
		})
	}
}

// strayMarks counts the marks on frame's lines that neither Dot, the
// frame's marks nor a span holds.
func strayMarks(frame *Frame) int {
	owned := map[*text.Mark]bool{frame.Dot: true}
	for _, m := range frame.Marks {
		owned[m] = true
	}
	for span := range spans.all() {
		owned[span.MarkOne], owned[span.MarkTwo] = true, true
	}
	stray := 0
	for line := frame.FirstGroup.FirstLine; line != nil; line = line.Next() {
		for _, m := range line.Marks {
			if !owned[m] {
				stray++
			}
		}
	}
	return stray
}

func TestBracketMarksNotDefined(t *testing.T) {
	tests := []struct {
		name     string
		lines    []string
		commands string
	}{
		{"NoBracketAtDot", []string{"f(a)"}, "@)J"},
		{"OnAClosingBracket", []string{"f(a)"}, "3J @(J"},
		{"JustAfterAnOpeningBracket", []string{"f(a)"}, "2J @)J"},
		{"Unmatched", []string{"f(a", "b"}, "J @)J"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, ft := commandFrame(t, tc.lines...)

			frame, ok := runCommands(t, frame, ed, tc.commands)

			assert.False(t, ok)
			assert.Equal(t, MsgMarkNotDefined, ft.Shown())
			assert.Equal(t, tc.lines, frameText(frame), "nothing is changed")
		})
	}
}

func TestBracketMarksSearchTheWholeFrame(t *testing.T) {
	lines := []string{"{"}
	for range 500 {
		lines = append(lines, "  x")
	}
	lines = append(lines, "}")
	frame, ed, ft := commandFrame(t, lines...)

	frame, ok := runCommands(t, frame, ed, "@)J")

	require.True(t, ok, "message: %q", ft.Shown())
	assert.Equal(t, len(lines), frame.Dot.Line.Number())
}

func TestTheBracketMarkSearchStopsForAnInterrupt(t *testing.T) {
	frame, _, _ := commandFrame(t, "(", "a", ")")
	terminal.Interrupt()
	t.Cleanup(terminal.ClearInterrupt)

	_, ok := bracketMark(frame, markClosingBracket)

	assert.False(t, ok)
}
