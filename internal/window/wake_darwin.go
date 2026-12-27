package window

import "github.com/ebitengine/purego/objc"

// wakeForTheSystem calls wake, on the main thread, after files are dropped on
// the window and when it is covered or uncovered. Ebitengine does not end its
// wait for an event for these, so the files would not be opened, and what
// changed while the window was covered not drawn, until a key was pressed or
// the mouse moved. It must be called once the window is open.
func wakeForTheSystem(wake func()) error {
	occlusionChanged := objc.RegisterName("occlusionChanged:")
	waker, err := newHandler("LudwigWaker",
		objc.MethodDef{Cmd: occlusionChanged, Fn: func(_ objc.ID, _ objc.SEL, _ objc.ID) { wake() }})
	if err != nil {
		return err
	}
	observe("NSWindowDidChangeOcclusionStateNotification", waker, occlusionChanged)

	dropped := objc.NewIMP(func(_ objc.ID, _ objc.SEL, _ objc.ID) { wake() })
	objc.GetClass("GLFWContentView").AddMethod(objc.RegisterName("concludeDragOperation:"), dropped, "v@:@")
	return nil
}
