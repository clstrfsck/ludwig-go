//go:build !darwin

package window

import "time"

// systemRepeatRate returns the usual rate, whatever the system's settings.
func systemRepeatRate() (delay, interval time.Duration) {
	return defaultRepeatDelay, defaultRepeatInterval
}
