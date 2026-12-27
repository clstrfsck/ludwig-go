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
	onMainThread(marker, "markEdited:", value)
}

// editedMarker returns an object whose markEdited: method marks the
// application's windows, as only the main thread may.
var editedMarker = sync.OnceValues(func() (objc.ID, error) {
	return newHandler("LudwigEditedMarker",
		objc.MethodDef{Cmd: objc.RegisterName("markEdited:"), Fn: func(_ objc.ID, _ objc.SEL, value objc.ID) {
			edited := objc.Send[bool](value, objc.RegisterName("boolValue"))
			for window := range applicationWindows() {
				window.Send(objc.RegisterName("setDocumentEdited:"), edited)
			}
		}})
})
