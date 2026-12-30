package pattern

// contexts finds the middle context of a match. The DFA cannot, as each of its
// states stands for every way to have matched the text so far, and those can
// differ in which context they have reached.
type contexts struct {
	states NFATable
	nfa    NFA
}

// newContexts returns nil if the pattern is all middle context.
func newContexts(states NFATable, nfa NFA) *contexts {
	if nfa.leftContextEnd == patternNull {
		nfa.leftContextEnd = nfa.start
	}
	if nfa.leftContextEnd == nfa.start && nfa.middleContextEnd == nfa.finalState {
		return nil
	}
	return &contexts{states, nfa}
}

// middle returns the edges of the middle context of the match that starts where
// in is. Of the ways to match, it goes by the one with the shortest left
// context, and of those the one with the longest middle one. It refuses a middle
// context that is empty and at column refused.
func (c *contexts) middle(in *patternInput, refused int) (Match, bool) {
	from := newRoutes(c, refused)
	to := newRoutes(c, refused)
	from.add(c.nfa.start, route{}, in.column)
	best := from.best[c.nfa.finalState]
	for pastEnd := false; len(from.reached) > 0 && !pastEnd; {
		if in.endOfLine {
			in.pushSpace()
			pastEnd = true
		} else {
			in.next()
		}
		for _, state := range from.reached {
			r := from.best[state]
			if !r.canBeat(best) {
				continue
			}
			nta := &c.states[state]
			if !nta.EpsilonOut && in.accepted(nta.AcceptSet) {
				to.add(nta.NextState, r, in.column)
			}
			if in.markFlag {
				to.improve(state, r, in.column)
			}
		}
		if r := to.best[c.nfa.finalState]; r.betterThan(best) {
			best = r
		}
		from.clear()
		from, to = to, from
	}
	return Match{best.start, best.finish}, best.reached
}

// route is a way to have reached an NFA state: the edges of the middle context
// along it, each 0 until it is passed.
type route struct {
	start   int
	finish  int
	reached bool
}

func (r route) betterThan(other route) bool {
	switch {
	case !r.reached || !other.reached:
		return r.reached
	case r.start != other.start:
		return r.start < other.start
	}
	return r.finish > other.finish
}

// canBeat reports whether r might go on to be a better match than best. One
// still in its left context cannot, as that is already as long as best's.
func (r route) canBeat(best route) bool {
	switch {
	case !best.reached:
		return true
	case r.start == 0:
		return false
	case r.start != best.start:
		return r.start < best.start
	}
	return r.finish == 0 || r.finish > best.finish
}

// routes holds the NFA states that a match can have reached, and the best route
// to each.
type routes struct {
	*contexts
	refused int
	reached []int
	best    []route // by NFA state
	pending []int
}

func newRoutes(c *contexts, refused int) *routes {
	return &routes{contexts: c, refused: refused, best: make([]route, len(c.states))}
}

func (rs *routes) clear() {
	for _, state := range rs.reached {
		rs.best[state] = route{}
	}
	rs.reached = rs.reached[:0]
}

// add records a route to state, and to those it leads to without reading
// anything.
func (rs *routes) add(state int, r route, column int) {
	if !rs.improve(state, r, column) {
		return
	}
	rs.pending = append(rs.pending[:0], state)
	for len(rs.pending) > 0 {
		state = rs.pending[len(rs.pending)-1]
		rs.pending = rs.pending[:len(rs.pending)-1]
		if nta := &rs.states[state]; nta.EpsilonOut {
			for _, next := range [...]int{nta.FirstOut, nta.SecondOut} {
				if next != patternNull && rs.improve(next, rs.best[state], column) {
					rs.pending = append(rs.pending, next)
				}
			}
		}
	}
}

// improve records a route to state if it is better than the one there, and
// reports whether it was.
func (rs *routes) improve(state int, r route, column int) bool {
	r.reached = true
	if state == rs.nfa.leftContextEnd {
		r.start = column
	}
	if state == rs.nfa.middleContextEnd {
		r.finish = column
		if r.start == column && column == rs.refused {
			return false
		}
	}
	if !r.betterThan(rs.best[state]) {
		return false
	}
	if !rs.best[state].reached {
		rs.reached = append(rs.reached, state)
	}
	rs.best[state] = r
	return true
}
