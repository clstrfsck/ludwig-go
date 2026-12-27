//go:build !darwin

package window

// onQuitRequest does nothing, as other systems ask by closing the window or
// with a signal.
func onQuitRequest(func()) error { return nil }
