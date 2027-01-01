package ludwig

import (
	"cmp"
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
	noName             nameKind = iota
	spanToUse                   // an existing span or frame
	spanToSet                   // any span or frame, or a new span
	spanToDefine                // any span, but not a frame, or a new one
	spanToDelete                // an existing span, but not a frame
	frameToEdit                 // any frame, or a new one
	frameToMake                 // a new frame
	frameToKill                 // an existing frame, but not one of the editor's own
	fileToRead                  // an existing file
	fileToEdit                  // an existing file, whose language -L can give
	fileToWrite                 // any file, or a new one
	directory                   // an existing directory
	keyToBind                   // a character or a key's name
	helpTopic                   // an entry in the help file
	parametersToSet             // what EP sets
	fileSettingsToMake          // options that FF takes
	otherText                   // not what the command's own prompt asks for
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
	// detailed keeps what is known of the names when not all of them fit.
	detailed bool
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
	case frameToEdit, frameToMake, frameToKill:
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
		help = nameRules{names: allSpans, missing: "No such span"}.help()
	case spanToSet:
		help = nameRules{names: allSpans, onNew: "New span", onOld: "Replaces its text"}.help()
	case spanToDefine:
		help = nameRules{names: spansThat(isNotFrame), unsuitable: anySpanIs("That is a frame"),
			onNew: "New span", onOld: "Redefines this span"}.help()
	case spanToDelete:
		help = nameRules{names: spansThat(isNotFrame), unsuitable: anySpanIs("That is a frame"),
			missing: "No such span"}.help()
	case frameToEdit:
		help = nameRules{names: spansThat(isFrame), unsuitable: anySpanIs("That is a span"),
			onNew: "New frame", onOld: "Existing frame"}.help()
	case frameToMake:
		help = nameRules{names: func() []matchingName { return nil },
			unsuitable: anySpanIs("That name is in use"), onNew: "New frame"}.help()
	case frameToKill:
		help = nameRules{names: spansThat(isKillable), unsuitable: anySpanIs("That cannot be killed"),
			missing: "No such frame"}.help()
	case fileToRead:
		help = helpWithFiles(files.CheckFileToRead, files.FileNames{}, false)
	case fileToEdit:
		help = helpWithFiles(files.CheckFileToRead, files.FileNames{Languages: SyntaxLanguages}, false)
	case fileToWrite:
		help = helpWithFiles(files.CheckFileToWrite, files.FileNames{}, true)
	case directory:
		help = helpWithFiles(files.CheckDirectory, files.FileNames{DirectoriesOnly: true}, false)
	case keyToBind:
		help = nameRules{names: keyNamesToBind, alsoRight: isOneCharacter, missing: "No such key"}.help()
	case helpTopic:
		help = nameRules{names: helpTopics, missing: "No such topic"}.help()
	default:
		return help
	}
	return help.unlessNested()
}

// unlessNested returns help that leaves alone a reply that is nested.
func (help promptHelp) unlessNested() promptHelp {
	check, matches := help.Check, help.matches
	if check != nil {
		help.Check = func(reply string) string {
			if isNested(reply) {
				return ""
			}
			return check(reply)
		}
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

func isFrame(span *Span) bool    { return span.Frame != nil }
func isNotFrame(span *Span) bool { return span.Frame == nil }

func isKillable(span *Span) bool {
	return span.Frame != nil && !span.Frame.Options.Has(text.OptSpecialFrame) &&
		!recorder.recordedInto(span.Frame)
}

// nameRules is which names a reply may give, and what the command does with
// them. Only names is needed.
type nameRules struct {
	// names returns the names to offer, all of which are right. It is called
	// once for a prompt, when they are first wanted.
	names func() []matchingName
	// alsoRight reports whether a name that is not offered is right as well.
	alsoRight func(name string) bool
	// unsuitable returns what is wrong with a name that something has, but
	// not something that suits, or nothing if nothing has it.
	unsuitable func(name string) string
	// missing is what is wrong with a name that nothing has, or empty if that
	// is all right.
	missing string
	// onNew and onOld are what the command does with a name that nothing has,
	// and with one that is offered.
	onNew, onOld string
}

func (r nameRules) help() promptHelp {
	r.names = sync.OnceValue(r.names)
	return promptHelp{
		ReplyHelp: terminal.ReplyHelp{
			Complete: func(reply string) []string { return namesOf(r.starting(reply)) },
			Check:    r.check,
		},
		matches: r.matches,
	}
}

// starting returns the names that start with reply.
func (r nameRules) starting(reply string) []matchingName {
	var found []matchingName
	for _, name := range r.names() {
		if strings.HasPrefix(name.name, trimmedName(reply)) {
			found = append(found, name)
		}
	}
	return found
}

func (r nameRules) offers(name string) bool {
	return slices.ContainsFunc(r.names(), func(n matchingName) bool { return n.name == name })
}

func (r nameRules) isAlsoRight(name string) bool {
	return name == "" || r.alsoRight != nil && r.alsoRight(name)
}

func (r nameRules) whyUnsuitable(name string) string {
	if r.unsuitable == nil {
		return ""
	}
	return r.unsuitable(name)
}

func (r nameRules) check(reply string) string {
	name := trimmedName(reply)
	if r.offers(name) || r.isAlsoRight(name) {
		return ""
	}
	if problem := r.whyUnsuitable(name); problem != "" || r.missing == "" {
		return problem
	}
	return r.missing + text.Suggestion(name, namesOf(r.names()))
}

func (r nameRules) matches(typed, reply string) replyMatches {
	m := replyMatches{names: r.starting(typed)}
	name := trimmedName(reply)
	switch {
	case r.offers(name):
		m.effect = r.onOld
	case r.isAlsoRight(name):
	default:
		m.effect = cmp.Or(r.whyUnsuitable(name), r.onNew)
		if m.effect == "" && len(m.names) == 0 {
			m.effect = noMatch
		}
	}
	return m
}

func namesOf(list []matchingName) []string {
	var names []string
	for _, name := range list {
		names = append(names, name.name)
	}
	return names
}

// spansThat is a source of names for nameRules: the spans and frames that suit.
func spansThat(suit func(*Span) bool) func() []matchingName {
	return func() []matchingName {
		var names []matchingName
		for span := range spans.all() {
			if span.Name != "" && suit(span) {
				names = append(names, matchingName{name: span.Name, detail: spanDetail(span)})
			}
		}
		return names
	}
}

// allSpans returns spans and then frames, as SI lists them.
func allSpans() []matchingName {
	names := spansThat(isNotFrame)()
	frames := spansThat(isFrame)()
	for i := range names {
		names[i].group = "Spans"
	}
	for i := range frames {
		frames[i].group = "Frames"
	}
	return append(names, frames...)
}

// anySpanIs is an unsuitable for nameRules that gives problem for the name of
// any span or frame.
func anySpanIs(problem string) func(name string) string {
	return func(name string) string {
		if _, _, found := spans.locatePosition(name); found {
			return problem
		}
		return ""
	}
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

// helpWithFiles offers the names that known completes. writes says that the
// command writes the file, so that it matters whether there is one already.
func helpWithFiles(check func(string) string, known files.FileNames, writes bool) promptHelp {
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

// keyNamesToBind returns the names of the keys, in order.
func keyNamesToBind() []matchingName {
	var names []matchingName
	for _, key := range keyNameList {
		names = append(names, matchingName{name: key.KeyName})
	}
	slices.SortFunc(names, func(a, b matchingName) int { return strings.Compare(a.name, b.name) })
	return names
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
