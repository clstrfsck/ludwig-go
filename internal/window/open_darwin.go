package window

import (
	"github.com/ebitengine/purego/objc"
	"github.com/hajimehoshi/ebiten/v2"
)

// The four-character codes of the event that asks an application to open
// files, and of its list of them.
const (
	openDocuments = uint32('o')<<24 | 'd'<<16 | 'o'<<8 | 'c'
	directObject  = uint32('-')<<24 | '-'<<16 | '-'<<8 | '-'
	typeFileURL   = uint32('f')<<24 | 'u'<<16 | 'r'<<8 | 'l'
)

// ReceiveFiles starts the application, and from then on opens the files that
// the Finder and the Dock ask it to. It reports whether it was started to open
// any. It must be called on the main goroutine, before Run.
func (w *Window) ReceiveFiles() bool {
	received := false
	err := onOpenRequest(func(names []string) {
		if len(names) > 0 {
			received = true
			w.grid.RequestOpen(names...)
		}
	})
	if err != nil {
		return false
	}
	// The first use of the monitor starts the application, which receives the
	// files it was started for before this returns.
	ebiten.Monitor()
	return received
}

// onOpenRequest calls open, on the main thread, with the full names of files
// that the system asks the application to open. It must be called before the
// application starts: only a handler installed while it starts, once AppKit
// has installed its own, is there for the files it is started for.
func onOpenRequest(open func(names []string)) error {
	starting := objc.RegisterName("starting:")
	handle := objc.RegisterName("handleOpen:withReply:")
	class, err := objc.RegisterClass("LudwigOpenHandler", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
		{Cmd: starting, Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) {
			manager := objc.ID(objc.GetClass("NSAppleEventManager")).Send(objc.RegisterName("sharedAppleEventManager"))
			manager.Send(objc.RegisterName("setEventHandler:andSelector:forEventClass:andEventID:"),
				self, handle, coreEventClass, openDocuments)
		}},
		{Cmd: handle, Fn: func(_ objc.ID, _ objc.SEL, event, _ objc.ID) {
			open(namesIn(event.Send(objc.RegisterName("paramDescriptorForKeyword:"), directObject)))
		}},
	})
	if err != nil {
		return err
	}
	// The manager does not keep the handler alive, so it is never released.
	handler := objc.ID(class).Send(objc.RegisterName("new"))
	center := objc.ID(objc.GetClass("NSNotificationCenter")).Send(objc.RegisterName("defaultCenter"))
	center.Send(objc.RegisterName("addObserver:selector:name:object:"),
		handler, starting, nsString("NSApplicationWillFinishLaunchingNotification"), objc.ID(0))
	return nil
}

// namesIn returns the names of the files in an Apple event's list.
func namesIn(list objc.ID) []string {
	var names []string
	for i := 1; i <= objc.Send[int](list, objc.RegisterName("numberOfItems")); i++ {
		url := list.Send(objc.RegisterName("descriptorAtIndex:"), i).
			Send(objc.RegisterName("coerceToDescriptorType:"), typeFileURL).
			Send(objc.RegisterName("fileURLValue"))
		if path := url.Send(objc.RegisterName("path")); path != 0 {
			names = append(names, objc.Send[string](path, objc.RegisterName("UTF8String")))
		}
	}
	return names
}

func nsString(s string) objc.ID {
	return objc.ID(objc.GetClass("NSString")).Send(objc.RegisterName("stringWithUTF8String:"), s+"\x00")
}
