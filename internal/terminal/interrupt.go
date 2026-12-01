package terminal

import (
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
)

// interrupted records that the user has asked to abandon what the editor is
// doing, by typing the terminal's interrupt character (usually CTRL/C). A
// signal handler sets it from another goroutine, so it is atomic.
var interrupted atomic.Bool

// Interrupted reports whether an interrupt is pending. The long-running
// operations poll it, so that a search or a repeated command can be
// abandoned part way through.
func Interrupted() bool {
	return interrupted.Load()
}

// Interrupt records an interrupt, as the key reader does when the interrupt
// character arrives as an ordinary key rather than as a signal.
func Interrupt() {
	interrupted.Store(true)
}

// ClearInterrupt forgets a pending interrupt. The command loop calls it once
// it has abandoned the command and tidied the screen.
func ClearInterrupt() {
	interrupted.Store(false)
}

// CatchInterrupts makes the interrupt character set the interrupt flag
// instead of killing the editor, and returns a function that stops catching
// it, which may be called more than once. Without this the editor would die
// part way through a command, losing whatever had not been written out.
//
// The channel is buffered because signal.Notify never blocks: one pending
// interrupt is as good as several, since the flag is a single boolean.
func CatchInterrupts() (stop func()) {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT)
	done := make(chan struct{})
	go func() {
		for {
			select {
			case <-ch:
				Interrupt()
			case <-done:
				return
			}
		}
	}()
	var once sync.Once
	return func() {
		once.Do(func() {
			signal.Stop(ch)
			close(done)
		})
	}
}
