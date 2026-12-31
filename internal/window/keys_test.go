package window

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ludwig-go/internal/terminal"
)

const (
	ctrl  = ebiten.KeyControl
	shift = ebiten.KeyShift
	alt   = ebiten.KeyAlt
	esc   = 27
)

const testDelay, testInterval = 400 * time.Millisecond, 50 * time.Millisecond

// typist types on a keyboard, for a grid terminal to read.
type typist struct {
	keyboard
	grid   *terminal.GridTerminal
	now    time.Time
	down   []ebiten.Key
	layout map[ebiten.Key]string
	pastes int
	copies int
	cuts   int
	keypad bool // Num Lock is off
}

func newTypist() *typist {
	t := &typist{grid: newWindow(10, 2).Terminal(), now: time.Unix(1000, 0)}
	t.press = t.grid.PressKey
	t.paste = func() { t.pastes++ }
	t.copy = func() { t.copies++ }
	t.cut = func() { t.cuts++ }
	t.repeatRate = func() (time.Duration, time.Duration) { return testDelay, testInterval }
	return t
}

// frame has the keyboard read a frame in which chars were typed, and pressed
// and released changed what is down, and returns the keys the editor gets.
func (t *typist) frame(chars string, pressed, released []ebiten.Key) []int {
	t.down = append(t.down, pressed...)
	down := slices.Clone(t.down)
	t.down = slices.DeleteFunc(t.down, func(k ebiten.Key) bool { return slices.Contains(released, k) })
	t.read(keyFrame{
		now:      t.now,
		chars:    []rune(chars),
		pressed:  pressed,
		down:     func(k ebiten.Key) bool { return slices.Contains(down, k) },
		released: func(k ebiten.Key) bool { return k != ctrl && slices.Contains(released, k) },
		name:     func(k ebiten.Key) string { return t.layout[k] },
		numLock:  !t.keypad,
	})
	var keys []int
	for t.grid.KeyPending() {
		keys = append(keys, t.grid.ReadKey())
	}
	return keys
}

// tap presses key with modifiers already down, which typed chars, and lets
// them all go in a later frame.
func (t *typist) tap(chars string, key ebiten.Key, mods ...ebiten.Key) []int {
	t.frame("", mods, nil)
	keys := t.frame(chars, []ebiten.Key{key}, nil)
	return append(keys, t.frame("", nil, append(mods, key))...)
}

func keyCodes() map[string]int {
	codes := map[string]int{}
	for _, k := range terminal.KeyboardInit(nil) {
		codes[k.KeyName] = k.KeyCode
	}
	return codes
}

type keyTest struct {
	name   string // of the key Ludwig should read
	key    ebiten.Key
	mods   []ebiten.Key
	keypad bool
}

// keyTests gives a way to type each key that has a name of its own.
func keyTests() []keyTest {
	tests := []keyTest{
		{"CONTROL-@", ebiten.KeySpace, []ebiten.Key{ctrl}, false},
		{"CONTROL-@", ebiten.KeyDigit2, []ebiten.Key{ctrl}, false},
		{"CONTROL-@", ebiten.KeyDigit2, []ebiten.Key{ctrl, shift}, false},
		{"CONTROL-[", ebiten.KeyEscape, nil, false},
		{"CONTROL-[", ebiten.KeyBracketLeft, []ebiten.Key{ctrl}, false},
		{"CONTROL-\\", ebiten.KeyBackslash, []ebiten.Key{ctrl}, false},
		{"CONTROL-]", ebiten.KeyBracketRight, []ebiten.Key{ctrl}, false},
		{"CONTROL-^", ebiten.KeyDigit6, []ebiten.Key{ctrl}, false},
		{"CONTROL-^", ebiten.KeyDigit6, []ebiten.Key{ctrl, shift}, false},
		{"CONTROL-_", ebiten.KeyMinus, []ebiten.Key{ctrl}, false},
		{"CONTROL-_", ebiten.KeyMinus, []ebiten.Key{ctrl, shift}, false},
		{"CONTROL-_", ebiten.KeySlash, []ebiten.Key{ctrl}, false},
		{"BACKSPACE", ebiten.KeyBackspace, []ebiten.Key{ctrl}, false},
		{"TAB", ebiten.KeyTab, nil, false},
		{"CONTROL-TAB", ebiten.KeyTab, []ebiten.Key{ctrl}, false},
		{"BACK-TAB", ebiten.KeyTab, []ebiten.Key{shift}, false},
		{"BACK-TAB", ebiten.KeyTab, []ebiten.Key{ctrl, shift}, false},
		{"RETURN", ebiten.KeyEnter, nil, false},
		{"RETURN", ebiten.KeyNumpadEnter, nil, false},
		{"SHIFT-RETURN", ebiten.KeyEnter, []ebiten.Key{shift}, false},
		{"CONTROL-RETURN", ebiten.KeyEnter, []ebiten.Key{ctrl}, false},
		{"DELETE", ebiten.KeyBackspace, nil, false},
		{"DELETE", ebiten.KeyBackspace, []ebiten.Key{shift}, false},
		{"DELETE", ebiten.KeySlash, []ebiten.Key{ctrl, shift}, false},
		{"UP-ARROW", ebiten.KeyArrowUp, nil, false},
		{"DOWN-ARROW", ebiten.KeyArrowDown, nil, false},
		{"LEFT-ARROW", ebiten.KeyArrowLeft, nil, false},
		{"RIGHT-ARROW", ebiten.KeyArrowRight, nil, false},
		{"HOME", ebiten.KeyHome, nil, false},
		{"END", ebiten.KeyEnd, nil, false},
		{"PAGE-UP", ebiten.KeyPageUp, nil, false},
		{"PAGE-DOWN", ebiten.KeyPageDown, nil, false},
		{"INSERT-CHAR", ebiten.KeyInsert, nil, false},
		{"DELETE-CHAR", ebiten.KeyDelete, nil, false},
		{"PRINT", ebiten.KeyPrintScreen, nil, false},
		{"PAUSE", ebiten.KeyPause, nil, false},
		{"MENU", ebiten.KeyContextMenu, nil, false},
		{"CONTROL-UP", ebiten.KeyArrowUp, []ebiten.Key{ctrl}, false},
		{"CONTROL-DOWN", ebiten.KeyArrowDown, []ebiten.Key{ctrl}, false},
		{"CONTROL-LEFT", ebiten.KeyArrowLeft, []ebiten.Key{ctrl}, false},
		{"CONTROL-RIGHT", ebiten.KeyArrowRight, []ebiten.Key{ctrl}, false},
		{"CONTROL-HOME", ebiten.KeyHome, []ebiten.Key{ctrl}, false},
		{"CONTROL-END", ebiten.KeyEnd, []ebiten.Key{ctrl}, false},
		{"CONTROL-INSERT-CHAR", ebiten.KeyInsert, []ebiten.Key{ctrl}, false},
		{"CONTROL-DELETE-CHAR", ebiten.KeyDelete, []ebiten.Key{ctrl}, false},
		{"CONTROL-PAGE-UP", ebiten.KeyPageUp, []ebiten.Key{ctrl}, false},
		{"CONTROL-PAGE-DOWN", ebiten.KeyPageDown, []ebiten.Key{ctrl}, false},
		{"SHIFT-PAGE-UP", ebiten.KeyPageUp, []ebiten.Key{shift}, false},
		{"SHIFT-PAGE-DOWN", ebiten.KeyPageDown, []ebiten.Key{shift}, false},
		{"SCROLL-REVERSE", ebiten.KeyArrowUp, []ebiten.Key{shift}, false},
		{"SCROLL-FORWARD", ebiten.KeyArrowDown, []ebiten.Key{shift}, false},
		{"SHIFT-LEFT", ebiten.KeyArrowLeft, []ebiten.Key{shift}, false},
		{"SHIFT-RIGHT", ebiten.KeyArrowRight, []ebiten.Key{shift}, false},
		{"SHIFT-HOME", ebiten.KeyHome, []ebiten.Key{shift}, false},
		{"SHIFT-INSERT-CHAR", ebiten.KeyInsert, []ebiten.Key{shift}, false},
		{"SHIFT-DELETE-CHAR", ebiten.KeyDelete, []ebiten.Key{shift}, false},
		{"INSERT-CHAR", ebiten.KeyNumpad0, nil, true},
		{"END", ebiten.KeyNumpad1, nil, true},
		{"DOWN-ARROW", ebiten.KeyNumpad2, nil, true},
		{"PAGE-DOWN", ebiten.KeyNumpad3, nil, true},
		{"LEFT-ARROW", ebiten.KeyNumpad4, nil, true},
		{"KEYPAD-CENTER", ebiten.KeyNumpad5, nil, true},
		{"RIGHT-ARROW", ebiten.KeyNumpad6, nil, true},
		{"HOME", ebiten.KeyNumpad7, nil, true},
		{"UP-ARROW", ebiten.KeyNumpad8, nil, true},
		{"PAGE-UP", ebiten.KeyNumpad9, nil, true},
		{"DELETE-CHAR", ebiten.KeyNumpadDecimal, nil, true},
	}
	for i := range 26 {
		key, letter := ebiten.KeyA+ebiten.Key(i), string(rune('A'+i))
		name := "CONTROL-" + letter
		switch letter {
		case "H":
			name = "BACKSPACE"
		case "I":
			name = "TAB"
		case "J":
			name = "LINE-FEED"
		case "M":
			name = "RETURN"
		}
		tests = append(tests,
			keyTest{name, key, []ebiten.Key{ctrl}, false},
			keyTest{"CONTROL-SHIFT-" + letter, key, []ebiten.Key{ctrl, shift}, false})
	}
	for i := range 12 {
		key, name := ebiten.KeyF1+ebiten.Key(i), "FUNCTION-"+strconv.Itoa(i+1)
		tests = append(tests,
			keyTest{name, key, nil, false},
			keyTest{"SHIFT-" + name, key, []ebiten.Key{shift}, false},
			keyTest{"SHIFT-" + name, ebiten.KeyF13 + ebiten.Key(i), nil, false},
			keyTest{"CONTROL-" + name, key, []ebiten.Key{ctrl}, false},
			keyTest{"CONTROL-SHIFT-" + name, key, []ebiten.Key{ctrl, shift}, false})
	}
	return tests
}

func TestEachKeyCode(t *testing.T) {
	codes := keyCodes()
	// The editor never waits in these tests, so these two act at once.
	atOnce := []int{3, 26}
	for _, tc := range keyTests() {
		code, ok := codes[tc.name]
		require.True(t, ok, "%s is not a key name", tc.name)
		if slices.Contains(atOnce, code) || tc.name == "CONTROL-SHIFT-C" || tc.name == "CONTROL-SHIFT-Z" {
			continue
		}
		typist := newTypist()
		typist.keypad = tc.keypad
		// Elsewhere these paste and cut.
		typist.mac = tc.name == "CONTROL-SHIFT-V" || tc.name == "CONTROL-SHIFT-X"
		assert.Equal(t, []int{code}, typist.tap("", tc.key, tc.mods...), "%s, from %v with %v", tc.name, tc.key, tc.mods)
		assert.Equal(t, []int{esc, code}, typist.tap("", tc.key, append([]ebiten.Key{alt}, tc.mods...)...), "%s with Alt", tc.name)
	}
}

func TestEveryKeyNameOnAKeyboardIsTested(t *testing.T) {
	tested := map[string]bool{}
	for _, tc := range keyTests() {
		tested[tc.name] = true
	}
	for name := range keyCodes() {
		modified := strings.HasPrefix(name, "CONTROL-") || strings.Contains(name, "SHIFT-FUNCTION-")
		if modified {
			assert.True(t, tested[name], "%s", name)
		}
	}
	for key, special := range specialKeys {
		assert.True(t, slices.ContainsFunc(keyTests(), func(tc keyTest) bool { return tc.key == key }), "%v gives %v", key, special)
	}
}

func TestInterruptTypedWhileACommandRuns(t *testing.T) {
	terminal.ClearInterrupt()
	t.Cleanup(terminal.ClearInterrupt)
	typist := newTypist()
	assert.Empty(t, typist.tap("", ebiten.KeyC, ctrl))
	assert.True(t, terminal.Interrupted())
}

func TestCharacterKeysAreTheKeysTheyAreNamedFor(t *testing.T) {
	for i := range rune(26) {
		key := ebiten.KeyA + ebiten.Key(i)
		assert.Equal(t, string('A'+i), key.String())
		assert.Equal(t, [2]rune{'a' + i, 'A' + i}, characterKeys[key])
	}
}

func TestTyping(t *testing.T) {
	const a, e, q, two = ebiten.KeyA, ebiten.KeyE, ebiten.KeyQ, ebiten.KeyDigit2
	for _, tc := range []struct {
		name  string
		mac   bool
		chars string
		key   ebiten.Key
		mods  []ebiten.Key
		want  []int
	}{
		{"Character", false, "a", a, nil, []int{'a'}},
		{"ShiftedCharacter", false, "A", a, []ebiten.Key{shift}, []int{'A'}},
		{"NoCharacterYetFromADeadKey", false, "", ebiten.KeyQuote, nil, nil},
		{"KeypadDigit", false, "5", ebiten.KeyNumpad5, nil, []int{'5'}},
		{"AltWithALetter", false, "", a, []ebiten.Key{alt}, []int{esc, 'a'}},
		{"AltAndShiftWithALetter", false, "", a, []ebiten.Key{alt, shift}, []int{esc, 'A'}},
		{"AltAndShiftWithADigit", false, "", two, []ebiten.Key{alt, shift}, []int{esc, '@'}},
		{"AltGrOnWindows", false, "@", q, []ebiten.Key{ctrl, alt, ebiten.KeyAltRight}, []int{'@'}},
		{"AltGrDeadKeyOnWindows", false, "", two, []ebiten.Key{ctrl, alt, ebiten.KeyAltRight}, nil},
		{"AltGrOnLinux", false, "@", q, []ebiten.Key{alt, ebiten.KeyAltRight}, []int{'@'}},
		{"AltGrDeadKeyOnLinux", false, "", two, []ebiten.Key{alt, ebiten.KeyAltRight}, nil},
		{"ControlAndAltThatTypeACharacter", false, "@", q, []ebiten.Key{ctrl, alt}, []int{'@'}},
		{"AltWithACharacterFromAnotherKey", false, "b", a, []ebiten.Key{alt}, []int{'b', esc, 'a'}},
		{"ControlAndRightOptionOnAMac", true, "", a, []ebiten.Key{ctrl, alt, ebiten.KeyAltRight}, []int{esc, 1}},
		{"OptionOnAMac", true, "≈", ebiten.KeyX, []ebiten.Key{alt}, []int{'≈'}},
		{"OptionDeadKeyOnAMac", true, "", e, []ebiten.Key{alt}, nil},
		{"OptionWithAnArrowOnAMac", true, "", ebiten.KeyArrowUp, []ebiten.Key{alt}, []int{esc, keyCodes()["UP-ARROW"]}},
		{"ControlThatTypesACharacterOnAMac", true, "/", ebiten.KeySlash, []ebiten.Key{ctrl}, []int{0x1f}},
		{"ControlWithoutAControlCharacter", true, "1", ebiten.KeyDigit1, []ebiten.Key{ctrl}, nil},
		{"Command", true, "", a, []ebiten.Key{ebiten.KeyMeta}, nil},
		{"CommandWithAnArrow", true, "", ebiten.KeyArrowUp, []ebiten.Key{ebiten.KeyMeta}, nil},
		{"KeysWithNoCode", false, "", ebiten.KeyCapsLock, nil, nil},
		{"ModifierAlone", false, "", ebiten.KeyShiftLeft, nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			typist := newTypist()
			typist.mac = tc.mac
			assert.Equal(t, tc.want, typist.tap(tc.chars, tc.key, tc.mods...))
		})
	}
}

func TestKeypad(t *testing.T) {
	left := keyCodes()["LEFT-ARROW"]
	for _, tc := range []struct {
		name    string
		numLock bool
		chars   string
		mods    []ebiten.Key
		want    []int
	}{
		{"Arrow", false, "", nil, []int{left}},
		{"DigitWithNumLockOff", false, "4", nil, []int{'4'}},
		{"DigitNotTyped", true, "", nil, nil},
		{"ControlWithADigit", true, "", []ebiten.Key{ctrl}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			typist := newTypist()
			typist.keypad = !tc.numLock
			assert.Equal(t, tc.want, typist.tap(tc.chars, ebiten.KeyNumpad4, tc.mods...))
		})
	}
}

func TestKeysPressedInTheFrameOfOneWithNoCode(t *testing.T) {
	got := newTypist().frame("", []ebiten.Key{ebiten.KeyCapsLock, ebiten.KeyArrowUp}, nil)
	assert.Equal(t, []int{keyCodes()["UP-ARROW"]}, got)
}

func TestPasteKey(t *testing.T) {
	const v, command, control = ebiten.KeyV, ebiten.KeyMeta, ctrl
	for _, tc := range []struct {
		name   string
		mac    bool
		layout map[ebiten.Key]string
		key    ebiten.Key
		mods   []ebiten.Key
		want   int
	}{
		{"CommandV", true, nil, v, []ebiten.Key{command}, 1},
		{"CommandAndShiftWithV", true, nil, v, []ebiten.Key{command, shift}, 0},
		{"CommandWithAnotherKey", true, nil, ebiten.KeyC, []ebiten.Key{command}, 0},
		{"CommandVInTheLayout", true, map[ebiten.Key]string{ebiten.KeyPeriod: "v", v: "k"}, ebiten.KeyPeriod, []ebiten.Key{command}, 1},
		{"CommandVInARussianLayout", true, map[ebiten.Key]string{v: "м"}, v, []ebiten.Key{command}, 1},
		{"WindowsKeyV", false, nil, v, []ebiten.Key{command}, 0},
		{"ControlShiftV", false, nil, v, []ebiten.Key{control, shift}, 1},
		{"ControlV", false, nil, v, []ebiten.Key{control}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			typist := newTypist()
			typist.mac, typist.layout = tc.mac, tc.layout
			typist.frame("", tc.mods, nil)
			keys := typist.frame("", []ebiten.Key{tc.key}, nil)
			assert.Equal(t, tc.want, typist.pastes)
			if tc.want == 1 {
				assert.Empty(t, keys)
			}
			typist.now = typist.now.Add(time.Hour)
			typist.frame("", nil, nil)
			assert.Equal(t, tc.want, typist.pastes, "held, it does not paste again")
		})
	}
}

func TestCopyAndCutKeys(t *testing.T) {
	for _, tc := range []struct {
		name         string
		mac          bool
		key          ebiten.Key
		mods         []ebiten.Key
		copies, cuts int
	}{
		{"CommandC", true, ebiten.KeyC, []ebiten.Key{ebiten.KeyMeta}, 1, 0},
		{"CommandX", true, ebiten.KeyX, []ebiten.Key{ebiten.KeyMeta}, 0, 1},
		{"WindowsKeyC", false, ebiten.KeyC, []ebiten.Key{ebiten.KeyMeta}, 0, 0},
		{"ControlShiftC", false, ebiten.KeyC, []ebiten.Key{ctrl, shift}, 1, 0},
		{"ControlShiftX", false, ebiten.KeyX, []ebiten.Key{ctrl, shift}, 0, 1},
		{"ControlX", false, ebiten.KeyX, []ebiten.Key{ctrl}, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			typist := newTypist()
			typist.mac = tc.mac
			keys := typist.tap("", tc.key, tc.mods...)
			assert.Equal(t, [2]int{tc.copies, tc.cuts}, [2]int{typist.copies, typist.cuts})
			assert.Zero(t, typist.pastes)
			if tc.copies+tc.cuts > 0 {
				assert.Empty(t, keys)
			}
		})
	}
}

func TestControlFollowsTheKeyboardLayout(t *testing.T) {
	typist := newTypist()
	typist.layout = map[ebiten.Key]string{
		ebiten.KeyQ:      "a", // AZERTY
		ebiten.KeyA:      "ф", // Russian
		ebiten.KeyDigit2: "é", // AZERTY
		ebiten.KeyW:      "Z",
		ebiten.KeySpace:  "Space",
	}
	assert.Equal(t, []int{1}, typist.tap("", ebiten.KeyQ, ctrl))
	assert.Equal(t, []int{1}, typist.tap("", ebiten.KeyA, ctrl), "a letter that is not ASCII is the US key's")
	assert.Equal(t, []int{0}, typist.tap("", ebiten.KeyDigit2, ctrl))
	assert.Equal(t, []int{0}, typist.tap("", ebiten.KeySpace, ctrl), "a name that is not a character is ignored")
	assert.Equal(t, []int{esc, 'ф'}, typist.tap("", ebiten.KeyA, alt), "with Alt it is itself")
	assert.Equal(t, []int{esc, 'z'}, typist.tap("", ebiten.KeyW, alt))
	assert.Equal(t, []int{keyCodes()["CONTROL-SHIFT-A"]}, typist.tap("", ebiten.KeyQ, ctrl, shift))
}

func TestCharacterTypedInTheFrameThatLetsControlGo(t *testing.T) {
	for _, control := range []ebiten.Key{ebiten.KeyControlLeft, ebiten.KeyControlRight} {
		typist := newTypist()
		typist.frame("", []ebiten.Key{ctrl, control}, nil)
		got := typist.frame("b", []ebiten.Key{ebiten.KeyA, ebiten.KeyB}, []ebiten.Key{ctrl, control, ebiten.KeyA})
		assert.ElementsMatch(t, []int{1, 'b'}, got, "%v", control)
	}
}

func TestHeldKeyRepeats(t *testing.T) {
	right := []ebiten.Key{ebiten.KeyArrowRight}
	code := keyCodes()["RIGHT-ARROW"]
	typist := newTypist()
	start := typist.now
	at := func(d time.Duration) []int {
		typist.now = start.Add(d)
		return typist.frame("", nil, nil)
	}

	assert.Equal(t, []int{code}, typist.frame("", right, nil))
	next, repeating := typist.nextRepeat()
	assert.True(t, repeating)
	assert.Equal(t, start.Add(testDelay), next)
	assert.Empty(t, at(testDelay-1))
	assert.Equal(t, []int{code}, at(testDelay+time.Millisecond))
	next, _ = typist.nextRepeat()
	assert.Equal(t, start.Add(testDelay+testInterval), next, "a late frame should not slow the rate")
	assert.Empty(t, at(testDelay+testInterval-1))
	assert.Equal(t, []int{code}, at(testDelay+testInterval))
	assert.Equal(t, []int{code}, at(testDelay+10*testInterval), "repeats missed are not made up")
	assert.Empty(t, at(testDelay+10*testInterval+1))

	assert.Empty(t, typist.frame("", nil, right))
	_, repeating = typist.nextRepeat()
	assert.False(t, repeating)
	assert.Empty(t, at(time.Hour))
}

func TestWhatStopsAKeyRepeating(t *testing.T) {
	const up, down = ebiten.KeyArrowUp, ebiten.KeyArrowDown
	codes := keyCodes()
	for _, tc := range []struct {
		name  string
		chars string
		press ebiten.Key
		now   []int
		later []int
	}{
		{"AnotherKeyRepeatsInstead", "", down, []int{codes["DOWN-ARROW"]}, []int{codes["DOWN-ARROW"]}},
		{"ACharacter", "x", ebiten.KeyX, []int{'x'}, nil},
		{"Command", "", ebiten.KeyMeta, nil, nil},
		{"NotAModifierWhichChangesIt", "", shift, nil, []int{codes["SCROLL-REVERSE"]}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			typist := newTypist()
			require.Equal(t, []int{codes["UP-ARROW"]}, typist.frame("", []ebiten.Key{up}, nil))
			assert.Equal(t, tc.now, typist.frame(tc.chars, []ebiten.Key{tc.press}, nil))
			typist.now = typist.now.Add(time.Second)
			assert.Equal(t, tc.later, typist.frame("", nil, nil))
			if tc.later == nil {
				assert.Empty(t, typist.frame("", nil, []ebiten.Key{tc.press}))
				assert.Empty(t, typist.frame("", nil, nil), "nor does it start again")
			}
		})
	}

	t.Run("LetGoInAFrameThatWasMissed", func(t *testing.T) {
		typist := newTypist()
		typist.frame("", []ebiten.Key{up}, nil)
		typist.down = nil
		typist.now = typist.now.Add(time.Second)
		assert.Empty(t, typist.frame("", nil, nil))
	})
}

func TestControlKeyRepeats(t *testing.T) {
	typist := newTypist()
	typist.frame("", []ebiten.Key{ctrl}, nil)
	assert.Equal(t, []int{4}, typist.frame("", []ebiten.Key{ebiten.KeyD}, nil))
	typist.now = typist.now.Add(testDelay)
	assert.Equal(t, []int{4}, typist.frame("", nil, nil))
	typist.now = typist.now.Add(testDelay)
	assert.Empty(t, typist.frame("d", nil, []ebiten.Key{ebiten.KeyD}), "until it is let go")
}

func TestTapWithinAFrameDoesNotRepeat(t *testing.T) {
	typist := newTypist()
	up := []ebiten.Key{ebiten.KeyArrowUp}
	assert.Equal(t, []int{keyCodes()["UP-ARROW"]}, typist.frame("", up, up))
	_, repeating := typist.nextRepeat()
	assert.False(t, repeating)
}

func TestSystemRepeatRate(t *testing.T) {
	delay, interval := systemRepeatRate()
	assert.GreaterOrEqual(t, delay, 100*time.Millisecond)
	assert.GreaterOrEqual(t, interval, time.Millisecond)
	assert.Less(t, interval, delay)
	t.Log(delay, interval)
}

func TestKeyboardPressesReachTcellsKeys(t *testing.T) {
	var got tcell.ModMask
	k := keyboard{
		press:      func(_ tcell.Key, _ rune, mod tcell.ModMask) { got = mod },
		repeatRate: systemRepeatRate,
	}
	k.read(keyFrame{
		pressed:  []ebiten.Key{ebiten.KeyF1},
		down:     func(key ebiten.Key) bool { return key != ebiten.KeyMeta },
		released: func(ebiten.Key) bool { return false },
	})
	assert.Equal(t, tcell.ModCtrl|tcell.ModShift|tcell.ModAlt, got)
}
