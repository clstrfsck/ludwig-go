package terminal

import (
	"testing"
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// heldTty is a terminal whose reads wait until the test releases them, and
// which counts the reads that reach it.
type heldTty struct {
	tcell.Tty
	reads   chan struct{}
	release chan struct{}
}

func newHeldTty() *heldTty {
	return &heldTty{reads: make(chan struct{}, 10), release: make(chan struct{})}
}

func (h *heldTty) Start() error { return nil }
func (h *heldTty) Stop() error  { return nil }

func (h *heldTty) Read(b []byte) (int, error) {
	h.reads <- struct{}{}
	<-h.release
	return copy(b, "x"), nil
}

func TestOrderedTtyReadsOnlyWhileStarted(t *testing.T) {
	held := newHeldTty()
	close(held.release)
	tty := newOrderedTty(held)
	b := make([]byte, 1)

	_, err := tty.Read(b)
	assert.ErrorIs(t, err, errTtyStopped, "before Start")

	require.NoError(t, tty.Start())
	require.NoError(t, tty.Stop())
	_, err = tty.Read(b)
	assert.ErrorIs(t, err, errTtyStopped, "after Stop")
	assert.Empty(t, held.reads, "and the terminal is not read")
}

func TestOrderedTtyStartWaitsForARunningRead(t *testing.T) {
	held := newHeldTty()
	tty := newOrderedTty(held)
	require.NoError(t, tty.Start())
	read := make(chan error, 1)
	go func() {
		_, err := tty.Read(make([]byte, 1))
		read <- err
	}()
	<-held.reads
	require.NoError(t, tty.Stop())

	started := make(chan error, 1)
	go func() { started <- tty.Start() }()
	select {
	case <-started:
		t.Fatal("Start returned while a read was still running")
	case <-time.After(50 * time.Millisecond):
	}

	close(held.release)
	require.NoError(t, <-read)
	select {
	case err := <-started:
		require.NoError(t, err, "once the read has returned, the terminal starts")
	case <-time.After(2 * time.Second):
		t.Fatal("Start did not return once the read had")
	}
	n, err := tty.Read(make([]byte, 1))
	assert.NoError(t, err)
	assert.Equal(t, 1, n, "and reads again")
}
