package text

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func chainOf(n int) (LineChain, []*Line) {
	var c LineChain
	lines := make([]*Line, n)
	for i := range lines {
		lines[i] = &Line{OffsetNr: i}
		c.Append(lines[i])
	}
	return c, lines
}

func chainLines(c LineChain) []*Line {
	var out []*Line
	for line := c.First; line != nil; line = line.Next() {
		out = append(out, line)
	}
	return out
}

func TestLineChainAppend(t *testing.T) {
	c, lines := chainOf(3)
	assert.Equal(t, 3, c.Count)
	assert.Same(t, lines[0], c.First)
	assert.Same(t, lines[2], c.Last)
	assert.Equal(t, lines, chainLines(c))
	assert.Nil(t, lines[0].Prev())
	assert.Same(t, lines[1], lines[2].Prev())
}

func TestLineChainTakeFirst(t *testing.T) {
	for n := 1; n <= 7; n++ {
		for count := 0; count <= n; count++ {
			c, lines := chainOf(n)
			taken := c.TakeFirst(count)

			require.Equal(t, count, taken.Count, "n=%d count=%d", n, count)
			assert.Equal(t, n-count, c.Count)
			if count == 0 {
				assert.Nil(t, taken.First)
				assert.Nil(t, taken.Last)
			} else {
				assert.Equal(t, lines[:count], chainLines(taken))
				assert.Same(t, lines[count-1], taken.Last)
				assert.Nil(t, taken.Last.Next())
			}
			if count == n {
				assert.Nil(t, c.First)
				assert.Nil(t, c.Last)
			} else {
				assert.Equal(t, lines[count:], chainLines(c))
				assert.Nil(t, c.First.Prev())
				assert.Same(t, lines[n-1], c.Last)
			}
		}
	}
}
