package window

import (
	"errors"
	"time"
)

// clipboardTimeout is how long the clipboard may take. The application that
// holds what was copied may have to supply it, and may have hung.
const clipboardTimeout = 2 * time.Second

var errClipboardTimeout = errors.New("the clipboard did not respond")

// clipboard is the system's clipboard. Its functions may block.
type clipboard struct {
	read  func() (string, error)
	write func(text string) error
}

// readText returns the text on the clipboard, or false if there is none or it
// cannot be read.
func (c clipboard) readText() (string, bool) {
	text, err := withTimeout(clipboardTimeout, func() (string, error) {
		text, err := c.read()
		if err != nil {
			// The editor collects any child process that has ended when it
			// closes a file, and may take the exit status of the one that
			// read the clipboard.
			text, err = c.read()
		}
		return text, err
	})
	return text, err == nil && text != ""
}

func (c clipboard) writeText(text string) error {
	_, err := withTimeout(clipboardTimeout, func() (struct{}, error) {
		return struct{}{}, c.write(text)
	})
	return err
}

// withTimeout returns what f does, or an error if it takes longer than
// timeout, when it is left to finish by itself.
func withTimeout[T any](timeout time.Duration, f func() (T, error)) (T, error) {
	type result struct {
		value T
		err   error
	}
	done := make(chan result, 1)
	go func() {
		value, err := f()
		done <- result{value, err}
	}()
	select {
	case r := <-done:
		return r.value, r.err
	case <-time.After(timeout):
		var none T
		return none, errClipboardTimeout
	}
}
