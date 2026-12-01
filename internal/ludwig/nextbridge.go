/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         NEXTBRIDGE
//
// Description:  The NEXT and BRIDGE commands.

package ludwig

import "ludwig-go/internal/text"

// Predicate checks whether a rune satisfies a membership test used by NEXT and BRIDGE.
type Predicate func(ch rune) bool

func (p Predicate) not() Predicate {
	return func(ch rune) bool {
		return !p(ch)
	}
}

// searchForward finds the first character for which contained returns true,
// at or after (line, col), scanning forward.
// Returns the matching (line, col), or (nil, 0) if not found.
func searchForward(contained Predicate, line *text.Line, col int) (*text.Line, int) {
	for line != nil {
		i := col
		for i <= line.Used {
			// TODO: Proper rune extraction
			if contained(rune(line.Str.Get(i))) {
				return line, i
			}
			i++
		}
		// Match a space at EOL
		if contained(' ') && i == line.Used+1 {
			return line, i
		}
		line = line.Next()
		col = 1
	}
	return nil, 0
}

// searchBackward finds the first character for which contained returns true,
// at or before (line, col), scanning backward.
// Returns the matching (line, col), or (nil, 0) if not found.
func searchBackward(contained Predicate, line *text.Line, col int, bridge bool) (*text.Line, int) {
	for line != nil {
		if line.Used < col {
			if contained(' ') {
				return line, col
			}
			col = line.Used
		}
		for j := col; j >= 1; j -= 1 {
			// TODO: Proper rune extraction
			if contained(rune(line.Str.Get(j))) {
				return line, j
			}
		}
		if line.Prev() != nil {
			line = line.Prev()
			col = line.Used + 1
		} else if bridge {
			return line, col // This is safe since only -1BR is allowed
		} else {
			return nil, 0
		}
	}
	return nil, 0
}

// NextbridgeCommand implements the NEXT and BRIDGE commands
// NEXT searches for characters in the set, BRIDGE searches for characters NOT in the set
func NextbridgeCommand(frame *Frame, count int, tpar *text.TPar, bridge bool) bool {
	// Form the character set
	chars := make(map[rune]struct{})
	runes := []rune(tpar.Str.Slice(1, tpar.Len))
	i := 0
	for i < len(runes) {
		ch1 := runes[i]
		ch2 := ch1
		i++
		if i+2 < len(runes) && runes[i] == '.' && runes[i+1] == '.' {
			ch2 = runes[i+2]
			i += 3
		}
		// Add range ch1..ch2 to set
		for ch := ch1; ch <= ch2; ch += 1 {
			chars[rune(ch)] = struct{}{}
		}
	}

	var predicate Predicate = func(ch rune) bool {
		_, exists := chars[ch]
		return exists
	}

	if bridge {
		// Bridge inverts the character set
		predicate = predicate.not()
	}

	// Search for a character in the set
	newLine := frame.Dot.Line
	var newCol int

	if count > 0 {
		newCol = frame.Dot.Col
		if !bridge {
			newCol++
		}
		for {
			newLine, newCol = searchForward(predicate, newLine, newCol)
			if newLine == nil {
				return false
			}
			newCol++
			count--
			if count == 0 {
				break
			}
		}
		newCol--
		frame.Marks[text.MarkEquals] = text.MarkCreate(frame.Dot.Line, frame.Dot.Col, frame.Marks[text.MarkEquals])
	} else if count < 0 {
		newCol = frame.Dot.Col - 1
		if !bridge {
			newCol--
		}
		for {
			newLine, newCol = searchBackward(predicate, newLine, newCol, bridge)
			if newLine == nil {
				return false
			}
			newCol--
			count++
			if count == 0 {
				break
			}
		}
		newCol += 2
		frame.Marks[text.MarkEquals] = text.MarkCreate(frame.Dot.Line, frame.Dot.Col, frame.Marks[text.MarkEquals])
	} else {
		frame.Marks[text.MarkEquals] = text.MarkCreate(frame.Dot.Line, frame.Dot.Col, frame.Marks[text.MarkEquals])
		return true
	}

	// Found it, move dot to new point
	frame.Dot = text.MarkCreate(newLine, newCol, frame.Dot)
	return true
}
