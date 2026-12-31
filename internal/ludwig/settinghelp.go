// Help with the settings typed at the EP and FF prompts.

package ludwig

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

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
	// meaning says what the reply does, or nothing if that is not known.
	meaning string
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
			now := read(reply)
			_, chosen := now.chosen()
			m := replyMatches{prefix: r.before, names: r.matching(), effect: now.meaning, detailed: !chosen}
			if m.effect == "" && len(m.names) == 0 && now.item != "" {
				m.effect = noMatch
			}
			if m.effect != "" {
				for i := range m.names {
					m.names[i].group = ""
				}
			}
			return m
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
					name: string(p.letter) + "=", detail: p.name + ": " + p.current(frame, inNewFrames),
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
	if i < 0 {
		return r
	}
	p := parameters[i]
	now := p.current(frame, inNewFrames)
	p.name = settingFor(p.name, inNewFrames)
	switch p.letter {
	case optionsLetter:
		r.meaning = p.name
		frame.readOption(&r, inNewFrames)
		return r
	case introducerLetter:
		r.choices = keyNamesToBind()
	default:
		r.choices = p.choices
	}
	value, problem := p.valueOf(r)
	switch {
	case problem != "":
		r.meaning = problem
	case value != "":
		r.meaning = changeTo(p.name, value, now)
	case r.item == "" || len(r.choices) == 0 || len(r.matching()) > 0:
		r.meaning = p.name + ", now " + now
	}
	return r
}

// settingFor names a setting made in the frame, and in new ones if inNewFrames.
func settingFor(name string, inNewFrames bool) string {
	if inNewFrames {
		return name + ", new frames too"
	}
	return name
}

// changeTo says that a setting which is now one value becomes another.
func changeTo(name, value, now string) string {
	return name + ": " + value + ", now " + now
}

// valueOf returns what the item of r makes p, or nothing if that is not all
// typed, or what is wrong with it.
func (p parameter) valueOf(r settingReply) (value, problem string) {
	if choice, ok := r.chosen(); ok {
		switch choice.name {
		case "W", "(":
			return "", ""
		case "ON", "OFF":
			return onOff(choice.name == "ON"), ""
		}
		return cmp.Or(choice.detail, choice.name), ""
	}
	item := strings.TrimSpace(r.item)
	switch {
	case item == "":
	case p.limits != nil:
		n, err := strconv.Atoi(item)
		if least, most := p.limits(); err != nil || n < least || n > most {
			return "", fmt.Sprintf("%s is a number from %d to %d", p.name, least, most)
		}
		return item, ""
	case p.letter == introducerLetter && utf8.RuneCountInString(item) == 1:
		return item, ""
	case p.letter == tabsLetter && strings.EqualFold(item[:1], "W"):
		n, err := strconv.Atoi(item[1:])
		if err != nil || n < 2 {
			return "", "W is followed by a number, at least 2"
		}
		stops := regularTabStops(n)
		return stops.String(), ""
	case strings.HasPrefix(item, "(") && strings.HasSuffix(item, ")"):
		return item, ""
	}
	return "", ""
}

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
		now := onOff(options.Has(opt.flag))
		r.choices = append(r.choices, matchingName{
			name: string(opt.letter), detail: opt.name + ": " + now,
		})
		if strings.EqualFold(r.item, string(opt.letter)) {
			r.meaning = changeTo(settingFor(opt.name, inNewFrames), onOff(!off), now)
		}
	}
	if !off {
		r.choices = append(r.choices, matchingName{name: "-", detail: "Turn off"})
		if !listed {
			r.choices = append(r.choices,
				matchingName{name: "(", detail: "Several"}, matchingName{name: "S", detail: "Show them"})
		}
	}
	if len(r.matching()) == 0 {
		r.meaning = ""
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

// readFileSettings reads a reply that FF would take.
func (frame *Frame) readFileSettings(reply string) settingReply {
	var r settingReply
	r.before, r.item = splitAfter(reply, strings.LastIndex(reply, " ")+1)
	out := frame.outputFileObj()
	made := r.item
	words := strings.Fields(r.before)
	if len(words) > 0 && strings.HasPrefix(words[len(words)-1], "-") && strings.Contains(words[len(words)-1], "e") {
		made = "-e " + r.item
		r.anyCase = true
		r.choices = []matchingName{{name: "lf"}, {name: "crlf"}, {name: "cr"}}
	} else {
		for _, s := range settingNames {
			value, _ := out.Describe(s.setting)
			for _, choice := range s.choices {
				choice.group = s.name + " (" + value + ")"
				r.choices = append(r.choices, choice)
			}
		}
	}
	if setting, value, ok := lastSettingMade(out, made); ok {
		now, _ := out.Describe(setting)
		r.meaning = changeTo(settingLabel(setting), value, now)
	} else if strings.HasPrefix(made, "-e") && len(r.matching()) > 0 {
		now, _ := out.Describe(files.SettingBreak)
		r.meaning = settingLabel(files.SettingBreak) + ", now " + now
	}
	return r
}

func settingLabel(setting files.Setting) string {
	i := slices.IndexFunc(settingNames, func(s settingName) bool { return s.setting == setting })
	return settingNames[i].name
}

// lastSettingMade returns the setting that the last of options makes, and what
// out would then have for it. ok is false if they are not right, or not all
// typed.
func lastSettingMade(out *files.File, options string) (setting files.Setting, value string, ok bool) {
	given, err := files.ParseSettings(options)
	if err != nil || options == "" {
		return 0, "", false
	}
	last := options
	if !strings.HasPrefix(options, "-e ") {
		last = "-" + options[len(options)-1:]
	}
	made, err := files.ParseSettings(last)
	if err != nil {
		return 0, "", false
	}
	setting = files.Setting(slices.Index(made.Origins[:], files.OriginCommand))
	value, _ = out.DescribeWith(out.Settings.With(given), setting)
	return setting, value, true
}

// promptForSettings shows the frame's settings and prompts for new ones, which
// it sets, until the reply is empty. The replies are those that read reads.
func (frame *Frame) promptForSettings(
	prompt string, keptAs Prompt, read func(string) settingReply, show func(), set func(*text.TPar) error,
) {
	recorder.noting()
	Screen.unload()
	screenHome(true)
	help := helpWithSettings(read)
	help.keptAs = keptAs
	for {
		screenHome(false) // Don't clear the screen here!
		show()
		request := text.TPar{}
		request.Str, request.Len = Screen.getLineP(frame, prompt, 1, 1, help)
		if request.Len == 0 {
			return
		}
		reply := request.Str.Slice(1, request.Len)
		err := set(&request)
		if err != nil {
			ShowMessage(err)
			ScreenBeep()
		} else {
			recorder.settingMade(reply)
		}
		help.ShowLast = err != nil
		if terminal.Interrupted() {
			return
		}
	}
}
