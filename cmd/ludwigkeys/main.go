// Command ludwigkeys shows, for each key typed, the name that the key
// mapping command UK takes for it. It reads the keyboard as the editor
// does, so a key it cannot name is one the editor cannot tell apart. The
// interrupt character, which the editor takes as an interrupt rather than
// as a key, ends it.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"unicode"

	"ludwig-go/internal/terminal"
)

func main() {
	noMouse := flag.Bool("P", false, "do not report the mouse, as the editor's -P")
	flag.Parse()

	// Set so that the terminal catches SIGHUP and SIGTERM: they interrupt
	// the wait for a key, which ends the loop and puts the terminal back.
	terminal.OnHangup(func(bool) { os.Exit(1) })

	var info terminal.TermInfo
	opened, err := terminal.Init(&info)
	if err == nil && !opened {
		err = errors.New("standard input and output must be a terminal")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "ludwigkeys:", err)
		os.Exit(1)
	}
	defer terminal.Free()
	terminal.SetMouse(!*noMouse)

	names := namesByCode(terminal.KeyboardInit(map[int]struct{}{}))
	show("Type keys to see their names. The interrupt character ends this.")
	for {
		key := terminal.GetKey()
		if terminal.Interrupted() {
			return
		}
		show(describe(key, names))
	}
}

// namesByCode gives the names of each key code.
func namesByCode(list []terminal.KeyNameRecord) map[int][]string {
	names := make(map[int][]string)
	for _, record := range list {
		names[record.KeyCode] = append(names[record.KeyCode], record.KeyName)
	}
	return names
}

func describe(key int, names map[int][]string) string {
	switch {
	case key == terminal.PasteKey:
		return fmt.Sprintf("a paste, taken whole: %q", terminal.Pasted().Text)
	case key == terminal.MouseKey:
		return describeMouse(terminal.MouseEvent())
	case len(names[key]) > 0:
		return strings.Join(names[key], " or ")
	case terminal.IsSpecialKey(key):
		return fmt.Sprintf("special key %d, which has no name", key-terminal.SpecialKeyBase)
	case unicode.IsPrint(rune(key)):
		return fmt.Sprintf("%c", key)
	}
	return fmt.Sprintf("%U, a character that cannot be shown", key)
}

func describeMouse(m terminal.Mouse) string {
	switch {
	case m.Wheel < 0:
		return fmt.Sprintf("MOUSE: the wheel up, at column %d, row %d", m.X, m.Y)
	case m.Wheel > 0:
		return fmt.Sprintf("MOUSE: the wheel down, at column %d, row %d", m.X, m.Y)
	}
	if m.Secondary {
		return fmt.Sprintf("MOUSE: a click of the secondary button at column %d, row %d", m.X, m.Y)
	}
	switch m.Drag {
	case terminal.DragStart:
		return fmt.Sprintf("MOUSE: a drag from column %d, row %d", m.X, m.Y)
	case terminal.DragTo:
		return fmt.Sprintf("MOUSE: a drag to column %d, row %d", m.X, m.Y)
	case terminal.DragHold:
		return fmt.Sprintf("MOUSE: a drag held at column %d, row %d", m.X, m.Y)
	}
	return fmt.Sprintf("MOUSE: a click at column %d, row %d", m.X, m.Y)
}

func show(line string) {
	terminal.DisplayStr(line, true)
	terminal.DisplayCrLf()
}
