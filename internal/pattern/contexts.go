package pattern

// contexts matches a pattern that has a left or right context, using its NFA.
// The DFA cannot find the edges of the middle context, as each of its states
// stands for every way to have matched the text so far, and those can differ in
// which context they have reached.
type contexts struct {
	states NFATable
	nfa    NFA
	// from and to are kept from line to line, so that searching does not
	// allocate for each.
	from *routes
	to   *routes
}

// newContexts returns nil if the pattern is all middle context.
func newContexts(states NFATable, nfa NFA) *contexts {
	if nfa.leftContextEnd == patternNull {
		nfa.leftContextEnd = nfa.start
	}
	if nfa.leftContextEnd == nfa.start && nfa.middleContextEnd == nfa.finalState {
		return nil
	}
	c := &contexts{states: states, nfa: nfa}
	c.from, c.to = newRoutes(c), newRoutes(c)
	return c
}

// recognize follows every way to match from every column of in together, so that
// the line is read only once. starts are the characters that a match can start
// with. If in is past the positionals of its first column, an empty middle context
// there has been found before, and is refused.
func (c *contexts) recognize(in *patternInput, starts *charSet) (Match, bool) {
	refused := 0
	if in.markFlag {
		refused = in.column
	}
	from, to := c.from, c.to
	from.reset(refused)
	to.reset(refused)
	from.addStart(in)
	var best route
	onlyStarting := true
	for len(from.reached) > 0 {
		if column := in.column; onlyStarting {
			if in.skipTo(starts); in.column != column {
				from.clear()
				from.addStart(in)
			}
		}
		if !in.next() {
			break
		}
		for _, state := range from.reached {
			r := from.best[state]
			if !r.canBeat(best) {
				continue
			}
			if in.markFlag {
				to.add(state, r, in)
			} else if nta := &c.states[state]; nta.reads(in.ch) {
				to.add(nta.NextState, r, in)
			}
		}
		onlyStarting = len(to.reached) == 0
		if !best.reached {
			to.addStart(in)
		}
		if r := to.best[c.nfa.finalState]; r.betterThan(best) {
			best = r
		}
		from.clear()
		from, to = to, from
	}
	return Match{best.start, best.finish}, best.reached
}

// route is a way to have reached an NFA state: the column it started from, and
// the edges of the middle context along it, each 0 until it is passed.
type route struct {
	origin  int
	start   int
	finish  int
	reached bool
}

func (r route) betterThan(other route) bool {
	switch {
	case !r.reached || !other.reached:
		return r.reached
	case r.origin != other.origin:
		return r.origin < other.origin
	case r.start != other.start:
		return r.start < other.start
	}
	return r.finish > other.finish
}

// canBeat reports whether r might go on to be a better match than best. One from
// the same column that is still in its left context cannot, as that is already as
// long as best's.
func (r route) canBeat(best route) bool {
	switch {
	case !best.reached:
		return true
	case r.origin != best.origin:
		return r.origin < best.origin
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
	refused int // the column where an empty middle context is refused, or 0
	reached []int
	best    []route // by NFA state
	pending []int
}

func newRoutes(c *contexts) *routes {
	return &routes{contexts: c, best: make([]route, len(c.states))}
}

func (rs *routes) reset(refused int) {
	rs.clear()
	rs.refused = refused
}

func (rs *routes) clear() {
	for _, state := range rs.reached {
		rs.best[state] = route{}
	}
	rs.reached = rs.reached[:0]
}

func (rs *routes) addStart(in *patternInput) {
	rs.add(rs.nfa.start, route{origin: in.column}, in)
}

// add records a route to state, and to those it leads to without reading a
// character. If in is at a gap, that can be by way of the positionals there.
func (rs *routes) add(state int, r route, in *patternInput) {
	if !rs.improve(state, r, in.column) {
		return
	}
	rs.pending = append(rs.pending[:0], state)
	for len(rs.pending) > 0 {
		state = rs.pending[len(rs.pending)-1]
		rs.pending = rs.pending[:len(rs.pending)-1]
		nta := &rs.states[state]
		var ways [2]int
		if nta.EpsilonOut {
			ways = [...]int{nta.FirstOut, nta.SecondOut}
		} else if nta.Positional && in.markFlag && nta.AcceptSet.Intersects(in.set) {
			ways[0] = nta.NextState
		}
		for _, next := range ways {
			if next != patternNull && rs.improve(next, rs.best[state], in.column) {
				rs.pending = append(rs.pending, next)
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
