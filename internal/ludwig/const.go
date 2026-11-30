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
	"math"
)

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

	// MaxSpace is the max chars allowed per frame
	MaxSpace = 1000000

	// MaxRecSize is the max length rec. in inp file
	MaxRecSize = 512

	// MaxStrLen is the max length of a string
	MaxStrLen  = 400
	MaxStrLenP = MaxStrLen + 1

	// MaxScrRows is the max nr of rows on screen
	MaxScrRows = 100

	// MaxScrCols is the max nr of cols on screen
	MaxScrCols = 255

	// MaxCode is the length of code array
	MaxCode = 4000

	// MaxVerify is the max nr of V commands in span
	MaxVerify = 256

	MaxTparRecursion = 100
	MaxTpCount       = 2
	MaxExecRecursion = 100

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
	ExpandLim      = 130  // at least # of multi-letter commands + 1

	// String lengths
	NameLen     = 31   // Max length of a spn/frm name
	FileNameLen = 1024 // Default length of file name (FILENAME_MAX varies by OS)
	KeyLen      = 4    // Key length for HELP FILE

	// Keyboard interface
	MaxSpecialKeys = 1000 // Taken from original XWin def
	MaxNrKeyNames  = 1000
	MaxParseTable  = 300

	// Regular expression state machine
	MaxNFAStateRange = 200        // no of states in NFA
	MaxDFAStateRange = 255        // no of states in DFA
	MaxSetRange      = OrdMaxChar // no of elts in accept sets
	PatternNull      = 0          // acts as nil in array ptrs
	PatternNFAStart  = 1          // the first NFA state allocated
	PatternDFAKill   = 0          // the dfa killer state
	PatternDFAFail   = 0          // To keep old versions happy
	PatternDFAStart  = 2          // The DFA starting state
	PatternMaxDepth  = 20         // maximum recursion depth in parser

	// Symbols used in pattern specification
	PatternKStar       = '*' // Kleene star
	PatternComma       = ',' // The context Delimiter
	PatternRParen      = ')'
	PatternLParen      = '('
	PatternDefineSetU  = 'D' // These two used as a pair
	PatternDefineSetL  = 'd' // The define a char set symbol
	PatternMark        = '@' // match the numbered mark
	PatternEquals      = '=' // match the Equals mark
	PatternModified    = '%' // match the Modified mark
	PatternPlus        = '+' // Kleene Plus
	PatternNegate      = '-' // To negate a char set
	PatternBar         = '|' // Alternation ( OR )
	PatternLRangeDelim = '[' // For specification of a range of
	PatternRRangeDelim = ']' // repetitions
	PatternSpace       = ' '

	// set locations for line end specifiers
	PatternBegLine     = 0 // the < ( beg. of line ) specifier
	PatternEndLine     = 1 // the > ( end of line  ) specifier
	PatternLeftMargin  = 3 // the { ( left margin  ) specifier
	PatternRightMargin = 4 // the } ( right margin ) specifier
	PatternDotColumn   = 5 // the ^ ( dot's column ) specifier

	PatternMarksStart    = 19 // mark 1 = 20, 2 = 21, etc
	PatternMarksModified = 29 // marks_start + mark_modified
	PatternMarksEquals   = 19 // marks_start + mark_equals

	PatternAlphaStart = 32 // IE. ASCII
)

// Frame names
const (
	BlankFrameName   = ""
	DefaultFrameName = "LUDWIG"
)

// Messages
const (
	MsgBlank                   Error = ""
	MsgAbort                   Error = "Aborted. Output Files may be CORRUPTED"
	MsgBadFormatInTabTable     Error = "Bad Format for list of Tab stops."
	MsgCantKillFrame           Error = "Can't Kill Frame."
	MsgCantSplitNullLine       Error = "Can't split the Null line."
	MsgCommandNotValid         Error = "No Command starts with this character."
	MsgCommandRecursionLimit   Error = "Command recursion limit exceeded."
	MsgCommentsIllegal         Error = "Immediate mode comments are not allowed."
	MsgCompilerCodeOverflow    Error = "Compiler code overflow, too many compiled spans."
	MsgCopyrightAndLoadingFile Error = "Copyright (C) 1981, 1987,  University of Adelaide."
	MsgCountTooLarge           Error = "Count too large."
	MsgDecommitted             Error = "Warning - Decommitted feature."
	MsgEmptySpan               Error = "Span is empty."
	MsgEqualsNotSet            Error = "The Equals mark is not defined."
	MsgErrorOpeningKeysFile    Error = "Error opening keys definitions file."
	MsgExecutingInitFile       Error = "Executing initialization file."
	MsgFileAlreadyInUse        Error = "File already in use."
	MsgFileAlreadyOpen         Error = "File already open."
	MsgFrameHasFilesAttached   Error = "Frame Has Files Attached."
	MsgFrameOfThatNameExists   Error = "Frame of that Name Already Exists."
	MsgIllegalLeadingParam     Error = "Illegal leading parameter."
	MsgIllegalMarkNumber       Error = "Illegal mark number."
	MsgIllegalParamDelimiter   Error = "Illegal parameter delimiter."
	MsgIncompat                Error = "Incompatible switches specified."
	MsgInteractiveModeOnly     Error = "Allowed in interactive mode only."
	MsgInvalidCmdIntroducer    Error = "Invalid command introducer."
	MsgInvalidInteger          Error = "Trailing parameter integer is invalid."
	MsgInvalidKeysFile         Error = "Invalid keys definition file."
	MsgInvalidScreenHeight     Error = "Invalid height for screen."
	MsgInvalidSlotNumber       Error = "Invalid file slot number."
	MsgInvalidTOption          Error = "Invalid Tab Option."
	MsgInvalidRuler            Error = "Invalid Ruler."
	MsgInvalidParameterCode    Error = "Invalid Parameter Code."
	MsgLeftMarginGeRight       Error = "Specified Left Margin is not less than Right Margin."
	MsgLongInputLine           Error = "Long input line has been split."
	MsgMarginOutOfRange        Error = "Margin out of Range."
	MsgMarginSyntaxError       Error = "Margin Syntax Error."
	MsgMarkNotDefined          Error = "Mark Not Defined."
	MsgMissingTrailingDelim    Error = "Missing trailing delimiter."
	MsgNoDefaultStr            Error = "No default for trailing parameter string."
	MsgNoFileOpen              Error = "No file open."
	MsgNoMoreFilesAllowed      Error = "No more files are allowed."
	MsgNoRoomOnLine            Error = "Operation would cause a line to become too long."
	MsgNoSuchFrame             Error = "No such frame."
	MsgNoSuchSpan              Error = "No such span."
	MsgNonprintableIntroducer  Error = "Command Introducer is not printable"
	MsgNotEnoughInputLeft      Error = "Not enough input left to satisfy request."
	MsgNotImplemented          Error = "Not implemented."
	MsgNotInputFile            Error = "File is not an input file."
	MsgNotOutputFile           Error = "File is not an output file."
	MsgNotWhileEditingCmd      Error = "Operation not allowed while editing frame COMMAND."
	MsgNotAllowedInInsertMode  Error = "Command not allowed in insert mode."
	MsgOptionsSyntaxError      Error = "Syntax error in options."
	MsgOutOfRangeTabValue      Error = "Invalid value for tab stop."
	MsgParameterTooLong        Error = "Parameter is too long."
	MsgPromptsAreOneLine       Error = "A prompt string must be on one line."
	MsgScreenModeOnly          Error = "Command allowed in screen mode only."
	MsgScreenWidthInvalid      Error = "Invalid screen width specified."
	MsgSpanMustBeOneLine       Error = "A span used as a trailing parameter for this command must be one line."
	MsgSpanNamesAreOneLine     Error = "A span name must be on one line."
	MsgSpanOfThatNameExists    Error = "Span of that name already exists."
	MsgEnquiryMustBeOneLine    Error = "An enquiry item must be on one line."
	MsgUnknownItem             Error = "Unknown enquiry item."
	MsgSyntaxError             Error = "Syntax error."
	MsgSyntaxErrorInOptions    Error = "Syntax error in options."
	MsgSyntaxErrorInParamCmd   Error = "Syntax error in parameter command."
	MsgTopMarginLssBottom      Error = "Top margin must be less than or equal to bottom margin."
	MsgTparTooDeep             Error = "Trailing parameter translation has gone too deep."
	MsgUnknownOption           Error = "Not a valid option."
	MsgPatNoMatchingDelim      Error = "Pattern - No matching delimiter in pattern."
	MsgPatIllegalParameter     Error = "Pattern - Illegal parameter in pattern."
	MsgPatIllegalMarkNumber    Error = "Pattern - Illegal mark number in pattern."
	MsgPatPrematurePatternEnd  Error = "Pattern - Premature pattern end."
	MsgPatSetNotDefined        Error = "Pattern - Set not defined."
	MsgPatIllegalSymbol        Error = "Pattern - Illegal symbol in pattern."
	MsgPatSyntaxError          Error = "Pattern - Syntax error in pattern."
	MsgPatNullPattern          Error = "Pattern - Null pattern."
	MsgPatPatternTooComplex    Error = "Pattern - Pattern too complex."
	MsgPatErrorInSpan          Error = "Pattern - Error in dereferenced span."
	MsgPatErrorInRange         Error = "Pattern - Error in range specification."
	MsgReservedTpd             Error = "Delimiter reserved for future use."
	MsgIntegerNotInRange       Error = "Integer not in range"
	MsgModeError               Error = "Illegal Mode specification -- must be O,C or I"
	MsgWritingFile             Error = "Writing File."
	MsgLoadingFile             Error = "Loading File."
	MsgSavingFile              Error = "Saving File."
	MsgPaging                  Error = "Paging."
	MsgSearching               Error = "Searching."
	MsgQuitting                Error = "Quitting."
	MsgNoOutput                Error = "This Frame has no Output File attached."
	MsgNotModified             Error = "This Frame has not been modified."
	MsgNotRenamed              Error = "Output Files have '-lw*' appended to filename"
	MsgCantInvoke              Error = "Character cannot be invoked by a key"
	MsgExceededDynamicMemory   Error = "Exceeded dynamic memory limit."
	MsgInconsistentQualifier   Error = "Use of this qualifier is inconsistent with file operation"
	MsgUnrecognizedKeyName     Error = "Unrecognized key name"
	MsgKeyNameTruncated        Error = "Key name too long, name truncated"
	DbgInternalLogicError      Error = "Internal logic error."
	DbgBadFile                 Error = "FILE and FILESYS definition of file_object disagree."
	DbgCantMarkScrBotLine      Error = "Can't mark scr bot line."
	DbgCodePtrIsNil            Error = "Code ptr is nil."
	DbgFailedToUnloadAllScr    Error = "Failed to unload all scr."
	DbgFatalErrorSet           Error = "Fatal error set."
	DbgFirstFollowsLast        Error = "First follows last."
	DbgFirstNotAtTop           Error = "First Not at Top."
	DbgFlinkOrBlinkNotNil      Error = "Flink or blink not nil."
	DbgFrameCreationFailed     Error = "Frame creation failed."
	DbgFramePtrIsNil           Error = "Frame ptr is nil."
	DbgGroupHasLines           Error = "Group has lines."
	DbgGroupPtrIsNil           Error = "Group ptr is nil."
	DbgIllegalInstruction      Error = "Illegal Instruction."
	DbgInvalidBlink            Error = "Incorrect blink."
	DbgInvalidColumnNumber     Error = "Invalid column number."
	DbgInvalidFlags            Error = "Invalid flags."
	DbgInvalidFramePtr         Error = "Invalid frame ptr."
	DbgInvalidGroupPtr         Error = "Invalid group ptr."
	DbgInvalidLineLength       Error = "Invalid line length."
	DbgInvalidLineNr           Error = "Invalid line nr."
	DbgInvalidLinePtr          Error = "Invalid line ptr."
	DbgInvalidLineUsedLength   Error = "Invalid line used length."
	DbgInvalidNrLines          Error = "Invalid nr lines."
	DbgInvalidOffsetNr         Error = "Invalid offset nr."
	DbgInvalidScrParam         Error = "Invalid SCR Parameter."
	DbgInvalidScrRowNr         Error = "Invalid scr row nr."
	DbgInvalidSpanPtr          Error = "Invalid span ptr."
	DbgLastNotAtEnd            Error = "Last not at end."
	DbgLibraryRoutineFailure   Error = "Library routine call failed."
	DbgLineFromNumberFailed    Error = "Line from number failed."
	DbgLineHasMarks            Error = "Line has marks."
	DbgLineIsEop               Error = "Line is eop."
	DbgLineNotInScrFrame       Error = "Line not in scr frame."
	DbgLineOnScreen            Error = "Line on screen."
	DbgLinePtrIsNil            Error = "Line ptr is nil."
	DbgLineToNumberFailed      Error = "Line to number failed."
	DbgLinesFromDiffFrames     Error = "Lines from diff frames."
	DbgMarkInWrongFrame        Error = "Mark in wrong frame."
	DbgMarkMoveFailed          Error = "Mark move failed."
	DbgMarkPtrIsNil            Error = "Mark ptr is nil."
	DbgMarksFromDiffFrames     Error = "Marks from diff frames."
	DbgNeededFrameNotFound     Error = "Frame C or OOPS is not in the span list"
	DbgNotImmedCmd             Error = "Not immed cmd."
	DbgNxtNotNil               Error = "Nxt should be nil here."
	DbgPcOutOfRange            Error = "PC is out of Range."
	DbgRefCountIsZero          Error = "Reference count is zero."
	DbgRepeatNegative          Error = "Repeat Negative."
	DbgSpanNotDestroyed        Error = "Span not destroyed."
	DbgTopLineNotDrawn         Error = "Top line not drawn."
	DbgTparNil                 Error = "Tpar should not be nil."
	DbgWrongRowNr              Error = "Wrong row nr."
)
