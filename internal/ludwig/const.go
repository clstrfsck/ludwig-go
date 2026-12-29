// Constants used throughout the Ludwig codebase, including limits,
// messages, and other fixed values.

package ludwig

import (
	"math"

	"ludwig-go/internal/text"
)

const (
	// Version of Ludwig
	ludwigVersion = "X5.0-006"
)

const (
	// maxInt is the maximum integer value
	maxInt = math.MaxInt

	// maxFiles is the maximum number of files
	maxFiles = 100

	maxTpCount = 2

	// String lengths
	nameLen = 31 // Max length of a spn/frm name
)

// Messages
const (
	MsgCantKillFrame           text.Error = "Can't kill frame."
	MsgCopyrightAndLoadingFile text.Error = "Copyright (C) 1981, 1987,  University of Adelaide."
	MsgIllegalMarkNumber       text.Error = "Illegal mark number."
	MsgInteractiveModeOnly     text.Error = "Allowed in interactive mode only."
	MsgLeftMarginGeRight       text.Error = "Specified left margin is not less than right margin."
	MsgNoDefaultStr            text.Error = "No default for trailing parameter string."
	MsgNoSuchSpan              text.Error = "No such span."
	MsgNonprintableIntroducer  text.Error = "Command introducer is not printable."
	MsgNotImplemented          text.Error = "Not implemented."
	MsgParameterTooLong        text.Error = "Parameter is too long."
	MsgScreenModeOnly          text.Error = "Command allowed in screen mode only."
	MsgNothingSelected         text.Error = "Nothing is selected."
	MsgNothingToCopy           text.Error = "Nothing to copy."
	MsgNothingToPaste          text.Error = "Nothing to paste."
	MsgTooMuchToCopy           text.Error = "Too much to copy: the terminal takes at most 64 KiB."
	MsgSyntaxError             text.Error = "Syntax error."
	MsgTooFewColors            text.Error = "This terminal has too few colours to highlight."
	MsgTooLargeToHighlight     text.Error = "File too large to highlight; -L gives its language and highlights it."
	MsgTooLargeToUndo          text.Error = "Change too large to undo."
	DbgInternalLogicError      text.Error = "Internal logic error."
)
