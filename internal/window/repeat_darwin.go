package window

import (
	"time"

	"github.com/ebitengine/purego/objc"
)

// systemRepeatRate returns the key repeat delay and interval from the
// keyboard settings. Ebitengine has loaded AppKit, which has NSEvent.
func systemRepeatRate() (delay, interval time.Duration) {
	event := objc.ID(objc.GetClass("NSEvent"))
	seconds := func(property string, otherwise time.Duration) time.Duration {
		s := objc.Send[float64](event, objc.RegisterName(property))
		if s <= 0 {
			return otherwise
		}
		// Repeat turned off is a very long delay.
		return time.Duration(min(s, 3600) * float64(time.Second))
	}
	return seconds("keyRepeatDelay", defaultRepeatDelay), seconds("keyRepeatInterval", defaultRepeatInterval)
}
