package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestErrorMessage(t *testing.T) {
	assert.Equal(t, "No such span.", MsgNoSuchSpan.Error())
}

func TestScreenMessageShowsError(t *testing.T) {
	t.Run("ShowsTheMessage", func(t *testing.T) {
		ft := useFakeTerminal(t, 40, 5)

		Screen.Message(MsgNoSuchSpan)

		assert.Equal(t, MsgNoSuchSpan, ft.Shown())
	})

	t.Run("NilShowsNothing", func(t *testing.T) {
		ft := useFakeTerminal(t, 40, 5)

		Screen.Message(nil)

		assert.Equal(t, Error(""), ft.Shown())
	})

	t.Run("QuietShowsNothing", func(t *testing.T) {
		ft := useFakeTerminal(t, 40, 5)

		Screen.Message(ErrQuiet)

		assert.Equal(t, Error(""), ft.Shown())
	})
}
