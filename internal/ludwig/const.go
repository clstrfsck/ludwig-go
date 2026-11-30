/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Constants used throughout the Ludwig codebase, including limits,
// messages, and other fixed values.

package ludwig

import "math"

const (
	// Version of Ludwig
	LudwigVersion = "X5.0-006"
)

const (
	// MaxInt is the maximum integer value
	MaxInt = math.MaxInt

	// OrdMaxChar is the max value of character
	OrdMaxChar = 255

	// MaxFiles is the maximum number of files
	MaxFiles = 100

	// MaxGroupLines is the maximum lines per group
	MaxGroupLines      = 64
	MaxGroupLineOffset = MaxGroupLines - 1

	// MaxLines is the maximum lines per frame
	MaxLines = MaxInt

	MaxMarkNumber     = 10
	MinUserMarkNumber = 1
	MaxUserMarkNumber = 9

	MarkEquals   = 0
	MarkModified = 10

	// MaxRecSize is the max length rec. in inp file
	MaxRecSize = 512

	// MaxStrLen is the max length of a string
	MaxStrLen  = 400
	MaxStrLenP = MaxStrLen + 1

	// MaxScrRows is the max nr of rows on screen
	MaxScrRows = 100

	// MaxScrCols is the max nr of cols on screen
	MaxScrCols = 255

	// MaxVerify is the max nr of V commands in span
	MaxVerify = 256

	MaxTpCount = 2

	// MaxWordSets is the max nr of word element sets
	MaxWordSets   = 2
	MaxWordSetsM1 = MaxWordSets - 1

	// TPar interpretations
	TpdLit         = '\'' // don't do fancy processing on this one
	TpdSmart       = '`'  // search target is a pattern
	TpdExact       = '"'  // use exact case during search
	TpdSpan        = '$'  // span substitution
	TpdPrompt      = '&'  // get parameter from user terminal
	TpdEnvironment = '?'  // environment enquiry

	// String lengths
	NameLen = 31 // Max length of a spn/frm name

	MaxNrKeyNames = 1000
	MaxParseTable = 300

	// Regular expression state machine
	MaxNFAStateRange = 200        // no of states in NFA
	MaxSetRange      = OrdMaxChar // no of elts in accept sets
)

// Messages
const (
	MsgBlank                   Error = ""
	MsgCantKillFrame           Error = "Can't Kill Frame."
	MsgCommandNotValid         Error = "No Command starts with this character."
	MsgCopyrightAndLoadingFile Error = "Copyright (C) 1981, 1987,  University of Adelaide."
	MsgCountTooLarge           Error = "Count too large."
	MsgDecommitted             Error = "Warning - Decommitted feature."
	MsgEmptySpan               Error = "Span is empty."
	MsgErrorOpeningKeysFile    Error = "Error opening keys definitions file."
	MsgExecutingInitFile       Error = "Executing initialization file."
	MsgIllegalLeadingParam     Error = "Illegal leading parameter."
	MsgIllegalMarkNumber       Error = "Illegal mark number."
	MsgIllegalParamDelimiter   Error = "Illegal parameter delimiter."
	MsgIncompat                Error = "Incompatible switches specified."
	MsgInteractiveModeOnly     Error = "Allowed in interactive mode only."
	MsgInvalidKeysFile         Error = "Invalid keys definition file."
	MsgInvalidSlotNumber       Error = "Invalid file slot number."
	MsgLeftMarginGeRight       Error = "Specified Left Margin is not less than Right Margin."
	MsgLongInputLine           Error = "Long input line has been split."
	MsgMissingTrailingDelim    Error = "Missing trailing delimiter."
	MsgNoDefaultStr            Error = "No default for trailing parameter string."
	MsgNoSuchSpan              Error = "No such span."
	MsgNonprintableIntroducer  Error = "Command Introducer is not printable"
	MsgNotImplemented          Error = "Not implemented."
	MsgParameterTooLong        Error = "Parameter is too long."
	MsgScreenModeOnly          Error = "Command allowed in screen mode only."
	MsgEnquiryMustBeOneLine    Error = "An enquiry item must be on one line."
	MsgSyntaxError             Error = "Syntax error."
	MsgTopMarginLssBottom      Error = "Top margin must be less than or equal to bottom margin."
	MsgIntegerNotInRange       Error = "Integer not in range"
	MsgSearching               Error = "Searching."
	MsgCantInvoke              Error = "Character cannot be invoked by a key"
	MsgExceededDynamicMemory   Error = "Exceeded dynamic memory limit."
	MsgInconsistentQualifier   Error = "Use of this qualifier is inconsistent with file operation"
	MsgKeyNameTruncated        Error = "Key name too long, name truncated"
	DbgInternalLogicError      Error = "Internal logic error."
	DbgBadFile                 Error = "FILE and FILESYS definition of file_object disagree."
	DbgCantMarkScrBotLine      Error = "Can't mark scr bot line."
	DbgFailedToUnloadAllScr    Error = "Failed to unload all scr."
	DbgFatalErrorSet           Error = "Fatal error set."
	DbgFirstFollowsLast        Error = "First follows last."
	DbgFlinkOrBlinkNotNil      Error = "Flink or blink not nil."
	DbgFrameCreationFailed     Error = "Frame creation failed."
	DbgFramePtrIsNil           Error = "Frame ptr is nil."
	DbgGroupHasLines           Error = "Group has lines."
	DbgGroupPtrIsNil           Error = "Group ptr is nil."
	DbgInvalidColumnNumber     Error = "Invalid column number."
	DbgInvalidFlags            Error = "Invalid flags."
	DbgLibraryRoutineFailure   Error = "Library routine call failed."
	DbgLineFromNumberFailed    Error = "Line from number failed."
	DbgLineHasMarks            Error = "Line has marks."
	DbgLineIsEop               Error = "Line is eop."
	DbgLineNotInScrFrame       Error = "Line not in scr frame."
	DbgLineOnScreen            Error = "Line on screen."
	DbgLineToNumberFailed      Error = "Line to number failed."
	DbgLinesFromDiffFrames     Error = "Lines from diff frames."
	DbgMarkMoveFailed          Error = "Mark move failed."
	DbgNotImmedCmd             Error = "Not immed cmd."
	DbgNxtNotNil               Error = "Nxt should be nil here."
	DbgRepeatNegative          Error = "Repeat Negative."
	DbgSpanNotDestroyed        Error = "Span not destroyed."
	DbgTopLineNotDrawn         Error = "Top line not drawn."
	DbgTparNil                 Error = "Tpar should not be nil."
	DbgWrongRowNr              Error = "Wrong row nr."
)
