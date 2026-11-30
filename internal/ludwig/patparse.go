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

import "ludwig-go/internal/text"

// Predefined accept sets for pattern parsing
var (
	quotedSet = func() [text.MaxSetRange + 1]bool {
		var s [text.MaxSetRange + 1]bool
		s[text.TpdLit] = true
		s[text.TpdExact] = true
		return s
	}()

	delimitedSet = func() [text.MaxSetRange + 1]bool {
		var s [text.MaxSetRange + 1]bool
		s[PatternKStar] = true
		for d := byte('0'); d <= '9'; d++ {
			s[d] = true
		}
		s[PatternLRangeDelim] = true
		s[PatternPlus] = true
		return s
	}()

	charsetsSet = func() [text.MaxSetRange + 1]bool {
		var s [text.MaxSetRange + 1]bool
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

	positionalsSet = func() [text.MaxSetRange + 1]bool {
		var s [text.MaxSetRange + 1]bool
		s['<'] = true
		s['>'] = true
		s['{'] = true
		s['}'] = true
		s['^'] = true
		return s
	}()

	chAndPosSet = func() [text.MaxSetRange + 1]bool {
		var s [text.MaxSetRange + 1]bool
		for i := range s {
			s[i] = charsetsSet[i] || positionalsSet[i]
		}
		return s
	}()

	syntaxSet = func() [text.MaxSetRange + 1]bool {
		var s [text.MaxSetRange + 1]bool
		chars := []byte{
			text.TpdSpan, text.TpdPrompt, text.TpdExact, text.TpdLit,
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

// patternRepeat is a repeat count on a pattern element: Min to Max
// occurrences, or Min or more when Indefinite. patch is the epsilon state
// that skips the element when Min is 0, or PatternNull.
type patternRepeat struct {
	Min        int
	Max        int
	Indefinite bool
	patch      int
}

// patternScanner reads a pattern definition one character at a time. pos is
// the 1-based index of ch, the character most recently read.
type patternScanner struct {
	text *text.TPar
	pos  int
	ch   byte
}

// DerefKind says how the contents of a dereferenced span or prompt are read.
type DerefKind int

const (
	// DerefSet is a span or prompt written as the contents of a D set
	// definition, before any pattern or text dereference in the same
	// element has been seen.
	DerefSet DerefKind = iota
	// DerefPattern is a span or prompt read as a pattern.
	DerefPattern
	// DerefText is a span or prompt read as a quoted string.
	DerefText
)

// PatternDereference resolves a $span$ or &prompt& written inside a
// pattern, returning its contents. kind says how the result is read, which
// decides the prompt shown for &prompt&.
type PatternDereference func(tpar *text.TPar, kind DerefKind, result *text.TPar) error

// PatternParser parses pattern into nfaTable and records its canonical text
// in patternDefinition, so callers can tell when a pattern is unchanged.
// deref, which must not be nil, resolves the spans and prompts a pattern
// may contain.
func PatternParser(
	deref PatternDereference,
	pattern *text.TPar,
	nfaTable *NFATable,
	patternDefinition *PatternDef,
) (PatternNFA, error) {
	var nfa PatternNFA
	var firstPatternEnd int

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
	patternDuplicateNFA := func(copyThisStart, copyThisFinish, currentState int) (int, bool) {
		offset := (currentState - copyThisStart) + 1
		if (nfa.StatesUsed + offset) > MaxNFAStateRange {
			parseErr = MsgPatPatternTooComplex
			return 0, false
		}
		duplicateStart := nfa.StatesUsed

		for aux := copyThisStart; aux <= copyThisFinish; aux++ {
			auxState, ok := patternNewNFA()
			if !ok {
				return 0, false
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
		return nfa.StatesUsed - 1, true
	}

	// patternGetch reads the next character into sc.ch, copying it to the
	// pattern definition. At the end of the text it sets sc.ch to 0 and
	// returns false.
	patternGetch := func(sc *patternScanner) bool {
		if parseErr != nil {
			return false
		}
		if sc.pos >= sc.text.Len {
			sc.ch = 0
			return false
		}
		sc.pos++
		sc.ch = sc.text.Str.Get(sc.pos)
		patternDefinition.Length++
		if patternDefinition.Length > text.MaxStrLen {
			parseErr = MsgPatPatternTooComplex
			return false
		}
		patternDefinition.Strng.Set(patternDefinition.Length, sc.ch)
		return true
	}

	// patternGetnumb reads a decimal number, leaving the character after it
	// unread. ok is false if the next character is not a digit.
	patternGetnumb := func(sc *patternScanner) (number int, ok bool) {
		more := patternGetch(sc)
		ok = more && sc.ch >= '0' && sc.ch <= '9'
		for more && sc.ch >= '0' && sc.ch <= '9' {
			number = number*10 + int(sc.ch-'0')
			more = patternGetch(sc)
		}
		if more {
			sc.pos--
		}
		return number, ok
	}

	// Forward declarations for mutually recursive functions
	var patternCompound func(first int, sc *patternScanner, depth int) (int, bool)
	var patternPattern func(first int, sc *patternScanner, depth int) (int, bool)

	// patternPattern is the main pattern parsing function
	patternPattern = func(first int, sc *patternScanner, depth int) (int, bool) {
		var aux, auxCount, temporary int
		var delimiter, auxCh1, auxCh2 byte
		derefSpan := text.TPar{Str: text.NewBlankStr(text.MaxStrLen)}
		var tparSort DerefKind
		var currentState, beginState int
		var endOfInput, negate, noDereference bool

		// patternRangeDelimgen parses the repeat count starting at sc.ch and,
		// if it allows zero occurrences, adds the state that skips the element.
		patternRangeDelimgen := func() (patternRepeat, bool) {
			var r patternRepeat
			switch sc.ch {
			case PatternKStar:
				r.Min = 0
				r.Max = 0
				r.Indefinite = true
			case PatternPlus:
				r.Min = 1
				r.Max = 0
				r.Indefinite = true
			case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
				sc.pos--
				r.Min, _ = patternGetnumb(sc)
				r.Max = r.Min
			case PatternLRangeDelim:
				if !patternGetch(sc) {
					if parseErr == nil {
						parseErr = MsgPatNoMatchingDelim
					}
					return patternRepeat{}, false
				}
				if sc.ch >= '0' && sc.ch <= '9' {
					sc.pos--
					r.Min, _ = patternGetnumb(sc)
					_ = patternGetch(sc)
					if parseErr != nil {
						return patternRepeat{}, false
					}
				} else {
					r.Min = 0
				}
				if sc.ch == PatternComma {
					if !patternGetch(sc) {
						if parseErr == nil {
							parseErr = MsgPatNoMatchingDelim
						}
						return patternRepeat{}, false
					}
				} else {
					if parseErr == nil {
						parseErr = MsgPatErrorInRange
					}
					return patternRepeat{}, false
				}
				if sc.ch >= '0' && sc.ch <= '9' {
					sc.pos--
					r.Max, _ = patternGetnumb(sc)
					_ = patternGetch(sc)
					if parseErr != nil {
						return patternRepeat{}, false
					}
				} else {
					r.Indefinite = true
					r.Max = 0
				}
				if sc.ch != PatternRRangeDelim {
					parseErr = MsgPatNoMatchingDelim
					return patternRepeat{}, false
				}
			}
			if r.Min == 0 {
				firstOut, ok := patternNewNFA()
				if !ok {
					return patternRepeat{}, false
				}
				r.patch = currentState
				nfaTable[r.patch].EpsilonOut = true
				nfaTable[r.patch].FirstOut = firstOut
				nfaTable[r.patch].SecondOut = PatternNull
				currentState = firstOut
			} else {
				r.patch = PatternNull
			}
			return r, true
		}

		// patternRangeBuild builds a range pattern
		patternRangeBuild := func(r patternRepeat) bool {
			endState := currentState
			indefinitePatch := beginState
			divertPtr := r.patch
			minCount := r.Min

			nfaTable[currentState].EpsilonOut = true
			nfaTable[currentState].FirstOut = PatternNull
			nfaTable[currentState].SecondOut = PatternNull

			for aux := 2; aux <= minCount; aux++ {
				indefinitePatch = currentState
				var ok bool
				if currentState, ok = patternDuplicateNFA(beginState, endState, currentState); !ok {
					return false
				}
			}

			if minCount > 0 {
				minCount--
			}

			for aux := minCount + 2; aux <= r.Max; aux++ {
				nfaTable[currentState].SecondOut = divertPtr
				divertPtr = currentState
				var ok bool
				if currentState, ok = patternDuplicateNFA(beginState, endState, currentState); !ok {
					return false
				}
			}

			nfaTable[currentState].SecondOut = PatternNull

			for divertPtr != PatternNull {
				auxPtr := nfaTable[divertPtr].SecondOut
				nfaTable[divertPtr].SecondOut = currentState
				divertPtr = auxPtr
			}

			if r.Indefinite {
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
			return 0, false
		}

		currentState = first
		endOfInput = false

		for !endOfInput && (sc.ch == PatternSpace) {
			endOfInput = !patternGetch(sc)
		}
		if parseErr != nil {
			return 0, false
		}

		for (sc.ch != PatternComma && sc.ch != PatternRParen && sc.ch != PatternBar) && !endOfInput {
			if !syntaxSet[sc.ch] {
				parseErr = MsgPatIllegalSymbol
				return 0, false
			}

			switch sc.ch {
			case text.TpdSpan, text.TpdPrompt:
				delimiter = sc.ch
				derefTpar := text.TPar{Str: text.NewBlankStr(text.MaxStrLen)}
				aux = 0
				if !patternGetch(sc) {
					if parseErr == nil {
						parseErr = MsgPatNoMatchingDelim
					}
					return 0, false
				}
				for sc.ch != delimiter {
					aux++
					derefTpar.Str.Set(aux, sc.ch)
					if !patternGetch(sc) {
						if parseErr == nil {
							parseErr = MsgPatNoMatchingDelim
						}
						return 0, false
					}
				}
				patternDefinition.Length = patternDefinition.Length - (aux + 2)
				tparSort = DerefPattern
				derefTpar.Len = aux
				derefTpar.Dlm = delimiter
				if err := deref(&derefTpar, tparSort, &derefSpan); err != nil {
					parseErr = err
					return 0, false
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
				spanScanner := patternScanner{text: &derefSpan}
				if patternGetch(&spanScanner) {
					finish, ok := patternCompound(currentState, &spanScanner, depth+1)
					if !ok {
						return 0, false
					}
					currentState = finish
					if spanScanner.pos != derefSpan.Len || derefSpan.Str.Get(spanScanner.pos) == PatternComma {
						parseErr = MsgPatErrorInSpan
						return 0, false
					}
				} else if parseErr != nil {
					return 0, false
				}

			case text.TpdExact, text.TpdLit, PatternLParen, PatternLRangeDelim, PatternKStar, PatternPlus,
				PatternNegate, PatternMark, PatternEquals, PatternModified,
				'0', '1', '2', '3', '4', '5', '6', '7', '8', '9',
				PatternDefineSetU, PatternDefineSetL,
				'a', 'b', 'c', 'e', 'f', 'g', 'h', 'i', 'j', 'k', 'l', 'm',
				'n', 'o', 'p', 'q', 'r', 's', 't', 'u', 'v', 'w', 'x', 'y', 'z',
				'A', 'B', 'C', 'E', 'F', 'G', 'H', 'I', 'J', 'K', 'L', 'M',
				'N', 'O', 'P', 'Q', 'R', 'S', 'T', 'U', 'V', 'W', 'X', 'Y', 'Z',
				'{', '}', '<', '>', '^':

				var repeat patternRepeat
				hasRepeat := delimitedSet[sc.ch]
				if hasRepeat {
					var ok bool
					if repeat, ok = patternRangeDelimgen(); !ok {
						return 0, false
					}
					if !patternGetch(sc) {
						if parseErr == nil {
							parseErr = MsgPatPrematurePatternEnd
						}
						return 0, false
					}
					beginState = currentState
				}

				switch sc.ch {
				case text.TpdExact, text.TpdLit:
					auxCh1 = sc.ch
					auxCount = sc.pos
					if !patternGetch(sc) {
						if parseErr == nil {
							parseErr = MsgPatNoMatchingDelim
						}
						return 0, false
					}
					if sc.ch == text.TpdSpan || sc.ch == text.TpdPrompt {
						noDereference = false
						delimiter = sc.ch
						derefTpar := text.TPar{Str: text.NewBlankStr(text.MaxStrLen)}
						aux = 0
						for {
							if !patternGetch(sc) {
								if parseErr == nil {
									parseErr = MsgPatNoMatchingDelim
								}
								return 0, false
							}
							aux++
							derefTpar.Str.Set(aux, sc.ch)
							if sc.ch == auxCh1 {
								break
							}
						}
						if aux >= 2 {
							if derefTpar.Str.Get(aux-1) == delimiter {
								patternDefinition.Length -= (aux + 2)
								tparSort = DerefText
								derefTpar.Len = aux - 2
								derefTpar.Dlm = delimiter
								if err := deref(&derefTpar, tparSort, &derefSpan); err != nil {
									parseErr = err
									return 0, false
								}
								// Insert quote at beginning: shift string right and add delimiters
								for i := derefSpan.Len; i >= 1; i-- {
									derefSpan.Str.Set(i+1, derefSpan.Str.Get(i))
								}
								derefSpan.Len += 2
								derefSpan.Str.Set(derefSpan.Len, auxCh1)
								derefSpan.Str.Set(1, auxCh1)
								spanScanner := patternScanner{text: &derefSpan}
								if patternGetch(&spanScanner) {
									finish, ok := patternPattern(currentState, &spanScanner, depth+1)
									if !ok {
										return 0, false
									}
									currentState = finish
								} else if parseErr != nil {
									return 0, false
								}
							} else {
								sc.ch = delimiter
								patternDefinition.Length += (aux + 2)
								sc.pos = auxCount + 1
								noDereference = true
							}
						} else {
							sc.ch = delimiter
							patternDefinition.Length += (aux + 2)
							sc.pos = auxCount + 1
							noDereference = true
						}
					} else {
						noDereference = true
					}

					if noDereference {
						if auxCh1 == text.TpdExact {
							for sc.ch != text.TpdExact {
								nfaTable[currentState].EpsilonOut = false
								nfaTable[currentState].AcceptSet = SingletonCharSet(int(sc.ch))
								nextState, ok := patternNewNFA()
								if !ok {
									return 0, false
								}
								nfaTable[currentState].NextState = nextState
								currentState = nextState
								if !patternGetch(sc) {
									if parseErr == nil {
										parseErr = MsgPatNoMatchingDelim
									}
									return 0, false
								}
							}
						} else {
							for sc.ch != text.TpdLit {
								nfaTable[currentState].EpsilonOut = false
								if sc.ch >= 'a' && sc.ch <= 'z' {
									nfaTable[currentState].AcceptSet = SingletonCharSet(int(sc.ch)).
										Union(SingletonCharSet(int(ChToUpper(sc.ch))))
								} else if sc.ch >= 'A' && sc.ch <= 'Z' {
									nfaTable[currentState].AcceptSet = SingletonCharSet(int(sc.ch)).
										Union(SingletonCharSet(int(ChToLower(sc.ch))))
								} else {
									nfaTable[currentState].AcceptSet = SingletonCharSet(int(sc.ch))
								}
								nextState, ok := patternNewNFA()
								if !ok {
									return 0, false
								}
								nfaTable[currentState].NextState = nextState
								currentState = nextState
								if !patternGetch(sc) {
									if parseErr == nil {
										parseErr = MsgPatNoMatchingDelim
									}
									return 0, false
								}
							}
						}
					}

				case PatternLParen:
					patternGetch(sc)
					if parseErr != nil {
						return 0, false
					}
					finish, ok := patternCompound(currentState, sc, depth+1)
					if !ok {
						return 0, false
					}
					currentState = finish
					if sc.ch != PatternRParen {
						parseErr = MsgPatNoMatchingDelim
						return 0, false
					}

				case PatternMark:
					if auxi, ok := patternGetnumb(sc); ok {
						if (auxi == 0) || (auxi > text.MaxUserMarkNumber) {
							parseErr = MsgPatIllegalMarkNumber
							return 0, false
						}
						nfaTable[currentState].EpsilonOut = false
						nfaTable[currentState].AcceptSet = SingletonCharSet(auxi + PatternMarksStart)
						nextState, ok := patternNewNFA()
						if !ok {
							return 0, false
						}
						nfaTable[currentState].NextState = nextState
						currentState = nextState
					} else {
						if parseErr == nil {
							parseErr = MsgPatIllegalMarkNumber
						}
						return 0, false
					}

				case PatternEquals, PatternModified:
					nfaTable[currentState].EpsilonOut = false
					if sc.ch == PatternEquals {
						nfaTable[currentState].AcceptSet = SingletonCharSet(PatternMarksEquals)
					} else {
						nfaTable[currentState].AcceptSet = SingletonCharSet(PatternMarksModified)
					}
					nextState, ok := patternNewNFA()
					if !ok {
						return 0, false
					}
					nfaTable[currentState].NextState = nextState
					currentState = nextState

				default:
					negate = false
					if sc.ch == PatternNegate {
						negate = true
						if !patternGetch(sc) {
							if parseErr == nil {
								parseErr = MsgPatPrematurePatternEnd
							}
							return 0, false
						}
					}

					if (sc.ch == PatternDefineSetU) || (sc.ch == PatternDefineSetL) {
						var auxSet CharSet
						if !patternGetch(sc) {
							if parseErr == nil {
								parseErr = MsgPatPrematurePatternEnd
							}
							return 0, false
						}
						delimiter = sc.ch
						temporary = patternDefinition.Length
						patternDefinition.Strng.Set(temporary, 0)

						if delimiter == text.TpdSpan || delimiter == text.TpdPrompt {
							derefTpar := text.TPar{
								Str: text.NewBlankStr(text.MaxStrLen),
								Dlm: delimiter,
							}
							if !patternGetch(sc) {
								if parseErr == nil {
									parseErr = MsgPatPrematurePatternEnd
								}
								return 0, false
							}
							aux = 0
							for sc.ch != delimiter {
								aux++
								derefTpar.Str.Set(aux, sc.ch)
								if !patternGetch(sc) {
									if parseErr == nil {
										parseErr = MsgPatNoMatchingDelim
									}
									return 0, false
								}
							}
							patternDefinition.Length -= (aux + 1)
							derefTpar.Len = aux
							if err := deref(&derefTpar, tparSort, &derefSpan); err != nil {
								parseErr = err
								return 0, false
							}
						} else {
							aux = 0
							if !patternGetch(sc) {
								if parseErr == nil {
									parseErr = MsgPatPrematurePatternEnd
								}
								return 0, false
							}
							patternDefinition.Strng.Set(patternDefinition.Length, 0)
							for sc.ch != delimiter {
								aux++
								derefSpan.Str.Set(aux, sc.ch)
								if !patternGetch(sc) {
									if parseErr == nil {
										parseErr = MsgPatNoMatchingDelim
									}
									return 0, false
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
							auxSet = RangeCharSet(PatternAlphaStart, text.MaxSetRange).Difference(auxSet)
						}
						nfaTable[currentState].EpsilonOut = false
						nfaTable[currentState].AcceptSet = auxSet
						nextState, ok := patternNewNFA()
						if !ok {
							return 0, false
						}
						nfaTable[currentState].NextState = nextState
						currentState = nextState

					} else if chAndPosSet[sc.ch] {
						nfaTable[currentState].EpsilonOut = false
						if positionalsSet[sc.ch] {
							if negate {
								parseErr = MsgPatIllegalParameter
								return 0, false
							}
							nfaTable[currentState].AcceptSet.Clear()
							switch sc.ch {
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
							upperCh := ChToUpper(sc.ch)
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
								nfaTable[currentState].AcceptSet = RangeCharSet(PatternAlphaStart, text.MaxSetRange).Difference(nfaTable[currentState].AcceptSet)
							}
						}
						nextState, ok := patternNewNFA()
						if !ok {
							return 0, false
						}
						nfaTable[currentState].NextState = nextState
						currentState = nextState
					} else {
						parseErr = MsgPatSetNotDefined
						return 0, false
					}
				}

				if hasRepeat {
					nfaTable[currentState].EpsilonOut = true
					nfaTable[currentState].FirstOut = PatternNull
					if !patternRangeBuild(repeat) {
						return 0, false
					}
				}
			}

			for {
				endOfInput = !patternGetch(sc)
				if endOfInput || (sc.ch != PatternSpace) {
					break
				}
			}
			if parseErr != nil {
				return 0, false
			}
		}
		return currentState, true
	}

	// patternCompound handles compound patterns (with alternatives)
	patternCompound = func(first int, sc *patternScanner, depth int) (int, bool) {
		var compoundFinish int
		var currentEStart int

		if depth > PatternMaxDepth {
			parseErr = MsgPatPatternTooComplex
			return 0, false
		}

		currentEStart = first
		nfaTable[currentEStart].EpsilonOut = true
		nfaTable[currentEStart].SecondOut = PatternNull
		firstOut, ok := patternNewNFA()
		if !ok {
			return 0, false
		}
		nfaTable[currentEStart].FirstOut = firstOut
		finish, ok := patternPattern(nfaTable[currentEStart].FirstOut, sc, depth+1)
		if !ok {
			return 0, false
		}
		compoundFinish = finish

		if sc.ch == PatternBar {
			if patternGetch(sc) {
				if parseErr != nil {
					return 0, false
				}
				secondOut, ok := patternNewNFA()
				if !ok {
					return 0, false
				}
				nfaTable[currentEStart].SecondOut = secondOut
				finish, ok = patternCompound(nfaTable[currentEStart].SecondOut, sc, depth+1)
				if !ok {
					return 0, false
				}
				nfaTable[compoundFinish].EpsilonOut = true
				nfaTable[compoundFinish].FirstOut = PatternNull
				nfaTable[compoundFinish].SecondOut = finish
			} else if parseErr != nil {
				return 0, false
			} else {
				nfaTable[currentEStart].SecondOut = finish
			}
		}
		return finish, true
	}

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
	sc := patternScanner{text: pattern}
	if patternGetch(&sc) {
		var ok bool
		if firstPatternEnd, ok = patternCompound(nfa.Start, &sc, 1); !ok {
			return PatternNFA{}, parseErr
		}
		if sc.ch == PatternComma {
			if patternGetch(&sc) {
				if parseErr != nil {
					return PatternNFA{}, parseErr
				}
				nfa.LeftContextEnd = firstPatternEnd
				if nfa.MiddleContextEnd, ok = patternCompound(nfa.LeftContextEnd, &sc, 1); !ok {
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
		if sc.ch == PatternComma {
			if patternGetch(&sc) {
				if parseErr != nil {
					return PatternNFA{}, parseErr
				}
				if nfa.FinalState, ok = patternCompound(nfa.MiddleContextEnd, &sc, 1); !ok {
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

	return nfa, nil
}
