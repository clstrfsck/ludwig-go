package terminal

import (
	"os"

	"golang.org/x/sys/unix"
)

// interruptChar is the terminal's interrupt character, usually CTRL/C.
// GetKey reads with the driver's signal characters switched off, so the
// interrupt character arrives as an ordinary key, and this records which key
// to treat as the interrupt. A terminal that cannot be queried keeps CTRL/C.
//
// The suspend character needs no such handling: with signals off it arrives
// as an ordinary key too, and its default binding, UP, suspends the editor.
var interruptChar = 3

// suspendChar is the terminal's suspend character, usually CTRL/Z, which the
// tcell terminal reads as a key at all times, and so must recognise.
var suspendChar = 26

// readControlChars records the terminal's own interrupt character, so that
// GetKey recognises whatever the user has configured rather than assuming
// CTRL/C.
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

// disableSignalChars stops the terminal driver acting on the interrupt and
// suspend characters, so that a blocking read sees them as ordinary keys.
// It returns a function that puts the driver's settings back; if the
// settings cannot be read or changed, it changes nothing and the returned
// function does nothing.
func disableSignalChars() (restore func()) {
	fd := int(os.Stdin.Fd())
	saved, err := unix.IoctlGetTermios(fd, getTermios)
	if err != nil {
		return func() {}
	}
	altered := *saved
	altered.Lflag &^= unix.ISIG
	if err := unix.IoctlSetTermios(fd, setTermios, &altered); err != nil {
		return func() {}
	}
	return func() {
		_ = unix.IoctlSetTermios(fd, setTermios, saved)
	}
}
