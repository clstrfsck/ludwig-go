/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         DFA
//
// Description:  Builds the deterministic FSA for the pattern recognizer.

package ludwig

import "ludwig-go/internal/text"

// acceptSetPartition represents a partition of an accept set
type acceptSetPartition struct {
	acceptSetPartition CharSet
	nfaTransitionList  NFAAttributes
	flink              *acceptSetPartition
	blink              *acceptSetPartition
}

// closureKill frees the equiv_list in a closure
func closureKill(closure *NFAAttributes) {
	closure.EquivList = nil
}

// transitionDrop releases a transition list. Dropping the head is enough:
// the rest of the list becomes unreachable.
func transitionDrop(state *DFAState) {
	state.Transitions = nil
}

// PatternDFATableKill releases a DFA table. It returns nil, which the caller
// should assign back:
//
//	frame.EqsPatternPtr = PatternDFATableKill(frame.EqsPatternPtr)
func PatternDFATableKill(table *DFATable) *DFATable {
	if table != nil {
		table.clearStates()
	}
	return nil
}

// clearStates releases the transitions and closures of every state in use.
func (table *DFATable) clearStates() {
	for count := 0; count <= table.StatesUsed; count++ {
		transitionDrop(&table.States[count])
		closureKill(&table.States[count].NFAAttributes)
	}
}

// PatternDFATableInitialize returns table ready for patternDefinition,
// reusing it if it is not nil and allocating one otherwise.
func PatternDFATableInitialize(table *DFATable, patternDefinition PatternDef) *DFATable {
	if table != nil {
		table.clearStates()
		table.StatesUsed = 0
	} else {
		table = &DFATable{}
	}
	table.Definition = patternDefinition
	return table
}

// Helper functions for PatternDFAConvert

// epsilonClosures computes the epsilon closure of a state set
func epsilonClosures(
	nfaTable *NFATable,
	stateSet *NFAAttributes,
	closure *NFAAttributes,
) bool {
	const maxStackSize = 50
	stack := make([]int, maxStackSize+1)
	stackTop := 0
	failEquivalent := false

	pushStack := func(state int) bool {
		if stackTop < maxStackSize {
			stackTop++
			stack[stackTop] = state
			closure.EquivSet[state] = true
		} else {
			return false
		}
		return true
	}

	// Clear closure sets
	for i := range closure.EquivSet {
		closure.EquivSet[i] = false
	}
	for i := range closure.GeneratorSet {
		closure.GeneratorSet[i] = false
	}

	stateEltPtr := stateSet.EquivList
	for stateEltPtr != nil {
		if !pushStack(stateEltPtr.StateElt) {
			return false
		}
		stateEltPtr = stateEltPtr.NextElt
	}

	for stackTop != 0 && !failEquivalent {
		auxState := stack[stackTop] // pop off stack
		stackTop--
		nta := &nfaTable[auxState]
		if nta.Fail {
			failEquivalent = true
		}
		if nta.EpsilonOut {
			if nta.FirstOut != PatternNull {
				if !closure.EquivSet[nta.FirstOut] {
					if !pushStack(nta.FirstOut) {
						return false
					}
				}
			}
			if nta.SecondOut != PatternNull {
				if !closure.EquivSet[nta.SecondOut] {
					if !pushStack(nta.SecondOut) {
						return false
					}
				}
			}
		}
	}

	if failEquivalent {
		closure.EquivList = nil
		closure.EquivSet[PatternDFAFail] = true
	}
	return true
}

// epsilonAndMask computes epsilon closure and mask for a state
func epsilonAndMask(
	nfaTable *NFATable,
	state int,
	closureSet *[MaxNFAStateRange + 1]bool,
	mask *[MaxNFAStateRange + 1]bool,
	maxim bool,
) bool {
	var transitionSet NFAAttributes

	auxEltPtr := &StateElt{}
	auxEltPtr.NextElt = nil
	auxEltPtr.StateElt = state
	transitionSet.EquivList = auxEltPtr
	transitionSet.EquivSet[state] = true
	if !epsilonClosures(nfaTable, &transitionSet, &transitionSet) {
		return false
	}
	*closureSet = transitionSet.EquivSet

	var auxElt int
	if maxim {
		auxElt = MaxNFAStateRange // the elt corr to M-C is always present
		for !(*closureSet)[auxElt] {
			auxElt--
		}
		for i := 0; i <= auxElt; i++ {
			mask[i] = true
		}
	} else {
		auxElt = PatternNFAStart
		for !(*closureSet)[auxElt] {
			auxElt++
		}
		for i := 0; i < auxElt; i++ {
			mask[i] = true
		}
	}
	return true
}

// transitionListMerge makes a copy of 2 lists and concatenates them
func transitionListMerge(list1 *StateElt, list2 *StateElt) *StateElt {
	var aux1 *StateElt
	for list1 != nil {
		aux2 := aux1
		aux1 = &StateElt{}
		aux1.StateElt = list1.StateElt
		aux1.NextElt = aux2
		list1 = list1.NextElt
	}
	for list2 != nil {
		aux2 := aux1
		aux1 = &StateElt{}
		aux1.StateElt = list2.StateElt
		aux1.NextElt = aux2
		list2 = list2.NextElt
	}
	return aux1
}

// transitionListAppend makes a copy of list2 and concatenates it to list1
func transitionListAppend(list1 *StateElt, list2 *StateElt) *StateElt {
	aux1 := list1
	for list2 != nil {
		aux2 := aux1
		aux1 = &StateElt{}
		aux1.StateElt = list2.StateElt
		aux1.NextElt = aux2
		list2 = list2.NextElt
	}
	return aux1
}

// Helper functions for bitset operations
func bitsetClear(set *[MaxNFAStateRange + 1]bool) {
	for i := range set {
		set[i] = false
	}
}

func bitsetEqualsNFA(set1 [MaxNFAStateRange + 1]bool, set2 [MaxNFAStateRange + 1]bool) bool {
	for i := range set1 {
		if set1[i] != set2[i] {
			return false
		}
	}
	return true
}

func bitsetDifference(set1 [MaxNFAStateRange + 1]bool, set2 [MaxNFAStateRange + 1]bool) [MaxNFAStateRange + 1]bool {
	var result [MaxNFAStateRange + 1]bool
	for i := range set1 {
		result[i] = set1[i] && !set2[i]
	}
	return result
}

func bitsetIsEmpty(set [MaxNFAStateRange + 1]bool) bool {
	for _, v := range set {
		if v {
			return false
		}
	}
	return true
}

// PatternDFAConvert builds in dfaTablePointer the DFA equivalent to the NFA
// that PatternParser described with nfa, and marks the states the recognizer
// needs to find the edges of the middle context. Conversion can take a
// while on a complex pattern, so it abandons the table and fails if
// interrupted reports that the user has pressed the interrupt key.
func PatternDFAConvert(
	nfaTable *NFATable,
	dfaTablePointer *DFATable,
	nfa PatternNFA,
	interrupted func() bool,
) error {
	nfaStart, nfaEnd := nfa.Start, nfa.FinalState
	middleContextStart, rightContextStart := nfa.LeftContextEnd, nfa.MiddleContextEnd
	var statesUsed int
	var dfaStart int

	// patternNewDFA creates a new DFA state, returning its position.
	patternNewDFA := func(equivalentSet *NFAAttributes) (int, bool) {
		if statesUsed >= MaxDFAStateRange {
			return 0, false
		}
		statesUsed++
		dts := &dfaTablePointer.States[statesUsed]
		dts.NFAAttributes = *equivalentSet
		dts.NFAAttributes.EquivList = nil
		for i := 0; i <= MaxNFAStateRange; i++ {
			if equivalentSet.EquivSet[i] {
				auxElt := &StateElt{}
				auxElt.NextElt = dts.NFAAttributes.EquivList
				auxElt.StateElt = i
				dts.NFAAttributes.EquivList = auxElt
			}
		}
		dts.Transitions = nil
		dts.Marked = false
		dts.PatternStart = false
		dts.LeftTransition = false
		dts.RightTransition = false
		dts.LeftContextCheck = false
		dts.FinalAccept = false
		return statesUsed, true
	}

	// dfaSearch finds the position in DFA_table of a state with given NFA equivalent
	dfaSearch := func(stateHead [MaxNFAStateRange + 1]bool) (int, bool) {
		for i := 0; i <= statesUsed; i++ {
			if bitsetEqualsNFA(stateHead, dfaTablePointer.States[i].NFAAttributes.EquivSet) {
				return i, true
			}
		}
		return 0, false
	}

	// patternAddDFA adds a DFA transition
	patternAddDFA := func(
		transferState NFAAttributes,
		acceptSet CharSet,
		fromState int,
	) bool {
		position, found := dfaSearch(transferState.EquivSet)
		if !found {
			var ok bool
			if position, ok = patternNewDFA(&transferState); !ok {
				return false
			}
		}
		dtf := &dfaTablePointer.States[fromState]
		auxTransition := &Transition{}
		auxTransition.NextTransition = dtf.Transitions
		dtf.Transitions = auxTransition
		auxTransition.TransitionAcceptSet = acceptSet
		auxTransition.AcceptNextState = position
		auxTransition.StartFlag = false
		return true
	}

	// unmarkedStates finds a state whose transitions are not built yet.
	unmarkedStates := func() (int, bool) {
		for i := dfaStart; i <= statesUsed; i++ {
			if !dfaTablePointer.States[i].Marked {
				return i, true
			}
		}
		return 0, false
	}

	// Initialize DFA kill state
	dtk := &dfaTablePointer.States[PatternDFAKill]
	dtk.Transitions = nil
	dtk.Marked = true
	bitsetClear(&dtk.NFAAttributes.EquivSet)
	dtk.PatternStart = false
	dtk.LeftTransition = false
	dtk.RightTransition = false
	dtk.LeftContextCheck = false
	dtk.FinalAccept = false

	// Initialize DFA fail state
	dtfail := &dfaTablePointer.States[PatternDFAFail]
	dtfail.Transitions = nil
	dtfail.Marked = true
	dtfail.NFAAttributes.EquivSet[PatternDFAFail] = true
	dtfail.PatternStart = false
	dtfail.LeftTransition = false
	dtfail.RightTransition = false
	dtfail.LeftContextCheck = false
	dtfail.FinalAccept = false

	// Build initial state
	statesUsed = 1
	auxElt := &StateElt{}
	auxElt.NextElt = nil
	auxElt.StateElt = nfaStart
	var transitionSet NFAAttributes
	transitionSet.EquivList = auxElt
	transitionSet.EquivSet[nfaStart] = true
	var auxClosure NFAAttributes
	if !epsilonClosures(nfaTable, &transitionSet, &auxClosure) {
		return MsgPatPatternTooComplex
	}
	var ok bool
	if dfaStart, ok = patternNewDFA(&auxClosure); !ok {
		return MsgPatPatternTooComplex
	}

	for currentState, more := unmarkedStates(); more; currentState, more = unmarkedStates() {
		if interrupted() {
			dfaTablePointer.Definition.Length = 0 // invalidate the table
			return MsgPatPatternTooComplex
		}
		killSet := RangeCharSet(0, text.MaxSetRange)
		var partitionPtr *acceptSetPartition
		dtc := &dfaTablePointer.States[currentState]
		dtc.Marked = true
		auxEquivPtr := dtc.NFAAttributes.EquivList

		for auxEquivPtr != nil {
			nta := &nfaTable[auxEquivPtr.StateElt]
			if !nta.EpsilonOut {
				auxPartitionPtr := partitionPtr
				partitionPtr = &acceptSetPartition{}
				partitionPtr.acceptSetPartition = nta.AcceptSet
				killSet = killSet.Difference(nta.AcceptSet)
				partitionPtr.flink = auxPartitionPtr
				partitionPtr.blink = nil
				if partitionPtr.flink != nil {
					partitionPtr.flink.blink = partitionPtr
				}
				partitionPtr.nfaTransitionList.EquivList = &StateElt{}
				partitionPtr.nfaTransitionList.EquivList.NextElt = nil
				partitionPtr.nfaTransitionList.EquivList.StateElt = nta.NextState
			}
			auxEquivPtr = auxEquivPtr.NextElt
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
					if currentPartitionPtr.acceptSetPartition == auxPartitionPtr.acceptSetPartition {
						// merge entries
						auxStatePtr := currentPartitionPtr.nfaTransitionList.EquivList
						for auxStatePtr.NextElt != nil {
							auxStatePtr = auxStatePtr.NextElt
						}
						auxStatePtr.NextElt = auxPartitionPtr.nfaTransitionList.EquivList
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
							if intersectionSet == currentPartitionPtr.acceptSetPartition {
								currentPartitionPtr.nfaTransitionList.EquivList = transitionListAppend(
									currentPartitionPtr.nfaTransitionList.EquivList,
									auxPartitionPtr.nfaTransitionList.EquivList,
								)
								auxPartitionPtr.acceptSetPartition = auxPartitionPtr.acceptSetPartition.Difference(intersectionSet)
							} else if intersectionSet == auxPartitionPtr.acceptSetPartition {
								auxPartitionPtr.nfaTransitionList.EquivList = transitionListAppend(
									auxPartitionPtr.nfaTransitionList.EquivList,
									currentPartitionPtr.nfaTransitionList.EquivList,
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
								insertPartition.nfaTransitionList.EquivList = transitionListMerge(
									currentPartitionPtr.nfaTransitionList.EquivList,
									auxPartitionPtr.nfaTransitionList.EquivList,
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
		dtc2 := &dfaTablePointer.States[currentState]
		dtc2.Transitions = &Transition{}
		dtc2.Transitions.AcceptNextState = PatternDFAKill
		dtc2.Transitions.StartFlag = false
		dtc2.Transitions.NextTransition = nil
		// The kill transition is created first and patternAddDFA prepends the
		// real transitions, so it is searched last and only catches input no
		// partition accepts.
		dtc2.Transitions.TransitionAcceptSet = killSet

		for partitionPtr != nil {
			var transferState NFAAttributes
			auxPartitionPtr := partitionPtr
			if !epsilonClosures(nfaTable, &auxPartitionPtr.nfaTransitionList, &transferState) {
				return MsgPatPatternTooComplex
			}
			if !patternAddDFA(transferState, auxPartitionPtr.acceptSetPartition, currentState) {
				return MsgPatPatternTooComplex
			}
			partitionPtr = auxPartitionPtr.flink
			auxPartitionPtr = nil
		}
	}

	// END OF DFA GENERATION
	// Now fix it up so it will drive the recognizer

	// Find all final states
	for auxCount := 0; auxCount <= statesUsed; auxCount++ {
		if dfaTablePointer.States[auxCount].NFAAttributes.EquivSet[nfaEnd] {
			dfaTablePointer.States[auxCount].FinalAccept = true
		}
	}

	// Start pattern flag creation
	incomingTranPtr := dfaTablePointer.States[PatternDFAStart].Transitions
	for incomingTranPtr != nil {
		if (incomingTranPtr.AcceptNextState != PatternDFAKill) &&
			(incomingTranPtr.AcceptNextState != PatternDFAFail) &&
			!dfaTablePointer.States[incomingTranPtr.AcceptNextState].FinalAccept {
			dtans := &dfaTablePointer.States[incomingTranPtr.AcceptNextState]
			dtans.PatternStart = true
			killTranPtr := dtans.Transitions
			for (killTranPtr != nil) && (killTranPtr.AcceptNextState != PatternDFAKill) {
				killTranPtr = killTranPtr.NextTransition
			}
			if killTranPtr != nil {
				auxTransitionSet := incomingTranPtr.TransitionAcceptSet.Intersection(
					killTranPtr.TransitionAcceptSet,
				)
				if !auxTransitionSet.Empty() {
					auxTranPtr := &Transition{}
					auxTranPtr.TransitionAcceptSet = auxTransitionSet
					auxTranPtr.AcceptNextState = incomingTranPtr.AcceptNextState
					auxTranPtr.NextTransition = nil
					auxTranPtr.StartFlag = true
					killTranPtr.TransitionAcceptSet = killTranPtr.TransitionAcceptSet.Difference(auxTranPtr.TransitionAcceptSet)
					killTranPtr.NextTransition = auxTranPtr
				}
			}
		}
		incomingTranPtr = incomingTranPtr.NextTransition
	}

	// Find all end of left context states
	var closureSet [MaxNFAStateRange + 1]bool
	var mask [MaxNFAStateRange + 1]bool
	if !epsilonAndMask(nfaTable, middleContextStart, &closureSet, &mask, true) {
		return MsgPatPatternTooComplex
	}
	for auxCount := PatternDFAStart; auxCount <= statesUsed; auxCount++ {
		dtac := &dfaTablePointer.States[auxCount]
		if dtac.NFAAttributes.EquivSet[middleContextStart] &&
			bitsetIsEmpty(bitsetDifference(dtac.NFAAttributes.EquivSet, mask)) {
			dtac.LeftTransition = true
		}
	}

	// Create auxSet for middle context range
	var auxSet [MaxNFAStateRange + 1]bool
	for i := middleContextStart; i <= rightContextStart && i <= MaxNFAStateRange; i++ {
		if closureSet[i] {
			auxSet[i] = true
		}
	}

	for auxCount2 := PatternDFAStart; auxCount2 <= statesUsed; auxCount2++ {
		if dfaTablePointer.States[auxCount2].LeftTransition {
			auxTranPtr2 := dfaTablePointer.States[auxCount2].Transitions
			for auxTranPtr2 != nil {
				state := auxTranPtr2.AcceptNextState
				if state > auxCount2 {
					auxTranPtr := dfaTablePointer.States[state].Transitions
					found := false
					for auxTranPtr != nil && !found {
						if auxTranPtr.AcceptNextState == state {
							found = true
						} else {
							auxTranPtr = auxTranPtr.NextTransition
						}
					}
					if found {
						dfaTablePointer.States[state].LeftContextCheck = true
						for auxCount := middleContextStart; auxCount <= rightContextStart; auxCount++ {
							if nfaTable[auxCount].Indefinite &&
								auxSet[auxCount] &&
								dfaTablePointer.States[state].NFAAttributes.EquivSet[auxCount] {
								dfaTablePointer.States[state].LeftContextCheck = false
							}
						}
					}
				}
				auxTranPtr2 = auxTranPtr2.NextTransition
			}
		}
	}

	// Find all end of middle context states
	if !epsilonAndMask(nfaTable, rightContextStart, &closureSet, &mask, true) {
		return MsgPatPatternTooComplex
	}
	for auxCount := 0; auxCount <= statesUsed; auxCount++ {
		dtac := &dfaTablePointer.States[auxCount]
		if dtac.NFAAttributes.EquivSet[rightContextStart] &&
			bitsetIsEmpty(bitsetDifference(dtac.NFAAttributes.EquivSet, mask)) {
			dtac.RightTransition = true
		}
	}

	dfaTablePointer.StatesUsed = statesUsed

	return nil
}
