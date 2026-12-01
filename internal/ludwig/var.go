// Global variables used throughout the Ludwig code base.

package ludwig

import (
	"ludwig-go/internal/files"
	"ludwig-go/internal/text"
)

// KeyboardMode represents the editor mode
type KeyboardMode int

const (
	ModeOvertype KeyboardMode = iota
	ModeInsert
	ModeCommand
)

// Global variables

// Version and configuration
var ProgramDirectory string
var TtControlC bool

var KeyIntroducers map[int]struct{}

// Global variables
var LudwigAborted bool
var ExitAbort bool
var VduFreeFlag bool
var Hangup bool

var EditMode KeyboardMode
var PreviousMode KeyboardMode

var CommandIntroducer int

var ExecLevel int

// Useful values - should not be mutated
var BlankString = text.NewBlankStr(text.MaxStrLen)

// Output file actions
var FileData files.FileDefaults
