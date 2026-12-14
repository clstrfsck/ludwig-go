// Package textmate tokenizes text with TextMate grammars, the format VS Code
// and many other editors use for syntax highlighting.
//
// A [Registry] loads grammars by scope name. [Grammar.TokenizeLine]
// tokenizes one line, given the [State] at the end of the line before, and
// returns the state at its end, so an editor can store a state per line and
// retokenize from an edited line until the states agree again.
package textmate

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

type rawCaptures map[string]*rawRule

// UnmarshalJSON skips entries that are not rules, which some grammars have
// and vscode-textmate ignores.
func (c *rawCaptures) UnmarshalJSON(b []byte) error {
	var entries map[string]json.RawMessage
	if err := json.Unmarshal(b, &entries); err != nil {
		var list []*rawRule
		if json.Unmarshal(b, &list) == nil {
			*c = rawCaptures{}
			for i, r := range list {
				(*c)[strconv.Itoa(i)] = r
			}
			return nil
		}
		return err
	}
	*c = rawCaptures{}
	for k, v := range entries {
		r := &rawRule{}
		if json.Unmarshal(v, r) == nil {
			(*c)[k] = r
		}
	}
	return nil
}

type flag bool

func (f *flag) UnmarshalJSON(b []byte) error {
	s := string(b)
	*f = flag(s == "true" || s == "1")
	return nil
}

type rawRule struct {
	Include             string              `json:"include"`
	Name                string              `json:"name"`
	ContentName         string              `json:"contentName"`
	Match               string              `json:"match"`
	Begin               string              `json:"begin"`
	End                 string              `json:"end"`
	While               string              `json:"while"`
	Captures            rawCaptures         `json:"captures"`
	BeginCaptures       rawCaptures         `json:"beginCaptures"`
	EndCaptures         rawCaptures         `json:"endCaptures"`
	WhileCaptures       rawCaptures         `json:"whileCaptures"`
	Patterns            []*rawRule          `json:"patterns"`
	Repository          map[string]*rawRule `json:"repository"`
	ApplyEndPatternLast flag                `json:"applyEndPatternLast"`
	Disabled            flag                `json:"disabled"`

	compiled *rule
}

type rawGrammar struct {
	rawRule
	ScopeName string `json:"scopeName"`
}

// Loader returns the JSON of the grammar for a scope name, such as
// "source.go", or nil if there is none.
type Loader func(scopeName string) ([]byte, error)

// Registry loads grammars and resolves the includes between them.
type Registry struct {
	load     Loader
	grammars map[string]*Grammar
	nextID   int
}

// NewRegistry returns a registry that loads grammars with load.
func NewRegistry(load Loader) *Registry {
	return &Registry{load: load, grammars: map[string]*Grammar{}}
}

// Grammar is a loaded grammar.
type Grammar struct {
	registry  *Registry
	raw       *rawGrammar
	scopeName string
	root      *rule

	candidateCache map[*rule][]*rule
}

// Grammar returns the grammar for scopeName, loading it if needed, or nil
// if the loader has none.
func (r *Registry) Grammar(scopeName string) (*Grammar, error) {
	if g, ok := r.grammars[scopeName]; ok {
		return g, nil
	}
	r.grammars[scopeName] = nil
	data, err := r.load(scopeName)
	if err != nil || data == nil {
		return nil, err
	}
	raw := &rawGrammar{}
	if err := json.Unmarshal(data, raw); err != nil {
		return nil, fmt.Errorf("grammar %s: %w", scopeName, err)
	}
	g := &Grammar{registry: r, raw: raw, scopeName: raw.ScopeName}
	r.grammars[scopeName] = g
	root := &rawRule{Patterns: raw.Patterns, Repository: raw.Repository}
	g.root = g.compile(root, []map[string]*rawRule{raw.Repository})
	g.root.name = raw.ScopeName
	return g, nil
}

// ScopeName is the grammar's root scope, such as "source.go".
func (g *Grammar) ScopeName() string { return g.scopeName }

type ruleKind int

const (
	kindInclude ruleKind = iota
	kindMatch
	kindBeginEnd
	kindBeginWhile
)

type rule struct {
	id                  int
	kind                ruleKind
	name                string
	contentName         string
	match               *regex
	end                 string
	endHasBackrefs      bool
	endRegex            *regex
	while               string
	captures            []*rule
	endCaptures         []*rule
	whileCaptures       []*rule
	patterns            []*rule
	applyEndPatternLast bool

	// An include is resolved on first use, as it can refer to a rule that
	// is still being compiled, or to another grammar.
	grammar  *Grammar
	ref      string
	repos    []map[string]*rawRule
	resolved bool
	target   *rule
}

// includeTarget returns the rule an include refers to, or nil. $base is the
// grammar being tokenized, base, which a rule cannot know when compiled.
func (r *rule) includeTarget(base *Grammar) *rule {
	if r.ref == "$base" {
		return base.root
	}
	if !r.resolved {
		r.resolved = true
		r.target = r.grammar.include(r.ref, r.repos)
	}
	return r.target
}

// compile turns a raw rule into a rule, resolving its includes within the
// repositories in scope.
func (g *Grammar) compile(raw *rawRule, repos []map[string]*rawRule) *rule {
	if raw == nil {
		return nil
	}
	if raw.compiled != nil {
		return raw.compiled
	}
	g.registry.nextID++
	r := &rule{id: g.registry.nextID, name: raw.Name, contentName: raw.ContentName, grammar: g}
	raw.compiled = r
	if raw.Repository != nil {
		repos = append(append([]map[string]*rawRule(nil), repos...), raw.Repository)
	}

	switch {
	case raw.Include != "":
		r.kind = kindInclude
		r.ref = raw.Include
		r.repos = repos
		return r
	case raw.Match != "":
		r.kind = kindMatch
		r.match = newRegex(raw.Match)
		r.captures = g.compileCaptures(raw.Captures, repos)
		return r
	case raw.Begin != "":
		r.match = newRegex(raw.Begin)
		r.captures = g.compileCaptures(raw.BeginCaptures, repos)
		if r.captures == nil {
			r.captures = g.compileCaptures(raw.Captures, repos)
		}
		if raw.While != "" {
			r.kind = kindBeginWhile
			r.while = raw.While
			r.whileCaptures = g.compileCaptures(raw.WhileCaptures, repos)
			if r.whileCaptures == nil {
				r.whileCaptures = g.compileCaptures(raw.Captures, repos)
			}
		} else {
			r.kind = kindBeginEnd
			r.end = raw.End
			r.endHasBackrefs = hasBackref(raw.End)
			if !r.endHasBackrefs {
				r.endRegex = newRegex(raw.End)
			}
			r.endCaptures = g.compileCaptures(raw.EndCaptures, repos)
			if r.endCaptures == nil {
				r.endCaptures = g.compileCaptures(raw.Captures, repos)
			}
			r.applyEndPatternLast = bool(raw.ApplyEndPatternLast)
		}
	default:
		r.kind = kindInclude
	}
	for _, p := range raw.Patterns {
		if p.Disabled {
			continue
		}
		if c := g.compile(p, repos); c != nil {
			r.patterns = append(r.patterns, c)
		}
	}
	return r
}

func (g *Grammar) compileCaptures(raw rawCaptures, repos []map[string]*rawRule) []*rule {
	if len(raw) == 0 {
		return nil
	}
	var out []*rule
	for k, v := range raw {
		i, err := strconv.Atoi(k)
		if err != nil || i < 0 {
			continue
		}
		for len(out) <= i {
			out = append(out, nil)
		}
		out[i] = g.compile(v, repos)
	}
	return out
}

// include resolves an include: "#name" in the repositories in scope,
// "$self" or "$base", or "scope" or "scope#name" in another grammar.
func (g *Grammar) include(ref string, repos []map[string]*rawRule) *rule {
	switch {
	case ref == "$self":
		return g.root
	case strings.HasPrefix(ref, "#"):
		name := ref[1:]
		for i := len(repos) - 1; i >= 0; i-- {
			if raw, ok := repos[i][name]; ok {
				return g.compile(raw, repos[:i+1])
			}
		}
		return nil
	}
	scope, name, _ := strings.Cut(ref, "#")
	other, err := g.registry.Grammar(scope)
	if err != nil || other == nil {
		return nil
	}
	if name == "" {
		return other.root
	}
	raw, ok := other.raw.Repository[name]
	if !ok {
		return nil
	}
	return other.compile(raw, []map[string]*rawRule{other.raw.Repository})
}

func hasBackref(src string) bool {
	for i := 0; i+1 < len(src); i++ {
		if src[i] == '\\' {
			if src[i+1] >= '0' && src[i+1] <= '9' {
				return true
			}
			i++
		}
	}
	return false
}
