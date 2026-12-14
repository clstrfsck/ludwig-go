package terminal

/*
#include <signal.h>

// stop_process stops the process with SIGTSTP's default action and returns
// once it has been continued. raise sends the signal to the calling thread,
// so it is acted on before raise returns; kill would let any thread take it,
// possibly after the editor had carried on. The disposition the editor had
// is put back afterwards, exactly as it was.
static int stop_process(void) {
	struct sigaction dfl, old;
	sigset_t tstp, mask;
	sigemptyset(&dfl.sa_mask);
	dfl.sa_flags = 0;
	dfl.sa_handler = SIG_DFL;
	sigemptyset(&tstp);
	sigaddset(&tstp, SIGTSTP);
	pthread_sigmask(SIG_UNBLOCK, &tstp, &mask);
	sigaction(SIGTSTP, &dfl, &old);
	int result = raise(SIGTSTP);
	sigaction(SIGTSTP, &old, NULL);
	pthread_sigmask(SIG_SETMASK, &mask, NULL);
	return result;
}
*/
import "C"

import (
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
)

// suspendRequested records a suspend signal that arrived while a command was
// running, which the key reader acts on before waiting for the next key.
var suspendRequested atomic.Bool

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
	ch := make(chan os.Signal, 1)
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
		close(done)
	}
}

// Suspend gives the terminal back to the shell and stops the editor, as the
// suspend character stops other programs. It returns once the shell has
// continued the editor, or at once if there is no job-control shell to do
// so. The caller redraws afterwards.
func Suspend() bool {
	suspendRequested.Store(false)
	reclaim := Lend()
	defer reclaim()
	return C.stop_process() == 0
}
