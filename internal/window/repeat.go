package window

import "time"

// The rate at which a held key repeats if the system's is not known, which is
// X.Org's own default.
const (
	defaultRepeatDelay    = 500 * time.Millisecond
	defaultRepeatInterval = time.Second / 30
)
