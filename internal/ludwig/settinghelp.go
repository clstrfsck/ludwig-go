// Help with the settings typed at the EP and FF prompts.

package ludwig

import (
	"fmt"
	"slices"
	"strings"

	"ludwig-go/internal/files"
	"ludwig-go/internal/terminal"
	"ludwig-go/internal/text"
)

// settingReply is a reply that is a list of settings, read as far as the last
// thing in it, item, which follows before. choices are what item could be.
type settingReply struct {
	before, item string
	choices      []matchingName
	// anyCase is whether item means the same in upper and lower case.
	anyCase bool
}

// matching returns the choices that start with the item.
func (r settingReply) matching() []matchingName {
	var found []matchingName
	for _, choice := range r.choices {
		start := choice.name[:min(len(r.item), len(choice.name))]
		if start == r.item || r.anyCase && strings.EqualFold(start, r.item) {
			found = append(found, choice)
		}
	}
	return found
}

// chosen returns the choice that the item is.
func (r settingReply) chosen() (matchingName, bool) {
	for _, choice := range r.matching() {
		if len(choice.name) == len(r.item) {
			return choice, true
		}
	}
	return matchingName{}, false
}

// helpWithSettings returns the help for a prompt whose replies read reads.
func helpWithSettings(read func(reply string) settingReply) promptHelp {
	return promptHelp{
		ReplyHelp: terminal.ReplyHelp{Complete: func(reply string) []string {
			r := read(reply)
			var replies []string
			for _, choice := range r.matching() {
				replies = append(replies, r.before+choice.name)
			}
			return replies
		}},
		matches: func(typed, reply string) replyMatches {
			r := read(typed)
			_, chosen := read(reply).chosen()
			return replyMatches{prefix: r.before, names: r.matching(), detailed: !chosen}
		},
	}
}

// helpFor is helpFor for a prompt in frame, whose settings it may show.
func (frame *Frame) helpFor(kind nameKind) promptHelp {
	switch kind {
	case parametersToSet:
		return helpWithSettings(frame.readParameters).unlessNested()
	case fileSettingsToMake:
		return helpWithSettings(frame.readFileSettings).unlessNested()
	}
	return helpFor(kind)
}

// parameter is one that EP sets. now returns its value in a frame, or in new
// frames, which only one with ownDefault can have different.
type parameter struct {
	letter     rune
	name       string
	ownDefault bool
	now        func(frame *Frame, inNewFrames bool) string
	// choices is what its value can be, if that is not only typed.
	choices []matchingName
}

// parameters are in the order EP displays them.
var parameters = []parameter{
	{letter: 'K', name: "Keyboard Mode",
		now: func(*Frame, bool) string { return keyboardModeNames[editMode] },
		choices: []matchingName{
			{name: "I", detail: "Insert"}, {name: "O", detail: "Overtype"}, {name: "C", detail: "Command"},
		}},
	{letter: 'C', name: "Command introducer",
		now: func(*Frame, bool) string { return commandIntroducerName() }},
	{letter: 'P', name: "Mouse",
		now:     func(*Frame, bool) string { return onOff(mouseReporting) },
		choices: []matchingName{{name: "ON"}, {name: "OFF"}}},
	{letter: 'S', name: "Memory", ownDefault: true,
		now: inFrameOrNew(func(f *Frame) string { return fmt.Sprint(f.SpaceLimit) },
			func() string { return fmt.Sprint(FileData.Space) })},
	{letter: 'H', name: "Screen height", ownDefault: true,
		now: inFrameOrNew(func(f *Frame) string { return fmt.Sprint(f.ScrHeight) },
			func() string { return fmt.Sprint(Defaults.ScrHeight) })},
	{letter: 'W', name: "Screen width", ownDefault: true,
		now: inFrameOrNew(func(f *Frame) string { return fmt.Sprint(f.ScrWidth) },
			func() string { return fmt.Sprint(Defaults.ScrWidth) })},
	{letter: optionsLetter, name: "Editing options", ownDefault: true,
		now: inFrameOrNew(func(f *Frame) string { return strings.TrimSpace(optionList(f.Options)) },
			func() string { return strings.TrimSpace(optionList(Defaults.Options)) })},
	{letter: 'M', name: "Horizontal margins", ownDefault: true,
		now: inFrameOrNew(func(f *Frame) string { return marginPair(f.MarginLeft, f.MarginRight) },
			func() string { return marginPair(Defaults.MarginLeft, Defaults.MarginRight) })},
	{letter: 'V', name: "Vertical margins", ownDefault: true,
		now: inFrameOrNew(func(f *Frame) string { return marginPair(f.MarginTop, f.MarginBottom) },
			func() string { return marginPair(Defaults.MarginTop, Defaults.MarginBottom) })},
	{letter: 'I', name: "Indentation", ownDefault: true,
		now: inFrameOrNew((*Frame).indentName, func() string { return indentNames[Defaults.Indent] }),
		choices: []matchingName{
			{name: "A", detail: indentNames[text.IndentAuto]},
			{name: "S", detail: indentNames[text.IndentSpaces]},
			{name: "T", detail: indentNames[text.IndentTabs]},
		}},
	{letter: 'T', name: "Tab settings", ownDefault: true,
		now: inFrameOrNew(func(f *Frame) string { return f.TabStops.String() },
			func() string { return Defaults.TabStops.String() }),
		choices: []matchingName{
			{name: "D", detail: "Default"},
			{name: "W", detail: "Every n columns"},
			{name: "(", detail: "Columns listed"},
			{name: "S", detail: "Set at Dot"},
			{name: "C", detail: "Clear at Dot"},
			{name: "T", detail: "At words of Dot's line"},
			{name: "I", detail: "Insert a ruler"},
			{name: "R", detail: "As Dot's line, a ruler"},
		}},
}

const optionsLetter = 'O'

func inFrameOrNew(inFrame func(*Frame) string, inNew func() string) func(*Frame, bool) string {
	return func(frame *Frame, inNewFrames bool) string {
		if inNewFrames {
			return inNew()
		}
		return inFrame(frame)
	}
}

// String says where the stops are, if that is short.
func (t *tabStops) String() string {
	if t.every > 0 && len(t.flipped) == 0 {
		return fmt.Sprintf("Every %d columns", t.every)
	}
	return "As in ruler"
}

// readParameters reads a reply that EP would take.
func (frame *Frame) readParameters(reply string) settingReply {
	r := settingReply{anyCase: true}
	r.before, r.item = splitAfter(reply, lastParameter(reply))
	inNewFrames := strings.HasPrefix(r.item, "$")
	if inNewFrames {
		r.before, r.item = splitAfter(reply, len(r.before)+1)
	}
	name, _, hasValue := strings.Cut(r.item, "=")
	if !hasValue {
		for _, p := range parameters {
			if p.ownDefault || !inNewFrames {
				r.choices = append(r.choices, matchingName{
					name: string(p.letter) + "=", detail: p.name + ": " + p.now(frame, inNewFrames),
				})
			}
		}
		if !inNewFrames {
			r.choices = append(r.choices, matchingName{name: "$", detail: "For new frames as well"})
		}
		return r
	}

	r.before, r.item = splitAfter(reply, len(r.before)+len(name)+len("="))
	i := slices.IndexFunc(parameters, func(p parameter) bool {
		return strings.EqualFold(string(p.letter), strings.TrimSpace(name))
	})
	switch {
	case i < 0:
	case parameters[i].letter == optionsLetter:
		frame.readOption(&r, inNewFrames)
	case parameters[i].letter == introducerLetter:
		r.choices = keyNamesToBind()
	default:
		r.choices = parameters[i].choices
	}
	return r
}

const introducerLetter = 'C'

// readOption goes on from r, whose item is the value of O, to the last option
// in it.
func (frame *Frame) readOption(r *settingReply, inNewFrames bool) {
	reply, start := r.before+r.item, len(r.before)
	listed := strings.HasPrefix(r.item, "(")
	if listed {
		if strings.HasSuffix(r.item, ")") {
			return
		}
		r.before, r.item = splitAfter(reply, start+strings.LastIndexAny(r.item, "(,")+1)
	}
	off := strings.HasPrefix(r.item, "-")
	if off {
		r.before, r.item = splitAfter(reply, len(r.before)+1)
	}
	options := frame.Options
	if inNewFrames {
		options = Defaults.Options
	}
	for _, opt := range frameOptions {
		r.choices = append(r.choices, matchingName{
			name: string(opt.letter), detail: opt.name + ": " + onOff(options.Has(opt.flag)),
		})
	}
	if !off {
		r.choices = append(r.choices, matchingName{name: "-", detail: "Turn off"})
		if !listed {
			r.choices = append(r.choices,
				matchingName{name: "(", detail: "Several"}, matchingName{name: "S", detail: "Show them"})
		}
	}
}

// lastParameter returns where the last parameter that reply sets starts, which
// is after a comma that is not in parentheses.
func lastParameter(reply string) int {
	start, depth := 0, 0
	for i, r := range reply {
		switch r {
		case '(':
			depth++
		case ')':
			depth--
		case ',':
			if depth <= 0 || introducerSetIn(reply[start:i]) {
				start, depth = i+1, 0
			}
		}
	}
	return start
}

// introducerSetIn reports whether str sets the command introducer, which can
// be a parenthesis.
func introducerSetIn(str string) bool {
	name, _, hasValue := strings.Cut(str, "=")
	return hasValue && strings.EqualFold(strings.Trim(name, " $"), string(introducerLetter))
}

// splitAfter splits str after its first n bytes and the spaces that follow.
func splitAfter(str string, n int) (before, after string) {
	after = strings.TrimLeft(str[n:], " ")
	return str[:len(str)-len(after)], after
}

// fileOptions are the options that FF takes, those that make the same setting
// together. One that ends with a space takes a value.
var fileOptions = []struct {
	name    string
	setting files.Setting
	detail  string
}{
	{"-e ", files.SettingBreak, ""},
	{"-z", files.SettingTrim, "trim"},
	{"-Z", files.SettingTrim, "keep"},
	{"-n", files.SettingFinalBreak, "yes"},
	{"-N", files.SettingFinalBreak, "no"},
	{"-t", files.SettingEntab, "tabs"},
	{"-T", files.SettingEntab, "spaces"},
	{"-U", files.SettingEncoding, "UTF-8"},
}

// readFileSettings reads a reply that FF would take.
func (frame *Frame) readFileSettings(reply string) settingReply {
	var r settingReply
	r.before, r.item = splitAfter(reply, strings.LastIndex(reply, " ")+1)
	words := strings.Fields(r.before)
	if len(words) > 0 && strings.HasPrefix(words[len(words)-1], "-") && strings.Contains(words[len(words)-1], "e") {
		r.anyCase = true
		r.choices = []matchingName{{name: "lf"}, {name: "crlf"}, {name: "cr"}}
		return r
	}
	out := frame.outputFileObj()
	for _, option := range fileOptions {
		value, _ := out.Describe(option.setting)
		i := slices.IndexFunc(settingNames, func(s settingName) bool { return s.setting == option.setting })
		r.choices = append(r.choices, matchingName{
			group: settingNames[i].name + " (" + value + ")", name: option.name, detail: option.detail,
		})
	}
	return r
}
