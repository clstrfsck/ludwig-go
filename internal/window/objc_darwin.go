package window

import (
	"iter"

	"github.com/ebitengine/purego/objc"
)

// newHandler returns an object of a new class, for the system to call the
// methods of. The system does not keep it alive, so it is never released.
func newHandler(class string, methods ...objc.MethodDef) (objc.ID, error) {
	c, err := objc.RegisterClass(class, objc.GetClass("NSObject"), nil, nil, methods)
	if err != nil {
		return 0, err
	}
	return objc.ID(c).Send(objc.RegisterName("new")), nil
}

// observe has the system call method on handler for each notification of the
// given name.
func observe(notification string, handler objc.ID, method objc.SEL) {
	center := objc.ID(objc.GetClass("NSNotificationCenter")).Send(objc.RegisterName("defaultCenter"))
	center.Send(objc.RegisterName("addObserver:selector:name:object:"),
		handler, method, nsString(notification), objc.ID(0))
}

// handleAppleEvent has the system call method on handler for each of the core
// Apple events with the given code, instead of what handled them before.
func handleAppleEvent(code string, handler objc.ID, method objc.SEL) {
	manager := objc.ID(objc.GetClass("NSAppleEventManager")).Send(objc.RegisterName("sharedAppleEventManager"))
	manager.Send(objc.RegisterName("setEventHandler:andSelector:forEventClass:andEventID:"),
		handler, method, fourCharCode("aevt"), fourCharCode(code))
}

// fourCharCode returns the number that stands for a code of four ASCII
// characters in Apple events.
func fourCharCode(code string) uint32 {
	return uint32(code[0])<<24 | uint32(code[1])<<16 | uint32(code[2])<<8 | uint32(code[3])
}

// onMainThread calls method on target with arg, on the main thread, without
// waiting for it.
func onMainThread(target objc.ID, method string, arg objc.ID) {
	target.Send(objc.RegisterName("performSelectorOnMainThread:withObject:waitUntilDone:"),
		objc.RegisterName(method), arg, false)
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

func nsString(s string) objc.ID {
	return objc.ID(objc.GetClass("NSString")).Send(objc.RegisterName("stringWithUTF8String:"), s+"\x00")
}
