package window

import "github.com/ebitengine/purego/objc"

// setIcon gives the application its icon in the Dock. One in an application
// bundle has it from there, in the form the system prefers. It must be called
// once the application is running.
func setIcon() {
	bundle := objc.ID(objc.GetClass("NSBundle")).Send(objc.RegisterName("mainBundle"))
	if bundle.Send(objc.RegisterName("bundleIdentifier")) != 0 {
		return
	}
	data := objc.ID(objc.GetClass("NSData")).Send(objc.RegisterName("alloc")).
		Send(objc.RegisterName("initWithBytes:length:"), &iconPNG[0], uint(len(iconPNG)))
	image := objc.ID(objc.GetClass("NSImage")).Send(objc.RegisterName("alloc")).
		Send(objc.RegisterName("initWithData:"), data)
	data.Send(objc.RegisterName("release"))
	app := objc.ID(objc.GetClass("NSApplication")).Send(objc.RegisterName("sharedApplication"))
	app.Send(objc.RegisterName("performSelectorOnMainThread:withObject:waitUntilDone:"),
		objc.RegisterName("setApplicationIconImage:"), image, false)
}
