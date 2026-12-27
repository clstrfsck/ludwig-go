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

// promptHelp is the help a prompt gives with a reply. matches returns what a
// reply could be completed to, for showing, and may be nil.
type promptHelp struct {
	terminal.ReplyHelp
	matches func(typed, reply string) replyMatches
}

// replyMatches is what is known of a reply: what it could be completed to,
// each of names after prefix, and the effect of the reply as it is, if that is
// worth saying.
type replyMatches struct {
	prefix string
	names  []matchingName
	effect string
}

const noMatch = "No match"

// matchingName is a name that matches a reply, with what is known of it.
type matchingName struct {
	name, detail string
}

// helpFor returns what helps with a reply that names a kind.
func helpFor(kind nameKind) promptHelp {
	var help promptHelp
	switch kind {
	case spanToUse:
		help = spanRules{suits: isAnySpan, missing: "No such span"}.help()
	case spanToSet:
		help = spanRules{suits: isAnySpan, onNew: "New span", onOld: "Replaces its text"}.help()
	case spanToDefine:
		help = spanRules{suits: isNotFrame, unsuitable: "That is a frame",
			onNew: "New span", onOld: "Redefines this span"}.help()
	case spanToDelete:
		help = spanRules{suits: isNotFrame, missing: "No such span", unsuitable: "That is a frame"}.help()
	case frameToEdit:
		help = spanRules{suits: isFrame, framesOnly: true, unsuitable: "That is a span",
			onNew: "New frame", onOld: "Existing frame"}.help()
	case frameToKill:
		help = spanRules{suits: isKillable, framesOnly: true, missing: "No such frame", unsuitable: "That cannot be killed"}.help()
	case fileToRead:
		help = helpWithFiles(files.CheckFileToRead, false)
	case fileToWrite:
		help = helpWithFiles(files.CheckFileToWrite, true)
	case keyToBind:
		help.Check = checkKeyName
	default:
		return help
	}
	check, matches := help.Check, help.matches
	help.Check = func(reply string) string {
		if isNested(reply) {
			return ""
		}
		return check(reply)
	}
	if matches != nil {
		help.matches = func(typed, reply string) replyMatches {
			if isNested(reply) {
				return replyMatches{}
			}
			return matches(typed, reply)
		}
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

// spanRules is which spans and frames a reply may name. missing is what is
// wrong with a name that nothing has, and unsuitable with the name of
// something that suits refuses; either is empty if that is all right. onNew
// and onOld are what the command does with a name that nothing has, and with
// one that something has.
type spanRules struct {
	suits               func(*Span) bool
	missing, unsuitable string
	onNew, onOld        string
	framesOnly          bool
}

func (r spanRules) help() promptHelp {
	return promptHelp{
		ReplyHelp: terminal.ReplyHelp{
			Complete: func(reply string) []string { return spanNames(r.starting(trimmedName(reply))) },
			Check:    r.check,
		},
		matches: r.matches,
	}
}

// starting returns the spans that suit and whose names start with prefix.
func (r spanRules) starting(prefix string) []*Span {
	var found []*Span
	for span := range spans.all() {
		if span.Name != "" && strings.HasPrefix(span.Name, prefix) && r.suits(span) {
			found = append(found, span)
		}
	}
	return found
}

func (r spanRules) check(reply string) string {
	name := trimmedName(reply)
	span, _, found := spans.locatePosition(name)
	switch {
	case name == "" || found && r.suits(span):
		return ""
	case found:
		return r.unsuitable
	case r.missing == "":
		return ""
	}
	return r.missing + text.Suggestion(name, spanNames(r.starting("")))
}

func (r spanRules) matches(typed, reply string) replyMatches {
	var m replyMatches
	for _, span := range r.starting(trimmedName(typed)) {
		m.names = append(m.names, matchingName{name: span.Name, detail: r.detail(span)})
	}
	if name := trimmedName(reply); name != "" {
		span, _, found := spans.locatePosition(name)
		switch {
		case !found:
			m.effect = r.onNew
		case r.suits(span):
			m.effect = r.onOld
		default:
			m.effect = r.unsuitable
		}
		if m.effect == "" && len(m.names) == 0 {
			m.effect = noMatch
		}
	}
	return m
}

func spanNames(list []*Span) []string {
	var names []string
	for _, span := range list {
		names = append(names, span.Name)
	}
	return names
}

// detail returns the start of a span's or frame's text, in quotes, marking a
// frame as one where spans are offered too.
func (r spanRules) detail(span *Span) string {
	const maxChars = 20
	kind := ""
	if span.Frame != nil {
		if !r.framesOnly {
			kind = "(frame) "
		}
		// A frame's own marks are only brought up to date when it is looked up.
		span = &Span{
			MarkOne: &text.Mark{Line: span.Frame.FirstLine(), Col: 1},
			MarkTwo: &text.Mark{Line: span.Frame.LastLine(), Col: 1},
		}
	}
	start, more := spanStart(span, maxChars)
	if more {
		start += "..."
	}
	return kind + `"` + strings.TrimLeft(start, " ") + `"`
}

// helpWithFiles offers file names. writes says that the command writes the
// file, so that it matters whether there is one already.
func helpWithFiles(check func(string) string, writes bool) promptHelp {
	var known files.FileNames
	return promptHelp{
		ReplyHelp: terminal.ReplyHelp{Complete: known.Complete, Check: check},
		matches: func(typed, reply string) replyMatches {
			prefix, names, ok := known.Known(typed)
			if !ok {
				return replyMatches{}
			}
			m := replyMatches{prefix: prefix}
			for _, name := range names {
				m.names = append(m.names, matchingName{name: name})
			}
			switch {
			case reply == prefix || strings.HasSuffix(reply, "/"):
			case writes && files.NamesExistingFile(reply):
				m.effect = "Replaces this file"
			case writes:
				m.effect = "New file"
			case len(names) == 0:
				m.effect = noMatch
			}
			return m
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
