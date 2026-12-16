package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDumpFailsAsNotImplemented(t *testing.T) {
	frame, ed, ft := commandFrame(t, "one")

	frame, ok := runCommands(t, frame, ed, "~D")

	assert.False(t, ok)
	assert.Equal(t, MsgNotImplemented, ft.Shown())
	assert.Equal(t, []string{"one"}, frameText(frame))
}
