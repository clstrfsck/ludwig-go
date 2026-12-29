package text

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// indentedFrame returns a frame holding lines, with each ^ in them a tab.
func indentedFrame(t *testing.T, lines ...string) *Frame {
	t.Helper()
	frame, made := contentLinesFrame(slices.Repeat([]string{""}, len(lines)))
	for i, content := range lines {
		dot := MarkCreate(made[i], 1, nil)
		for _, part := range strings.SplitAfter(content, "^") {
			str, tab := strings.CutSuffix(part, "^")
			require.True(t, Insert(true, 1, NewStrFrom(str), len(str), dot))
			if tab {
				require.True(t, InsertTabs(1, dot))
			}
		}
		MarkDestroy(dot)
	}
	return frame
}

func useLanguageWithTabs(t *testing.T, tabs bool) {
	t.Helper()
	old := LanguageUsesTabs
	t.Cleanup(func() { LanguageUsesTabs = old })
	LanguageUsesTabs = func(*Frame) bool { return tabs }
}

func TestAutomaticIndentation(t *testing.T) {
	for _, tt := range []struct {
		name     string
		lines    []string
		at       int
		language bool
		want     bool
	}{
		{"the nearest line above", []string{"    a", "^b", "c", "", "    d"}, 4, false, true},
		{"even if one below is nearer", []string{"^a", "b", "c", "d", "    e"}, 4, false, true},
		{"the line itself", []string{"^a", "    b"}, 2, true, false},
		{"failing them, the nearest below", []string{"a", "b", "^c", "    d"}, 1, false, true},
		{"spaces before a tab are tabs", []string{"  ^a", "b"}, 2, false, true},
		{"a tab in the text is not", []string{"    a^b", "c"}, 2, true, false},
		{"blank lines say nothing", []string{"    a", "^", "b"}, 3, true, false},
		{"nor does a single space", []string{"^a", "/*", " * b", " */", "c"}, 5, false, true},
		{"the language comes last", []string{"a", "b"}, 1, true, true},
		{"and is spaces for most", []string{"a", "b"}, 1, false, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			useLanguageWithTabs(t, tt.language)
			frame := indentedFrame(t, tt.lines...)

			assert.Equal(t, tt.want, frame.IndentsWithTabs(frame.LineFromNumber(tt.at)))
		})
	}
}

func TestIndentationThatIsChosenIgnoresTheText(t *testing.T) {
	useLanguageWithTabs(t, true)
	frame := indentedFrame(t, "^a", "b")
	frame.Indent = IndentSpaces
	assert.False(t, frame.IndentsWithTabs(frame.FirstLine()))

	useLanguageWithTabs(t, false)
	frame = indentedFrame(t, "    a", "b")
	frame.Indent = IndentTabs
	assert.True(t, frame.IndentsWithTabs(frame.FirstLine()))
}

func TestAutomaticIndentationLooksOnlySoFar(t *testing.T) {
	useLanguageWithTabs(t, false)
	for distance, want := range map[int]bool{indentSearchLimit - 1: true, indentSearchLimit: false} {
		lines := append([]string{"^a"}, slices.Repeat([]string{"b"}, distance)...)
		frame := indentedFrame(t, lines...)
		assert.Equal(t, want, frame.IndentsWithTabs(frame.LastLine().Prev()), "%d lines down", distance)
	}
}

func TestAutomaticIndentationAtTheEndOfTheFrame(t *testing.T) {
	useLanguageWithTabs(t, false)
	frame := indentedFrame(t, "^a")
	assert.True(t, frame.IndentsWithTabs(frame.LastLine()))
}
