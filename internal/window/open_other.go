//go:build !darwin

package window

// ReceiveFiles does nothing, as the system gives the files to open as
// arguments.
func (w *Window) ReceiveFiles() bool { return false }
