/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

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

var Spans SpanList

var CommandIntroducer int

var Screen ScreenState

// Variables used in interpreting a command
var CmdTable CommandTable
var ExecLevel int

// Useful values - should not be mutated
var BlankString = text.NewBlankStr(text.MaxStrLen)

// Output file actions
var FileData files.FileDefaults

func init() {
	files.ShowMessage = Screen.MessageText
	files.TabWidth = func() int { return FileData.TabWidth }
	text.SetDisplay(&Screen)
	text.Interrupted = func() bool { return TtControlC }
	Screen.Defaults.SetRegularTabStops(8)
	KeyIntroducers = make(map[int]struct{})
}
