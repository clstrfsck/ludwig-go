// What the file layer needs from the editor, supplied by it at start-up.

package files

import (
	"bufio"
	"os"

	"ludwig-go/internal/text"
)

// ShowMessage reports a message about file activity, such as a file being
// closed or an error opening one. The editor sets it to show the message to
// the user; until then messages are discarded.
var ShowMessage = func(string) {}

// Stdin is where input from standard input is read, shared with the
// editor's own prompting so that neither buffers input the other needs.
var Stdin = bufio.NewReader(os.Stdin)

// LendTerminal hands the terminal to another program and returns a function
// that takes it back, for Shell to run an interactive shell in. The editor
// sets it to lend out the screen; until then it does nothing, which is what
// the tests and the batch modes want. It returns an error if there is no
// terminal to hand over.
var LendTerminal = func() (reclaim func(), err error) { return func() {}, nil }

// TabWidth returns the tab stop width used when entabbing and detabbing
// files, clamped to 2..8 when used. The editor sets it to read the width
// the user chose.
var TabWidth = func() int { return 8 }

// Language returns the name of the language for syntax highlighting that
// name stands for, ignoring case, or false if there is no such language.
// The editor sets it; until then every name is taken as it is.
var Language = func(name string) (string, bool) { return name, true }

// ProgramOption is a start-up option that only the program running takes.
type ProgramOption struct {
	Letter      rune
	Usage       string // what the usage message calls its value
	Description string // what the usage message says it does
	// Set acts on the option's value. If it returns an error, which is shown
	// unless it is text.ErrQuiet, the session does not start.
	Set func(value string) error
}

// ProgramName is what the usage message calls the program.
var ProgramName = "ludwig"

// ProgramOptions are the options the program running takes besides those
// that every program does.
var ProgramOptions []ProgramOption

func showMessage(message string) {
	ShowMessage(message)
}

func showError(err error) {
	if err == nil || err == text.ErrQuiet {
		return
	}
	ShowMessage(err.Error())
}
