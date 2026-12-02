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

// Global variables
var LudwigAborted bool
var ExitAbort bool
var vduFreeFlag bool
var Hangup bool

var editMode keyboardMode
var previousMode keyboardMode

var CommandIntroducer int

var execLevel int

// Useful values - should not be mutated
var blankString = text.NewBlankStr(text.MaxStrLen)

// Output file actions
var FileData files.FileDefaults
