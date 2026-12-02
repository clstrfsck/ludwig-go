package ludwig

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// returnsWithin runs f and fails the test if it does not return in time.
// The prompts below used to spin forever on an interrupt, so without the
// timeout a regression would hang the whole test run instead of failing.
func returnsWithin(t *testing.T, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		f()
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("prompt did not return after an interrupt; it is spinning on GetKey")
	}
}

// Each prompt loops reading keys until a terminator. GetKey returns at once
// while an interrupt is pending, so a loop that only stops on a terminator
// spins. The fake terminal raises an interrupt once its keys run out, which
// is the situation a CTRL/C at the prompt creates.
func TestPromptsStopOnInterrupt(t *testing.T) {
	t.Run("ScreenHelpPrompt", func(t *testing.T) {
		ft := useFakeTerminal(t, 40, 10)
		ft.TypeString("AB") // no terminator follows
		var reply string
		returnsWithin(t, func() { reply = screenHelpPrompt("Topic : ") })
		assert.True(t, terminal.Interrupted())
		assert.Equal(t, "AB", reply, "keys typed before the interrupt are kept")
	})

	t.Run("GetInput", func(t *testing.T) {
		ft := useFakeTerminal(t, 40, 10)
		ft.TypeString("XY")
		var outlen int
		returnsWithin(t, func() { _, outlen = terminal.GetInput("Frame  : ", text.MaxStrLen) })
		assert.True(t, terminal.Interrupted())
		assert.Equal(t, 2, outlen)
	})

	t.Run("GetText", func(t *testing.T) {
		ft := useFakeTerminal(t, 40, 10)
		ft.TypeString("pq")
		buf := text.NewBlankStr(text.MaxStrLen)
		var n int
		returnsWithin(t, func() { n = terminal.GetText(10, buf) })
		assert.True(t, terminal.Interrupted())
		assert.Equal(t, 2, n)
	})
}
