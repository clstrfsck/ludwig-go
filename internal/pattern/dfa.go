// Builds the deterministic FSA for the pattern recognizer.

package pattern

import (
	"encoding/binary"
	"slices"
)

// acceptSetPartition is one set of characters a DFA state accepts, and the
// NFA states those characters lead to.
type acceptSetPartition struct {
	acceptSetPartition charSet
	targets            *stateElt
	flink              *acceptSetPartition
	blink              *acceptSetPartition
}

// stateElt is one NFA state in a list of them.
type stateElt struct {
	StateElt int
	NextElt  *stateElt
}

// NewTable returns table ready for patternDefinition, reusing it if it is
// not nil and allocating one otherwise.
func NewTable(table *Table, patternDefinition Definition) *Table {
	if table == nil {
		table = &Table{}
	}
	*table = Table{Definition: patternDefinition}
	return table
}

// closures finds epsilon closures in one NFA, reusing its scratch space
// from one closure to the next.
type closures struct {
	nfaTable *NFATable
	visited  []bool
	stack    []int
}

func newClosures(nfaTable *NFATable) *closures {
	return &closures{nfaTable: nfaTable, visited: make([]bool, len(*nfaTable))}
}

// of returns the NFA states reachable from those in start by epsilon
// transitions, start included, in ascending order. If it reaches a state
// that fails, it stops there and adds the fail state.
func (c *closures) of(start *stateElt) []int {
	var found []int
	push := func(state int) {
		c.stack = append(c.stack, state)
		if !c.visited[state] {
			c.visited[state] = true
			found = append(found, state)
		}
	}
	c.stack = c.stack[:0]
	for elt := start; elt != nil; elt = elt.NextElt {
		push(elt.StateElt)
	}
	failEquivalent := false
	for len(c.stack) != 0 && !failEquivalent {
		state := c.stack[len(c.stack)-1]
		c.stack = c.stack[:len(c.stack)-1]
		nta := &(*c.nfaTable)[state]
		if nta.Fail {
			failEquivalent = true
		}
		if nta.EpsilonOut {
			if nta.FirstOut != patternNull && !c.visited[nta.FirstOut] {
				push(nta.FirstOut)
			}
			if nta.SecondOut != patternNull && !c.visited[nta.SecondOut] {
				push(nta.SecondOut)
			}
		}
	}
	for _, state := range found {
		c.visited[state] = false
	}
	if failEquivalent && !slices.Contains(found, patternDFAFail) {
		found = append(found, patternDFAFail)
	}
	slices.Sort(found)
	return found
}

// starts returns the characters that a match can start with if s is where it
// starts, which are all of them if it can be empty.
func (s *dfaState) starts() charSet {
	if s.FinalAccept {
		return rangeCharSet(0, maxElement)
	}
	var chars charSet
	for t := s.Transitions; t != nil; t = t.NextTransition {
		if t.AcceptNextState != patternDFAKill {
			chars = chars.Union(t.TransitionAcceptSet)
		}
	}
	return chars
}

// positionalsOf returns the different positionals that members test for.
func positionalsOf(nfaTable NFATable, members []int) []charSet {
	var positionals []charSet
	for _, member := range members {
		nta := &nfaTable[member]
		if nta.Positional && !slices.ContainsFunc(positionals, nta.AcceptSet.Equal) {
			positionals = append(positionals, nta.AcceptSet)
		}
	}
	return positionals
}

// afterPositional returns members and the states that positional leads to from
// them.
func afterPositional(nfaTable NFATable, members []int, positional charSet) *stateElt {
	var after *stateElt
	for _, member := range members {
		after = &stateElt{StateElt: member, NextElt: after}
		if nta := &nfaTable[member]; nta.Positional && nta.AcceptSet.Equal(positional) {
			after = &stateElt{StateElt: nta.NextState, NextElt: after}
		}
	}
	return after
}

func contains(states []int, state int) bool {
	_, found := slices.BinarySearch(states, state)
	return found
}

// stateKey encodes a set of NFA states for looking up the DFA state that
// stands for it.
func stateKey(states []int) string {
	key := make([]byte, 0, 2*len(states))
	for _, state := range states {
		key = binary.AppendUvarint(key, uint64(state))
	}
	return string(key)
}

// transitionListMerge makes a copy of 2 lists and concatenates them
func transitionListMerge(list1 *stateElt, list2 *stateElt) *stateElt {
	var aux1 *stateElt
	for list1 != nil {
		aux2 := aux1
		aux1 = &stateElt{}
		aux1.StateElt = list1.StateElt
		aux1.NextElt = aux2
		list1 = list1.NextElt
	}
	for list2 != nil {
		aux2 := aux1
		aux1 = &stateElt{}
		aux1.StateElt = list2.StateElt
		aux1.NextElt = aux2
		list2 = list2.NextElt
	}
	return aux1
}

// transitionListAppend makes a copy of list2 and concatenates it to list1
func transitionListAppend(list1 *stateElt, list2 *stateElt) *stateElt {
	aux1 := list1
	for list2 != nil {
		aux2 := aux1
		aux1 = &stateElt{}
		aux1.StateElt = list2.StateElt
		aux1.NextElt = aux2
		list2 = list2.NextElt
	}
	return aux1
}

// Convert builds in dfaTablePointer the DFA equivalent to the NFA
// that PatternParser described with nfa. The table keeps nfaTable if the
// pattern has contexts. Conversion can take a while on a complex pattern, so
// it abandons the table and fails if interrupted reports that the user has
// pressed the interrupt key.
func Convert(
	nfaTable *NFATable,
	dfaTablePointer *Table,
	nfa NFA,
	interrupted func() bool,
) error {
	nfaStart, nfaEnd := nfa.start, nfa.finalState
	closure := newClosures(nfaTable)

	// The kill state, which is also the fail state, stands for the fail
	// set; the state between it and the start state stands for no NFA
	// states and is never reached.
	states := []dfaState{
		{Marked: true, nfaStates: []int{patternDFAFail}},
		{},
	}
	byNFAStates := map[string]int{stateKey(states[0].nfaStates): 0, "": 1}
	dfaStart := patternDFAStart

	// patternNewDFA creates a new DFA state, returning its position.
	patternNewDFA := func(nfaStates []int) (int, bool) {
		if len(states) > maxDFAStates {
			return 0, false
		}
		states = append(states, dfaState{nfaStates: nfaStates})
		position := len(states) - 1
		byNFAStates[stateKey(nfaStates)] = position
		return position, true
	}

	// stateFor returns the DFA state that stands for nfaStates, making it if
	// there is none.
	stateFor := func(nfaStates []int) (int, bool) {
		if position, found := byNFAStates[stateKey(nfaStates)]; found {
			return position, true
		}
		return patternNewDFA(nfaStates)
	}

	// patternAddDFA adds to fromState a transition on acceptSet to the DFA
	// state that stands for nfaStates.
	patternAddDFA := func(nfaStates []int, acceptSet charSet, fromState int) bool {
		position, ok := stateFor(nfaStates)
		if !ok {
			return false
		}
		dtf := &states[fromState]
		dtf.Transitions = &transition{
			TransitionAcceptSet: acceptSet,
			AcceptNextState:     position,
			NextTransition:      dtf.Transitions,
		}
		return true
	}

	// unmarkedStates finds a state whose transitions are not built yet.
	unmarkedStates := func() (int, bool) {
		for i := dfaStart; i < len(states); i++ {
			if !states[i].Marked {
				return i, true
			}
		}
		return 0, false
	}

	if _, ok := patternNewDFA(closure.of(&stateElt{StateElt: nfaStart})); !ok {
		return msgPatPatternTooComplex
	}

	for currentState, more := unmarkedStates(); more; currentState, more = unmarkedStates() {
		if interrupted() {
			dfaTablePointer.Definition.Length = 0 // invalidate the table
			return msgPatPatternTooComplex
		}
		killSet := rangeCharSet(0, maxElement)
		var partitionPtr *acceptSetPartition
		states[currentState].Marked = true
		members := states[currentState].nfaStates

		// Highest first, the order the list this replaced was built in, so
		// that states are numbered as they were.
		for _, member := range slices.Backward(members) {
			nta := &(*nfaTable)[member]
			if !nta.EpsilonOut && !nta.Positional {
				auxPartitionPtr := partitionPtr
				partitionPtr = &acceptSetPartition{}
				partitionPtr.acceptSetPartition = nta.AcceptSet
				killSet = killSet.Difference(nta.AcceptSet)
				partitionPtr.flink = auxPartitionPtr
				partitionPtr.blink = nil
				if partitionPtr.flink != nil {
					partitionPtr.flink.blink = partitionPtr
				}
				partitionPtr.targets = &stateElt{StateElt: nta.NextState}
			}
		}

		// Partition the list
		if partitionPtr != nil && partitionPtr.flink != nil {
			currentPartitionPtr := partitionPtr
			followerPtr := currentPartitionPtr.flink
			for currentPartitionPtr != nil {
				if followerPtr == currentPartitionPtr {
					followerPtr = followerPtr.flink
				}
				auxPartitionPtr := followerPtr
				for auxPartitionPtr != nil {
					if currentPartitionPtr.acceptSetPartition.Equal(auxPartitionPtr.acceptSetPartition) {
						// merge entries
						auxStatePtr := currentPartitionPtr.targets
						for auxStatePtr.NextElt != nil {
							auxStatePtr = auxStatePtr.NextElt
						}
						auxStatePtr.NextElt = auxPartitionPtr.targets
						// remove aux entry
						auxPartitionPtr.blink.flink = auxPartitionPtr.flink
						if auxPartitionPtr.flink != nil {
							auxPartitionPtr.flink.blink = auxPartitionPtr.blink
						}
						if followerPtr == auxPartitionPtr {
							followerPtr = auxPartitionPtr.flink
						}
						auxPartitionPtr = auxPartitionPtr.flink
					} else {
						// form partition
						intersectionSet := currentPartitionPtr.acceptSetPartition.Intersection(
							auxPartitionPtr.acceptSetPartition,
						)
						if !intersectionSet.Empty() {
							if intersectionSet.Equal(currentPartitionPtr.acceptSetPartition) {
								currentPartitionPtr.targets = transitionListAppend(
									currentPartitionPtr.targets,
									auxPartitionPtr.targets,
								)
								auxPartitionPtr.acceptSetPartition = auxPartitionPtr.acceptSetPartition.Difference(intersectionSet)
							} else if intersectionSet.Equal(auxPartitionPtr.acceptSetPartition) {
								auxPartitionPtr.targets = transitionListAppend(
									auxPartitionPtr.targets,
									currentPartitionPtr.targets,
								)
								currentPartitionPtr.acceptSetPartition = currentPartitionPtr.acceptSetPartition.Difference(intersectionSet)
							} else {
								// need to do a full partition
								insertPartition := &acceptSetPartition{}
								insertPartition.acceptSetPartition = intersectionSet
								insertPartition.flink = followerPtr
								insertPartition.blink = followerPtr.blink
								insertPartition.flink.blink = insertPartition
								insertPartition.blink.flink = insertPartition
								insertPartition.targets = transitionListMerge(
									currentPartitionPtr.targets,
									auxPartitionPtr.targets,
								)
								currentPartitionPtr.acceptSetPartition = currentPartitionPtr.acceptSetPartition.Difference(intersectionSet)
								auxPartitionPtr.acceptSetPartition = auxPartitionPtr.acceptSetPartition.Difference(intersectionSet)
							}
						}
						auxPartitionPtr = auxPartitionPtr.flink
					}
				}
				currentPartitionPtr = currentPartitionPtr.flink
			}
		}

		// Form DFA using partitioned list
		// The kill transition is created first and patternAddDFA prepends the
		// real transitions, so it is searched last and only catches input no
		// partition accepts.
		states[currentState].Transitions = &transition{
			TransitionAcceptSet: killSet,
			AcceptNextState:     patternDFAKill,
		}

		for ; partitionPtr != nil; partitionPtr = partitionPtr.flink {
			if !patternAddDFA(closure.of(partitionPtr.targets), partitionPtr.acceptSetPartition, currentState) {
				return msgPatPatternTooComplex
			}
		}

		for _, positional := range positionalsOf(*nfaTable, members) {
			next, ok := stateFor(closure.of(afterPositional(*nfaTable, members, positional)))
			if !ok {
				return msgPatPatternTooComplex
			}
			if next != currentState {
				states[currentState].positionals = append(states[currentState].positionals,
					positionalTransition{positional, next})
			}
		}
	}

	// Now fix it up so it will drive the recognizer

	for i := range states {
		if contains(states[i].nfaStates, nfaEnd) {
			states[i].FinalAccept = true
		}
	}

	dfaTablePointer.StatesUsed = len(states) - 1
	dfaTablePointer.States = slices.Clone(states)
	dfaTablePointer.starts = states[patternDFAStart].starts()
	dfaTablePointer.contexts = newContexts(*nfaTable, nfa)

	return nil
}
