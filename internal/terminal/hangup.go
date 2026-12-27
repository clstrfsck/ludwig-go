package terminal

import (
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
)

// hangupSignal holds the signal, SIGHUP or SIGTERM, that has told the
// editor to wind up, or 0 if none has.
var hangupSignal atomic.Int32

// windup is what the editor does once told to wind up; see OnHangup.
var windup func(lostTerminal bool)

// OnHangup sets what the editor does when, while it has the screen, its
// terminal hangs up (SIGHUP) or it is told to terminate (SIGTERM). The
// signal interrupts the command running, and windup runs the next time a
// key is wanted, on the goroutine that wants it, so that it finds the
// editor between edits. lostTerminal reports whether the terminal has gone,
// so that nothing more can be shown on it. windup must not return.
//
// Unless this is called before the terminal is started, the signals kill
// the editor as they kill other programs.
func OnHangup(f func(lostTerminal bool)) {
	windup = f
}

// hangUp tells the editor to wind up as sig does, interrupting the command
// running and calling wake to stop the key reader waiting.
func hangUp(sig syscall.Signal, wake func()) {
	hangupSignal.CompareAndSwap(0, int32(sig))
	Interrupt()
	wake()
}

// catchHangups has each of signals tell the editor to wind up, and returns a
// function that stops doing so.
func catchHangups(wake func(), signals ...os.Signal) (stop func()) {
	ch := make(chan os.Signal, 1)
	for _, sig := range signals {
		signal.Notify(ch, sig)
	}
	done := make(chan struct{})
	go func() {
		for {
			select {
			case sig := <-ch:
				hangUp(sig.(syscall.Signal), wake)
			case <-done:
				return
			}
		}
	}()
	return func() {
		signal.Stop(ch)
		close(done)
	}
}

// WindingUp reports whether a signal has told the editor to wind up. The
// interrupt it raises then ends what is in hand, but work in hand, such as
// text being typed, is kept for the windup to save rather than discarded as
// an interrupt otherwise discards it.
func WindingUp() bool {
	return hangupSignal.Load() != 0
}

// windUpIfTold runs windup if a signal has told the editor to wind up.
func windUpIfTold() {
	if sig := syscall.Signal(hangupSignal.Load()); sig != 0 && windup != nil {
		windup(sig == syscall.SIGHUP)
	}
}
