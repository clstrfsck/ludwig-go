package terminal

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

// namedKey returns the key code that keyNames gives name.
func namedKey(t *testing.T, name string) int {
	t.Helper()
	for _, k := range keyNames()[1:] {
		if k.KeyName == name {
			return k.KeyCode
		}
	}
	t.Fatalf("no key is named %s", name)
	return 0
}

func TestSpecialKeys(t *testing.T) {
	left := namedKey(t, "LEFT-ARROW")
	assert.True(t, IsSpecialKey(left))
	assert.NotEqual(t, left, namedKey(t, "RIGHT-ARROW"))
	assert.False(t, IsSpecialKey(int('ł')),
		"ł is U+0142, among the curses key codes, and must stay a character")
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
	assert.Len(t, keyNames(), 1+numControlChars+numCursesKeys-1+24,
		"the table is 1-based, and stops short of KEY_MAX, with the former names of F25 to F48 after it")
	assert.Equal(t, 0, codes["CONTROL-@"])
	assert.Equal(t, 8, codes["BACKSPACE"], "CTRL/H is named BACKSPACE, before the key")
	assert.Equal(t, DEL, codes["DELETE"])
	assert.Equal(t, specialKey(0403), codes["UP-ARROW"])
	assert.Equal(t, specialKey(cursesKeyF0+12), codes["FUNCTION-12"])
	assert.Equal(t, specialKey(cursesKeyF0+13), codes["SHIFT-FUNCTION-1"])
	assert.Equal(t, specialKey(cursesKeyF0+cursesMaxF), codes["FUNCTION-63"])
	assert.Equal(t, specialKey(cursesKeyF0+24), codes["SHIFT-FUNCTION-12"])
	assert.Equal(t, specialKey(cursesKeyF0+25), codes["CONTROL-FUNCTION-1"])
	assert.Equal(t, specialKey(cursesKeyF0+36), codes["CONTROL-FUNCTION-12"])
	assert.Equal(t, specialKey(cursesKeyF0+37), codes["CONTROL-SHIFT-FUNCTION-1"])
	assert.Equal(t, specialKey(cursesKeyF0+48), codes["CONTROL-SHIFT-FUNCTION-12"])
	assert.Equal(t, specialKey(cursesKeyF0+49), codes["FUNCTION-49"])
	for n := 25; n <= 48; n++ {
		assert.Equal(t, specialKey(cursesKeyF0+n), codes["FUNCTION-"+strconv.Itoa(n)], "F%d keeps its former name", n)
	}
	_, named := codes["FUNCTION-13"]
	assert.False(t, named, "F13 to F24 have only their SHIFT names, as before")
	assert.Equal(t, specialKey(0522), codes["PAGE-DOWN"])
	assert.Equal(t, specialKey(0550), codes["END"])
	assert.Equal(t, specialKey(cursesKeyResize), codes["WINDOW-RESIZE-EVENT"])
	assert.Equal(t, specialKey(cursesKeyControlShiftA), codes["CONTROL-SHIFT-A"])
	assert.Equal(t, specialKey(cursesKeyControlShiftA+25), codes["CONTROL-SHIFT-Z"])
	assert.Equal(t, specialKey(cursesKeyControlShiftA+26), codes["SHIFT-RETURN"])
	assert.Equal(t, specialKey(cursesKeyControlShiftA+27), codes["CONTROL-RETURN"])
	assert.Equal(t, specialKey(cursesKeyControlShiftA+28), codes["CONTROL-TAB"])
	assert.Less(t, cursesKeyControlTab, cursesKeyMax)
	assert.Greater(t, cursesKeyControlShiftA, cursesKeyPaste)
}

func TestKeyNamesFirstNameOfEachKey(t *testing.T) {
	first := map[int]string{}
	for _, k := range keyNames()[1:] {
		if _, seen := first[k.KeyCode]; !seen && k.KeyName != "" {
			first[k.KeyCode] = k.KeyName
		}
	}
	assert.Equal(t, "CONTROL-FUNCTION-1", first[specialKey(cursesKeyF0+25)], "a key's first name is its new one")
	assert.Equal(t, "CONTROL-SHIFT-FUNCTION-12", first[specialKey(cursesKeyF0+48)])
}

func TestNoTwoSpecialKeysShareAName(t *testing.T) {
	codes := map[string]int{}
	for _, k := range keyNames()[1:] {
		if k.KeyName == "" || !IsSpecialKey(k.KeyCode) {
			continue
		}
		code, seen := codes[k.KeyName]
		assert.False(t, seen, "%s names both %d and %d, so only the first can be bound", k.KeyName, code, k.KeyCode)
		codes[k.KeyName] = k.KeyCode
	}
}

func TestEndsText(t *testing.T) {
	NewIntroducer('\\')
	for _, key := range []int{'a', 'é', 'ж', '€', 'ł', 0x1F642, 0xA0, 0xAD} {
		assert.False(t, EndsText(key), "%q is text", rune(key))
	}
	for _, key := range []int{'\\', 13, 127, 0x80, 0x85, 0x9F, 0x200B, SpecialKeyBase, SpecialKeyBase + 5} {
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

func TestLastCells(t *testing.T) {
	for _, tc := range []struct {
		str  string
		n    int
		want string
	}{
		{"abc", 3, "abc"},
		{"abc", 2, "bc"},
		{"abc", 0, ""},
		{"字字", 3, "字"},
		{"ae\u0301b", 2, "e\u0301b"},
		{"ae\u0301b", 1, "b"},
	} {
		assert.Equal(t, tc.want, LastCells(tc.str, tc.n), "%q in %d", tc.str, tc.n)
	}
}
