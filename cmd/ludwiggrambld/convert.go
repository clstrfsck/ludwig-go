package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"ludwig-go/internal/grammar/microgroups"
)

// grammarScope is the scope name of the grammar converted from the syntax
// file for fileType.
func grammarScope(fileType string) string {
	return "source.micro." + strings.ToLower(fileType)
}

type tmRule struct {
	Name          string               `json:"name,omitempty"`
	ContentName   string               `json:"contentName,omitempty"`
	Match         string               `json:"match,omitempty"`
	Begin         string               `json:"begin,omitempty"`
	End           string               `json:"end,omitempty"`
	Captures      map[string]tmCapture `json:"captures,omitempty"`
	BeginCaptures map[string]tmCapture `json:"beginCaptures,omitempty"`
	EndCaptures   map[string]tmCapture `json:"endCaptures,omitempty"`
	Include       string               `json:"include,omitempty"`
	Patterns      []tmRule             `json:"patterns,omitempty"`
}

type tmCapture struct {
	Name     string   `json:"name,omitempty"`
	Patterns []tmRule `json:"patterns,omitempty"`
}

type tmGrammar struct {
	ScopeName  string            `json:"scopeName"`
	Name       string            `json:"name"`
	Patterns   []tmRule          `json:"patterns"`
	Repository map[string]tmRule `json:"repository,omitempty"`
}

// regexes returns every regular expression in the grammar.
func (g *tmGrammar) regexes() []string {
	var out []string
	var walk func(rules []tmRule)
	var walkCaptures func(captures map[string]tmCapture)
	walk = func(rules []tmRule) {
		for _, r := range rules {
			for _, re := range []string{r.Match, r.Begin, r.End} {
				if re != "" {
					out = append(out, re)
				}
			}
			walkCaptures(r.Captures)
			walkCaptures(r.BeginCaptures)
			walkCaptures(r.EndCaptures)
			walk(r.Patterns)
		}
	}
	walkCaptures = func(captures map[string]tmCapture) {
		for _, c := range captures {
			walk(c.Patterns)
		}
	}
	walk(g.Patterns)
	for _, name := range slices.Sorted(maps.Keys(g.Repository)) {
		walk([]tmRule{g.Repository[name]})
	}
	return out
}

// microRules is a list of micro rules split into its kinds, in order, with
// the file types it includes.
type microRules struct {
	patterns []microPattern
	regions  []microRegion
	includes []string
}

type microPattern struct {
	group, re string
}

type microRegion struct {
	group, limitGroup string
	start, end, skip  string
	rules             microRules
}

func parseMicroRules(list []any) (microRules, error) {
	var r microRules
	for _, item := range list {
		m, ok := item.(map[string]any)
		if !ok {
			return r, fmt.Errorf("bad rule %v", item)
		}
		for key, val := range m {
			switch v := val.(type) {
			case string:
				if key == "include" {
					r.includes = append(r.includes, v)
				} else {
					r.patterns = append(r.patterns, microPattern{group: key, re: v})
				}
			case map[string]any:
				str := func(k string) string { s, _ := v[k].(string); return s }
				region := microRegion{group: key, limitGroup: str("limit-group"),
					start: str("start"), end: str("end"), skip: str("skip")}
				if region.start == "" || region.end == "" {
					return r, fmt.Errorf("region %s needs a start and an end", key)
				}
				if region.limitGroup == "" {
					region.limitGroup = key
				}
				inner, _ := v["rules"].([]any)
				rules, err := parseMicroRules(inner)
				if err != nil {
					return r, err
				}
				region.rules = rules
				r.regions = append(r.regions, region)
			default:
				return r, fmt.Errorf("bad rule %s: %T", key, val)
			}
		}
	}
	return r, nil
}

// converter converts micro syntax files into TextMate grammars, naming each
// group's text by the scope microgroups gives it. It follows micro's way of
// choosing between rules, which differs from TextMate's:
//
//   - micro finds the first region start, and applies the patterns only to
//     the text before it; inside a region, only to the text before its end
//     or a nested region. So each run of text between region boundaries is
//     matched as one token, and its captured text tokenized again with the
//     patterns. A capture is tokenized in a string that ends where it ends,
//     so a pattern cannot reach past the boundary, as in micro.
//   - micro's skip hides text while looking for the start and end of the
//     regions it belongs to, but not from patterns or other regions, so the
//     run steps over a skip match whole unless another delimiter starts
//     within it.
//   - micro applies every pattern to the run and lets a later one overwrite
//     an earlier. So each pattern's match is tokenized again with the
//     patterns after it, and a pattern gives way to a later one whose match
//     starts within its own and runs at least as far. TextMate takes the
//     first match leftmost, so a later pattern that starts before an earlier
//     one's match and ends inside it still hides the rest of that match,
//     which micro would show.
//   - micro matches "^" at the start of the text after a region's start or
//     end delimiter, not only at the start of the line. TextMate does not.
//   - inside a region with a limit-group, micro applies only the patterns of
//     that group.
//   - micro adds an included file's patterns and regions after a list's own,
//     so includes are copied in the same way.
type converter struct {
	files      map[string]microRules // top-level rules by file type
	repository map[string]tmRule
	contexts   int
	fileType   string
	unscoped   []string // groups of fileType that have no scope
}

// withIncludes returns rules with the patterns and regions of the files they
// include added after their own, as micro resolves them.
func (c *converter) withIncludes(rules microRules, depth int) microRules {
	if depth > 4 {
		return rules
	}
	out := microRules{patterns: slices.Clone(rules.patterns), regions: slices.Clone(rules.regions)}
	for _, ft := range rules.includes {
		inc, ok := c.files[ft]
		if !ok {
			continue
		}
		out.patterns = append(out.patterns, inc.patterns...)
		out.regions = append(out.regions, inc.regions...)
	}
	for i := range out.regions {
		out.regions[i].rules = c.withIncludes(out.regions[i].rules, depth+1)
	}
	return out
}

// convert returns the grammar for the syntax file of fileType, and the
// groups it uses that have no scope, sorted.
func (c *converter) convert(fileType string) (*tmGrammar, []string) {
	c.repository = map[string]tmRule{}
	c.contexts = 0
	c.fileType = fileType
	c.unscoped = nil
	patterns := c.context(c.withIncludes(c.files[fileType], 0), "", "", "", "")
	slices.Sort(c.unscoped)
	g := &tmGrammar{ScopeName: grammarScope(fileType), Name: fileType, Patterns: patterns, Repository: c.repository}
	return g, slices.Compact(c.unscoped)
}

func (c *converter) scope(group string) string {
	scope, ok := microgroups.Scope(c.fileType, group)
	if !ok {
		c.unscoped = append(c.unscoped, group)
	}
	return scope
}

// context converts a list of rules: its regions, then a rule for each run
// of text between them. Only patterns of limitGroup are kept, unless it is
// group. end and skip are those of the region the rules are in, if any.
func (c *converter) context(rules microRules, group, limitGroup, end, skip string) []tmRule {
	type stop struct{ re, skip string }
	var stops []stop
	if end != "" {
		stops = append(stops, stop{end, skip})
	}
	var patterns []tmRule
	for _, region := range rules.regions {
		stops = append(stops, stop{region.start, region.skip})
		patterns = append(patterns, c.region(region))
	}
	var kept []microPattern
	for _, p := range rules.patterns {
		if group == limitGroup || p.group == limitGroup {
			kept = append(kept, p)
		}
	}
	var skips, alts []string
	for _, s := range stops {
		alts = append(alts, "(?:"+fromRE2(s.re)+")")
		if s.skip != "" && !slices.Contains(skips, s.skip) {
			skips = append(skips, s.skip)
		}
	}
	// TextMate adds a newline to each line, which micro's patterns must not
	// see, as micro matches them against the line alone. It is excluded by
	// a lookahead, not by [^\n]: when a single negated character follows
	// another alternative, regexp2 excludes that alternative's characters
	// from where a match can start, so it would miss a match that starts
	// with a skip.
	step := `(?!\n)[\s\S]`
	if len(alts) > 0 {
		step = "(?!" + strings.Join(alts, "|") + `|\n)[\s\S]`
	}
	for k, sk := range skips {
		var unhidden []string
		for _, s := range stops {
			if s.skip != sk {
				unhidden = append(unhidden, "(?:"+fromRE2(s.re)+")")
			}
		}
		step = skipOver(sk, unhidden, k) + "|" + step
	}
	run := tmRule{Match: "(?:" + step + ")+"}
	if len(kept) > 0 {
		run.Captures = map[string]tmCapture{"0": {Patterns: []tmRule{{Include: "#" + c.chain(kept)}}}}
	}
	return append(patterns, run)
}

// endOfText matches only at the end of the text. vscode-textmate rewrites
// "\z" so that it does not match at the end of text ending in a newline.
const endOfText = `(?![\s\S])`

// skipOver returns a pattern that steps over a match of skip, as micro
// hides it while looking for the delimiters it belongs to, unless one of
// the other delimiters, which see through it, starts within it.
func skipOver(skip string, others []string, k int) string {
	re := "(?:" + fromRE2(skip) + ")"
	if len(others) == 0 {
		return re
	}
	return fmt.Sprintf(`(?=(?<k%d>%s))(?=\k<k%d>(?<rk%d>[\s\S]*))(?:(?!%s)(?=[\s\S]+\k<rk%d>%s)[\s\S])+(?=\k<rk%d>%s)`,
		k, re, k, k, strings.Join(others, "|"), k, endOfText, k, endOfText)
}

// chain adds to the repository a rule for each pattern, whose match is
// tokenized again with the patterns after it, and returns the name of the
// entry that includes them all in order.
func (c *converter) chain(patterns []microPattern) string {
	c.contexts++
	name := func(kind string, i int) string { return fmt.Sprintf("c%d_%s%d", c.contexts, kind, i) }
	for i, pattern := range slices.Backward(patterns) {
		p := tmRule{Match: yieldToLater(patterns, i)}
		capture := tmCapture{Name: c.scope(pattern.group)}
		rest := []tmRule{{Include: "#" + name("p", i)}}
		if i+1 < len(patterns) {
			capture.Patterns = []tmRule{{Include: "#" + name("r", i+1)}}
			rest = append(rest, tmRule{Include: "#" + name("r", i+1)})
		}
		p.Captures = map[string]tmCapture{"0": capture}
		c.repository[name("p", i)] = p
		c.repository[name("r", i)] = tmRule{Patterns: rest}
	}
	return name("r", 0)
}

// yieldToLater returns pattern i, made to fail where a later pattern
// matches at the same place and at least as far, and to stop where a match
// of a later pattern starts within its match and runs past its end, as
// micro would colour those characters with the later pattern. Lengths are
// compared through what each match leaves of the string, as TextMate has no
// other way to compare two matches: after a match comes its rest, and a
// match ends later than another if its rest is shorter, that is, if the
// other's rest ends with it.
func yieldToLater(patterns []microPattern, i int) string {
	re := fromRE2(patterns[i].re)
	if i+1 == len(patterns) {
		return re
	}
	var later, same []string
	for j := i + 1; j < len(patterns); j++ {
		other := fromRE2(patterns[j].re)
		same = append(same, fmt.Sprintf(`(?=(?<s%d>%s))(?=\k<s%d>(?<t%d>[\s\S]*))\k<a>[\s\S]*\k<t%d>%s`,
			j, other, j, j, j, endOfText))
		later = append(later, fmt.Sprintf(`(?=(?<b%d>%s))(?=\k<b%d>(?<r%d>[\s\S]*))`, j, other, j, j)+
			fmt.Sprintf(`(?=(?<m%d>[\s\S]+)\k<ra>%s)\k<m%d>[\s\S]+\k<r%d>%s`, j, endOfText, j, j, endOfText))
	}
	return `(?=(?<a>` + re + `))(?!` + strings.Join(same, "|") + `)(?=\k<a>(?<ra>[\s\S]*))` +
		`(?:(?!` + strings.Join(later, "|") + `)(?=[\s\S]+\k<ra>` + endOfText + `)[\s\S])+`
}

func (c *converter) region(r microRegion) tmRule {
	delimiter := map[string]tmCapture{"0": {Name: c.scope(r.limitGroup)}}
	return tmRule{
		Begin:         fromRE2(r.start),
		End:           fromRE2(r.end),
		BeginCaptures: delimiter,
		EndCaptures:   delimiter,
		ContentName:   c.scope(r.group),
		Patterns:      c.context(r.rules, r.group, r.limitGroup, r.end, r.skip),
	}
}

// fromRE2 rewrites a micro pattern, written for Go's RE2, where Oniguruma
// reads it differently: in a character class, RE2 takes "[" literally, and
// "]" too when it comes first, where Oniguruma opens a nested class or ends
// the class. POSIX classes such as "[:alpha:]" are left alone.
func fromRE2(re string) string {
	var b strings.Builder
	inClass, classStart := false, false
	for i := 0; i < len(re); i++ {
		c := re[i]
		switch {
		case c == '\\' && i+1 < len(re):
			b.WriteByte(c)
			i++
			b.WriteByte(re[i])
			classStart = false
			continue
		case !inClass && c == '[':
			inClass, classStart = true, true
			b.WriteByte(c)
			if i+1 < len(re) && re[i+1] == '^' {
				b.WriteByte('^')
				i++
			}
			continue
		case inClass && c == '[' && strings.HasPrefix(re[i:], "[:"):
			end := strings.Index(re[i+2:], ":]")
			if end >= 0 {
				b.WriteString(re[i : i+2+end+2])
				i += 2 + end + 1
				classStart = false
				continue
			}
			b.WriteString(`\[`)
		case inClass && c == '[':
			b.WriteString(`\[`)
		case inClass && c == ']' && classStart:
			b.WriteString(`\]`)
		case inClass && c == ']':
			inClass = false
			b.WriteByte(c)
		default:
			b.WriteByte(c)
		}
		classStart = false
	}
	return b.String()
}
