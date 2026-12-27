//go:build !darwin

package window

// wakeForTheSystem does nothing, as Ebitengine wakes for every event that
// matters.
func wakeForTheSystem(func()) error { return nil }
