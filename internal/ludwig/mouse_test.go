// Tests for the mouse: clicks and the wheel, which arrive as the MOUSE key.

package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"ludwig-go/internal/terminal"
)

func TestTheMouseIsIgnoredWhereNothingUsesIt(t *testing.T) {
	t.Run("AtAYesOrNoQuestion", func(t *testing.T) {
		ft := useFakeTerminal(t, 20, 6)
		_, lines := screenFrame(t, 20, 6, []string{"text"})
		Screen.load(lines[0])
		ft.Click(2, 1)
		ft.Type('Y')

		got := Screen.verify(frameOf(lines[0].Group.Frame), "Sure? ")

		require.False(t, terminal.Interrupted(), "the test ran out of keys")
		assert.Equal(t, verifyReplyYes, got)
	})

	t.Run("AtAPrompt", func(t *testing.T) {
		ft := useFakeTerminal(t, 20, 6)
		ft.Click(2, 1)
		ft.TypeString("ab")
		ft.Wheel(1, 2, 1)
		ft.Type(13)

		got, n := terminal.GetInput("P: ", 10)

		assert.Equal(t, "ab", got.Slice(1, n))
	})

	t.Run("InACommandBeingTyped", func(t *testing.T) {
		ft := useFakeTerminal(t, 20, 6)
		ft.Click(2, 1)
		ft.Type('J')
		ps := &parseState{}

		require.True(t, nextKey(ps))

		assert.Equal(t, int('J'), ps.key)
	})
}
