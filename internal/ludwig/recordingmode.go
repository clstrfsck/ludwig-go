// Keeping a script in the keyboard modes that what it does depends on.

package ludwig

import (
	"slices"
	"strings"

	"ludwig-go/internal/text"
)

// inMode is a keyboard mode. In command mode, typing is the mode to go back to.
type inMode struct {
	typing  keyboardMode
	command bool
}

// anyMode is for typing modes that are not known, or make no difference.
const anyMode keyboardMode = -1

func modeNow() inMode {
	if editMode == modeCommand {
		return inMode{previousMode, true}
	}
	return inMode{editMode, false}
}

// modeNeeded returns the mode now if what command does in frame depends on it, or
// else nil. Unless it is part of a procedure, what RETURN and rubbing out do in
// insert mode is written with other commands, which do not depend on it.
func modeNeeded(frame *Frame, command Commands, inProcedure bool) *inMode {
	now := modeNow()
	switch command {
	case CmdDittoUp, CmdDittoDown:
		return &now
	case CmdReturn, CmdRubout:
		if command == CmdReturn && !frame.Options.Has(text.OptNewLine) || editMode == modeInsert && !inProcedure {
			return nil
		}
		if now.command && !inProcedure {
			now.typing = anyMode
		}
		return &now
	case CmdCommand:
		if now.command {
			return &inMode{anyMode, true}
		}
	}
	return nil
}

func sameNeeds(a, b action) bool {
	if a.needs == nil || b.needs == nil {
		return a.needs == b.needs
	}
	return *a.needs == *b.needs
}

// modeLeft returns the mode that the action, just done, has set, or nil. before is
// the mode when it began.
func (a action) modeLeft(before inMode) *inMode {
	now := modeNow()
	switch {
	case a.kind == remark:
		return nil
	case a.command == CmdCommand && a.kind == command:
		return &inMode{anyMode, now.command}
	case a.command == CmdFrameParameters && len(a.params.parts) > 0 && strings.Contains(strings.ToUpper(a.params.parts[0]), "K="),
		a.command == CmdInsertMode, a.command == CmdOvertypeMode, now != before:
		return &now
	}
	return nil
}

func settingMode(mode keyboardMode) action {
	value := "K=I"
	if mode == modeOvertype {
		value = "K=O"
	}
	return action{command: CmdFrameParameters, params: newParams(value)}
}

// withModes returns the actions with the mode set before each that needs it, unless
// it is already as it should be. A first line is all it takes, but for undoing, which
// does not put the mode back, and redoing, which puts a change after others to the mode.
func withModes(actions []action) []action {
	var all []action
	mode, isSet := inMode{typing: anyMode}, false
	for _, a := range actions {
		if a.needs != nil && !mode.meets(*a.needs) {
			mode = *a.needs
			setting := []action{settingMode(mode.typing)}
			if mode.command {
				setting = append(setting, commandAction(CmdCommand, LeadParamMinus, -1))
			}
			at := len(all)
			if !isSet {
				at = 0
			}
			all = slices.Insert(all, at, setting...)
			isSet = true
		}
		all = append(all, a)
		if a.leaves != nil {
			isSet = true
			mode.command = a.leaves.command
			if a.leaves.typing != anyMode {
				mode.typing = a.leaves.typing
			}
		}
	}
	return all
}

func (m inMode) meets(needed inMode) bool {
	return m.command == needed.command && (needed.typing == anyMode || needed.typing == m.typing)
}
