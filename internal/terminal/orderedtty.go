package terminal

import (
	"errors"
	"sync"

	"github.com/gdamore/tcell/v3"
)

// errTtyStopped is what reading a stopped terminal gives.
var errTtyStopped = errors.New("terminal stopped")

// orderedTty keeps a terminal's reads from overlapping its restart. tcell
// reads in a goroutine of its own, which it stops waiting for, but does not
// wait for, when the screen is suspended. Resumed, the screen restarts the
// terminal while that read may still be running or yet to begin, and a read
// begun on the restarted terminal would take keys typed on it and drop them.
// So a read once the terminal is stopped fails at once, and Start waits for
// a read still running, which Stop has woken, to return.
type orderedTty struct {
	tcell.Tty
	mu      sync.Mutex
	idle    *sync.Cond
	running bool
	reading int
}

func newOrderedTty(tty tcell.Tty) *orderedTty {
	t := &orderedTty{Tty: tty}
	t.idle = sync.NewCond(&t.mu)
	return t
}

func (t *orderedTty) Read(b []byte) (int, error) {
	t.mu.Lock()
	if !t.running {
		t.mu.Unlock()
		return 0, errTtyStopped
	}
	t.reading++
	t.mu.Unlock()
	defer func() {
		t.mu.Lock()
		t.reading--
		t.idle.Broadcast()
		t.mu.Unlock()
	}()
	return t.Tty.Read(b)
}

func (t *orderedTty) Start() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	for t.reading > 0 {
		t.idle.Wait()
	}
	err := t.Tty.Start()
	t.running = err == nil
	return err
}

func (t *orderedTty) Stop() error {
	t.mu.Lock()
	t.running = false
	t.mu.Unlock()
	return t.Tty.Stop()
}
