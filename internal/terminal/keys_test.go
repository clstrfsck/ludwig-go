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
		"ł is U+0142, among the numbers of the special keys, and must stay a character")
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
	assert.Equal(t, 0, codes["CONTROL-@"])
	assert.Equal(t, 8, codes["BACKSPACE"], "CTRL/H is named BACKSPACE")
	assert.Equal(t, DEL, codes["DELETE"])
	assert.Equal(t, keyUp, codes["UP-ARROW"])
	assert.Equal(t, keyF0+12, codes["FUNCTION-12"])
	assert.Equal(t, keyF0+13, codes["SHIFT-FUNCTION-1"])
	assert.Equal(t, keyF0+maxFunctionKey, codes["FUNCTION-63"])
	assert.Equal(t, keyF0+24, codes["SHIFT-FUNCTION-12"])
	assert.Equal(t, keyF0+25, codes["CONTROL-FUNCTION-1"])
	assert.Equal(t, keyF0+36, codes["CONTROL-FUNCTION-12"])
	assert.Equal(t, keyF0+37, codes["CONTROL-SHIFT-FUNCTION-1"])
	assert.Equal(t, keyF0+48, codes["CONTROL-SHIFT-FUNCTION-12"])
	assert.Equal(t, keyF0+49, codes["FUNCTION-49"])
	for n := 25; n <= 48; n++ {
		assert.Equal(t, keyF0+n, codes["FUNCTION-"+strconv.Itoa(n)], "F%d keeps its former name", n)
	}
	_, named := codes["FUNCTION-13"]
	assert.False(t, named, "F13 to F24 have only their SHIFT names, as before")
	assert.Equal(t, keyPageDown, codes["PAGE-DOWN"])
	assert.Equal(t, keyEnd, codes["END"])
	assert.Equal(t, keyResize, codes["WINDOW-RESIZE-EVENT"])
	assert.Equal(t, keyControlShiftA, codes["CONTROL-SHIFT-A"])
	assert.Equal(t, keyControlShiftA+25, codes["CONTROL-SHIFT-Z"])
	assert.Equal(t, keyControlShiftA+26, codes["SHIFT-RETURN"])
	assert.Equal(t, keyControlShiftA+27, codes["CONTROL-RETURN"])
	assert.Equal(t, keyControlShiftA+28, codes["CONTROL-TAB"])
}

func TestKeyRangesDoNotOverlapTheKeysAfterThem(t *testing.T) {
	assert.Equal(t, keyDeleteChar, keyF0+maxFunctionKey+1)
	assert.Equal(t, keyShiftReturn, keyControlShiftA+26)
}

func TestEveryKeyThatCanBeReadHasAName(t *testing.T) {
	named := map[int]bool{}
	for _, k := range keyNames()[1:] {
		named[k.KeyCode] = true
	}
	for key, code := range tcellSpecialKeys {
		assert.True(t, named[code], "tcell key %d", key)
	}
	for key, code := range tcellControlKeys {
		assert.True(t, named[code], "tcell key %d with CTRL", key)
	}
	for key, code := range tcellShiftedKeys {
		assert.True(t, named[code], "tcell key %d with Shift", key)
	}
}

func TestKeyNamesFirstNameOfEachKey(t *testing.T) {
	first := map[int]string{}
	for _, k := range keyNames()[1:] {
		if _, seen := first[k.KeyCode]; !seen && k.KeyName != "" {
			first[k.KeyCode] = k.KeyName
		}
	}
	assert.Equal(t, "CONTROL-FUNCTION-1", first[keyF0+25], "a key's first name is its new one")
	assert.Equal(t, "CONTROL-SHIFT-FUNCTION-12", first[keyF0+48])
	assert.Equal(t, "KEYPAD-CENTER", first[keyCenter])
}

func TestKeypadCenterKeepsItsFormerNames(t *testing.T) {
	assert.Equal(t, keyCenter, namedKey(t, "KEYPAD-CENTER"))
	assert.Equal(t, keyCenter, namedKey(t, "KEY-B2"))
	assert.Equal(t, keyCenter, namedKey(t, "CLEAR"))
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
