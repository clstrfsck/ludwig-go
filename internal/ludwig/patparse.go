/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         PATPARSE
//
// Description:  This is the parser for the pattern matcher for EQS, Get
//               and Replace.

package ludwig

// Predefined accept sets for pattern parsing
var (
	quotedSet = func() [MaxSetRange + 1]bool {
		var s [MaxSetRange + 1]bool
		s[TpdLit] = true
		s[TpdExact] = true
		return s
	}()

	delimitedSet = func() [MaxSetRange + 1]bool {
		var s [MaxSetRange + 1]bool
		s[PatternKStar] = true
		for d := byte('0'); d <= '9'; d++ {
			s[d] = true
		}
		s[PatternLRangeDelim] = true
		s[PatternPlus] = true
		return s
	}()

	charsetsSet = func() [MaxSetRange + 1]bool {
		var s [MaxSetRange + 1]bool
		s['s'] = true
		s['S'] = true
		s['a'] = true
		s['A'] = true
		s['c'] = true
		s['C'] = true
		s['l'] = true
		s['L'] = true
		s['u'] = true
		s['U'] = true
		s['n'] = true
		s['N'] = true
		s['p'] = true
		s['P'] = true
		return s
	}()

	positionalsSet = func() [MaxSetRange + 1]bool {
		var s [MaxSetRange + 1]bool
		s['<'] = true
		s['>'] = true
		s['{'] = true
		s['}'] = true
		s['^'] = true
		return s
	}()

	chAndPosSet = func() [MaxSetRange + 1]bool {
		var s [MaxSetRange + 1]bool
		for i := range s {
			s[i] = charsetsSet[i] || positionalsSet[i]
		}
		return s
	}()

	syntaxSet = func() [MaxSetRange + 1]bool {
		var s [MaxSetRange + 1]bool
		chars := []byte{
			TpdSpan, TpdPrompt, TpdExact, TpdLit,
			PatternLParen, PatternLRangeDelim, PatternKStar, PatternPlus,
			PatternNegate, PatternMark, PatternEquals, PatternModified,
			'0', '1', '2', '3', '4', '5', '6', '7', '8', '9',
			PatternDefineSetU, PatternDefineSetL,
			'a', 'b', 'c', 'e', 'f', 'g', 'h', 'i', 'j', 'k', 'l', 'm',
			'n', 'o', 'p', 'q', 'r', 's', 't', 'u', 'v', 'w', 'x', 'y', 'z',
			'A', 'B', 'C', 'E', 'F', 'G', 'H', 'I', 'J', 'K', 'L', 'M',
			'N', 'O', 'P', 'Q', 'R', 'S', 'T', 'U', 'V', 'W', 'X', 'Y', 'Z',
			'{', '}', '<', '>', '^',
		}
		for _, ch := range chars {
			s[ch] = true
		}
		return s
	}()

	// These retain Ludwig's original ASCII meanings for compatibility rather
	// than Unicode character classes.
	spaceSet       = SingletonCharSet(' ')
	lowerSet       = RangeCharSet('a', 'z')
	upperSet       = RangeCharSet('A', 'Z')
	alphaSet       = lowerSet.Union(upperSet)
	numericSet     = RangeCharSet('0', '9')
	printableSet   = RangeCharSet(' ', '~')
	punctuationSet = func() CharSet {
		var s CharSet
		for _, ch := range "!\"'(),.:;?`" {
			s.Add(int(ch))
		}
		return s
	}()
)

// PatternNFA locates a parsed pattern within its NFA table. A pattern has
// left, middle and right contexts laid end to end: Start..LeftContextEnd,
// LeftContextEnd..MiddleContextEnd and MiddleContextEnd..FinalState.
type PatternNFA struct {
	Start            int
	LeftContextEnd   int
	MiddleContextEnd int
	FinalState       int
	StatesUsed       int
}

// PatternParser parses pattern into nfaTable and records its canonical text
// in patternDefinition, so callers can tell when a pattern is unchanged.
func PatternParser(
	frame *Frame,
	pattern *TPar,
	nfaTable *NFATable,
	patternDefinition *PatternDef,
) (PatternNFA, error) {
	var nfa PatternNFA
	var firstPatternEnd int
	var parseCount int
	// parseErr is the first error found; the nested helpers cannot return
	// early, so they record it here.
	var parseErr error

	// patternNewNFA allocates a new NFA state
	patternNewNFA := func() (int, bool) {
		if nfa.StatesUsed < MaxNFAStateRange {
			newNfa := nfa.StatesUsed
			nfaTable[nfa.StatesUsed].Fail = false
			nfaTable[nfa.StatesUsed].Indefinite = false
			nfa.StatesUsed++
			return newNfa, true
		}
		parseErr = MsgPatPatternTooComplex
		return 0, false
	}

	// patternDuplicateNFA duplicates an NFA path
	patternDuplicateNFA := func(copyThisStart, copyThisFinish, currentState int, duplicateFinish *int) bool {
		offset := (currentState - copyThisStart) + 1
		if (nfa.StatesUsed + offset) > MaxNFAStateRange {
			parseErr = MsgPatPatternTooComplex
			return false
		}
		duplicateStart := nfa.StatesUsed

		for aux := copyThisStart; aux <= copyThisFinish; aux++ {
			auxState, ok := patternNewNFA()
			if !ok {
				return false
			}
			nfaTable[auxState].Fail = nfaTable[aux].Fail
			if !nfaTable[auxState].Fail {
				nfaTable[auxState].EpsilonOut = nfaTable[aux].EpsilonOut
				if nfaTable[auxState].EpsilonOut {
					if nfaTable[aux].FirstOut == PatternNull {
						nfaTable[auxState].FirstOut = nfaTable[aux].FirstOut
					} else {
						nfaTable[auxState].FirstOut = nfaTable[aux].FirstOut + offset
					}
					if nfaTable[aux].SecondOut == PatternNull {
						nfaTable[auxState].SecondOut = nfaTable[aux].SecondOut
					} else {
						nfaTable[auxState].SecondOut = nfaTable[aux].SecondOut + offset
					}
				} else {
					if nfaTable[aux].NextState == PatternNull {
						nfaTable[auxState].NextState = nfaTable[aux].NextState
					} else {
						nfaTable[auxState].NextState = nfaTable[aux].NextState + offset
					}
					nfaTable[auxState].AcceptSet = nfaTable[aux].AcceptSet
				}
			}
			nfaTable[currentState].EpsilonOut = true
			nfaTable[currentState].FirstOut = duplicateStart
		}
		*duplicateFinish = nfa.StatesUsed - 1
		return true
	}

	// patternGetch reads next character from pattern
	patternGetch := func(parseCount *int, ch *byte, inString *TPar) bool {
		if parseErr != nil {
			return false
		}
		result := true
		if *parseCount < inString.Len {
			(*parseCount)++
			*ch = inString.Str.Get(*parseCount)
			patternDefinition.Length++
			if patternDefinition.Length > MaxStrLen {
				parseErr = MsgPatPatternTooComplex
				return false
			}
			patternDefinition.Strng.Set(patternDefinition.Length, *ch)
		} else {
			*ch = 0 // null
			result = false
		}
		return result
	}

	// patternGetnumb reads a number from pattern
	patternGetnumb := func(parseCount *int, number *int, ch *byte, inString *TPar) bool {
		auxBool := patternGetch(parseCount, ch, inString)
		result := auxBool && (*ch >= '0' && *ch <= '9')

		*number = 0
		for auxBool && (*ch >= '0' && *ch <= '9') {
			*number = (*number * 10) + int(*ch-'0')
			auxBool = patternGetch(parseCount, ch, inString)
		}
		if auxBool {
			(*parseCount)--
		}
		return result
	}

	// Forward declarations for mutually recursive functions
	var patternCompound func(first int, finish *int, parseCount *int, inString *TPar, patCh *byte, depth int) bool
	var patternPattern func(first int, finish *int, parseCount *int, inString *TPar, patCh *byte, depth int) bool

	// patternPattern is the main pattern parsing function
	patternPattern = func(first int, finish *int, parseCount *int, inString *TPar, patCh *byte, depth int) bool {
		var leadingParam PatternParamKind
		var aux, auxCount, temporary int
		var delimiter, auxCh1, auxCh2, auxPatCh byte
		derefSpan := TPar{Str: NewBlankStr(MaxStrLen)}
		var tparSort Commands
		var currentState, auxState, beginState int
		var endOfInput, negate, noDereference bool
		var rangePatch, rangeStart, rangeEnd int
		var auxi int
		var rangeIndefinite bool

		// patternRangeDelimgen processes range delimiters
		patternRangeDelimgen := func(rangePatch, rangeStart, rangeEnd *int, rangeIndefinite *bool, leadingParam *PatternParamKind) bool {
			*rangeIndefinite = false
			*leadingParam = PatternRange
			switch *patCh {
			case PatternKStar:
				*rangeStart = 0
				*rangeEnd = 0
				*rangeIndefinite = true
			case PatternPlus:
				*rangeStart = 1
				*rangeEnd = 0
				*rangeIndefinite = true
			case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
				(*parseCount)--
				patternGetnumb(parseCount, rangeStart, patCh, inString)
				*rangeEnd = *rangeStart
			case PatternLRangeDelim:
				if !patternGetch(parseCount, patCh, inString) {
					if parseErr == nil {
						parseErr = MsgPatNoMatchingDelim
					}
					return false
				}
				if *patCh >= '0' && *patCh <= '9' {
					(*parseCount)--
					_ = patternGetnumb(parseCount, rangeStart, patCh, inString)
					_ = patternGetch(parseCount, patCh, inString)
					if parseErr != nil {
						return false
					}
				} else {
					*rangeStart = 0
				}
				if *patCh == PatternComma {
					if !patternGetch(parseCount, patCh, inString) {
						if parseErr == nil {
							parseErr = MsgPatNoMatchingDelim
						}
						return false
					}
				} else {
					if parseErr == nil {
						parseErr = MsgPatErrorInRange
					}
					return false
				}
				if *patCh >= '0' && *patCh <= '9' {
					(*parseCount)--
					_ = patternGetnumb(parseCount, rangeEnd, patCh, inString)
					_ = patternGetch(parseCount, patCh, inString)
					if parseErr != nil {
						return false
					}
				} else {
					*rangeIndefinite = true
					*rangeEnd = 0
				}
				if *patCh != PatternRRangeDelim {
					parseErr = MsgPatNoMatchingDelim
					return false
				}
			}
			if *rangeStart == 0 {
				firstOut, ok := patternNewNFA()
				if !ok {
					return false
				}
				*rangePatch = currentState
				nfaTable[*rangePatch].EpsilonOut = true
				nfaTable[*rangePatch].FirstOut = firstOut
				nfaTable[*rangePatch].SecondOut = PatternNull
				currentState = firstOut
			} else {
				*rangePatch = PatternNull
			}
			return true
		}

		// patternRangeBuild builds a range pattern
		patternRangeBuild := func(rangeStart, rangeEnd, rangePatch int, indefinite bool) bool {
			endState := currentState
			indefinitePatch := beginState
			divertPtr := rangePatch

			nfaTable[currentState].EpsilonOut = true
			nfaTable[currentState].FirstOut = PatternNull
			nfaTable[currentState].SecondOut = PatternNull

			for aux := 2; aux <= rangeStart; aux++ {
				indefinitePatch = currentState
				if !patternDuplicateNFA(beginState, endState, currentState, &currentState) {
					return false
				}
			}

			if rangeStart > 0 {
				rangeStart--
			}

			for aux := rangeStart + 2; aux <= rangeEnd; aux++ {
				nfaTable[currentState].SecondOut = divertPtr
				divertPtr = currentState
				if !patternDuplicateNFA(beginState, endState, currentState, &currentState) {
					return false
				}
			}

			nfaTable[currentState].SecondOut = PatternNull

			for divertPtr != PatternNull {
				auxPtr := nfaTable[divertPtr].SecondOut
				nfaTable[divertPtr].SecondOut = currentState
				divertPtr = auxPtr
			}

			if indefinite {
				nfaTable[currentState].EpsilonOut = true
				nfaTable[currentState].FirstOut = indefinitePatch
				secondOut, ok := patternNewNFA()
				if !ok {
					return false
				}
				nfaTable[currentState].SecondOut = secondOut
				currentState = secondOut
				nfaTable[indefinitePatch].Indefinite = true
			}
			return true
		}

		derefSpan.Nxt = nil
		derefSpan.Con = nil

		if depth > PatternMaxDepth {
			parseErr = MsgPatPatternTooComplex
			return false
		}

		currentState = first
		endOfInput = false

		for !endOfInput && (*patCh == PatternSpace) {
			endOfInput = !patternGetch(parseCount, patCh, inString)
		}
		if parseErr != nil {
			return false
		}

		for (*patCh != PatternComma && *patCh != PatternRParen && *patCh != PatternBar) && !endOfInput {
			if !syntaxSet[*patCh] {
				parseErr = MsgPatIllegalSymbol
				return false
			}

			switch *patCh {
			case TpdSpan, TpdPrompt:
				delimiter = *patCh
				derefTpar := TPar{Str: NewBlankStr(MaxStrLen)}
				aux = 0
				if !patternGetch(parseCount, patCh, inString) {
					if parseErr == nil {
						parseErr = MsgPatNoMatchingDelim
					}
					return false
				}
				for *patCh != delimiter {
					aux++
					derefTpar.Str.Set(aux, *patCh)
					if !patternGetch(parseCount, patCh, inString) {
						if parseErr == nil {
							parseErr = MsgPatNoMatchingDelim
						}
						return false
					}
				}
				patternDefinition.Length = patternDefinition.Length - (aux + 2)
				tparSort = CmdPatternDummyPattern
				derefTpar.Len = aux
				derefTpar.Dlm = delimiter
				if err := TparGet1(frame, &derefTpar, tparSort, &derefSpan); err != nil {
					parseErr = err
					return false
				}

				if quotedSet[derefSpan.Dlm] {
					// Insert quote at beginning: shift string right and add delimiters
					for i := derefSpan.Len; i >= 1; i-- {
						derefSpan.Str.Set(i+1, derefSpan.Str.Get(i))
					}
					derefSpan.Len += 2
					derefSpan.Str.Set(derefSpan.Len, derefSpan.Dlm)
					derefSpan.Str.Set(1, derefSpan.Dlm)
				}
				auxCount = 0
				if patternGetch(&auxCount, &auxPatCh, &derefSpan) {
					if !patternCompound(currentState, &currentState, &auxCount, &derefSpan, &auxPatCh, depth+1) {
						return false
					}
					if (auxCount != derefSpan.Len) || (derefSpan.Str.Get(auxCount) == PatternComma) {
						parseErr = MsgPatErrorInSpan
						return false
					}
				} else if parseErr != nil {
					return false
				}

			case TpdExact, TpdLit, PatternLParen, PatternLRangeDelim, PatternKStar, PatternPlus,
				PatternNegate, PatternMark, PatternEquals, PatternModified,
				'0', '1', '2', '3', '4', '5', '6', '7', '8', '9',
				PatternDefineSetU, PatternDefineSetL,
				'a', 'b', 'c', 'e', 'f', 'g', 'h', 'i', 'j', 'k', 'l', 'm',
				'n', 'o', 'p', 'q', 'r', 's', 't', 'u', 'v', 'w', 'x', 'y', 'z',
				'A', 'B', 'C', 'E', 'F', 'G', 'H', 'I', 'J', 'K', 'L', 'M',
				'N', 'O', 'P', 'Q', 'R', 'S', 'T', 'U', 'V', 'W', 'X', 'Y', 'Z',
				'{', '}', '<', '>', '^':

				leadingParam = NullParam
				if delimitedSet[*patCh] {
					if !patternRangeDelimgen(&rangePatch, &rangeStart, &rangeEnd, &rangeIndefinite, &leadingParam) {
						return false
					}
					if !patternGetch(parseCount, patCh, inString) {
						if parseErr == nil {
							parseErr = MsgPatPrematurePatternEnd
						}
						return false
					}
					beginState = currentState
				}

				switch *patCh {
				case TpdExact, TpdLit:
					auxCh1 = *patCh
					auxCount = *parseCount
					if !patternGetch(parseCount, patCh, inString) {
						if parseErr == nil {
							parseErr = MsgPatNoMatchingDelim
						}
						return false
					}
					if *patCh == TpdSpan || *patCh == TpdPrompt {
						noDereference = false
						delimiter = *patCh
						derefTpar := TPar{Str: NewBlankStr(MaxStrLen)}
						aux = 0
						for {
							if !patternGetch(parseCount, patCh, inString) {
								if parseErr == nil {
									parseErr = MsgPatNoMatchingDelim
								}
								return false
							}
							aux++
							derefTpar.Str.Set(aux, *patCh)
							if *patCh == auxCh1 {
								break
							}
						}
						if aux >= 2 {
							if derefTpar.Str.Get(aux-1) == delimiter {
								patternDefinition.Length -= (aux + 2)
								tparSort = CmdPatternDummyText
								derefTpar.Len = aux - 2
								derefTpar.Dlm = delimiter
								if err := TparGet1(frame, &derefTpar, tparSort, &derefSpan); err != nil {
									parseErr = err
									return false
								}
								// Insert quote at beginning: shift string right and add delimiters
								for i := derefSpan.Len; i >= 1; i-- {
									derefSpan.Str.Set(i+1, derefSpan.Str.Get(i))
								}
								derefSpan.Len += 2
								derefSpan.Str.Set(derefSpan.Len, auxCh1)
								derefSpan.Str.Set(1, auxCh1)
								auxCount = 0
								if patternGetch(&auxCount, &auxPatCh, &derefSpan) {
									if !patternPattern(currentState, &currentState, &auxCount, &derefSpan, &auxPatCh, depth+1) {
										return false
									}
								} else if parseErr != nil {
									return false
								}
							} else {
								*patCh = delimiter
								patternDefinition.Length += (aux + 2)
								*parseCount = auxCount + 1
								noDereference = true
							}
						} else {
							*patCh = delimiter
							patternDefinition.Length += (aux + 2)
							*parseCount = auxCount + 1
							noDereference = true
						}
					} else {
						noDereference = true
					}

					if noDereference {
						if auxCh1 == TpdExact {
							for *patCh != TpdExact {
								nfaTable[currentState].EpsilonOut = false
								nfaTable[currentState].AcceptSet = SingletonCharSet(int(*patCh))
								nextState, ok := patternNewNFA()
								if !ok {
									return false
								}
								nfaTable[currentState].NextState = nextState
								currentState = nextState
								if !patternGetch(parseCount, patCh, inString) {
									if parseErr == nil {
										parseErr = MsgPatNoMatchingDelim
									}
									return false
								}
							}
						} else {
							for *patCh != TpdLit {
								nfaTable[currentState].EpsilonOut = false
								if *patCh >= 'a' && *patCh <= 'z' {
									nfaTable[currentState].AcceptSet = SingletonCharSet(int(*patCh)).
										Union(SingletonCharSet(int(ChToUpper(*patCh))))
								} else if *patCh >= 'A' && *patCh <= 'Z' {
									nfaTable[currentState].AcceptSet = SingletonCharSet(int(*patCh)).
										Union(SingletonCharSet(int(ChToLower(*patCh))))
								} else {
									nfaTable[currentState].AcceptSet = SingletonCharSet(int(*patCh))
								}
								nextState, ok := patternNewNFA()
								if !ok {
									return false
								}
								nfaTable[currentState].NextState = nextState
								currentState = nextState
								if !patternGetch(parseCount, patCh, inString) {
									if parseErr == nil {
										parseErr = MsgPatNoMatchingDelim
									}
									return false
								}
							}
						}
					}

				case PatternLParen:
					patternGetch(parseCount, patCh, inString)
					if parseErr != nil {
						return false
					}
					if !patternCompound(currentState, &auxState, parseCount, inString, patCh, depth+1) {
						return false
					}
					currentState = auxState
					if *patCh != PatternRParen {
						parseErr = MsgPatNoMatchingDelim
						return false
					}

				case PatternMark:
					if patternGetnumb(parseCount, &auxi, patCh, inString) {
						if (auxi == 0) || (auxi > MaxUserMarkNumber) {
							parseErr = MsgPatIllegalMarkNumber
							return false
						}
						nfaTable[currentState].EpsilonOut = false
						nfaTable[currentState].AcceptSet = SingletonCharSet(auxi + PatternMarksStart)
						nextState, ok := patternNewNFA()
						if !ok {
							return false
						}
						nfaTable[currentState].NextState = nextState
						currentState = nextState
					} else {
						if parseErr == nil {
							parseErr = MsgPatIllegalMarkNumber
						}
						return false
					}

				case PatternEquals, PatternModified:
					nfaTable[currentState].EpsilonOut = false
					if *patCh == PatternEquals {
						nfaTable[currentState].AcceptSet = SingletonCharSet(PatternMarksEquals)
					} else {
						nfaTable[currentState].AcceptSet = SingletonCharSet(PatternMarksModified)
					}
					nextState, ok := patternNewNFA()
					if !ok {
						return false
					}
					nfaTable[currentState].NextState = nextState
					currentState = nextState

				default:
					negate = false
					if *patCh == PatternNegate {
						negate = true
						if !patternGetch(parseCount, patCh, inString) {
							if parseErr == nil {
								parseErr = MsgPatPrematurePatternEnd
							}
							return false
						}
					}

					if (*patCh == PatternDefineSetU) || (*patCh == PatternDefineSetL) {
						var auxSet CharSet
						if !patternGetch(parseCount, patCh, inString) {
							if parseErr == nil {
								parseErr = MsgPatPrematurePatternEnd
							}
							return false
						}
						delimiter = *patCh
						temporary = patternDefinition.Length
						patternDefinition.Strng.Set(temporary, 0)

						if delimiter == TpdSpan || delimiter == TpdPrompt {
							derefTpar := TPar{
								Str: NewBlankStr(MaxStrLen),
								Dlm: delimiter,
							}
							if !patternGetch(parseCount, patCh, inString) {
								if parseErr == nil {
									parseErr = MsgPatPrematurePatternEnd
								}
								return false
							}
							aux = 0
							for *patCh != delimiter {
								aux++
								derefTpar.Str.Set(aux, *patCh)
								if !patternGetch(parseCount, patCh, inString) {
									if parseErr == nil {
										parseErr = MsgPatNoMatchingDelim
									}
									return false
								}
							}
							patternDefinition.Length -= (aux + 1)
							derefTpar.Len = aux
							if err := TparGet1(frame, &derefTpar, tparSort, &derefSpan); err != nil {
								parseErr = err
								return false
							}
						} else {
							aux = 0
							if !patternGetch(parseCount, patCh, inString) {
								if parseErr == nil {
									parseErr = MsgPatPrematurePatternEnd
								}
								return false
							}
							patternDefinition.Strng.Set(patternDefinition.Length, 0)
							for *patCh != delimiter {
								aux++
								derefSpan.Str.Set(aux, *patCh)
								if !patternGetch(parseCount, patCh, inString) {
									if parseErr == nil {
										parseErr = MsgPatNoMatchingDelim
									}
									return false
								}
							}
							derefSpan.Len = aux
						}

						auxSet.Clear()
						aux = 1
						for aux <= derefSpan.Len {
							auxCh1 = derefSpan.Str.Get(aux)
							auxCh2 = auxCh1
							aux++
							if aux+2 <= derefSpan.Len {
								if (derefSpan.Str.Get(aux) == '.') && (derefSpan.Str.Get(aux+1) == '.') {
									auxCh2 = derefSpan.Str.Get(aux + 2)
									aux += 3
								}
							}
							auxSet.AddRange(int(auxCh1), int(auxCh2))
						}

						for auxCount = 1; auxCount <= derefSpan.Len; auxCount++ {
							patternDefinition.Strng.Set(temporary+auxCount, derefSpan.Str.Get(auxCount))
						}
						patternDefinition.Length = temporary + derefSpan.Len + 1
						patternDefinition.Strng.Set(patternDefinition.Length, 0)
						if negate {
							auxSet = RangeCharSet(PatternAlphaStart, MaxSetRange).Difference(auxSet)
						}
						nfaTable[currentState].EpsilonOut = false
						nfaTable[currentState].AcceptSet = auxSet
						nextState, ok := patternNewNFA()
						if !ok {
							return false
						}
						nfaTable[currentState].NextState = nextState
						currentState = nextState

					} else if chAndPosSet[*patCh] {
						nfaTable[currentState].EpsilonOut = false
						if positionalsSet[*patCh] {
							if negate {
								parseErr = MsgPatIllegalParameter
								return false
							}
							nfaTable[currentState].AcceptSet.Clear()
							switch *patCh {
							case '<':
								nfaTable[currentState].AcceptSet.Add(PatternBegLine)
							case '>':
								nfaTable[currentState].AcceptSet.Add(PatternEndLine)
							case '{':
								nfaTable[currentState].AcceptSet.Add(PatternLeftMargin)
							case '}':
								nfaTable[currentState].AcceptSet.Add(PatternRightMargin)
							case '^':
								nfaTable[currentState].AcceptSet.Add(PatternDotColumn)
							}
						} else {
							upperCh := ChToUpper(*patCh)
							switch upperCh {
							case 'S':
								nfaTable[currentState].AcceptSet = spaceSet
							case 'C':
								nfaTable[currentState].AcceptSet = printableSet
							case 'A':
								nfaTable[currentState].AcceptSet = alphaSet
							case 'L':
								nfaTable[currentState].AcceptSet = lowerSet
							case 'U':
								nfaTable[currentState].AcceptSet = upperSet
							case 'N':
								nfaTable[currentState].AcceptSet = numericSet
							case 'P':
								nfaTable[currentState].AcceptSet = punctuationSet
							}
							if negate {
								nfaTable[currentState].AcceptSet = RangeCharSet(PatternAlphaStart, MaxSetRange).Difference(nfaTable[currentState].AcceptSet)
							}
						}
						nextState, ok := patternNewNFA()
						if !ok {
							return false
						}
						nfaTable[currentState].NextState = nextState
						currentState = nextState
					} else {
						parseErr = MsgPatSetNotDefined
						return false
					}
				}

				if leadingParam == PatternRange {
					nfaTable[currentState].EpsilonOut = true
					nfaTable[currentState].FirstOut = PatternNull
					if !patternRangeBuild(rangeStart, rangeEnd, rangePatch, rangeIndefinite) {
						return false
					}
				}
			}

			for {
				endOfInput = !patternGetch(parseCount, patCh, inString)
				if endOfInput || (*patCh != PatternSpace) {
					break
				}
			}
			if parseErr != nil {
				return false
			}
		}
		*finish = currentState
		return true
	}

	// patternCompound handles compound patterns (with alternatives)
	patternCompound = func(first int, finish *int, parseCount *int, inString *TPar, patCh *byte, depth int) bool {
		var compoundFinish int
		var currentEStart int

		if depth > PatternMaxDepth {
			parseErr = MsgPatPatternTooComplex
			return false
		}

		currentEStart = first
		nfaTable[currentEStart].EpsilonOut = true
		nfaTable[currentEStart].SecondOut = PatternNull
		firstOut, ok := patternNewNFA()
		if !ok {
			return false
		}
		nfaTable[currentEStart].FirstOut = firstOut
		if !patternPattern(nfaTable[currentEStart].FirstOut, finish, parseCount, inString, patCh, depth+1) {
			return false
		}
		compoundFinish = *finish

		if *patCh == PatternBar {
			if patternGetch(parseCount, patCh, inString) {
				if parseErr != nil {
					return false
				}
				secondOut, ok := patternNewNFA()
				if !ok {
					return false
				}
				nfaTable[currentEStart].SecondOut = secondOut
				if !patternCompound(nfaTable[currentEStart].SecondOut, finish, parseCount, inString, patCh, depth+1) {
					return false
				}
				nfaTable[compoundFinish].EpsilonOut = true
				nfaTable[compoundFinish].FirstOut = PatternNull
				nfaTable[compoundFinish].SecondOut = *finish
			} else if parseErr != nil {
				return false
			} else {
				nfaTable[currentEStart].SecondOut = *finish
			}
		}
		return true
	}

	ExitAbort = true
	patternDefinition.Length = 0

	nfaTable[PatternNull].EpsilonOut = true
	nfaTable[PatternNull].FirstOut = PatternNull
	nfaTable[PatternNull].SecondOut = PatternNull

	nfa.StatesUsed = PatternNFAStart
	firstStart, ok := patternNewNFA()
	if !ok {
		return PatternNFA{}, parseErr
	}
	nfa.Start = firstStart
	parseCount = 0
	var patCh byte
	if patternGetch(&parseCount, &patCh, pattern) {
		if !patternCompound(nfa.Start, &firstPatternEnd, &parseCount, pattern, &patCh, 1) {
			return PatternNFA{}, parseErr
		}
		if patCh == PatternComma {
			if patternGetch(&parseCount, &patCh, pattern) {
				if parseErr != nil {
					return PatternNFA{}, parseErr
				}
				nfa.LeftContextEnd = firstPatternEnd
				if !patternCompound(nfa.LeftContextEnd, &nfa.MiddleContextEnd, &parseCount, pattern, &patCh, 1) {
					return PatternNFA{}, parseErr
				}
			} else {
				nfa.MiddleContextEnd = firstPatternEnd
				nfa.FinalState = firstPatternEnd
			}
		} else {
			nfa.LeftContextEnd = nfa.Start
			nfa.FinalState = firstPatternEnd
			nfa.MiddleContextEnd = firstPatternEnd
		}
		if patCh == PatternComma {
			if patternGetch(&parseCount, &patCh, pattern) {
				if parseErr != nil {
					return PatternNFA{}, parseErr
				}
				if !patternCompound(nfa.MiddleContextEnd, &nfa.FinalState, &parseCount, pattern, &patCh, 1) {
					return PatternNFA{}, parseErr
				}
			} else {
				nfa.FinalState = nfa.MiddleContextEnd
			}
		} else {
			nfa.FinalState = nfa.MiddleContextEnd
		}
	} else {
		if parseErr == nil {
			parseErr = MsgPatNullPattern
		}
		return PatternNFA{}, parseErr
	}

	nfaTable[nfa.FinalState].EpsilonOut = true
	nfaTable[nfa.FinalState].FirstOut = PatternNull
	nfaTable[nfa.FinalState].SecondOut = PatternNull

	ExitAbort = false
	return nfa, nil
}
