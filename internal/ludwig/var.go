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

import "math/big"

// ModeType represents the editor mode
type ModeType int

const (
	ModeOvertype ModeType = iota
	ModeInsert
	ModeCommand
)

// LudwigModeType represents the Ludwig execution mode
type LudwigModeType int

const (
	LudwigBatch LudwigModeType = iota
	LudwigHardcopy
	LudwigScreen
)

// LookupExpType represents a lookup expansion entry
type LookupExpType struct {
	Extn    byte
	Command Commands
}

// Global variables

// Version and configuration
var ProgramDirectory string
var TtControlC bool
var TtWinChanged bool

// Keyboard interface
var KeyNameList []KeyNameRecord
var KeyIntroducers map[int]struct{}

// Global variables
var LudwigAborted bool
var ExitAbort bool
var VduFreeFlag bool
var Hangup bool

var EditMode ModeType
var PreviousMode ModeType

var Files [MaxFiles + 1]*FileObject
var FilesFrames [MaxFiles + 1]*FrameObject

var FgiFile int
var FgoFile int

var FirstSpan *SpanObject

var LudwigMode LudwigModeType
var CommandIntroducer int

var PromptRegion [MaxTpCount + 1]PromptRegionAttrib

var Screen ScreenState

// Variables used in interpreting a command
var Prefixes big.Int
var Lookup [OrdMaxChar + MaxSpecialKeys + 1]CommandObject
var LookupExp [ExpandLim + 1]LookupExpType
var LookupExpPtr [CmdNoSuch + 1]int
var CmdAttrib [CmdNoSuch + 1]CmdAttribRec
var DfltPrompts [PatternSetPrompt + 1]string
var ExecLevel int

var Defaults FrameDefaults

// Useful values - should not be mutated
var BlankString = NewBlankStrObject(MaxStrLen)

// Output file actions
var FileData FileDataType

// Info about the terminal
var TerminalInfo TerminalInfoType

func init() {
	Defaults.SetRegularTabStops(8)
	KeyIntroducers = make(map[int]struct{})
}
