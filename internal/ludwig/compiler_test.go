// Tests for Compiler: the code array and its reference-counted code headers.

package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// addCode appends n instructions to c with the given ops, links a header
// for them into c's list as CodeCompile does, and returns the header.
func addCode(c *Compiler, ops ...Commands) *CodeHeader {
	start := c.top + 1
	for i, op := range ops {
		*c.At(start + i) = CodeObject{Op: op}
	}
	head := &CodeHeader{
		Ref:   1,
		Code:  start,
		Len:   len(ops),
		FLink: c.list.FLink,
		BLink: c.list,
	}
	c.list.FLink.BLink = head
	c.list.FLink = head
	c.top += len(ops)
	return head
}

// ops returns the ops of the instructions head refers to.
func ops(c *Compiler, head *CodeHeader) []Commands {
	out := make([]Commands, head.Len)
	for i := range out {
		out[i] = c.At(head.Code + i).Op
	}
	return out
}

func TestNewCompiler(t *testing.T) {
	c := NewCompiler()

	assert.Equal(t, 0, c.top, "a new compiler should hold no code")
	require.NotNil(t, c.list)
	assert.Same(t, c.list, c.list.FLink, "the header list should be empty")
	assert.Same(t, c.list, c.list.BLink, "the header list should be empty")
}

func TestCompilerDiscard(t *testing.T) {
	t.Run("NilIsIgnored", func(t *testing.T) {
		c := NewCompiler()

		assert.Nil(t, c.Discard(nil))
	})

	t.Run("SharedCodeIsKept", func(t *testing.T) {
		c := NewCompiler()
		head := addCode(c, CmdUp, CmdDown)
		head.Ref = 2

		got := c.Discard(head)

		assert.Same(t, head, got, "code still referenced elsewhere should be returned")
		assert.Equal(t, 1, head.Ref, "one reference should be dropped")
		assert.Equal(t, 2, c.top, "the code should not be released")
	})

	t.Run("LastReferenceReleasesCode", func(t *testing.T) {
		c := NewCompiler()
		head := addCode(c, CmdUp, CmdDown)

		got := c.Discard(head)

		assert.Nil(t, got, "released code should return nil")
		assert.Equal(t, 0, c.top, "the code array should be empty")
		assert.Same(t, c.list, c.list.FLink, "the header should be unlinked")
	})

	t.Run("LaterCodeIsCompactedDown", func(t *testing.T) {
		c := NewCompiler()
		first := addCode(c, CmdUp, CmdDown)
		second := addCode(c, CmdLeft, CmdRight, CmdHome)

		c.Discard(first)

		assert.Equal(t, 3, c.top, "only the second block should remain")
		assert.Equal(t, 1, second.Code, "the second block should move to the start")
		assert.Equal(t, []Commands{CmdLeft, CmdRight, CmdHome}, ops(c, second),
			"the second block's instructions should be intact")
	})

	t.Run("EarlierCodeIsUntouched", func(t *testing.T) {
		c := NewCompiler()
		first := addCode(c, CmdUp, CmdDown)
		second := addCode(c, CmdLeft)

		c.Discard(second)

		assert.Equal(t, 2, c.top)
		assert.Equal(t, 1, first.Code)
		assert.Equal(t, []Commands{CmdUp, CmdDown}, ops(c, first))
	})

	t.Run("NestedCodeIsReleased", func(t *testing.T) {
		// An instruction can refer to other compiled code (an extended
		// command). Releasing the outer code releases the inner code too.
		c := NewCompiler()
		inner := addCode(c, CmdUp)
		outer := addCode(c, CmdExtended)
		c.At(outer.Code).Code = inner

		c.Discard(outer)

		assert.Equal(t, 0, c.top, "both blocks should be released")
		assert.Same(t, c.list, c.list.FLink, "both headers should be unlinked")
	})
}
