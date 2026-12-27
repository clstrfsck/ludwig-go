package window

import "github.com/ebitengine/purego/objc"

// onQuitRequest calls quit, on the main thread, when the system asks the
// application to quit, as the Dock and logging out do. Ebitengine would see
// that only at the next key or movement of the mouse, as it does not end the
// wait for an event, and would refuse it, which stops a logout. It must be
// called once the application is running, as it replaces the handler that
// AppKit installs then.
func onQuitRequest(quit func()) error {
	handle := objc.RegisterName("handleQuit:withReply:")
	handler, err := newHandler("LudwigQuitHandler",
		objc.MethodDef{Cmd: objc.RegisterName("install:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) {
			handleAppleEvent("quit", self, handle)
		}},
		objc.MethodDef{Cmd: handle, Fn: func(_ objc.ID, _ objc.SEL, _, _ objc.ID) {
			showApplication()
			quit()
		}},
	)
	if err != nil {
		return err
	}
	onMainThread(handler, "install:", 0)
	return nil
}

// showApplication brings the application's window into view, as it may be
// hidden or behind others when the editor has a question to ask.
func showApplication() {
	for window := range applicationWindows() {
		if objc.Send[bool](window, objc.RegisterName("isMiniaturized")) {
			window.Send(objc.RegisterName("deminiaturize:"), objc.ID(0))
		}
	}
	application().Send(objc.RegisterName("activateIgnoringOtherApps:"), true)
}
