package terminal

// Terminal state and key mapping declarations.

// RunMode represents the Ludwig execution mode
type RunMode int

const (
	LudwigBatch RunMode = iota
	LudwigHardcopy
	LudwigScreen
)

var TtWinChanged bool

var LudwigMode RunMode

// Info about the terminal
var TerminalInfo TermInfo

// KeyLen is the key length in the help file index.
const KeyLen = 4

// TermInfo represents terminal information
type TermInfo struct {
	Name   string
	Width  int
	Height int
}

// KeyNameRecord represents a key name mapping
type KeyNameRecord struct {
	KeyName string
	KeyCode int
}
