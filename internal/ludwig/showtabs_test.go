package ludwig

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// tabsFrame returns a frame, shown with option A on, that holds a line with a tab
// for each ^ in it.
func tabsFrame(t *testing.T, line string) (*Frame, *Editor, *fakeTerminal) {
	t.Helper()
	frame, ed, ft := commandFrame(t)
	insertWithTabs(t, frame.Dot, line)
	frame.Dot = text.MarkCreate(frame.FirstLine(), 1, frame.Dot)
	frame.Options.Set(text.OptShowTabs)
	Screen.Fixup(frame)
	return frame, ed, ft
}

func TestTabsAreShownWhereTheyStart(t *testing.T) {
	for _, tc := range []struct {
		name, line, want string
		offset           int
	}{
		{"Indentation", "^^ab", "→       →       ab", 0},
		{"AmongText", "ab^c  d^e", "ab→     c  d→   e", 0},
		{"OneColumnWide", "abcdefg^h", "abcdefg→h", 0},
		{"AfterSpaces", "  ^a", "  →     a", 0},
		{"AtTheEnd", "ab ^", "ab →", 0},
		{"AfterAWideCharacter", "\u4e2d^b", "\u4e2d→      b", 0},
		{"NoTabs", "a  b", "a  b", 0},
		{"StartIsJustInView", "ab^c^d", "→     c→      d", 2},
		{"StartIsOutOfView", "ab^c^d", "     c→      d", 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame, _, ft := tabsFrame(t, tc.line)
			Screen.slide(tc.offset)

			assert.Equal(t, tc.want, ft.Row(1))
			assert.NotContains(t, frameText(frame)[0], "→", "the text is as it was")
		})
	}
}

func TestTabsRightOfTheWindowAreNotShown(t *testing.T) {
	_, _, ft := tabsFrame(t, strings.Repeat("x", 79)+"^^end")

	assert.Equal(t, strings.Repeat("x", 79)+"→", ft.Row(1))
	assert.Equal(t, 1, strings.Count(strings.Join(ft.Rows(), ""), "→"))
}

func TestTheOptionThatShowsTabs(t *testing.T) {
	frame, ed, ft := tabsFrame(t, "^ab")

	frame, ok := runCommands(t, frame, ed, "EP'O=(-A)'")
	require.True(t, ok)
	assert.Equal(t, "        ab", ft.Row(1))

	_, ok = runCommands(t, frame, ed, "EP'O=A'")
	require.True(t, ok)
	assert.Equal(t, "→       ab", ft.Row(1))
}

func TestTabsAreDrawnDimmed(t *testing.T) {
	withoutTheme(t)
	oldStyle := lineNumberStyle
	t.Cleanup(func() { lineNumberStyle = oldStyle })
	at := [2]int{3, 1}

	lineNumberStyle = 0
	_, _, ft := tabsFrame(t, "ab^c")
	assert.NotEqual(t, terminal.AttrNormal, ft.marked[at])

	lineNumberStyle = 7
	Screen.redraw()
	assert.Equal(t, 7, ft.styled[at])
	assert.Zero(t, ft.styled[[2]int{4, 1}])
	assert.Zero(t, ft.style, "the style is put back")
}

func TestMarksKeepTheArrowsOfTabs(t *testing.T) {
	t.Run("BlanksAtTheEnd", func(t *testing.T) {
		numberedStyles(t)
		frame, _, ft := tabsFrame(t, "ab ^")
		frame.Options.Set(text.OptTrailingBlanks)
		Screen.redraw()

		assert.Equal(t, "ab →", ft.Row(1))
		for x := 3; x <= 8; x++ {
			assert.Equal(t, trailingStyle, ft.styled[[2]int{x, 1}], "column %d", x)
		}
	})

	t.Run("Selection", func(t *testing.T) {
		withoutTheme(t)
		frame, _, ft := tabsFrame(t, "ab^c^d^e")
		Screen.startSelection(frame, frame.FirstLine(), 5)
		Screen.extendSelection(frame, frame.FirstLine(), 12)
		Screen.Fixup(frame)

		assert.Equal(t, "ab→     c→      d→      e", ft.Row(1), "the first tab is not marked again inside it")
		assert.NotEqual(t, terminal.AttrNormal, ft.marked[[2]int{10, 1}])
	})
}

func TestTabsAreShownAsTheyAreTyped(t *testing.T) {
	withoutTheme(t)
	frame, ed, ft := tabsFrame(t, "ab^c")
	frame.Dot.Col = 2

	typeKeys(t, frame, ed, ft, "x", ctrlA)
	assert.Equal(t, "axb→    c", ft.Row(1))
}
