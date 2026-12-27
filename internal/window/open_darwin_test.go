package window

import (
	"testing"

	"github.com/ebitengine/purego/objc"
	"github.com/stretchr/testify/assert"
)

func TestNamesInAnOpenEvent(t *testing.T) {
	descriptor := objc.ID(objc.GetClass("NSAppleEventDescriptor"))
	list := descriptor.Send(objc.RegisterName("listDescriptor"))
	want := []string{"/tmp/my file.txt", "/tmp/日本.txt"}
	for _, name := range want {
		url := objc.ID(objc.GetClass("NSURL")).Send(objc.RegisterName("fileURLWithPath:"), nsString(name))
		list.Send(objc.RegisterName("insertDescriptor:atIndex:"),
			descriptor.Send(objc.RegisterName("descriptorWithFileURL:"), url), 0)
	}
	assert.Equal(t, want, namesIn(list))
	assert.Empty(t, namesIn(0))
}
