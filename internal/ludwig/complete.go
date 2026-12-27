package ludwig

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"ludwig-go/internal/files"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// nameKind is what a trailing parameter names, which decides how a prompt
// for it helps.
type nameKind int

const (
	noName       nameKind = iota
	spanToUse             // an existing span or frame
	spanToSet             // any span or frame, or a new span
	spanToDefine          // any span, but not a frame, or a new one
	spanToDelete          // an existing span, but not a frame
	frameToEdit           // any frame, or a new one
	frameToKill           // an existing frame, but not one of the editor's own
	fileToRead            // an existing file
	fileToWrite           // any file, or a new one
	keyToBind             // a character or a key's name
)

// kindWithin returns what a prompt asks for when it is nested in a parameter
// that is delimited by delim and names a kind.
func kindWithin(delim rune, kind nameKind) nameKind {
	switch delim {
	case text.TpdSpan:
		return spanToUse
	case text.TpdEnvironment, text.TpdPrompt:
		return noName
	}
	return kind
}

// helpFor returns what helps with a reply that names a kind.
func helpFor(kind nameKind) terminal.ReplyHelp {
	var help terminal.ReplyHelp
	switch kind {
	case spanToUse:
		help = helpWithSpans(isAnySpan, "No such span", "")
	case spanToSet:
		help = helpWithSpans(isAnySpan, "", "")
	case spanToDefine:
		help = helpWithSpans(isNotFrame, "", "That is a frame")
	case spanToDelete:
		help = helpWithSpans(isNotFrame, "No such span", "That is a frame")
	case frameToEdit:
		help = helpWithSpans(isFrame, "", "That is a span")
	case frameToKill:
		help = helpWithSpans(isKillable, "No such frame", "That cannot be killed")
	case fileToRead:
		help = terminal.ReplyHelp{Complete: files.CompleteFileParam, Check: files.CheckFileToRead}
	case fileToWrite:
		help = terminal.ReplyHelp{Complete: files.CompleteFileParam, Check: files.CheckFileToWrite}
	case keyToBind:
		help = terminal.ReplyHelp{Check: checkKeyName}
	default:
		return help
	}
	check := help.Check
	help.Check = func(reply string) string {
		if isNested(reply) {
			return ""
		}
		return check(reply)
	}
	return help
}

// isNested reports whether reply is in delimiters of its own, such as
// $name$, so that what it names is not known until it is analysed.
func isNested(reply string) bool {
	first, _ := utf8.DecodeRuneInString(reply)
	return len(reply) > 1 && strings.HasSuffix(reply, string(first)) && isNestingDelimiter(first)
}

func isAnySpan(*Span) bool       { return true }
func isFrame(span *Span) bool    { return span.Frame != nil }
func isNotFrame(span *Span) bool { return span.Frame == nil }

func isKillable(span *Span) bool {
	return span.Frame != nil && !span.Frame.Options.Has(text.OptSpecialFrame)
}

// helpWithSpans offers the names of the spans and frames that suits accepts.
// missing is what is wrong with a name that nothing has, and unsuitable with
// the name of something that suits refuses; either is empty if that is all
// right.
func helpWithSpans(suits func(*Span) bool, missing, unsuitable string) terminal.ReplyHelp {
	namesStarting := func(prefix string) []string {
		var names []string
		for span := range spans.all() {
			if span.Name != "" && strings.HasPrefix(span.Name, prefix) && suits(span) {
				names = append(names, span.Name)
			}
		}
		return names
	}
	return terminal.ReplyHelp{
		Complete: func(reply string) []string { return namesStarting(trimmedName(reply)) },
		Check: func(reply string) string {
			name := trimmedName(reply)
			span, _, found := spans.locatePosition(name)
			switch {
			case name == "" || found && suits(span):
				return ""
			case found:
				return unsuitable
			case missing == "":
				return ""
			}
			return missing + text.Suggestion(name, namesStarting(""))
		},
	}
}

func checkKeyName(reply string) string {
	name := trimmedName(reply)
	if utf8.RuneCountInString(name) <= 1 {
		return ""
	}
	if _, found := userKeyNameToCode(name); found {
		return ""
	}
	var names []string
	for _, key := range keyNameList {
		names = append(names, key.KeyName)
	}
	return "No such key" + text.Suggestion(name, slices.DeleteFunc(names, func(n string) bool { return n == "" }))
}

// trimmedName returns reply as trim leaves a parameter: without its leading
// spaces, and in upper case.
func trimmedName(reply string) string {
	return strings.Map(unicode.ToUpper, strings.TrimLeft(reply, " "))
}
