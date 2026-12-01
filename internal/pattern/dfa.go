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

package pattern

import (
	"slices"

	"ludwig-go/internal/text"
)

// acceptSetPartition represents a partition of an accept set
type acceptSetPartition struct {
	acceptSetPartition charSet
	nfaTransitionList  nfaAttributes
	flink              *acceptSetPartition
	blink              *acceptSetPartition
}

// closureKill frees the equiv_list in a closure
func closureKill(closure *nfaAttributes) {
	closure.EquivList = nil
}

// transitionDrop releases a transition list. Dropping the head is enough:
// the rest of the list becomes unreachable.
func transitionDrop(state *dfaState) {
	state.Transitions = nil
}

// Release releases a DFA table. It returns nil, which the caller
// should assign back:
//
//	frame.EqsPatternPtr = Release(frame.EqsPatternPtr)
func Release(table *Table) *Table {
	if table != nil {
		table.clearStates()
	}
	return nil
}

// clearStates releases the transitions and closures of every state in use.
func (table *Table) clearStates() {
	for count := 0; count <= table.StatesUsed && count < len(table.States); count++ {
		transitionDrop(&table.States[count])
		closureKill(&table.States[count].NFAAttributes)
	}
}

// NewTable returns table ready for patternDefinition,
// reusing it if it is not nil and allocating one otherwise. States is sized
// to the full state range so that Convert can take scratch pointers into it.
func NewTable(table *Table, patternDefinition Definition) *Table {
	if table != nil {
		table.clearStates()
		table.StatesUsed = 0
	} else {
		table = &Table{}
	}
	table.States = make([]dfaState, maxDFAStateRange+1)
	table.Definition = patternDefinition
	return table
}

// Helper functions for PatternDFAConvert

// epsilonClosures computes the epsilon closure of a state set
func epsilonClosures(
	nfaTable *NFATable,
	stateSet *nfaAttributes,
	closure *nfaAttributes,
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
			if nta.FirstOut != patternNull {
				if !closure.EquivSet[nta.FirstOut] {
					if !pushStack(nta.FirstOut) {
						return false
					}
				}
			}
			if nta.SecondOut != patternNull {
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
		closure.EquivSet[patternDFAFail] = true
	}
	return true
}

// epsilonAndMask computes epsilon closure and mask for a state
func epsilonAndMask(
	nfaTable *NFATable,
	state int,
	closureSet *[maxNFAStateRange + 1]bool,
	mask *[maxNFAStateRange + 1]bool,
	maxim bool,
) bool {
	var transitionSet nfaAttributes

	auxEltPtr := &stateElt{}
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
		auxElt = maxNFAStateRange // the elt corr to M-C is always present
		for !(*closureSet)[auxElt] {
			auxElt--
		}
		for i := 0; i <= auxElt; i++ {
			mask[i] = true
		}
	} else {
		auxElt = patternNFAStart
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

func bitsetClear(set *[maxNFAStateRange + 1]bool) {
	for i := range set {
		set[i] = false
	}
}

func bitsetEqualsNFA(set1 [maxNFAStateRange + 1]bool, set2 [maxNFAStateRange + 1]bool) bool {
	for i := range set1 {
		if set1[i] != set2[i] {
			return false
		}
	}
	return true
}

func bitsetDifference(set1 [maxNFAStateRange + 1]bool, set2 [maxNFAStateRange + 1]bool) [maxNFAStateRange + 1]bool {
	var result [maxNFAStateRange + 1]bool
	for i := range set1 {
		result[i] = set1[i] && !set2[i]
	}
	return result
}

func bitsetIsEmpty(set [maxNFAStateRange + 1]bool) bool {
	for _, v := range set {
		if v {
			return false
		}
	}
	return true
}

// Convert builds in dfaTablePointer the DFA equivalent to the NFA
// that PatternParser described with nfa, and marks the states the recognizer
// needs to find the edges of the middle context. Conversion can take a
// while on a complex pattern, so it abandons the table and fails if
// interrupted reports that the user has pressed the interrupt key.
func Convert(
	nfaTable *NFATable,
	dfaTablePointer *Table,
	nfa NFA,
	interrupted func() bool,
) error {
	nfaStart, nfaEnd := nfa.start, nfa.finalState
	middleContextStart, rightContextStart := nfa.leftContextEnd, nfa.middleContextEnd
	var statesUsed int
	var dfaStart int

	// patternNewDFA creates a new DFA state, returning its position.
	patternNewDFA := func(equivalentSet *nfaAttributes) (int, bool) {
		if statesUsed >= maxDFAStateRange {
			return 0, false
		}
		statesUsed++
		dts := &dfaTablePointer.States[statesUsed]
		dts.NFAAttributes = *equivalentSet
		dts.NFAAttributes.EquivList = nil
		for i := 0; i <= maxNFAStateRange; i++ {
			if equivalentSet.EquivSet[i] {
				auxElt := &stateElt{}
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
	dfaSearch := func(stateHead [maxNFAStateRange + 1]bool) (int, bool) {
		for i := 0; i <= statesUsed; i++ {
			if bitsetEqualsNFA(stateHead, dfaTablePointer.States[i].NFAAttributes.EquivSet) {
				return i, true
			}
		}
		return 0, false
	}

	// patternAddDFA adds a DFA transition
	patternAddDFA := func(
		transferState nfaAttributes,
		acceptSet charSet,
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
		auxTransition := &transition{}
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
	dtk := &dfaTablePointer.States[patternDFAKill]
	dtk.Transitions = nil
	dtk.Marked = true
	bitsetClear(&dtk.NFAAttributes.EquivSet)
	dtk.PatternStart = false
	dtk.LeftTransition = false
	dtk.RightTransition = false
	dtk.LeftContextCheck = false
	dtk.FinalAccept = false

	// Initialize DFA fail state
	dtfail := &dfaTablePointer.States[patternDFAFail]
	dtfail.Transitions = nil
	dtfail.Marked = true
	dtfail.NFAAttributes.EquivSet[patternDFAFail] = true
	dtfail.PatternStart = false
	dtfail.LeftTransition = false
	dtfail.RightTransition = false
	dtfail.LeftContextCheck = false
	dtfail.FinalAccept = false

	// Build initial state
	statesUsed = 1
	auxElt := &stateElt{}
	auxElt.NextElt = nil
	auxElt.StateElt = nfaStart
	var transitionSet nfaAttributes
	transitionSet.EquivList = auxElt
	transitionSet.EquivSet[nfaStart] = true
	var auxClosure nfaAttributes
	if !epsilonClosures(nfaTable, &transitionSet, &auxClosure) {
		return msgPatPatternTooComplex
	}
	var ok bool
	if dfaStart, ok = patternNewDFA(&auxClosure); !ok {
		return msgPatPatternTooComplex
	}

	for currentState, more := unmarkedStates(); more; currentState, more = unmarkedStates() {
		if interrupted() {
			dfaTablePointer.Definition.Length = 0 // invalidate the table
			return msgPatPatternTooComplex
		}
		killSet := rangeCharSet(0, text.MaxSetRange)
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
				partitionPtr.nfaTransitionList.EquivList = &stateElt{}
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
		dtc2.Transitions = &transition{}
		dtc2.Transitions.AcceptNextState = patternDFAKill
		dtc2.Transitions.StartFlag = false
		dtc2.Transitions.NextTransition = nil
		// The kill transition is created first and patternAddDFA prepends the
		// real transitions, so it is searched last and only catches input no
		// partition accepts.
		dtc2.Transitions.TransitionAcceptSet = killSet

		for partitionPtr != nil {
			var transferState nfaAttributes
			auxPartitionPtr := partitionPtr
			if !epsilonClosures(nfaTable, &auxPartitionPtr.nfaTransitionList, &transferState) {
				return msgPatPatternTooComplex
			}
			if !patternAddDFA(transferState, auxPartitionPtr.acceptSetPartition, currentState) {
				return msgPatPatternTooComplex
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
	incomingTranPtr := dfaTablePointer.States[patternDFAStart].Transitions
	for incomingTranPtr != nil {
		if (incomingTranPtr.AcceptNextState != patternDFAKill) &&
			(incomingTranPtr.AcceptNextState != patternDFAFail) &&
			!dfaTablePointer.States[incomingTranPtr.AcceptNextState].FinalAccept {
			dtans := &dfaTablePointer.States[incomingTranPtr.AcceptNextState]
			dtans.PatternStart = true
			killTranPtr := dtans.Transitions
			for (killTranPtr != nil) && (killTranPtr.AcceptNextState != patternDFAKill) {
				killTranPtr = killTranPtr.NextTransition
			}
			if killTranPtr != nil {
				auxTransitionSet := incomingTranPtr.TransitionAcceptSet.Intersection(
					killTranPtr.TransitionAcceptSet,
				)
				if !auxTransitionSet.Empty() {
					auxTranPtr := &transition{}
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
	var closureSet [maxNFAStateRange + 1]bool
	var mask [maxNFAStateRange + 1]bool
	if !epsilonAndMask(nfaTable, middleContextStart, &closureSet, &mask, true) {
		return msgPatPatternTooComplex
	}
	for auxCount := patternDFAStart; auxCount <= statesUsed; auxCount++ {
		dtac := &dfaTablePointer.States[auxCount]
		if dtac.NFAAttributes.EquivSet[middleContextStart] &&
			bitsetIsEmpty(bitsetDifference(dtac.NFAAttributes.EquivSet, mask)) {
			dtac.LeftTransition = true
		}
	}

	// Create auxSet for middle context range
	var auxSet [maxNFAStateRange + 1]bool
	for i := middleContextStart; i <= rightContextStart && i <= maxNFAStateRange; i++ {
		if closureSet[i] {
			auxSet[i] = true
		}
	}

	for auxCount2 := patternDFAStart; auxCount2 <= statesUsed; auxCount2++ {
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
		return msgPatPatternTooComplex
	}
	for auxCount := 0; auxCount <= statesUsed; auxCount++ {
		dtac := &dfaTablePointer.States[auxCount]
		if dtac.NFAAttributes.EquivSet[rightContextStart] &&
			bitsetIsEmpty(bitsetDifference(dtac.NFAAttributes.EquivSet, mask)) {
			dtac.RightTransition = true
		}
	}

	dfaTablePointer.StatesUsed = statesUsed
	// Copy rather than reslice, so the full-range backing array is freed.
	dfaTablePointer.States = slices.Clone(dfaTablePointer.States[:statesUsed+1])

	return nil
}
