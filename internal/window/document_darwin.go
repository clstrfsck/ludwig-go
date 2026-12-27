package window

import (
	"sync"

	"github.com/ebitengine/purego/objc"
)

// markEdited puts the dot that means unsaved edits in the window's close
// button, or takes it away. Ebitengine puts it there for any window that
// handles being closed.
func markEdited(edited bool) {
	marker, err := editedMarker()
	if err != nil {
		return
	}
	value := objc.ID(objc.GetClass("NSNumber")).Send(objc.RegisterName("numberWithBool:"), edited)
	marker.Send(objc.RegisterName("performSelectorOnMainThread:withObject:waitUntilDone:"),
		objc.RegisterName("markEdited:"), value, false)
}

// editedMarker returns an object whose markEdited: method marks the
// application's windows, as only the main thread may.
var editedMarker = sync.OnceValues(func() (objc.ID, error) {
	class, err := objc.RegisterClass("LudwigEditedMarker", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
		{Cmd: objc.RegisterName("markEdited:"), Fn: func(_ objc.ID, _ objc.SEL, value objc.ID) {
			edited := objc.Send[bool](value, objc.RegisterName("boolValue"))
			for window := range applicationWindows() {
				window.Send(objc.RegisterName("setDocumentEdited:"), edited)
			}
		}},
	})
	if err != nil {
		return 0, err
	}
	return objc.ID(class).Send(objc.RegisterName("new")), nil
})
