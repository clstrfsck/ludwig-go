package ludwig

import (
	"slices"
	"strings"
	"sync"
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
	fileToEdit            // an existing file, whose language -L can give
	fileToWrite           // any file, or a new one
	keyToBind             // a character or a key's name
	helpTopic             // an entry in the help file
	otherText             // not what the command's own prompt asks for
)

// kindWithin returns what a prompt asks for when it is nested in a parameter
// that is delimited by delim and names a kind.
func kindWithin(delim rune, kind nameKind) nameKind {
	switch delim {
	case text.TpdSpan:
		return spanToUse
	case text.TpdEnvironment, text.TpdPrompt:
		return otherText
	}
	return kind
}

// promptHelp is the help a prompt gives with a reply. matches returns what a
// reply could be completed to, for showing, and may be nil. Replies are kept to
// be recalled at prompts with the same keptAs, unless it is NoPrompt.
type promptHelp struct {
	terminal.ReplyHelp
	keptAs  Prompt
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
// group is the heading to show it under, if any; names of a group are together.
type matchingName struct {
	group, name, detail string
}

// keptAs returns which replies to recall at a prompt for a kind: those that
// name the same sort of thing, whatever the command, or else those to the same
// prompt, which is the command's own.
func (kind nameKind) keptAs(prompt Prompt) Prompt {
	switch kind {
	case spanToUse, spanToSet, spanToDefine, spanToDelete:
		return SpanPrompt
	case frameToEdit, frameToKill:
		return FramePrompt
	case fileToRead, fileToEdit, fileToWrite:
		return FilePrompt
	case otherText:
		return NoPrompt
	}
	return prompt
}

// helpFor returns what helps with a reply that names a kind.
func helpFor(kind nameKind) promptHelp {
	var help promptHelp
	switch kind {
	case spanToUse:
		help = spanRules{suits: isAnySpan, grouped: true, missing: "No such span"}.help()
	case spanToSet:
		help = spanRules{suits: isAnySpan, grouped: true, onNew: "New span", onOld: "Replaces its text"}.help()
	case spanToDefine:
		help = spanRules{suits: isNotFrame, unsuitable: "That is a frame",
			onNew: "New span", onOld: "Redefines this span"}.help()
	case spanToDelete:
		help = spanRules{suits: isNotFrame, missing: "No such span", unsuitable: "That is a frame"}.help()
	case frameToEdit:
		help = spanRules{suits: isFrame, unsuitable: "That is a span",
			onNew: "New frame", onOld: "Existing frame"}.help()
	case frameToKill:
		help = spanRules{suits: isKillable, missing: "No such frame", unsuitable: "That cannot be killed"}.help()
	case fileToRead:
		help = helpWithFiles(files.CheckFileToRead, nil, false)
	case fileToEdit:
		help = helpWithFiles(files.CheckFileToRead, SyntaxLanguages, false)
	case fileToWrite:
		help = helpWithFiles(files.CheckFileToWrite, nil, true)
	case keyToBind:
		help = helpWithNames(keyNamesToBind, isOneCharacter, "No such key")
	case helpTopic:
		help = helpWithNames(helpTopics, func(string) bool { return false }, "No such topic")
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
	grouped             bool // both spans and frames suit, so say which is which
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

// starting returns the spans that suit and whose names start with prefix,
// with spans before frames, as SI lists them.
func (r spanRules) starting(prefix string) []*Span {
	var found, frames []*Span
	for span := range spans.all() {
		if span.Name != "" && strings.HasPrefix(span.Name, prefix) && r.suits(span) {
			if isFrame(span) {
				frames = append(frames, span)
			} else {
				found = append(found, span)
			}
		}
	}
	return append(found, frames...)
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
		match := matchingName{name: span.Name, detail: spanDetail(span)}
		if r.grouped {
			match.group = "Spans"
			if isFrame(span) {
				match.group = "Frames"
			}
		}
		m.names = append(m.names, match)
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

// spanDetail returns the start of a span's or frame's text, in quotes.
func spanDetail(span *Span) string {
	const maxChars = 20
	if span.Frame != nil {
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
	return `"` + strings.TrimLeft(start, " ") + `"`
}

// helpWithFiles offers file names, and languages for -L unless that is nil.
// writes says that the command writes the
// file, so that it matters whether there is one already.
func helpWithFiles(check func(string) string, languages func() []string, writes bool) promptHelp {
	known := files.FileNames{Languages: languages}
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

// helpWithNames offers names, which are worked out when first wanted. missing
// is what is wrong with a name that is not one of them, unless allows accepts
// it.
func helpWithNames(names func() []matchingName, allows func(string) bool, missing string) promptHelp {
	names = sync.OnceValue(names)
	starting := func(reply string) []matchingName {
		var found []matchingName
		for _, name := range names() {
			if strings.HasPrefix(name.name, trimmedName(reply)) {
				found = append(found, name)
			}
		}
		return found
	}
	isRight := func(name string) bool {
		return name == "" || allows(name) ||
			slices.ContainsFunc(names(), func(n matchingName) bool { return n.name == name })
	}
	return promptHelp{
		ReplyHelp: terminal.ReplyHelp{
			Complete: func(reply string) []string { return justNames(starting(reply)) },
			Check: func(reply string) string {
				name := trimmedName(reply)
				if isRight(name) {
					return ""
				}
				return missing + text.Suggestion(name, justNames(names()))
			},
		},
		matches: func(typed, reply string) replyMatches {
			m := replyMatches{names: starting(typed)}
			if len(m.names) == 0 && !isRight(trimmedName(reply)) {
				m.effect = noMatch
			}
			return m
		},
	}
}

func justNames(list []matchingName) []string {
	var names []string
	for _, name := range list {
		names = append(names, name.name)
	}
	return names
}

// keyNamesToBind returns the names of the keys, in order. Some keys have the
// same name.
func keyNamesToBind() []matchingName {
	var names []matchingName
	for _, key := range keyNameList {
		if key.KeyName != "" {
			names = append(names, matchingName{name: key.KeyName})
		}
	}
	slices.SortFunc(names, func(a, b matchingName) int { return strings.Compare(a.name, b.name) })
	return slices.Compact(names)
}

func helpTopics() []matchingName {
	var names []matchingName
	for _, topic := range files.HelpTopics(FileData.OldCmds) {
		names = append(names, matchingName{name: topic.Key, detail: `"` + topic.Title + `"`})
	}
	return names
}

func isOneCharacter(name string) bool { return utf8.RuneCountInString(name) == 1 }

// trimmedName returns reply as trim leaves a parameter: without its leading
// spaces, and in upper case.
func trimmedName(reply string) string {
	return strings.Map(unicode.ToUpper, strings.TrimLeft(reply, " "))
}
