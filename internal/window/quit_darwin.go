package window

import (
	"iter"

	"github.com/ebitengine/purego/objc"
)

// The four-character codes of the event that asks an application to quit.
const (
	coreEventClass  = uint32('a')<<24 | 'e'<<16 | 'v'<<8 | 't'
	quitApplication = uint32('q')<<24 | 'u'<<16 | 'i'<<8 | 't'
)

// onQuitRequest calls quit, on the main thread, when the system asks the
// application to quit, as the Dock and logging out do. Ebitengine would see
// that only at the next key or movement of the mouse, as it does not end the
// wait for an event, and would refuse it, which stops a logout. It must be
// called once the application is running, as it replaces the handler that
// AppKit installs then.
func onQuitRequest(quit func()) error {
	install := objc.RegisterName("install")
	handle := objc.RegisterName("handleQuit:withReply:")
	class, err := objc.RegisterClass("LudwigQuitHandler", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
		{Cmd: install, Fn: func(self objc.ID, _ objc.SEL) {
			manager := objc.ID(objc.GetClass("NSAppleEventManager")).Send(objc.RegisterName("sharedAppleEventManager"))
			manager.Send(objc.RegisterName("setEventHandler:andSelector:forEventClass:andEventID:"),
				self, handle, coreEventClass, quitApplication)
		}},
		{Cmd: handle, Fn: func(_ objc.ID, _ objc.SEL, _, _ objc.ID) {
			showApplication()
			quit()
		}},
	})
	if err != nil {
		return err
	}
	// The manager does not keep the handler alive, so it is never released.
	handler := objc.ID(class).Send(objc.RegisterName("new"))
	handler.Send(objc.RegisterName("performSelectorOnMainThread:withObject:waitUntilDone:"), install, objc.ID(0), false)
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

func application() objc.ID {
	return objc.ID(objc.GetClass("NSApplication")).Send(objc.RegisterName("sharedApplication"))
}

func applicationWindows() iter.Seq[objc.ID] {
	return func(yield func(objc.ID) bool) {
		windows := application().Send(objc.RegisterName("windows"))
		for i := range objc.Send[uint](windows, objc.RegisterName("count")) {
			if !yield(windows.Send(objc.RegisterName("objectAtIndex:"), i)) {
				return
			}
		}
	}
}
