package ludwig

import (
	"slices"

	"ludwig-go/internal/text"
)

// tabLanguages are the languages whose files are indented with tabs, either
// because they must be or because their formatter makes them so.
var tabLanguages = []string{"makefile", "go", "gomod", "gdscript"}

func languageUsesTabs(f *text.Frame) bool {
	return slices.Contains(tabLanguages, frameOf(f).language())
}

// setIndent sets what new indentation is made of, from A, S or T.
func (p *tparParser) setIndent(frame *Frame, setInitial bool) error {
	var indent text.Indentation
	switch p.nextChar() {
	case 'A':
		indent = text.IndentAuto
	case 'S':
		indent = text.IndentSpaces
	case 'T':
		indent = text.IndentTabs
	default:
		return MsgIndentError
	}
	if setInitial {
		Defaults.Indent, Defaults.indentFrom = indent, chosenByUser
	}
	frame.Indent, frame.indentFrom = indent, chosenByUser
	return nil
}

// indentName names what new indentation in frame is made of, for the EP
// display. If that is chosen automatically it includes what it comes to at Dot.
func (frame *Frame) indentName() string {
	name := indentNames[frame.Indent]
	if frame.Indent != text.IndentAuto {
		return name
	}
	if frame.IndentsWithTabs(frame.Dot.Line) {
		return name + " (tabs)"
	}
	return name + " (spaces)"
}

var indentNames = map[text.Indentation]string{
	text.IndentAuto:   "Automatic",
	text.IndentTabs:   "Tabs",
	text.IndentSpaces: "Spaces",
}
