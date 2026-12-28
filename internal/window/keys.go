package window

import (
	"slices"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/gdamore/tcell/v3"
	"github.com/hajimehoshi/ebiten/v2"
)

// specialKeys gives tcell's key for each key that types no character.
var specialKeys = map[ebiten.Key]tcell.Key{
	ebiten.KeyArrowDown:   tcell.KeyDown,
	ebiten.KeyArrowLeft:   tcell.KeyLeft,
	ebiten.KeyArrowRight:  tcell.KeyRight,
	ebiten.KeyArrowUp:     tcell.KeyUp,
	ebiten.KeyBackspace:   tcell.KeyBackspace,
	ebiten.KeyDelete:      tcell.KeyDelete,
	ebiten.KeyContextMenu: tcell.KeyMenu,
	ebiten.KeyEnd:         tcell.KeyEnd,
	ebiten.KeyEnter:       tcell.KeyEnter,
	ebiten.KeyEscape:      tcell.KeyEsc,
	ebiten.KeyHome:        tcell.KeyHome,
	ebiten.KeyInsert:      tcell.KeyInsert,
	ebiten.KeyNumpadEnter: tcell.KeyEnter,
	ebiten.KeyPageDown:    tcell.KeyPgDn,
	ebiten.KeyPageUp:      tcell.KeyPgUp,
	ebiten.KeyPause:       tcell.KeyPause,
	ebiten.KeyPrintScreen: tcell.KeyPrint,
	ebiten.KeyTab:         tcell.KeyTab,
	ebiten.KeyF1:          tcell.KeyF1,
	ebiten.KeyF2:          tcell.KeyF2,
	ebiten.KeyF3:          tcell.KeyF3,
	ebiten.KeyF4:          tcell.KeyF4,
	ebiten.KeyF5:          tcell.KeyF5,
	ebiten.KeyF6:          tcell.KeyF6,
	ebiten.KeyF7:          tcell.KeyF7,
	ebiten.KeyF8:          tcell.KeyF8,
	ebiten.KeyF9:          tcell.KeyF9,
	ebiten.KeyF10:         tcell.KeyF10,
	ebiten.KeyF11:         tcell.KeyF11,
	ebiten.KeyF12:         tcell.KeyF12,
	ebiten.KeyF13:         tcell.KeyF13,
	ebiten.KeyF14:         tcell.KeyF14,
	ebiten.KeyF15:         tcell.KeyF15,
	ebiten.KeyF16:         tcell.KeyF16,
	ebiten.KeyF17:         tcell.KeyF17,
	ebiten.KeyF18:         tcell.KeyF18,
	ebiten.KeyF19:         tcell.KeyF19,
	ebiten.KeyF20:         tcell.KeyF20,
	ebiten.KeyF21:         tcell.KeyF21,
	ebiten.KeyF22:         tcell.KeyF22,
	ebiten.KeyF23:         tcell.KeyF23,
	ebiten.KeyF24:         tcell.KeyF24,
}

// keypadKeys gives tcell's key for each key of the numeric keypad while Num
// Lock is off.
var keypadKeys = map[ebiten.Key]tcell.Key{
	ebiten.KeyNumpad0:       tcell.KeyInsert,
	ebiten.KeyNumpad1:       tcell.KeyEnd,
	ebiten.KeyNumpad2:       tcell.KeyDown,
	ebiten.KeyNumpad3:       tcell.KeyPgDn,
	ebiten.KeyNumpad4:       tcell.KeyLeft,
	ebiten.KeyNumpad5:       tcell.KeyCenter,
	ebiten.KeyNumpad6:       tcell.KeyRight,
	ebiten.KeyNumpad7:       tcell.KeyHome,
	ebiten.KeyNumpad8:       tcell.KeyUp,
	ebiten.KeyNumpad9:       tcell.KeyPgUp,
	ebiten.KeyNumpadDecimal: tcell.KeyDelete,
}

// characterKeys gives the characters that each key that types one has on a US
// keyboard, alone and with Shift.
var characterKeys = map[ebiten.Key][2]rune{
	ebiten.KeyBackquote:    {'`', '~'},
	ebiten.KeyBackslash:    {'\\', '|'},
	ebiten.KeyBracketLeft:  {'[', '{'},
	ebiten.KeyBracketRight: {']', '}'},
	ebiten.KeyComma:        {',', '<'},
	ebiten.KeyDigit0:       {'0', ')'},
	ebiten.KeyDigit1:       {'1', '!'},
	ebiten.KeyDigit2:       {'2', '@'},
	ebiten.KeyDigit3:       {'3', '#'},
	ebiten.KeyDigit4:       {'4', '$'},
	ebiten.KeyDigit5:       {'5', '%'},
	ebiten.KeyDigit6:       {'6', '^'},
	ebiten.KeyDigit7:       {'7', '&'},
	ebiten.KeyDigit8:       {'8', '*'},
	ebiten.KeyDigit9:       {'9', '('},
	ebiten.KeyEqual:        {'=', '+'},
	ebiten.KeyMinus:        {'-', '_'},
	ebiten.KeyPeriod:       {'.', '>'},
	ebiten.KeyQuote:        {'\'', '"'},
	ebiten.KeySemicolon:    {';', ':'},
	ebiten.KeySlash:        {'/', '?'},
	ebiten.KeySpace:        {' ', ' '},
}

func init() {
	for i := range rune(26) {
		characterKeys[ebiten.KeyA+ebiten.Key(i)] = [2]rune{'a' + i, 'A' + i}
	}
}

// keyFrame is what the keyboard did since the last frame.
type keyFrame struct {
	now time.Time
	// chars are the characters typed, with the system's key repeat.
	chars []rune
	// pressed are the keys newly pressed, which do not include repeats.
	pressed []ebiten.Key
	// down reports whether a key was down at any time in the frame, and
	// released whether it was let go in it. released does not know the keys
	// that stand for a left and a right one, such as ebiten.KeyControl.
	down, released func(ebiten.Key) bool
	// name gives what a key types in the user's keyboard layout, without
	// modifiers, or "" if that is not known.
	name    func(ebiten.Key) string
	numLock bool
}

func (f *keyFrame) modifiers() tcell.ModMask {
	mod := tcell.ModNone
	for _, m := range []struct {
		key ebiten.Key
		mod tcell.ModMask
	}{
		{ebiten.KeyControl, tcell.ModCtrl},
		{ebiten.KeyShift, tcell.ModShift},
		{ebiten.KeyAlt, tcell.ModAlt},
	} {
		if f.down(m.key) {
			mod |= m.mod
		}
	}
	return mod
}

// keyboard turns what the keyboard does into key presses for the editor.
type keyboard struct {
	press func(key tcell.Key, char rune, mod tcell.ModMask)
	// paste, copy and cut are called for Command with V, C and X on a Mac, or
	// CTRL and Shift with them elsewhere, as in terminals there.
	paste, copy, cut func()
	// mac is set for a Mac's keyboard. Its Option key, with another, types a
	// character, or starts one with a dead key.
	mac bool
	// repeatRate gives the system's delay before a held key repeats, and the
	// interval between repeats.
	repeatRate func() (delay, interval time.Duration)

	// held is the key being repeated, if holding is set.
	held     ebiten.Key
	holding  bool
	repeatAt time.Time
}

// nextRepeat returns when the key being held next repeats, if one is.
func (k *keyboard) nextRepeat() (time.Time, bool) {
	return k.repeatAt, k.holding
}

// read passes on the key presses of a frame. Characters typed are taken as
// they are. Other keys, and character keys with CTRL or Alt, are worked out
// from the keys pressed, and are repeated here, as the system repeats only
// characters. The order of the presses within a frame is not known, so
// characters come first.
func (k *keyboard) read(f keyFrame) {
	if f.down(ebiten.KeyMeta) {
		// Other combinations with Command or the Windows key are the
		// system's.
		k.holding = false
		if k.mac && f.modifiers() == tcell.ModNone {
			for _, key := range f.pressed {
				if act := k.clipboardAction(&f, key); act != nil {
					act()
				}
			}
		}
		return
	}
	mod := f.modifiers()
	controlReleased := f.released(ebiten.KeyControlLeft) || f.released(ebiten.KeyControlRight)
	if mod&tcell.ModCtrl != 0 && mod&tcell.ModAlt == 0 && !controlReleased {
		// A Mac can type a character for CTRL with a key too.
		f.chars = nil
	}
	for _, char := range f.chars {
		k.press(tcell.KeyRune, char, tcell.ModNone)
	}
	for _, key := range f.pressed {
		_, isCharacter := characterKeys[key]
		_, isSpecial := specialKeys[key]
		_, isKeypad := keypadKeys[key]
		if !isCharacter && !isSpecial && !isKeypad {
			continue
		}
		// The last key pressed is the one that repeats, even if that is a
		// character key, which the system repeats.
		k.holding = false
		if k.pressKey(&f, key, mod) {
			delay, _ := k.repeatRate()
			k.held, k.holding, k.repeatAt = key, true, f.now.Add(delay)
		}
	}
	if !k.holding {
		return
	}
	if !f.down(k.held) || f.released(k.held) {
		k.holding = false
		return
	}
	if !f.now.Before(k.repeatAt) {
		k.pressKey(&f, k.held, mod)
		_, interval := k.repeatRate()
		k.repeatAt = k.repeatAt.Add(interval)
		if k.repeatAt.Before(f.now) {
			k.repeatAt = f.now.Add(interval)
		}
	}
}

// pressKey passes on a press of key, unless it is one that typed a character
// or does nothing, and reports whether it did.
func (k *keyboard) pressKey(f *keyFrame, key ebiten.Key, mod tcell.ModMask) bool {
	special, ok := specialKeys[key]
	if !ok && !f.numLock && len(f.chars) == 0 {
		special, ok = keypadKeys[key]
	}
	if ok {
		if special == tcell.KeyTab && mod&tcell.ModShift != 0 {
			special = tcell.KeyBacktab
		}
		k.press(special, 0, mod)
		return true
	}
	if mod&(tcell.ModCtrl|tcell.ModAlt) == 0 {
		return false
	}
	if !k.mac && mod == tcell.ModCtrl|tcell.ModShift {
		if act := k.clipboardAction(f, key); act != nil {
			act()
			return false
		}
	}
	char, ok := characterOf(f, key, mod)
	if !ok || k.typed(f, char, mod) {
		return false
	}
	k.press(tcell.KeyRune, char, mod)
	return true
}

// typed reports whether a key that has char, pressed with CTRL or Alt, typed
// a character or is part of typing one, so that it is not a command.
func (k *keyboard) typed(f *keyFrame, char rune, mod tcell.ModMask) bool {
	switch {
	case mod&tcell.ModCtrl == 0 && k.mac:
		return true
	case mod&tcell.ModAlt != 0 && !k.mac && f.down(ebiten.KeyAltRight):
		// The right Alt key is AltGr, which types the third character on a
		// key, or starts one with a dead key. Windows reports it as CTRL
		// and Alt.
		return true
	case mod&tcell.ModCtrl != 0 && mod&tcell.ModAlt != 0:
		return len(f.chars) > 0
	}
	// The modifier was let go before the character was typed.
	return slices.ContainsFunc(f.chars, func(r rune) bool { return unicode.ToLower(r) == unicode.ToLower(char) })
}

// clipboardAction returns what key does with the modifiers for the clipboard,
// or nil. It goes by the letter the key types.
func (k *keyboard) clipboardAction(f *keyFrame, key ebiten.Key) func() {
	char, _ := characterOf(f, key, tcell.ModCtrl)
	switch char {
	case 'v':
		return k.paste
	case 'c':
		return k.copy
	case 'x':
		return k.cut
	}
	return nil
}

// characterOf returns the character that a key pressed with CTRL or Alt has.
// It is the one in the user's keyboard layout, but with CTRL a key without an
// ASCII character, such as one with a Cyrillic letter, is taken as the key in
// its place on a US keyboard, so that every layout has CTRL with each letter.
func characterOf(f *keyFrame, key ebiten.Key, mod tcell.ModMask) (rune, bool) {
	us, ok := characterKeys[key]
	if !ok {
		return 0, false
	}
	char := us[0]
	name := f.name(key)
	if r, size := utf8.DecodeRuneInString(name); size > 0 && size == len(name) &&
		(r < utf8.RuneSelf || mod&tcell.ModCtrl == 0) {
		char = unicode.ToLower(r)
	}
	if mod&tcell.ModShift != 0 && !unicode.IsLetter(char) {
		// What Shift gives in other layouts is not known.
		for _, chars := range characterKeys {
			if chars[0] == char {
				char = chars[1]
				break
			}
		}
	}
	return char, true
}
