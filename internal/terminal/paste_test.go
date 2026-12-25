package terminal

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	pasteStart = "\x1b[200~"
	pasteEnd   = "\x1b[201~"
)

func TestTcellPaste(t *testing.T) {
	t.Run("IsOneKeyWithItsText", func(t *testing.T) {
		ClearInterrupt()
		t.Cleanup(ClearInterrupt)
		term, mock := mockTcell(t, 20, 2)

		mock.SendRaw([]byte("a" + pasteStart + "x\ry\x03z\x1a" + pasteEnd + "b"))

		assert.Equal(t, []int{'a', PasteKey, 'b'}, readKeys(t, term, 3))
		assert.Equal(t, Paste{Text: "x\ry\x03z\x1a"}, term.Pasted())
		assert.False(t, Interrupted(), "an interrupt character in a paste is text")
		assert.False(t, suspendRequested.Load(), "and so is a suspend character")
	})

	t.Run("KeepsItsTextWhenPutBack", func(t *testing.T) {
		term, mock := mockTcell(t, 20, 2)
		mock.SendRaw([]byte(pasteStart + "first" + pasteEnd + pasteStart + "second" + pasteEnd))
		require.Equal(t, []int{PasteKey}, readKeys(t, term, 1))
		require.Equal(t, "first", term.Pasted().Text)

		term.UngetKey(PasteKey)

		assert.Equal(t, []int{PasteKey}, readKeys(t, term, 1))
		assert.Equal(t, "first", term.Pasted().Text)
		assert.Equal(t, []int{PasteKey}, readKeys(t, term, 1))
		assert.Equal(t, "second", term.Pasted().Text)
	})
}

func TestTcellPasteWithoutItsEnd(t *testing.T) {
	old := pasteIdleTimeout
	pasteIdleTimeout = 50 * time.Millisecond
	t.Cleanup(func() { pasteIdleTimeout = old })
	term, mock := mockTcell(t, 20, 2)

	mock.SendRaw([]byte(pasteStart + "abc"))

	assert.Equal(t, []int{PasteKey}, readKeys(t, term, 1), "a pause should end the paste")
	assert.Equal(t, Paste{Text: "abc", Stalled: true}, term.Pasted())

	mock.SendRaw([]byte("x" + pasteEnd + "y"))
	assert.Equal(t, []int{'x', 'y'}, readKeys(t, term, 2),
		"keys should be keys again, and the late end of the paste ignored")
}

func TestPastedLines(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		want       []string
	}{
		{"one line", "abc", []string{"abc"}},
		{"line feeds", "a\nb", []string{"a", "b"}},
		{"returns", "a\rb", []string{"a", "b"}},
		{"return line feeds", "a\r\nb", []string{"a", "b"}},
		{"ending with a break", "a\n", []string{"a", ""}},
		{"blank line between", "a\r\rb", []string{"a", "", "b"}},
		{"empty", "", []string{""}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, PastedLines(tc.text))
		})
	}
}

func TestTypePaste(t *testing.T) {
	term, mock := mockTcell(t, 20, 2)
	old := Use(term)
	t.Cleanup(func() { Use(old) })
	mock.SendRaw([]byte(pasteStart + "ab\r\nc" + pasteEnd + "d"))
	require.Equal(t, PasteKey, GetKey())

	TypePaste()

	assert.Equal(t, []int{'a', 'b', CR, 'c', 'd'}, readKeys(t, term, 5))
}

func TestGetInputPaste(t *testing.T) {
	t.Run("TakesAOneLinePaste", func(t *testing.T) {
		term, mock := mockTcell(t, 30, 2)
		old := Use(term)
		t.Cleanup(func() { Use(old) })
		mock.SendRaw([]byte("x" + pasteStart + "yz" + pasteEnd + "!\r"))

		got, n := GetInput("? ", 20)

		assert.Equal(t, "xyz!", got.Slice(1, n))
	})

	t.Run("TakesOnlyTheFirstLine", func(t *testing.T) {
		term, mock := mockTcell(t, 30, 2)
		old := Use(term)
		t.Cleanup(func() { Use(old) })
		mock.SendRaw([]byte(pasteStart + "one\rtwo\r" + pasteEnd + "\r"))

		got, n := GetInput("? ", 20)

		assert.Equal(t, "one", got.Slice(1, n), "the rest should be dropped, not typed")
		assert.False(t, term.KeyPending(), "nothing of the paste should be left to run")
	})
}
