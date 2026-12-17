package main

import (
	"fmt"
	"regexp/syntax"
	"unicode"

	"github.com/eugenioenko/textmate-go/oniguruma"
)

// checkRules returns a problem for each regular expression of rules that a
// converted grammar cannot use safely:
//
//   - a pattern, region start or skip that can match an empty string, at
//     which TextMate stops tokenizing the line. A region's end may, as with
//     "$".
//   - one that loops in a way that lets some text match in more than one
//     way, which makes a backtracking engine take time exponential in the
//     length of a line it fails to match.
//
// The loops are those Go's parser leaves, which has merged alternatives of
// single characters into one class, as regexp2 does before running them.
func checkRules(rules microRules) []string {
	var problems []string
	check := func(kind, group, re string, emptyAllowed bool) {
		if p := checkRegex(re, emptyAllowed); p != "" {
			problems = append(problems, fmt.Sprintf("%s %s %s: %q", kind, group, p, re))
		}
	}
	for _, p := range rules.patterns {
		check("pattern", p.group, p.re, false)
	}
	for _, r := range rules.regions {
		check("start of region", r.group, r.start, false)
		check("end of region", r.group, r.end, true)
		if r.skip != "" {
			check("skip of region", r.group, r.skip, false)
		}
		problems = append(problems, checkRules(r.rules)...)
	}
	return problems
}

func checkRegex(re string, emptyAllowed bool) string {
	parsed, err := syntax.Parse(re, syntax.Perl)
	if err != nil {
		return err.Error()
	}
	auto := newPositionAutomaton(parsed.Simplify())
	switch {
	case !emptyAllowed && auto.nullable:
		return "can match an empty string"
	case auto.ambiguousLoop():
		return "loops so that text can match it in more than one way"
	}
	return ""
}

// checkCompiles returns a problem for each regular expression of g that
// textmate-go cannot compile exactly.
func checkCompiles(g *tmGrammar) []string {
	var problems []string
	for _, re := range g.regexes() {
		oniguruma.NewScanner([]string{re}, oniguruma.WithDiagnosticHandler(func(d oniguruma.Diagnostic) {
			problems = append(problems, fmt.Sprintf("%s: %s: %.200s", d.Kind, d.Message, re))
		}))
	}
	return problems
}

// positionAutomaton is the Glushkov automaton of a regular expression: a
// state for each character or class it matches, and a transition from one
// to each that can follow it. A loop adds transitions of its own, even
// where another loop or a concatenation adds the same one, so that two
// transitions between the same states stand for two ways of matching.
// Assertions, such as "^" or "\b", are treated as matching anywhere.
type positionAutomaton struct {
	classes  [][]rune // ranges of characters, in pairs, by state
	follow   [][]transition
	nullable bool
	nodes    int
}

type transition struct {
	to, origin int
}

func newPositionAutomaton(re *syntax.Regexp) *positionAutomaton {
	a := &positionAutomaton{}
	_, _, a.nullable = a.add(re)
	return a
}

// add adds re's states and the transitions within it, and returns the
// states that can match its first and last characters, and whether it can
// match an empty string.
func (a *positionAutomaton) add(re *syntax.Regexp) (first, last []int, nullable bool) {
	switch re.Op {
	case syntax.OpLiteral:
		for _, r := range re.Rune {
			class := []rune{r, r}
			if re.Flags&syntax.FoldCase != 0 {
				class = foldClass(r)
			}
			state := a.state(class)
			if first == nil {
				first = []int{state}
			} else {
				a.link(last, []int{state}, a.node())
			}
			last = []int{state}
		}
		return first, last, len(re.Rune) == 0
	case syntax.OpCharClass:
		state := a.state(re.Rune)
		return []int{state}, []int{state}, false
	case syntax.OpAnyChar:
		state := a.state([]rune{0, unicode.MaxRune})
		return []int{state}, []int{state}, false
	case syntax.OpAnyCharNotNL:
		state := a.state([]rune{0, '\n' - 1, '\n' + 1, unicode.MaxRune})
		return []int{state}, []int{state}, false
	case syntax.OpCapture:
		return a.add(re.Sub[0])
	case syntax.OpStar, syntax.OpPlus, syntax.OpQuest:
		first, last, nullable = a.add(re.Sub[0])
		if re.Op != syntax.OpQuest {
			a.link(last, first, a.node())
		}
		return first, last, nullable || re.Op != syntax.OpPlus
	case syntax.OpAlternate:
		for _, sub := range re.Sub {
			f, l, n := a.add(sub)
			first, last = append(first, f...), append(last, l...)
			nullable = nullable || n
		}
		return first, last, nullable
	case syntax.OpConcat:
		origin := a.node()
		nullable = true
		for _, sub := range re.Sub {
			f, l, n := a.add(sub)
			a.link(last, f, origin)
			if nullable {
				first = append(first, f...)
			}
			if n {
				last = append(last, l...)
			} else {
				last = l
			}
			nullable = nullable && n
		}
		return first, last, nullable
	case syntax.OpNoMatch:
		return nil, nil, false
	}
	return nil, nil, true
}

func (a *positionAutomaton) state(class []rune) int {
	a.classes = append(a.classes, class)
	a.follow = append(a.follow, nil)
	return len(a.classes) - 1
}

func (a *positionAutomaton) node() int {
	a.nodes++
	return a.nodes
}

func (a *positionAutomaton) link(from, to []int, origin int) {
	for _, f := range from {
		for _, t := range to {
			a.follow[f] = append(a.follow[f], transition{t, origin})
		}
	}
}

// ambiguousLoop reports whether some text can take the automaton from a
// state back to itself along two different paths. Then text that repeats
// it n times can be matched in 2ⁿ ways. That is so if, in the automaton
// whose states are pairs of states, reading a character in both, some pair
// (q, q) is in a cycle with a step in which the two take different
// transitions.
func (a *positionAutomaton) ambiguousLoop() bool {
	type pair struct{ p, r int }
	type step struct {
		to      pair
		differs bool
	}
	steps := map[pair][]step{}
	var pending []pair
	for q := range a.classes {
		pending = append(pending, pair{q, q})
		steps[pair{q, q}] = nil
	}
	for len(pending) > 0 {
		from := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		var out []step
		for _, t1 := range a.follow[from.p] {
			for _, t2 := range a.follow[from.r] {
				if !classesOverlap(a.classes[t1.to], a.classes[t2.to]) {
					continue
				}
				to := pair{t1.to, t2.to}
				out = append(out, step{to, t1 != t2})
				if _, seen := steps[to]; !seen {
					steps[to] = nil
					pending = append(pending, to)
				}
			}
		}
		steps[from] = out
	}

	component := stronglyConnected(steps, func(s step) pair { return s.to })
	hasDiagonal := map[int]bool{}
	for v, c := range component {
		if v.p == v.r {
			hasDiagonal[c] = true
		}
	}
	for from, out := range steps {
		for _, s := range out {
			if s.differs && component[from] == component[s.to] && hasDiagonal[component[from]] {
				return true
			}
		}
	}
	return false
}

// stronglyConnected numbers the strongly connected components of a graph,
// by Tarjan's algorithm, and returns the component of each vertex.
func stronglyConnected[V comparable, E any](edges map[V][]E, target func(E) V) map[V]int {
	index := map[V]int{}
	low := map[V]int{}
	onStack := map[V]bool{}
	component := map[V]int{}
	var stack []V
	components := 0
	var visit func(v V)
	visit = func(v V) {
		index[v] = len(index)
		low[v] = index[v]
		stack = append(stack, v)
		onStack[v] = true
		for _, e := range edges[v] {
			w := target(e)
			if _, seen := index[w]; !seen {
				visit(w)
				low[v] = min(low[v], low[w])
			} else if onStack[w] {
				low[v] = min(low[v], index[w])
			}
		}
		if low[v] == index[v] {
			for {
				w := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				onStack[w] = false
				component[w] = components
				if w == v {
					break
				}
			}
			components++
		}
	}
	for v := range edges {
		if _, seen := index[v]; !seen {
			visit(v)
		}
	}
	return component
}

func classesOverlap(a, b []rune) bool {
	for i := 0; i < len(a); i += 2 {
		for j := 0; j < len(b); j += 2 {
			if a[i] <= b[j+1] && b[j] <= a[i+1] {
				return true
			}
		}
	}
	return false
}

func foldClass(r rune) []rune {
	class := []rune{r, r}
	for f := unicode.SimpleFold(r); f != r; f = unicode.SimpleFold(f) {
		class = append(class, f, f)
	}
	return class
}
