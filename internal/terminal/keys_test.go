package terminal

import (
	"testing"

	"github.com/stretchr/testify/assert"
	nc "ludwig-go/internal/ncurses"
)

func TestMassageKey(t *testing.T) {
	oldMin, oldMax := minCursesKey, maxCursesKey
	t.Cleanup(func() { minCursesKey, maxCursesKey = oldMin, oldMax })
	minCursesKey, maxCursesKey = 257, 511

	assert.Equal(t, int('a'), massageKey('a', false))
	assert.Equal(t, int('ж'), massageKey('ж', false), "a character is its own code point")
	assert.Equal(t, int('ł'), massageKey('ł', false),
		"ł is U+0142, inside the range ncurses uses for function keys, and must stay a character")
	assert.Equal(t, DEL, massageKey(nc.KEY_BACKSPACE, true))

	left := massageKey(nc.KEY_LEFT, true)
	assert.True(t, IsSpecialKey(left))
	assert.Equal(t, SpecialKeyBase+nc.KEY_LEFT-257, left)
	assert.NotEqual(t, left, massageKey(nc.KEY_RIGHT, true))
	assert.False(t, IsSpecialKey(int('ł')))
	assert.False(t, IsSpecialKey(0x10FFFF), "the largest character is not a special key")
}

func TestEndsText(t *testing.T) {
	NewIntroducer('\\')
	for _, key := range []int{'a', 'é', 'ж', '€', 'ł', 0x1F642} {
		assert.False(t, EndsText(key), "%q is text", rune(key))
	}
	for _, key := range []int{'\\', 13, 127, 0x200B, SpecialKeyBase, SpecialKeyBase + 5} {
		assert.True(t, EndsText(key), "%#x ends typed text", key)
	}
}

func TestCharWidth(t *testing.T) {
	for _, tc := range []struct {
		ch    rune
		width int
	}{
		{'a', 1}, {'é', 1}, {'ж', 1}, {'€', 1},
		{'字', 2}, {'ア', 2}, {'🙂', 2}, {'Ａ', 2}, // the last is FULLWIDTH LATIN CAPITAL LETTER A
		{'\u0301', 0}, {'\ufe0f', 0}, // a combining accent and an emoji variation selector
		{'\x01', 1}, {'\u200b', 1}, // drawn as one-cell stand-ins
	} {
		assert.Equal(t, tc.width, CharWidth(tc.ch), "%q (U+%04X)", tc.ch, tc.ch)
	}
	assert.Equal(t, 5, StringWidth("a字e\u0301b"))
}
