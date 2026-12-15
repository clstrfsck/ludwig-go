// Tests for the help command, which shows entries from the embedded help
// file a page at a time.

package ludwig

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

const (
	morePrompt  = "<space> for more, <return> to exit :"
	topicPrompt = "Command or Section or <return> to exit :"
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

	t.Run("SpaceShowsTheNextPage", func(t *testing.T) {
		screens, ok := helpScreens(t, "H'G'", " ", "")

		require.True(t, ok)
		require.Len(t, screens, 2)
		assert.Contains(t, screens[0], "G       GET")
		assert.Contains(t, screens[0], morePrompt)
		assert.NotContains(t, screens[0], "EXAMPLES:")
		assert.Contains(t, screens[1], "EXAMPLES:")
		assert.Contains(t, screens[1], topicPrompt)
	})

	t.Run("ReturnLeavesTheEntryForAnother", func(t *testing.T) {
		screens, ok := helpScreens(t, "H'G'", "", "")

		require.True(t, ok)
		require.Len(t, screens, 2)
		assert.NotContains(t, screens[1], "EXAMPLES:")
		assert.Contains(t, screens[1], topicPrompt)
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

	t.Run("ReportsAnUnknownTopic", func(t *testing.T) {
		screens, ok := helpScreens(t, "H'NOSUCH'", "")

		require.True(t, ok, "help never fails")
		require.Len(t, screens, 1)
		assert.Contains(t, screens[0], "Can't find Command or Section in HELP")
		assert.Contains(t, screens[0], topicPrompt)
	})

	t.Run("InterruptEndsHelp", func(t *testing.T) {
		var screens []string
		returnsWithin(t, func() { screens, _ = helpScreens(t, "H'G'") })

		assert.NotContains(t, strings.Join(screens, "\n"), "EXAMPLES:", "the next page should not be shown")
	})

	t.Run("RefusedInBatchMode", func(t *testing.T) {
		frame, ed, _ := commandFrame(t)
		terminal.LudwigMode = terminal.LudwigBatch

		_, ok := runCommands(t, frame, ed, "H'A'")

		assert.False(t, ok)
	})
}
