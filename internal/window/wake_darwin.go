package window

import "github.com/ebitengine/purego/objc"

// wakeForTheSystem calls wake, on the main thread, after files are dropped on
// the window and when it is covered or uncovered. Ebitengine does not end its
// wait for an event for these, so the files would not be opened, and what
// changed while the window was covered not drawn, until a key was pressed or
// the mouse moved. It must be called once the window is open.
func wakeForTheSystem(wake func()) error {
	occlusionChanged := objc.RegisterName("occlusionChanged:")
	class, err := objc.RegisterClass("LudwigWaker", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
		{Cmd: occlusionChanged, Fn: func(_ objc.ID, _ objc.SEL, _ objc.ID) { wake() }},
	})
	if err != nil {
		return err
	}
	// The notification centre does not keep the observer alive, so it is never
	// released.
	observer := objc.ID(class).Send(objc.RegisterName("new"))
	center := objc.ID(objc.GetClass("NSNotificationCenter")).Send(objc.RegisterName("defaultCenter"))
	center.Send(objc.RegisterName("addObserver:selector:name:object:"),
		observer, occlusionChanged, nsString("NSWindowDidChangeOcclusionStateNotification"), objc.ID(0))

	dropped := objc.NewIMP(func(_ objc.ID, _ objc.SEL, _ objc.ID) { wake() })
	objc.GetClass("GLFWContentView").AddMethod(objc.RegisterName("concludeDragOperation:"), dropped, "v@:@")
	return nil
}
