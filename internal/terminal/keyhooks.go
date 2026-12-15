package terminal

// KeyHooks are called by the key reader around each wait for a key, so that
// something outside the editor, such as a test, can tell when the editor is
// idle without judging from timing. A nil hook is skipped.
type KeyHooks struct {
	// BeforeWait is called once the screen is up to date, just before the
	// reader blocks for a key. It is not called when GetKey returns at once
	// because an interrupt is pending, as that is not a wait.
	BeforeWait func()
	// AfterRead is called with each key as soon as it has been read,
	// including the interrupt character typed as a key.
	AfterRead func(key int)
}

var keyHooks KeyHooks

// SetKeyHooks installs the hooks the key reader calls, replacing any
// installed before.
func SetKeyHooks(hooks KeyHooks) {
	keyHooks = hooks
}

func (h KeyHooks) beforeWait() {
	if h.BeforeWait != nil {
		h.BeforeWait()
	}
}

func (h KeyHooks) afterRead(key int) {
	if h.AfterRead != nil {
		h.AfterRead(key)
	}
}
