/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         COMPILER
//
// Description:  Storage for compiled commands: a code array, a free
//               pointer into it, and a circular list of the code headers
//               that refer to it.

package ludwig

// Compiler holds the compiled code for an editing session.
type Compiler struct {
	// Slots are 1-based, so code[0] is unused and top is the last slot used.
	// The slice grows as spans are compiled, up to MaxCode slots.
	code []Instruction
	top  int
	// list is a circular list sentinel, not a code header in its own right.
	list *CodeHeader
}

func NewCompiler() *Compiler {
	sentinel := &CodeHeader{Ref: 1, Code: 1}
	sentinel.FLink = sentinel
	sentinel.BLink = sentinel
	return &Compiler{list: sentinel}
}

// At returns the instruction at the given 1-based slot, growing the code
// slice to reach it. The caller checks the slot against MaxCode first.
func (c *Compiler) At(slot int) *Instruction {
	if slot >= len(c.code) {
		c.code = append(c.code, make([]Instruction, slot+1-len(c.code))...)
	}
	return &c.code[slot]
}

// Discard releases the code referred to by codeHead, if nothing else refers
// to it, and compacts the code array. It returns nil if the code was
// released, and codeHead otherwise; the result should always be assigned
// back.
func (c *Compiler) Discard(codeHead *CodeHeader) *CodeHeader {
	if codeHead == nil {
		return nil
	}

	codeHead.Ref--
	if codeHead.Ref != 0 {
		return codeHead
	}

	start := codeHead.Code
	size := codeHead.Len

	for source := start; source < start+size; source++ {
		if c.code[source].Code != nil {
			c.code[source].Code = c.Discard(c.code[source].Code)
		}
		c.code[source].Tpar = nil
	}

	for source := start + size; source <= c.top; source++ {
		c.code[source-size] = c.code[source]
	}
	c.top -= size

	link := codeHead.BLink
	for link != c.list {
		link.Code -= size
		link = link.BLink
	}

	codeHead.FLink.BLink = codeHead.BLink
	codeHead.BLink.FLink = codeHead.FLink

	return nil
}
