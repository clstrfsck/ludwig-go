// Tests for the help command, which shows entries from the embedded help
// file a page at a time.

package ludwig

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/help"
	"ludwig-go/internal/highlight"
	"ludwig-go/internal/terminal"
)

// helpScreens runs commands and answers each help prompt with the next of
// replies, each followed by RETURN unless it ends in a space. It returns the
// screen as it was at each prompt.
func helpScreens(t *testing.T, commands string, replies ...string) ([]string, bool) {
	t.Helper()
	frame, ed, ft := commandFrame(t)
	for i, r := range replies {
		if !strings.HasSuffix(r, " ") {
			replies[i] = r + "\r"
		}
	}
	screens, _, ok := runAnswering(t, frame, ed, ft, commands, replies...)
	return screens, ok
}

// helpKeys runs commands and types the next of keys at each help prompt. It
// returns the screen as it was at each, and lets an interrupt end the help.
func helpKeys(t *testing.T, commands string, keys ...[]int) []string {
	t.Helper()
	frame, ed, ft := commandFrame(t)
	return helpKeysOn(t, frame, ed, ft, commands, keys...)
}

func helpKeysOn(t *testing.T, frame *Frame, ed *Editor, ft *fakeTerminal, commands string, keys ...[]int) []string {
	t.Helper()
	var screens []string
	want := len(keys) + 1
	ft.idle = func() {
		screens = append(screens, strings.Join(ft.Rows(), "\n"))
		if len(keys) > 0 {
			ft.Type(keys[0]...)
			keys = keys[1:]
		}
	}
	returnsWithin(t, func() { runCommands(t, frame, ed, commands) })
	require.GreaterOrEqual(t, len(screens), want)
	return screens
}

// helpAfterResize runs commands, types typed at the help prompt, and changes the
// size of the screen once that has been read. It returns the screen after that.
func helpAfterResize(t *testing.T, commands string, width, height int, typed ...int) string {
	t.Helper()
	frame, ed, ft := commandFrame(t)
	var screen string
	resized := false
	ft.idle = func() {
		switch {
		case len(typed) > 0:
			ft.Type(typed...)
			typed = nil
		case !resized:
			resized = true
			ft.resize(width, height)
			ft.Type(terminal.ResizeKey)
		default:
			screen = strings.Join(ft.Rows(), "\n")
		}
	}
	returnsWithin(t, func() { runCommands(t, frame, ed, commands) })
	return screen
}

const (
	morePrompt  = "<space> for more, <return> to exit :"
	topicPrompt = "Command or section or <return> to exit :"
	lastPrompt  = "Command or section, <backspace> for back, or <return> to exit :"
)

func TestHelp(t *testing.T) {
	t.Run("ShowsTheEntryAsked", func(t *testing.T) {
		screens, ok := helpScreens(t, "H'A'", "")

		require.True(t, ok)
		require.Len(t, screens, 1)
		assert.Contains(t, screens[0], "A       ADVANCE")
		assert.Contains(t, screens[0], topicPrompt)
	})

	t.Run("WithoutATopicShowsTheContents", func(t *testing.T) {
		screens, ok := helpScreens(t, "H''", "")

		require.True(t, ok)
		require.Len(t, screens, 1)
		assert.Contains(t, screens[0], "Help for Ludwig users")
	})

	t.Run("SpaceShowsTheNextScreenful", func(t *testing.T) {
		screens, ok := helpScreens(t, "H'G'", " ", " ", "")

		require.True(t, ok)
		require.Len(t, screens, 3)
		assert.Contains(t, screens[0], "G       GET")
		assert.Contains(t, screens[0], morePrompt)
		assert.NotContains(t, screens[0], "G'cat'")
		assert.Contains(t, screens[1], "G'cat'")
		assert.Contains(t, screens[2], lastPrompt)
		assert.Regexp(t, `exit : +\d\d%$`, screens[0])
		assert.Regexp(t, `exit : +100%$`, screens[2])
	})

	t.Run("ReturnLeavesTheHelpFromAnywhere", func(t *testing.T) {
		screens, ok := helpScreens(t, "H'G'", "")

		require.True(t, ok)
		assert.Len(t, screens, 1)
	})

	t.Run("HelpThatFitsHasNoPercentage", func(t *testing.T) {
		screens, _ := helpScreens(t, "H'A'", "")

		assert.NotContains(t, screens[0], "%")
	})

	t.Run("ArrowsScrollOneRow", func(t *testing.T) {
		screens := helpKeys(t, "H'3'", []int{terminal.UpKey}, []int{terminal.DownKey}, []int{terminal.UpKey})

		first, second := strings.Split(screens[0], "\n"), strings.Split(screens[2], "\n")
		assert.Equal(t, screens[0], screens[1], "there is nothing above the start")
		assert.Equal(t, first[1:22], second[:21])
		assert.Equal(t, screens[0], screens[3])
	})

	t.Run("AScreenfulKeepsTwoRowsInView", func(t *testing.T) {
		screens := helpKeys(t, "H'3'", []int{terminal.PageDownKey})

		first, second := strings.Split(screens[0], "\n"), strings.Split(screens[1], "\n")
		assert.Equal(t, first[20:22], second[:2])
	})

	t.Run("HomeAndEnd", func(t *testing.T) {
		screens := helpKeys(t, "H'3'", []int{terminal.EndKey}, []int{terminal.DownKey}, []int{terminal.HomeKey})

		assert.Contains(t, screens[1], "100%")
		assert.Equal(t, screens[1], screens[2], "there is nothing below the end")
		assert.Equal(t, screens[0], screens[3])
	})

	t.Run("OnlyTheEndIs100Percent", func(t *testing.T) {
		screens := helpKeys(t, "H'3'", []int{terminal.EndKey}, []int{terminal.UpKey})

		assert.Contains(t, screens[2], "99%")
		assert.Contains(t, screens[2], morePrompt[:len("<space> for more")])
	})

	t.Run("ScrollingKeysDoNothingOnceATopicIsTyped", func(t *testing.T) {
		screens := helpKeys(t, "H'G'", []int{'a', terminal.DownKey, terminal.EndKey, terminal.CR})

		assert.Contains(t, screens[1], "A       ADVANCE")
	})

	t.Run("ShowsTheTopicTypedNextIgnoringCase", func(t *testing.T) {
		screens, ok := helpScreens(t, "H'A'", "j", "")

		require.True(t, ok)
		require.Len(t, screens, 2)
		assert.Contains(t, screens[1], "J       JUMP")
		assert.NotContains(t, screens[1], "ADVANCE")
	})

	t.Run("SpaceForATopicShowsTheContents", func(t *testing.T) {
		screens, ok := helpScreens(t, "H'A'", " ", "")

		require.True(t, ok)
		require.Len(t, screens, 2)
		assert.Contains(t, screens[1], "Help for Ludwig users")
	})

	t.Run("TakesATopicPastedWithSpacesAroundIt", func(t *testing.T) {
		frame, ed, ft := commandFrame(t)
		ft.QueuePaste(terminal.Paste{Text: " sd "})

		screens := helpKeysOn(t, frame, ed, ft, "H'G'")

		assert.Contains(t, screens[0], "SD      SPAN DEFINE")
	})

	t.Run("ReportsAnUnknownTopic", func(t *testing.T) {
		screens, ok := helpScreens(t, "H'NOSUCH'", "")

		require.True(t, ok, "help never fails")
		require.Len(t, screens, 1)
		assert.Contains(t, screens[0], "Can't find command or section in HELP")
		assert.Contains(t, screens[0], topicPrompt)
	})

	t.Run("TakesATopicAfterAnUnknownOne", func(t *testing.T) {
		screens, _ := helpScreens(t, "H'NOSUCH'", "j", "")

		require.Len(t, screens, 2)
		assert.Contains(t, screens[1], "J       JUMP")
		assert.NotContains(t, screens[1], "Can't find")
	})

	t.Run("BackspaceGoesBack", func(t *testing.T) {
		screens := helpKeys(t, "H'G'", []int{' '}, []int{terminal.DEL}, []int{terminal.PageDownKey}, []int{terminal.PageUpKey})

		assert.Equal(t, screens[0], screens[2])
		assert.Equal(t, screens[1], screens[3])
		assert.Equal(t, screens[0], screens[4])
	})

	t.Run("BackspaceTakesBackATypedCharacterFirst", func(t *testing.T) {
		screens := helpKeys(t, "H'G'", []int{' '}, []int{'x', terminal.DEL, 'a', terminal.CR})

		assert.Contains(t, screens[2], "A       ADVANCE")
	})

	t.Run("BackspaceAtTheStartStaysThere", func(t *testing.T) {
		screens := helpKeys(t, "H'G'", []int{terminal.DEL})

		assert.Equal(t, screens[0], screens[1])
	})

	t.Run("InterruptEndsHelp", func(t *testing.T) {
		var screens []string
		returnsWithin(t, func() { screens, _ = helpScreens(t, "H'G'") })

		assert.NotContains(t, strings.Join(screens, "\n"), "G'cat'", "the next screenful should not be shown")
	})

	t.Run("RefusedInBatchMode", func(t *testing.T) {
		frame, ed, _ := commandFrame(t)
		terminal.LudwigMode = terminal.LudwigBatch

		_, ok := runCommands(t, frame, ed, "H'A'")

		assert.False(t, ok)
	})
}

func TestHelpFitsTheScreen(t *testing.T) {
	t.Cleanup(func() { terminal.TtWinChanged = false })

	t.Run("ATallScreenShowsMore", func(t *testing.T) {
		frame, ed, ft := commandFrame(t)
		ft.resize(80, 60)
		screens := helpKeysOn(t, frame, ed, ft, "H'G'")

		assert.Contains(t, screens[0], "EXAMPLES:")
		assert.True(t, strings.HasPrefix(screens[0], "  G       GET\n"))
		assert.Contains(t, screens[0], topicPrompt)
	})

	t.Run("ThePercentageEndsWhereTheTextDoes", func(t *testing.T) {
		for width, end := range map[int]int{60: 60, 80: 79, 200: 79} {
			frame, ed, ft := commandFrame(t)
			ft.resize(width, 24)
			screens := helpKeysOn(t, frame, ed, ft, "H'3'")

			rows := strings.Split(screens[0], "\n")
			prompt := rows[len(rows)-1]
			assert.Regexp(t, `\d%$`, prompt)
			assert.Len(t, prompt, end, "on a screen of %d columns", width)
		}
	})

	t.Run("AResizeKeepsThePlace", func(t *testing.T) {
		frame, ed, ft := commandFrame(t)
		var screens []string
		ft.idle = func() {
			screens = append(screens, strings.Join(ft.Rows(), "\n"))
			switch len(screens) {
			case 1:
				ft.Type(' ')
			case 2:
				ft.resize(50, 15)
				ft.Type(terminal.ResizeKey)
			}
		}
		returnsWithin(t, func() { runCommands(t, frame, ed, "H'G'") })

		require.Len(t, screens, 3)
		assert.Contains(t, strings.Split(screens[1], "\n")[1], "EXAMPLES:")
		assert.Contains(t, strings.Split(screens[2], "\n")[1], "EXAMPLES:")
		assert.Len(t, strings.Split(screens[2], "\n"), 15)
	})

	t.Run("AResizeWrapsTheTextAgain", func(t *testing.T) {
		resized := helpAfterResize(t, "H'G'", 50, 15)

		frame, ed, ft := commandFrame(t)
		ft.resize(50, 15)
		assert.Equal(t, helpKeysOn(t, frame, ed, ft, "H'G'")[0], resized)
	})

	t.Run("AResizeShowsAgainThatATopicIsUnknown", func(t *testing.T) {
		rows := strings.Split(helpAfterResize(t, "H'NOSUCH'", 60, 12), "\n")

		assert.Contains(t, rows[0], "Can't find command or section in HELP")
		assert.Contains(t, rows[11], topicPrompt)
	})

	t.Run("AResizeKeepsWhatIsTyped", func(t *testing.T) {
		for _, topic := range []string{"G", "NOSUCH"} {
			resized := helpAfterResize(t, "H'"+topic+"'", 60, 12, 's')
			assert.Regexp(t, `exit : ?s( |$)`, strings.Split(resized, "\n")[11])

			screens := helpKeys(t, "H'"+topic+"'", []int{'s', terminal.ResizeKey, 'd', terminal.CR})
			assert.Contains(t, screens[1], "SD      SPAN DEFINE")
		}
	})

	t.Run("WhatIsDeletedAfterAResizeStaysDeleted", func(t *testing.T) {
		screens := helpKeys(t, "H'3'", []int{'s', terminal.ResizeKey, terminal.DEL, terminal.DownKey}, []int{terminal.UpKey})

		assert.Equal(t, screens[0], screens[2])
	})

	t.Run("ManyResizesKeepThePlace", func(t *testing.T) {
		heights := []int{14}
		for height := 15; height <= 24; height++ {
			heights = append(heights, height)
		}
		frame, ed, ft := commandFrame(t)
		ft.resize(80, 24)
		var atEnd, screen string
		ft.idle = func() {
			screen = strings.Join(ft.Rows(), "\n")
			switch {
			case atEnd == "" && !strings.Contains(screen, "100%"):
				ft.Type(terminal.EndKey)
			case len(heights) > 0:
				if atEnd == "" {
					atEnd = screen
				}
				ft.resize(80, heights[0])
				ft.Type(terminal.ResizeKey)
				heights = heights[1:]
			}
		}
		returnsWithin(t, func() { runCommands(t, frame, ed, "H'3'") })

		assert.Empty(t, heights)
		assert.NotEmpty(t, atEnd)
		assert.Equal(t, atEnd, screen)
	})
}

func TestHelpStyles(t *testing.T) {
	t.Run("WithATheme", func(t *testing.T) {
		loaded, err := highlight.LoadTheme("catppuccin-mocha")
		require.NoError(t, err)
		frame, ed, ft := commandFrame(t)
		styles := numberStylesOf(t, loaded)
		plain := loaded.DefaultStyle()
		var styled map[[2]int]int
		var labelRow int
		ft.idle = func() {
			styled = maps.Clone(ft.styled)
			labelRow = slices.IndexFunc(ft.Rows(), func(row string) bool {
				return strings.Contains(row, "LEADING PARAMETER:")
			}) + 1
		}
		returnsWithin(t, func() { runCommands(t, frame, ed, "H'D'") })

		title := styles[styled[[2]int{3, 1}]]
		assert.True(t, title.Bold && title.Underline)
		assert.NotEqual(t, plain.FG, title.FG, "the title is in the colour of headings")
		assert.Zero(t, styled[[2]int{4, 1}], "the gap after the key is plain")
		assert.Zero(t, ft.style)

		label := styles[styled[[2]int{3, labelRow}]]
		assert.True(t, label.Bold && !label.Underline)
		assert.Equal(t, title.FG, label.FG)
	})

	t.Run("WithoutAThemeUsesAttributes", func(t *testing.T) {
		frame, ed, ft := commandFrame(t)
		withoutTheme(t)
		var title terminal.Attr
		ft.idle = func() { title = ft.marked[[2]int{3, 1}] }
		returnsWithin(t, func() { runCommands(t, frame, ed, "H'D'") })

		assert.NotEqual(t, terminal.AttrNormal, title)
		assert.Equal(t, terminal.AttrNormal, ft.attr)
	})

	t.Run("EachStyleHasItsAttributeWithoutATheme", func(t *testing.T) {
		ft := useFakeTerminal(t, 40, 1)
		for style, setAttr := range map[help.Style]func(){
			help.Plain:        terminal.Normal,
			help.Title:        terminal.BoldUnderline,
			help.Subheading:   terminal.Bold,
			help.MinorHeading: terminal.Italic,
			help.Strong:       terminal.Bold,
			help.Code:         terminal.Normal,
			help.Placeholder:  terminal.Italic,
		} {
			setAttr()
			want := ft.attr
			terminal.Normal()
			terminal.MoveCurs(1, 1)
			helpStyles(nil).draw(help.Span{Text: "x", Style: style})

			assert.Equal(t, want, ft.marked[[2]int{1, 1}], "style %d", style)
			assert.Equal(t, terminal.AttrNormal, ft.attr)
		}
	})
}
