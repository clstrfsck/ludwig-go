package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"ludwig-go/internal/terminal"
)

func TestUndrawableCharactersAreShownAsStandIns(t *testing.T) {
	ft := useFakeTerminal(t, 30, 5)
	_, lines := screenFrame(t, 30, 5, []string{"a\x01b\u200bc\x7fd?e", "plain"})
	// A byte that was not valid UTF-8 is held as an escape character, which
	// a string literal cannot contain.
	lines[0].Str.Set(8, 0xDCE9)

	Screen.load(lines[0])

	assert.Equal(t, "a\u2401b\ufffdc\u2421d\ufffde", ft.Row(1), "each character should take one column")
	assert.Equal(t, "plain", ft.Row(2))
	var marked []int
	for x := 1; x <= 30; x++ {
		if _, ok := ft.marked[[2]int{x, 1}]; ok {
			marked = append(marked, x)
		}
	}
	assert.Equal(t, []int{2, 4, 6, 8}, marked, "only the stand-ins should be drawn in another attribute")
	assert.Equal(t, terminal.AttrNormal, ft.attr, "the attribute should be put back afterwards")
}
