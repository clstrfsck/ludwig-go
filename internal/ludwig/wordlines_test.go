// Tests for what the commands that lay out lines one at a time have in common.

package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ludwig-go/internal/text"
)

type lineCommand struct {
	name         string
	run          func(frame *Frame, rept LeadParam, count int) bool
	line         string
	laidOut      string
	refused      string
	afterRefusal string
}

// lineCommands has each command with a line it changes, between margins of 3
// and 20, and one it refuses, if any, with what it leaves of that one.
var lineCommands = []lineCommand{
	{"Centre", wordCentre, "  one  two  ", "       one  two", " x y z  ", " x y z  "},
	{"Justify", wordJustify, "  one two  ", "  one            two", "  a line that is too long  ", "  a line that is too long"},
	{"Squeeze", wordSqueeze, "  one   two  ", "  one two", "", ""},
	{"Right", wordRight, "  one  two  ", "            one  two", " x y z  ", " x y z  "},
	{"Left", wordLeft, "      one  two  ", "  one  two", "  a line that is too long  ", "  a line that is too long  "},
}

func TestLineCommands(t *testing.T) {
	for _, command := range lineCommands {
		setUp := func(content ...string) (*Frame, []*text.Line) {
			frame, lines := contentLinesInFrame(content)
			frame.MarginLeft, frame.MarginRight = 3, 20
			frame.TextModified = false
			return frame, lines
		}
		contents := func(lines []*text.Line) []string {
			var got []string
			for _, line := range lines {
				got = append(got, getLineContent(line))
			}
			return got
		}
		requireUntouched := func(t *testing.T, frame *Frame, lines []*text.Line, content []string) {
			t.Helper()
			assert.Equal(t, content, contents(lines))
			assert.Same(t, lines[0], frame.Dot.Line)
			assert.Equal(t, 1, frame.Dot.Col)
			assert.False(t, frame.TextModified)
			assert.Nil(t, frame.Marks[text.MarkModified])
		}
		// The line after the third is there so that Justify works on all three.
		paragraph := []string{command.line, command.line, command.line, "  end", "", "  next"}

		t.Run(command.name, func(t *testing.T) {
			for _, param := range []struct {
				name  string
				rept  LeadParam
				count int
				done  int
			}{
				{"no parameter", LeadParamNone, 1, 1},
				{"plus", LeadParamPlus, 1, 1},
				{"count", LeadParamPInt, 3, 3},
			} {
				t.Run(param.name, func(t *testing.T) {
					frame, lines := setUp(paragraph...)
					require.True(t, command.run(frame, param.rept, param.count))
					for i := range 3 {
						want := command.line
						if i < param.done {
							want = command.laidOut
						}
						assert.Equal(t, want, getLineContent(lines[i]), "line %d", i)
					}
					assert.Same(t, lines[param.done], frame.Dot.Line)
					assert.Equal(t, 3, frame.Dot.Col)
					assert.True(t, frame.TextModified)
					modified := frame.Marks[text.MarkModified]
					require.NotNil(t, modified)
					assert.Same(t, lines[param.done], modified.Line)
					assert.Equal(t, 3, modified.Col)
				})
			}

			t.Run("indefinite stops at the end of the paragraph", func(t *testing.T) {
				frame, lines := setUp(paragraph...)
				require.True(t, command.run(frame, LeadParamPIndef, 0))
				for i := range 3 {
					assert.Equal(t, command.laidOut, getLineContent(lines[i]), "line %d", i)
				}
				assert.Same(t, lines[4], frame.Dot.Line)
				assert.Equal(t, 3, frame.Dot.Col)
				assert.Equal(t, "  next", getLineContent(lines[5]))
			})

			t.Run("indefinite succeeds with nothing to do", func(t *testing.T) {
				content := []string{"", command.line}
				frame, lines := setUp(content...)
				assert.True(t, command.run(frame, LeadParamPIndef, 0))
				requireUntouched(t, frame, lines, content)
			})

			t.Run("no parameter fails between paragraphs", func(t *testing.T) {
				content := []string{"", command.line}
				frame, lines := setUp(content...)
				assert.False(t, command.run(frame, LeadParamNone, 1))
				requireUntouched(t, frame, lines, content)
			})

			t.Run("count of zero does nothing", func(t *testing.T) {
				frame, lines := setUp(paragraph...)
				assert.True(t, command.run(frame, LeadParamPInt, 0))
				requireUntouched(t, frame, lines, paragraph)
			})

			t.Run("count past the paragraph does nothing", func(t *testing.T) {
				frame, lines := setUp(paragraph...)
				assert.False(t, command.run(frame, LeadParamPInt, 5))
				requireUntouched(t, frame, lines, paragraph)
			})

			t.Run("count past the end of the frame does nothing", func(t *testing.T) {
				content := []string{command.line, command.line}
				frame, lines := setUp(content...)
				assert.False(t, command.run(frame, LeadParamPInt, 4))
				requireUntouched(t, frame, lines, content)
			})

			if command.refused == "" {
				return
			}
			for _, param := range []struct {
				name  string
				rept  LeadParam
				count int
			}{{"count", LeadParamPInt, 3}, {"indefinite", LeadParamPIndef, 0}} {
				t.Run(param.name+" stops at a refused line", func(t *testing.T) {
					frame, lines := setUp(command.line, command.refused, command.line, "  end")
					assert.False(t, command.run(frame, param.rept, param.count))
					assert.Equal(t, []string{command.laidOut, command.afterRefusal, command.line, "  end"}, contents(lines))
					assert.Same(t, lines[1], frame.Dot.Line)
					assert.Equal(t, 3, frame.Dot.Col)
					assert.Same(t, lines[1], frame.Marks[text.MarkModified].Line)
				})
			}
		})
	}
}
