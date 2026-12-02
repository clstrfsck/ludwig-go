package terminal

// Terminal state and key mapping declarations.

// RunMode represents the Ludwig execution mode
type RunMode int

// The run modes: batch (no terminal), hardcopy, and full-screen.
const (
	LudwigBatch RunMode = iota
	LudwigHardcopy
	LudwigScreen
)

// TtWinChanged is set when the terminal reports that its window size has
// changed, so the editor resizes at the next chance.
var TtWinChanged bool

// LudwigMode is the current run mode.
var LudwigMode RunMode

// TerminalInfo describes the terminal in use: its name, size and speed.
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
