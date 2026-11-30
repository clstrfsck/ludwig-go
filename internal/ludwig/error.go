package ludwig

// Error is a Ludwig error: a message to show the user, as a value that can
// be returned instead of printed where it is detected.
//
// The message texts are part of Ludwig's specification, so they keep the
// capitalisation and trailing stops of the Msg* and Dbg* constants, and
// staticcheck's ST1005 is disabled for this reason.
type Error string

func (e Error) Error() string {
	return string(e)
}

// ErrQuiet is returned by a command that has failed but has already
// reported the reason, or has none to give.
const ErrQuiet = Error("")
