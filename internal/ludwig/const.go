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

import (
	"ludwig-go/internal/text"
	"math"
)

const (
	// Version of Ludwig
	LudwigVersion = "X5.0-006"
)

const (
	// MaxInt is the maximum integer value
	MaxInt = math.MaxInt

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

	// MaxScrRows is the max nr of rows on screen
	MaxScrRows = 100

	// MaxScrCols is the max nr of cols on screen
	MaxScrCols = 255

	MaxTpCount = 2

	// MaxWordSets is the max nr of word element sets
	MaxWordSets   = 2
	MaxWordSetsM1 = MaxWordSets - 1

	// String lengths
	NameLen = 31 // Max length of a spn/frm name

	MaxNrKeyNames = 1000
	MaxParseTable = 300

	// Regular expression state machine
	MaxNFAStateRange = 200 // no of states in NFA
)

// Messages
const (
	MsgBlank                   text.Error = ""
	MsgCantKillFrame           text.Error = "Can't Kill Frame."
	MsgCommandNotValid         text.Error = "No Command starts with this character."
	MsgCopyrightAndLoadingFile text.Error = "Copyright (C) 1981, 1987,  University of Adelaide."
	MsgCountTooLarge           text.Error = "Count too large."
	MsgDecommitted             text.Error = "Warning - Decommitted feature."
	MsgEmptySpan               text.Error = "Span is empty."
	MsgErrorOpeningKeysFile    text.Error = "Error opening keys definitions file."
	MsgExecutingInitFile       text.Error = "Executing initialization file."
	MsgIllegalLeadingParam     text.Error = "Illegal leading parameter."
	MsgIllegalMarkNumber       text.Error = "Illegal mark number."
	MsgIllegalParamDelimiter   text.Error = "Illegal parameter delimiter."
	MsgIncompat                text.Error = "Incompatible switches specified."
	MsgInteractiveModeOnly     text.Error = "Allowed in interactive mode only."
	MsgInvalidKeysFile         text.Error = "Invalid keys definition file."
	MsgInvalidSlotNumber       text.Error = "Invalid file slot number."
	MsgLeftMarginGeRight       text.Error = "Specified Left Margin is not less than Right Margin."
	MsgLongInputLine           text.Error = "Long input line has been split."
	MsgMissingTrailingDelim    text.Error = "Missing trailing delimiter."
	MsgNoDefaultStr            text.Error = "No default for trailing parameter string."
	MsgNoSuchSpan              text.Error = "No such span."
	MsgNonprintableIntroducer  text.Error = "Command Introducer is not printable"
	MsgNotImplemented          text.Error = "Not implemented."
	MsgParameterTooLong        text.Error = "Parameter is too long."
	MsgScreenModeOnly          text.Error = "Command allowed in screen mode only."
	MsgEnquiryMustBeOneLine    text.Error = "An enquiry item must be on one line."
	MsgSyntaxError             text.Error = "Syntax error."
	MsgTopMarginLssBottom      text.Error = "Top margin must be less than or equal to bottom margin."
	MsgIntegerNotInRange       text.Error = "Integer not in range"
	MsgSearching               text.Error = "Searching."
	MsgCantInvoke              text.Error = "Character cannot be invoked by a key"
	MsgExceededDynamicMemory   text.Error = "Exceeded dynamic memory limit."
	MsgInconsistentQualifier   text.Error = "Use of this qualifier is inconsistent with file operation"
	MsgKeyNameTruncated        text.Error = "Key name too long, name truncated"
	DbgInternalLogicError      text.Error = "Internal logic error."
	DbgBadFile                 text.Error = "FILE and FILESYS definition of file_object disagree."
	DbgCantMarkScrBotLine      text.Error = "Can't mark scr bot line."
	DbgFailedToUnloadAllScr    text.Error = "Failed to unload all scr."
	DbgFatalErrorSet           text.Error = "Fatal error set."
	DbgFirstFollowsLast        text.Error = "First follows last."
	DbgFlinkOrBlinkNotNil      text.Error = "Flink or blink not nil."
	DbgFrameCreationFailed     text.Error = "Frame creation failed."
	DbgFramePtrIsNil           text.Error = "Frame ptr is nil."
	DbgGroupHasLines           text.Error = "Group has lines."
	DbgGroupPtrIsNil           text.Error = "Group ptr is nil."
	DbgInvalidColumnNumber     text.Error = "Invalid column number."
	DbgInvalidFlags            text.Error = "Invalid flags."
	DbgLibraryRoutineFailure   text.Error = "Library routine call failed."
	DbgLineFromNumberFailed    text.Error = "Line from number failed."
	DbgLineHasMarks            text.Error = "Line has marks."
	DbgLineIsEop               text.Error = "Line is eop."
	DbgLineNotInScrFrame       text.Error = "Line not in scr frame."
	DbgLineOnScreen            text.Error = "Line on screen."
	DbgLineToNumberFailed      text.Error = "Line to number failed."
	DbgLinesFromDiffFrames     text.Error = "Lines from diff frames."
	DbgMarkMoveFailed          text.Error = "Mark move failed."
	DbgNotImmedCmd             text.Error = "Not immed cmd."
	DbgNxtNotNil               text.Error = "Nxt should be nil here."
	DbgRepeatNegative          text.Error = "Repeat Negative."
	DbgSpanNotDestroyed        text.Error = "Span not destroyed."
	DbgTopLineNotDrawn         text.Error = "Top line not drawn."
	DbgTparNil                 text.Error = "Tpar should not be nil."
	DbgWrongRowNr              text.Error = "Wrong row nr."
)
