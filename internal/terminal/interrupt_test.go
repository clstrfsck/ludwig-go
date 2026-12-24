package terminal

import (
	"os"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInterruptFlag(t *testing.T) {
	t.Cleanup(ClearInterrupt)

	ClearInterrupt()
	assert.False(t, Interrupted(), "a cleared flag reports no interrupt")

	Interrupt()
	assert.True(t, Interrupted(), "Interrupt sets the flag")

	ClearInterrupt()
	assert.False(t, Interrupted(), "ClearInterrupt forgets it")
}

func TestCatchInterrupts(t *testing.T) {
	t.Cleanup(ClearInterrupt)
	ClearInterrupt()

	stop := CatchInterrupts()
	defer stop()

	// The editor must survive the signal rather than being killed by it,
	// which is the whole point: a command is abandoned, not the session.
	require.NoError(t, syscall.Kill(os.Getpid(), syscall.SIGINT))

	assert.Eventually(t, Interrupted, time.Second, time.Millisecond,
		"SIGINT should set the interrupt flag")
}

func TestCatchInterruptsStopIsIdempotent(t *testing.T) {
	t.Cleanup(ClearInterrupt)
	stop := CatchInterrupts()
	stop()
	assert.NotPanics(t, func() { stop() },
		"Free may run after the terminal is already closed")
}

func TestInterruptCharDefault(t *testing.T) {
	// GetKey compares the key it read against this, so a wrong default would
	// stop CTRL/C being recognised on a terminal that cannot be queried.
	assert.Equal(t, 3, interruptChar, "the interrupt character defaults to CTRL/C")
}
