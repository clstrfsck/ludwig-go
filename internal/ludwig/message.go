package ludwig

import "ludwig-go/internal/text"

// showMessageText shows a message built at run time, such as one including a
// file name. The screen handler installs the real implementation at start-up;
// until then, and in tests that want no output, it discards the message.
var showMessageText = func(string) {}

// ShowMessage shows err to the user. A nil error, or ErrQuiet, shows nothing:
// ErrQuiet is a command that failed with nothing to say.
func ShowMessage(err error) {
	if err == nil || err == text.ErrQuiet {
		return
	}
	showMessageText(err.Error())
}
