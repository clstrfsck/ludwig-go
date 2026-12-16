package main

import (
	"fmt"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"ludwig-go/internal/highlight"
)

// microScope is the scope name of the grammar converted from the micro
// syntax file for fileType.
func microScope(fileType string) string {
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

// microRules is a list of micro rules split into its kinds, in order, with
// the files it includes.
type microRules struct {
	patterns [][2]string // group, regex
	regions  []microRegion
	includes []string
}

type microRegion struct {
	group, limitGroup string
	start, end, skip  string
	rules             microRules
}

// converter converts micro syntax files into TextMate grammars whose scopes
// are micro's group names, so that their tokens can be compared with micro's
// highlighting character by character. It follows micro's way of choosing
// between rules, which differs from TextMate's:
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
					r.patterns = append(r.patterns, [2]string{key, v})
				}
			case map[string]any:
				str := func(k string) string { s, _ := v[k].(string); return s }
				region := microRegion{group: key, limitGroup: str("limit-group"),
					start: str("start"), end: str("end"), skip: str("skip")}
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

// withIncludes returns rules with the patterns and regions of the files they
// include added after their own, as micro resolves them.
func (c *converter) withIncludes(rules microRules, depth int) microRules {
	if depth > 4 {
		return rules
	}
	out := microRules{patterns: append([][2]string{}, rules.patterns...), regions: append([]microRegion{}, rules.regions...)}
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
	var kept [][2]string
	for _, p := range rules.patterns {
		if group == limitGroup || p[0] == limitGroup {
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
	step := `[\s\S]`
	if len(alts) > 0 {
		step = "(?!" + strings.Join(alts, "|") + `)[\s\S]`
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

// skipOver returns a pattern that steps over a match of skip, as micro
// hides it while looking for the delimiters it belongs to, unless one of
// the other delimiters, which see through it, starts within it.
func skipOver(skip string, others []string, k int) string {
	re := "(?:" + fromRE2(skip) + ")"
	if len(others) == 0 {
		return re
	}
	const end = `(?![\s\S])`
	return fmt.Sprintf(`(?=(?<k%d>%s))(?=\k<k%d>(?<rk%d>[\s\S]*))(?:(?!%s)(?=[\s\S]+\k<rk%d>%s)[\s\S])+(?=\k<rk%d>%s)`,
		k, re, k, k, strings.Join(others, "|"), k, end, k, end)
}

// chain adds to the repository a rule for each pattern, whose match is
// tokenized again with the patterns after it, and returns the name of the
// entry that includes them all in order.
func (c *converter) chain(patterns [][2]string) string {
	c.contexts++
	name := func(kind string, i int) string { return fmt.Sprintf("c%d_%s%d", c.contexts, kind, i) }
	for i := len(patterns) - 1; i >= 0; i-- {
		p := tmRule{Match: c.yieldToLater(patterns, i)}
		capture := tmCapture{Name: patterns[i][0]}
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
// micro would colour those characters with the later pattern. Lengths are compared through what each match leaves of the
// string, as TextMate has no other way to compare two matches: after a
// match comes its rest, and a match ends later than another if its rest is
// shorter, that is, if the other's rest ends with it.
func (c *converter) yieldToLater(patterns [][2]string, i int) string {
	re := fromRE2(patterns[i][1])
	if i+1 == len(patterns) {
		return re
	}
	const end = `(?![\s\S])`
	var later, same []string
	for j := i + 1; j < len(patterns); j++ {
		same = append(same, fmt.Sprintf(`(?=(?<s%d>%s))(?=\k<s%d>(?<t%d>[\s\S]*))\k<a>[\s\S]*\k<t%d>%s`,
			j, fromRE2(patterns[j][1]), j, j, j, end))
		later = append(later, fmt.Sprintf(`(?=(?<b%d>%s))(?=\k<b%d>(?<r%d>[\s\S]*))`, j, fromRE2(patterns[j][1]), j, j)+
			fmt.Sprintf(`(?=(?<m%d>[\s\S]+)\k<ra>%s)\k<m%d>[\s\S]+\k<r%d>%s`, j, end, j, j, end))
	}
	return `(?=(?<a>` + re + `))(?!` + strings.Join(same, "|") + `)(?=\k<a>(?<ra>[\s\S]*))` +
		`(?:(?!` + strings.Join(later, "|") + `)(?=[\s\S]+\k<ra>` + end + `)[\s\S])+`
}

func (c *converter) region(r microRegion) tmRule {
	delimiter := map[string]tmCapture{"0": {Name: r.limitGroup}}
	return tmRule{
		Begin:         fromRE2(r.start),
		End:           fromRE2(r.end),
		BeginCaptures: delimiter,
		EndCaptures:   delimiter,
		ContentName:   r.group,
		Patterns:      c.context(r.rules, r.group, r.limitGroup, r.end, r.skip),
	}
}

// convertAllMicro converts every micro syntax file in files, keyed by file
// type, into a grammar.
func convertAllMicro(files map[string][]byte) (map[string]*tmGrammar, error) {
	c := &converter{files: map[string]microRules{}}
	for ft, data := range files {
		var src struct {
			Rules []any `yaml:"rules"`
		}
		if err := yaml.Unmarshal(data, &src); err != nil {
			return nil, fmt.Errorf("%s: %w", ft, err)
		}
		rules, err := parseMicroRules(src.Rules)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", ft, err)
		}
		c.files[ft] = rules
	}
	out := map[string]*tmGrammar{}
	for ft, rules := range c.files {
		c.repository = map[string]tmRule{}
		c.contexts = 0
		patterns := c.context(c.withIncludes(rules, 0), "", "", "", "")
		out[ft] = &tmGrammar{ScopeName: microScope(ft), Name: ft, Patterns: patterns, Repository: c.repository}
	}
	return out, nil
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

// microGroups returns the group micro gives each character of each line.
func microGroups(def *highlight.Def, src string) [][]string {
	h := highlight.NewHighlighter(def)
	lines := strings.Split(strings.TrimSuffix(src, "\n"), "\n")
	out := make([][]string, len(lines))
	for i, lm := range h.HighlightString(strings.Join(lines, "\n")) {
		if i >= len(lines) {
			break
		}
		n := len([]rune(lines[i]))
		groups := make([]string, n)
		current := ""
		for col := range n {
			if g, ok := lm[col]; ok {
				current = ""
				if g != 0 {
					current = g.String()
				}
			}
			groups[col] = current
		}
		out[i] = groups
	}
	return out
}
