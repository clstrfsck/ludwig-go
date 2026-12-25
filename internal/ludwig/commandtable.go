package ludwig

import (
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// CommandTable defines how keys and command names map to commands, and how
// each command's parameters are parsed. It is built at start-up and only
// changed afterwards when the user rebinds a key.
type CommandTable struct {
	// Keys holds the command each key runs: one entry for each character
	// up to U+00FF, then one for each special key. Look a key up with
	// binding, which knows where its entry is.
	Keys [text.MaxBindableChar + maxSpecialKeys + 1]keyBinding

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

// binding returns the entry in Keys for key. A character beyond U+00FF has
// no entry, since it is only ever text; it gets a binding of its own that
// runs nothing, and that is not kept if changed.
func (t *CommandTable) binding(key int) *keyBinding {
	slot := key
	if terminal.IsSpecialKey(key) {
		slot = text.MaxBindableChar + 1 + key - terminal.SpecialKeyBase
	} else if key > text.MaxBindableChar {
		slot = -1
	}
	if slot < 0 || slot >= len(t.Keys) {
		return &keyBinding{}
	}
	return &t.Keys[slot]
}

// CmdTable holds the key bindings, command attributes and prompts that
// interpreting a command needs.
var CmdTable CommandTable
