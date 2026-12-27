//go:build !darwin

package window

// markEdited does nothing, as only the title shows it.
func markEdited(bool) {}
