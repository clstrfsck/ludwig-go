package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// addCode links a header into c's list the way CodeCompile does.
func addCode(c *compiler, ops ...Commands) *codeHeader {
	start := c.top + 1
	for i, op := range ops {
		*c.at(start + i) = instruction{Op: op}
	}
	head := &codeHeader{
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

func ops(c *compiler, head *codeHeader) []Commands {
	out := make([]Commands, head.Len)
	for i := range out {
		out[i] = c.at(head.Code + i).Op
	}
	return out
}

func TestNewCompiler(t *testing.T) {
	c := newCompiler()

	assert.Equal(t, 0, c.top, "a new compiler should hold no code")
	assert.Empty(t, c.code, "a new compiler should allocate no code slots")
	require.NotNil(t, c.list)
	assert.Same(t, c.list, c.list.FLink, "the header list should be empty")
	assert.Same(t, c.list, c.list.BLink, "the header list should be empty")
}

func TestCompilerAtGrows(t *testing.T) {
	c := newCompiler()

	c.at(1).Op = CmdUp
	assert.GreaterOrEqual(t, len(c.code), 2, "At should grow the slice to reach the slot")

	c.at(500).Op = CmdDown
	assert.GreaterOrEqual(t, len(c.code), 501)
	assert.Equal(t, CmdUp, c.at(1).Op, "growing must not disturb earlier slots")
	assert.Equal(t, CmdDown, c.at(500).Op)
	assert.Less(t, len(c.code), maxCode, "the slice grows to the slot, not the full limit")
}

func TestCompilerDiscard(t *testing.T) {
	t.Run("NilIsIgnored", func(t *testing.T) {
		c := newCompiler()

		assert.Nil(t, c.discard(nil))
	})

	t.Run("SharedCodeIsKept", func(t *testing.T) {
		c := newCompiler()
		head := addCode(c, CmdUp, CmdDown)
		head.Ref = 2

		got := c.discard(head)

		assert.Same(t, head, got, "code still referenced elsewhere should be returned")
		assert.Equal(t, 1, head.Ref, "one reference should be dropped")
		assert.Equal(t, 2, c.top, "the code should not be released")
	})

	t.Run("LastReferenceReleasesCode", func(t *testing.T) {
		c := newCompiler()
		head := addCode(c, CmdUp, CmdDown)

		got := c.discard(head)

		assert.Nil(t, got, "released code should return nil")
		assert.Equal(t, 0, c.top, "the code array should be empty")
		assert.Same(t, c.list, c.list.FLink, "the header should be unlinked")
	})

	t.Run("LaterCodeIsCompactedDown", func(t *testing.T) {
		c := newCompiler()
		first := addCode(c, CmdUp, CmdDown)
		second := addCode(c, CmdLeft, CmdRight, CmdHome)

		c.discard(first)

		assert.Equal(t, 3, c.top, "only the second block should remain")
		assert.Equal(t, 1, second.Code, "the second block should move to the start")
		assert.Equal(t, []Commands{CmdLeft, CmdRight, CmdHome}, ops(c, second),
			"the second block's instructions should be intact")
	})

	t.Run("EarlierCodeIsUntouched", func(t *testing.T) {
		c := newCompiler()
		first := addCode(c, CmdUp, CmdDown)
		second := addCode(c, CmdLeft)

		c.discard(second)

		assert.Equal(t, 2, c.top)
		assert.Equal(t, 1, first.Code)
		assert.Equal(t, []Commands{CmdUp, CmdDown}, ops(c, first))
	})

	t.Run("NestedCodeIsReleased", func(t *testing.T) {
		// An instruction can refer to other compiled code (an extended
		// command). Releasing the outer code releases the inner code too.
		c := newCompiler()
		inner := addCode(c, CmdUp)
		outer := addCode(c, CmdExtended)
		c.at(outer.Code).Code = inner

		c.discard(outer)

		assert.Equal(t, 0, c.top, "both blocks should be released")
		assert.Same(t, c.list, c.list.FLink, "both headers should be unlinked")
	})
}
