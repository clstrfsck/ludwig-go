package window

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ludwig-go/internal/terminal"
)

func clipboardOf(text string, failures int) clipboard {
	return clipboard{read: func() (string, error) {
		if failures > 0 {
			failures--
			return "", errors.New("no child processes")
		}
		return text, nil
	}}
}

func TestPaste(t *testing.T) {
	for _, tc := range []struct {
		name      string
		clipboard clipboard
		pasted    bool
	}{
		{"Text", clipboardOf("one\ntwo é", 0), true},
		{"TextAfterAFailure", clipboardOf("one\ntwo é", 1), true},
		{"Nothing", clipboardOf("", 0), false},
		{"Failure", clipboardOf("x", 2), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWindow(10, 2)
			w.clipboard = tc.clipboard
			w.paste()
			require.Equal(t, tc.pasted, w.grid.KeyPending())
			if tc.pasted {
				assert.Equal(t, terminal.PasteKey, w.grid.ReadKey())
				assert.Equal(t, terminal.Paste{Text: "one\ntwo é"}, w.grid.Pasted())
			}
		})
	}
}

func TestSetClipboard(t *testing.T) {
	w := newWindow(10, 2)
	var written []string
	w.clipboard = clipboard{write: func(text string) error {
		written = append(written, text)
		return errors.New("ignored")
	}}
	w.Terminal().SetClipboard("one\ntwo é")
	assert.Equal(t, []string{"one\ntwo é"}, written)
}

func TestClipboard(t *testing.T) {
	w := newWindow(10, 2)
	w.clipboard = clipboardOf("one\ntwo é", 0)
	got, ok := w.Terminal().Clipboard()
	assert.True(t, ok)
	assert.Equal(t, "one\ntwo é", got)
}

func TestClipboardThatHangs(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		hung := make(chan struct{})
		defer close(hung)
		c := clipboard{
			read: func() (string, error) {
				<-hung
				return "late", nil
			},
			write: func(string) error {
				<-hung
				return nil
			},
		}
		start := time.Now()
		_, ok := c.readText()
		assert.False(t, ok)
		assert.Equal(t, errClipboardTimeout, c.writeText("x"))
		assert.Equal(t, 2*clipboardTimeout, time.Since(start))
	})
}
