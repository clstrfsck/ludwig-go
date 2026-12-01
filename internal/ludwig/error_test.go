package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"ludwig-go/internal/files"
	"ludwig-go/internal/text"
)

func TestErrorMessage(t *testing.T) {
	assert.Equal(t, "No such span.", MsgNoSuchSpan.Error())
}

func TestScreenMessageShowsError(t *testing.T) {
	t.Run("ShowsTheMessage", func(t *testing.T) {
		ft := useFakeTerminal(t, 40, 5)

		ShowMessage(MsgNoSuchSpan)

		assert.Equal(t, MsgNoSuchSpan, ft.Shown())
	})

	t.Run("NilShowsNothing", func(t *testing.T) {
		ft := useFakeTerminal(t, 40, 5)

		ShowMessage(nil)

		assert.Equal(t, text.Error(""), ft.Shown())
	})

	t.Run("QuietShowsNothing", func(t *testing.T) {
		ft := useFakeTerminal(t, 40, 5)

		ShowMessage(text.ErrQuiet)

		assert.Equal(t, text.Error(""), ft.Shown())
	})
}

func TestShowMessageGoesThroughHook(t *testing.T) {
	useFakeTerminal(t, 40, 5)
	var got []string
	ShowMessageText = func(message string) { got = append(got, message) }

	ShowMessage(MsgNoSuchSpan)
	ShowMessage(nil)
	ShowMessage(text.ErrQuiet)
	files.ShowMessage("from files")

	assert.Equal(t, []string{"No such span.", "from files"}, got,
		"editor and file-package messages should both reach the installed hook")
}
