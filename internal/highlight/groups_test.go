package highlight

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGroupNamedForAColourIsDrawnInIt(t *testing.T) {
	styles := Scheme{"default": "#ffffff,#000010", "red": "blue"}.Styles()
	assert.Equal(t, Color{Index: 9}, styles["brightred"].FG)
	assert.Equal(t, rgb(0, 0, 16), styles["brightred"].BG, "on the scheme's own background")
	assert.Equal(t, Color{Index: 4}, styles["red"].FG, "a scheme's own style for the group wins")
}

func TestGroupStyleFallsBackToTheEnclosingGroup(t *testing.T) {
	styles := map[string]int{"constant": 1, "constant.string": 2}
	for group, want := range map[string]int{"constant.string.char": 2, "constant.number": 1, "constant": 1} {
		got, ok := GroupStyle(styles, group)
		assert.True(t, ok, group)
		assert.Equal(t, want, got, group)
	}
	_, ok := GroupStyle(styles, "comment.line")
	assert.False(t, ok)
}
