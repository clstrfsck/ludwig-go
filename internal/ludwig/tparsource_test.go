// Tests for text that a command takes from a span or from keys, whatever its
// length.

package ludwig

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/text"
)

func TestInsertTheTextOfASpan(t *testing.T) {
	for _, tc := range []struct {
		name                               string
		firstLine, firstCol, lastLine, col int
		want                               []string
	}{
		{"PartOfALine", 1, 2, 1, 4, []string{"one", "t→o", "", "four", "ne"}},
		{"PastTheEndOfALine", 1, 3, 1, 6, []string{"one", "t→o", "", "four", "e"}},
		{"TwoLines", 1, 2, 2, 3, []string{"one", "t→o", "", "four", "ne", "t→"}},
		{"SeveralLines", 1, 2, 4, 3, []string{"one", "t→o", "", "four", "ne", "t→o", "", "fo"}},
		{"FromPastTheEndOfALine", 1, 9, 2, 9, []string{"one", "t→o", "", "four", "", "t→o"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, _ := commandFrame(t, "one", "t→o", "", "four", "")
			require.NoError(t, spans.create(ed.codeStore(), "FROM",
				text.MarkCreate(frame.LineFromNumber(tc.firstLine), tc.firstCol, nil),
				text.MarkCreate(frame.LineFromNumber(tc.lastLine), tc.col, nil)))
			frame.Dot = text.MarkCreate(frame.LineFromNumber(5), 1, frame.Dot)

			_, ok := runCommands(t, frame, ed, "i/$from$/")

			require.True(t, ok)
			got := frameText(frame)
			for len(got) > len(tc.want) && got[len(got)-1] == "" {
				got = got[:len(got)-1]
			}
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestAPatternTakesTextFromSpans(t *testing.T) {
	for _, tc := range []struct {
		name, span, commands string
		col                  int
	}{
		{"Pattern", "'b→'", "g`$from$`", 6},
		{"QuotedPattern", "b→", "g`'$from$'`", 6},
		{"EmptyQuotedPattern", "", "g`'b'\"$from$\"'→'`", 6},
		{"Set", "x..z", "g`d$from$`", 8},
		{"SetGivenDirectly", "", "g`d/x..z/`", 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, _ := commandFrame(t, "a ab→ y", tc.span)
			second := frame.LineFromNumber(2)
			require.NoError(t, spans.create(ed.codeStore(), "FROM",
				text.MarkCreate(second, 1, nil), text.MarkCreate(second, second.Used+1, nil)))

			_, ok := runCommands(t, frame, ed, tc.commands)

			require.True(t, ok)
			assert.Equal(t, 1, frame.Dot.Line.Number())
			assert.Equal(t, tc.col, frame.Dot.Col)
		})
	}
}

func TestInsertInvisible(t *testing.T) {
	const enter = 13
	for _, tc := range []struct {
		name, commands string
		keys           []int
		want           string
	}{
		{"ACount", "3?", []int{'a', '→', 'c'}, "a→cxyz"},
		{"EnterPadsToTheCount", "4?", []int{'a', 'b', enter}, "ab  xyz"},
		{"EnterEndsAnyNumber", ">?", []int{'a', 'b', enter}, "abxyz"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, ft := commandFrame(t, "xyz")
			ft.Type(tc.keys...)

			_, ok := runCommands(t, frame, ed, tc.commands)

			require.True(t, ok)
			assert.Equal(t, []string{tc.want}, frameText(frame))
		})
	}
}

func TestSplitAVisibleLineNearItsStart(t *testing.T) {
	const tail = "the rest of the line is much longer"
	for _, tc := range []struct {
		name   string
		newCol int
	}{
		{"FurtherLeft", 2},
		{"SameColumn", 4},
		{"FurtherRight", 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, _, _ := commandFrame(t, "ab "+tail)
			Screen.load(frame.FirstLine())
			frame.Dot.Col = 4
			require.NotZero(t, frame.Dot.Line.ScrRowNr())

			_, err := text.SplitLine(frame.Dot, tc.newCol, nil)

			require.NoError(t, err)
			assert.Equal(t, []string{"ab ", strings.Repeat(" ", tc.newCol-1) + tail}, frameText(frame))
		})
	}
}

func TestACompileErrorIsShownAboveItsPlace(t *testing.T) {
	for _, tc := range []struct {
		name   string
		spaces int
		want   string
	}{
		{"Short", 2, "! Command not valid"},
		{"AtTheEndOfTheLongestLine", text.MaxStrLen - 1, "!"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, ed, _ := commandFrame(t, "text")
			indent := strings.Repeat(" ", tc.spaces)

			frame, ok := runCommands(t, frame, ed, indent+"→")

			require.False(t, ok)
			assert.Equal(t, []string{indent + tc.want, indent + "→"}, frameText(frame)[:2])
			assert.Equal(t, tc.spaces+1, frame.Dot.Col)
		})
	}
}
