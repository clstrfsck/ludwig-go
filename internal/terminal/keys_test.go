package terminal

import (
	"testing"

	"github.com/stretchr/testify/assert"
	nc "ludwig-go/internal/ncurses"
)

func TestCursesKeyCodesAreNcurses(t *testing.T) {
	assert.Equal(t, nc.KEY_BREAK, cursesKeyMin)
	assert.Equal(t, nc.KEY_BACKSPACE, cursesKeyBackspace)
	assert.Equal(t, nc.KEY_RESIZE, cursesKeyResize)
}

func TestMassageKey(t *testing.T) {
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

func TestKeyNames(t *testing.T) {
	codes := map[string]int{}
	for _, k := range keyNames()[1:] {
		if k.KeyName != "" {
			if _, seen := codes[k.KeyName]; !seen {
				codes[k.KeyName] = k.KeyCode
			}
		}
	}
	assert.Len(t, keyNames(), 1+numControlChars+numCursesKeys-1, "the table is 1-based, and stops short of KEY_MAX")
	assert.Equal(t, 0, codes["CONTROL-@"])
	assert.Equal(t, 8, codes["BACKSPACE"], "CTRL/H is named BACKSPACE, before the key")
	assert.Equal(t, DEL, codes["DELETE"])
	assert.Equal(t, massageKey(nc.KEY_UP, true), codes["UP-ARROW"])
	assert.Equal(t, massageKey(nc.KEY_F0+12, true), codes["FUNCTION-12"])
	assert.Equal(t, massageKey(nc.KEY_NPAGE, true), codes["PAGE-DOWN"])
	assert.Equal(t, massageKey(nc.KEY_END, true), codes["END"])
	assert.Equal(t, massageKey(nc.KEY_RESIZE, true), codes["WINDOW-RESIZE-EVENT"])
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
