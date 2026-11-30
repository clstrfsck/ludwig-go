package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCommandsIsPrefix(t *testing.T) {
	for _, cmd := range []Commands{CmdPrefixAst, CmdPrefixEo, CmdPrefixTilde} {
		assert.True(t, cmd.IsPrefix(), "%v should be a prefix", cmd)
	}
	for _, cmd := range []Commands{CmdNoop, CmdIterate, CmdNoSuch} {
		assert.False(t, cmd.IsPrefix(), "%v should not be a prefix", cmd)
	}
}
