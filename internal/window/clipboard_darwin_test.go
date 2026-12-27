package window

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPasteboardKeepsEveryCharacterWithoutALocale(t *testing.T) {
	for _, name := range []string{"LANG", "LC_ALL", "LC_CTYPE"} {
		t.Setenv(name, "")
	}
	// Not the general one, which the person running the tests is using.
	board := pasteboard("ruler")
	t.Cleanup(func() { _ = board.write("") })
	const text = "one\n\té字😀\n"
	require.NoError(t, board.write(text))
	got, err := board.read()
	require.NoError(t, err)
	assert.Equal(t, text, got)
}
