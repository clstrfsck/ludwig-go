package terminal

import (
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"

	"golang.org/x/sys/unix"
)

// suspendRequested records a suspend signal that arrived while a command was
// running, which the key reader acts on before waiting for the next key.
var suspendRequested atomic.Bool

// catchingSuspends records that catchSuspends is routing SIGTSTP to the
// editor, as it does while the editor has the screen.
var catchingSuspends bool

// tstpIgnored records that the editor was started with SIGTSTP ignored, as
// a parent without job control may start it, which then does not want the
// editor to stop.
var tstpIgnored bool

// catchSuspends routes SIGTSTP to the editor, and returns a function that
// stops doing so.
//
// It must be called before ncurses starts. ncurses installs its own SIGTSTP
// handler if it finds the default action, and that handler does not work in
// a multi-threaded process: it stops the process by sending the signal again
// with kill, which any thread may take after the handler has been put back,
// and each screen update sets the signal to be ignored while it runs, which
// discards one still pending. Finding a handler already in place, ncurses
// leaves the signal alone.
func catchSuspends() (stop func()) {
	tstpIgnored = signal.Ignored(syscall.SIGTSTP)
	ch := make(chan os.Signal, 1)
	catchingSuspends = true
	signal.Notify(ch, syscall.SIGTSTP)
	done := make(chan struct{})
	go func() {
		for {
			select {
			case <-ch:
				suspendRequested.Store(true)
			case <-done:
				return
			}
		}
	}()
	return func() {
		signal.Stop(ch)
		catchingSuspends = false
		close(done)
	}
}

// Suspend gives the terminal back to the shell and stops the editor, as the
// suspend character stops other programs. It returns once the shell has
// continued the editor. It reports false, and does nothing, if there is no
// job-control shell to continue the editor.
func Suspend() bool {
	suspendRequested.Store(false)
	if !catchingSuspends || tstpIgnored || !jobControlParent() {
		return false
	}
	reclaim := Lend()
	defer reclaim()
	stopProcess()
	return true
}

// jobControlParent reports whether the editor's parent can continue it once
// stopped: a parent in the editor's session but another process group, as
// a job-control shell is. Otherwise nothing would continue the editor, as
// when it leads its own session.
func jobControlParent() bool {
	parent := os.Getppid()
	sid, err := unix.Getsid(0)
	if err != nil {
		return false
	}
	parentSid, err := unix.Getsid(parent)
	if err != nil || parentSid != sid {
		return false
	}
	parentPgid, err := unix.Getpgid(parent)
	return err == nil && parentPgid != unix.Getpgrp()
}

// stopProcess stops the process and returns once it has been continued.
// It stops with SIGSTOP rather than SIGTSTP: once Go has caught SIGTSTP, its
// handler stays installed, and a SIGTSTP the editor sends itself would only
// be caught again. The signal is sent to the whole process, so any thread
// may take it, perhaps after this one has carried on; waiting for SIGCONT
// makes sure the editor does not go on until it has been stopped and
// continued.
func stopProcess() {
	cont := make(chan os.Signal, 1)
	signal.Notify(cont, syscall.SIGCONT)
	defer signal.Stop(cont)

	if syscall.Kill(os.Getpid(), syscall.SIGSTOP) == nil {
		<-cont
	}
}
