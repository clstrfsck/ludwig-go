package ludwig

import "ludwig-go/internal/text"

// CommandTable defines how keys and command names map to commands, and how
// each command's parameters are parsed. It is built at start-up and only
// changed afterwards when the user rebinds a key.
type CommandTable struct {
	// Keys maps a key code to the command it runs.
	Keys [text.OrdMaxChar + maxSpecialKeys + 1]keyBinding

	// Expansions lists the second characters of two-character command
	// names, grouped by prefix. ExpansionStart[prefix] is the index of that
	// prefix's first entry, and the next prefix's start ends the group.
	Expansions     [expandLim + 1]commandExpansion
	ExpansionStart [CmdNoSuch + 1]int

	Attributes [CmdNoSuch + 1]CmdAttributes
	Prompts    [PatternSetPrompt + 1]string
}

// commandExpansion is one two-character command name: the character that
// follows a prefix, and the command the pair names.
type commandExpansion struct {
	Extn    byte
	Command Commands
}

// CmdTable holds the key bindings, command attributes and prompts that
// interpreting a command needs.
var CmdTable CommandTable
