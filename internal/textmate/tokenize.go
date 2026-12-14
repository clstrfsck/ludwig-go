package textmate

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/dlclark/regexp2"
)

// Token is a run of characters of a line, [Start, End) in runes, and the
// scopes that apply to it, outermost first.
type Token struct {
	Start, End int
	Scopes     []string
}

// State is the stack of rules open at the end of a line. States are never
// changed once made, so an editor can keep one for each line.
type State struct {
	parent        *State
	rule          *rule
	depth         int
	endRegex      *regex
	nameScopes    []string
	contentScopes []string
	capturedEOL   bool

	// Where on the line the rule was entered, and the \G anchor to return
	// to when it ends; valid only on the line the rule was entered.
	line      uint64
	enterPos  int
	anchorPos int
}

// Equal reports whether two states would tokenize the following lines the
// same way.
func (s *State) Equal(o *State) bool {
	for s != o {
		if s == nil || o == nil || s.depth != o.depth || s.rule != o.rule ||
			s.endRegex != o.endRegex && (s.endRegex == nil || o.endRegex == nil || s.endRegex.src != o.endRegex.src) ||
			!slices.Equal(s.contentScopes, o.contentScopes) {
			return false
		}
		s, o = s.parent, o.parent
	}
	return true
}

var lineCounter atomic.Uint64

type tokenizer struct {
	base   *Grammar
	line   uint64
	tokens []Token
	last   int
	cache  map[cacheKey]*regexp2.Match
}

// cacheKey identifies a search: a capture is retokenized on a shortened
// line, where a pattern can match differently.
type cacheKey struct {
	re     *regexp2.Regexp
	length int
}

func (s *State) enter(t *tokenizer) int {
	if s.line == t.line {
		return s.enterPos
	}
	return -1
}

func (s *State) anchor(t *tokenizer) int {
	if s.line == t.line {
		return s.anchorPos
	}
	return -1
}

// TokenizeLine tokenizes line, given the state at the end of the line
// before, or nil for the first line, and returns its tokens and the state
// at its end.
func (g *Grammar) TokenizeLine(line []rune, prev *State) ([]Token, *State) {
	isFirstLine := prev == nil
	if prev == nil {
		scopes := []string{g.scopeName}
		prev = &State{rule: g.root, nameScopes: scopes, contentScopes: scopes}
	}
	t := &tokenizer{base: g, line: lineCounter.Add(1), cache: map[cacheKey]*regexp2.Match{}}
	text := append(slices.Clip(line), '\n')
	state := t.tokenize(text, isFirstLine, 0, prev, true)

	tokens := t.tokens[:0]
	for _, tok := range t.tokens {
		tok.End = min(tok.End, len(line))
		if tok.End > tok.Start {
			tokens = append(tokens, tok)
		}
	}
	return tokens, state
}

func (t *tokenizer) produce(end int, scopes []string) {
	if end > t.last {
		t.tokens = append(t.tokens, Token{Start: t.last, End: end, Scopes: scopes})
		t.last = end
	}
}

type found struct {
	rule  *rule
	isEnd bool
	m     *regexp2.Match
}

func (t *tokenizer) tokenize(line []rune, isFirstLine bool, pos int, stack *State, checkWhile bool) *State {
	anchor := -1
	if stack.capturedEOL {
		anchor = 0
	}
	if checkWhile {
		stack, pos, anchor, isFirstLine = t.checkWhile(line, isFirstLine, pos, stack, anchor)
	}
	for {
		f := t.matchRule(line, isFirstLine, pos, stack, anchor)
		if f == nil {
			t.produce(len(line), stack.contentScopes)
			return stack
		}
		start, end := f.m.Index, f.m.Index+f.m.Length
		advanced := end > pos

		if f.isEnd {
			popped := stack
			t.produce(start, popped.contentScopes)
			t.captures(line, isFirstLine, popped.nameScopes, popped.rule.endCaptures, f.m)
			t.produce(end, popped.nameScopes)
			stack = popped.parent
			anchor = popped.anchor(t)
			if !advanced && popped.enter(t) == pos {
				// The rule was entered and left without advancing.
				stack = popped
				t.produce(len(line), stack.contentScopes)
				return stack
			}
		} else {
			r := f.rule
			t.produce(start, stack.contentScopes)
			nameScopes := pushScopes(stack.contentScopes, substitute(r.name, line, f.m))
			switch r.kind {
			case kindMatch:
				t.captures(line, isFirstLine, nameScopes, r.captures, f.m)
				t.produce(end, nameScopes)
				if !advanced {
					// Neither advancing nor pushing: give up on the line.
					if stack.parent != nil {
						stack = stack.parent
					}
					t.produce(len(line), stack.contentScopes)
					return stack
				}
			case kindBeginEnd, kindBeginWhile:
				before := stack
				frame := &State{
					parent: stack, rule: r, depth: stack.depth + 1,
					nameScopes: nameScopes, contentScopes: nameScopes,
					capturedEOL: end == len(line),
					line:        t.line, enterPos: pos, anchorPos: anchor,
				}
				t.captures(line, isFirstLine, nameScopes, r.captures, f.m)
				t.produce(end, nameScopes)
				anchor = end
				frame.contentScopes = pushScopes(nameScopes, substitute(r.contentName, line, f.m))
				if r.kind == kindBeginEnd {
					frame.endRegex = r.endRegex
					if r.endHasBackrefs {
						frame.endRegex = newRegex(resolveBackrefs(r.end, line, f.m))
					}
				} else {
					frame.endRegex = newRegex(resolveBackrefs(r.while, line, f.m))
				}
				stack = frame
				if !advanced && before.hasSameRule(stack, t) {
					stack = stack.parent
					t.produce(len(line), stack.contentScopes)
					return stack
				}
			}
		}
		if end > pos {
			pos = end
			isFirstLine = false
		}
	}
}

func (s *State) hasSameRule(o *State, t *tokenizer) bool {
	for el := s; el != nil && el.enter(t) == o.enter(t); el = el.parent {
		if el.rule == o.rule {
			return true
		}
	}
	return false
}

// checkWhile checks the while conditions of the begin/while rules open at
// the start of a line, outermost first, and pops the first that fails.
func (t *tokenizer) checkWhile(line []rune, isFirstLine bool, pos int, stack *State, anchor int) (*State, int, int, bool) {
	var whiles []*State
	for s := stack; s != nil; s = s.parent {
		if s.rule.kind == kindBeginWhile {
			whiles = append(whiles, s)
		}
	}
	for i := len(whiles) - 1; i >= 0; i-- {
		w := whiles[i]
		re, err := w.endRegex.get(pos == anchor, isFirstLine)
		var m *regexp2.Match
		if err == nil && re != nil {
			m, _ = re.FindRunesMatchStartingAt(line, pos)
		}
		if m == nil {
			return w.parent, pos, anchor, isFirstLine
		}
		t.produce(m.Index, w.contentScopes)
		t.captures(line, isFirstLine, w.contentScopes, w.rule.whileCaptures, m)
		t.produce(m.Index+m.Length, w.contentScopes)
		anchor = m.Index + m.Length
		if anchor > pos {
			pos = anchor
			isFirstLine = false
		}
	}
	return stack, pos, anchor, isFirstLine
}

// matchRule finds the leftmost match, from pos, of the patterns of the rule
// on top of the stack and its end pattern.
func (t *tokenizer) matchRule(line []rune, isFirstLine bool, pos int, stack *State, anchor int) *found {
	top := stack.rule
	patterns := t.base.candidates(top)
	var best *found
	try := func(r *rule, isEnd bool, rx *regex) {
		if rx == nil {
			return
		}
		re, err := rx.get(pos == anchor, isFirstLine)
		if err != nil || re == nil {
			return
		}
		m := t.find(re, rx.hasG, line, pos)
		if m != nil && (best == nil || m.Index < best.m.Index) {
			best = &found{rule: r, isEnd: isEnd, m: m}
		}
	}
	hasEnd := top.kind == kindBeginEnd
	if hasEnd && !top.applyEndPatternLast {
		try(top, true, stack.endRegex)
	}
	for _, p := range patterns {
		try(p, false, p.match)
	}
	if hasEnd && top.applyEndPatternLast {
		try(top, true, stack.endRegex)
	}
	return best
}

// find searches line from pos. A pattern without \G finds the same leftmost
// match from any position up to that match, so the result of an earlier
// search on the same line is reused.
func (t *tokenizer) find(re *regexp2.Regexp, hasG bool, line []rune, pos int) *regexp2.Match {
	key := cacheKey{re, len(line)}
	if !hasG {
		if m, ok := t.cache[key]; ok && (m == nil || m.Index >= pos) {
			return m
		}
	}
	m, err := re.FindRunesMatchStartingAt(line, pos)
	if err != nil {
		m = nil
	}
	if !hasG {
		t.cache[key] = m
	}
	return m
}

// candidates returns the match, begin/end and begin/while rules reachable
// from r's patterns through includes, in order.
func (g *Grammar) candidates(r *rule) []*rule {
	if g.candidateCache == nil {
		g.candidateCache = map[*rule][]*rule{}
	}
	if c, ok := g.candidateCache[r]; ok {
		return c
	}
	var out []*rule
	seen := map[*rule]bool{}
	var collect func(*rule)
	collect = func(r *rule) {
		if seen[r] {
			return
		}
		seen[r] = true
		for _, p := range r.patterns {
			if p.kind == kindInclude {
				target := p
				if p.ref != "" {
					target = p.includeTarget(g)
				}
				if target == nil {
					continue
				}
				if target.kind == kindInclude {
					collect(target)
				} else {
					out = append(out, target)
				}
				continue
			}
			out = append(out, p)
		}
	}
	collect(r)
	g.candidateCache[r] = out
	return out
}

// captures produces the tokens for the captured groups of a match, nesting
// the scopes of groups inside one another.
func (t *tokenizer) captures(line []rune, isFirstLine bool, base []string, rules []*rule, m *regexp2.Match) {
	if len(rules) == 0 {
		return
	}
	type open struct {
		scopes []string
		end    int
	}
	var stack []open
	groups := m.Groups()
	matchEnd := m.Index + m.Length
	current := func() []string {
		if len(stack) == 0 {
			return base
		}
		return stack[len(stack)-1].scopes
	}
	for i, r := range rules {
		if r == nil || i >= len(groups) || len(groups[i].Captures) == 0 || groups[i].Length == 0 {
			continue
		}
		start, end := groups[i].Index, groups[i].Index+groups[i].Length
		if start > matchEnd {
			break
		}
		for len(stack) > 0 && stack[len(stack)-1].end <= start {
			top := stack[len(stack)-1]
			t.produce(top.end, top.scopes)
			stack = stack[:len(stack)-1]
		}
		t.produce(start, current())
		if len(r.patterns) > 0 || r.ref != "" {
			// As in vscode-textmate, a retokenized capture builds on the
			// rule's scopes, not on those of captures enclosing it.
			scopes := pushScopes(base, substitute(r.name, line, m))
			frame := &State{
				rule: r, nameScopes: scopes,
				contentScopes: pushScopes(scopes, substitute(r.contentName, line, m)),
				line:          t.line, enterPos: start, anchorPos: -1,
			}
			if r.ref != "" {
				frame.rule = &rule{kind: kindInclude, patterns: []*rule{r}}
			}
			t.tokenize(line[:end], isFirstLine && start == 0, start, frame, false)
			continue
		}
		if r.name != "" {
			stack = append(stack, open{scopes: pushScopes(current(), substitute(r.name, line, m)), end: end})
		}
	}
	for len(stack) > 0 {
		top := stack[len(stack)-1]
		t.produce(top.end, top.scopes)
		stack = stack[:len(stack)-1]
	}
}

func pushScopes(scopes []string, name string) []string {
	if name == "" {
		return scopes
	}
	return append(slices.Clip(scopes), strings.Fields(name)...)
}

var captureRef = regexp.MustCompile(`\$(\d+)|\$\{(\d+):/(downcase|upcase)\}`)

// substitute fills in a scope name's references to captured groups, such
// as "entity.name.$1" or "${1:/downcase}".
func substitute(name string, line []rune, m *regexp2.Match) string {
	if !strings.Contains(name, "$") {
		return name
	}
	groups := m.Groups()
	return captureRef.ReplaceAllStringFunc(name, func(ref string) string {
		sub := captureRef.FindStringSubmatch(ref)
		n, _ := strconv.Atoi(sub[1] + sub[2])
		if n >= len(groups) || len(groups[n].Captures) == 0 {
			return ""
		}
		text := strings.TrimLeft(string(line[groups[n].Index:groups[n].Index+groups[n].Length]), ".")
		switch sub[3] {
		case "downcase":
			text = strings.ToLower(text)
		case "upcase":
			text = strings.ToUpper(text)
		}
		return text
	})
}

// resolveBackrefs fills in an end or while pattern's references to the
// groups captured by its begin pattern, escaped so they match literally.
func resolveBackrefs(src string, line []rune, m *regexp2.Match) string {
	groups := m.Groups()
	var b strings.Builder
	for i := 0; i < len(src); i++ {
		if src[i] == '\\' && i+1 < len(src) {
			if c := src[i+1]; c >= '0' && c <= '9' {
				n := int(c - '0')
				if n < len(groups) && len(groups[n].Captures) > 0 {
					b.WriteString(regexp2.Escape(string(line[groups[n].Index : groups[n].Index+groups[n].Length])))
				}
				i++
				continue
			}
			b.WriteString(src[i : i+2])
			i++
			continue
		}
		b.WriteByte(src[i])
	}
	return b.String()
}
