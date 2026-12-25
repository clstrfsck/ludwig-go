package terminal

import (
	"os"

	"golang.org/x/sys/unix"
)

// interruptChar and suspendChar are the terminal's interrupt and suspend
// characters, usually CTRL/C and CTRL/Z. The terminal is in raw mode, so the
// driver never turns them into signals: they arrive as keys, and these
// record which keys to treat as the interrupt and the suspend. A terminal
// that cannot be queried keeps the usual ones.
var (
	interruptChar = 3
	suspendChar   = 26
)

// readControlChars records the terminal's own interrupt and suspend
// characters, so that whatever the user has configured is recognised.
func readControlChars() {
	termios, err := unix.IoctlGetTermios(int(os.Stdin.Fd()), getTermios)
	if err != nil {
		return
	}
	// A disabled character is _POSIX_VDISABLE, which is not a key the user
	// can type, so keeping the default is no worse.
	if c := int(termios.Cc[unix.VINTR]); c > 0 && c < 0x7f {
		interruptChar = c
	}
	if c := int(termios.Cc[unix.VSUSP]); c > 0 && c < 0x7f {
		suspendChar = c
	}
}
