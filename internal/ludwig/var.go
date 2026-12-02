// Global variables used throughout the Ludwig code base.

package ludwig

import (
	"ludwig-go/internal/files"
	"ludwig-go/internal/text"
)

// keyboardMode represents the editor mode
type keyboardMode int

const (
	modeOvertype keyboardMode = iota
	modeInsert
	modeCommand
)

// Global variables

// Version and configuration
var keyIntroducers map[int]struct{}

// LudwigAborted is set when the session is ending through an abort rather
// than a normal quit.
var LudwigAborted bool

// ExitAbort stops a command procedure: a command sets it to abandon the
// whole procedure, not just itself.
var ExitAbort bool

var vduFreeFlag bool

// Hangup is set when the terminal connection has been lost, after which the
// editor stops drawing and writes files out.
var Hangup bool

var editMode keyboardMode
var previousMode keyboardMode

// CommandIntroducer is the key that begins a command, "\\" by default.
var CommandIntroducer int

var execLevel int

// Useful values - should not be mutated
var blankString = text.NewBlankStr(text.MaxStrLen)

// FileData holds the defaults new files take, such as the space limit and
// tab width, set from the command line at start-up.
var FileData files.FileDefaults
