package window

import (
	"github.com/ebitengine/purego/objc"
	"github.com/hajimehoshi/ebiten/v2"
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
	handler, err := newHandler("LudwigOpenHandler",
		objc.MethodDef{Cmd: starting, Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) {
			handleAppleEvent("odoc", self, handle)
		}},
		objc.MethodDef{Cmd: handle, Fn: func(_ objc.ID, _ objc.SEL, event, _ objc.ID) {
			open(namesIn(event.Send(objc.RegisterName("paramDescriptorForKeyword:"), fourCharCode("----"))))
		}},
	)
	if err != nil {
		return err
	}
	observe("NSApplicationWillFinishLaunchingNotification", handler, starting)
	return nil
}

// namesIn returns the names of the files in an Apple event's list.
func namesIn(list objc.ID) []string {
	var names []string
	for i := 1; i <= objc.Send[int](list, objc.RegisterName("numberOfItems")); i++ {
		url := list.Send(objc.RegisterName("descriptorAtIndex:"), i).
			Send(objc.RegisterName("coerceToDescriptorType:"), fourCharCode("furl")).
			Send(objc.RegisterName("fileURLValue"))
		if path := url.Send(objc.RegisterName("path")); path != 0 {
			names = append(names, objc.Send[string](path, objc.RegisterName("UTF8String")))
		}
	}
	return names
}
