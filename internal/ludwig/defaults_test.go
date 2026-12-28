package ludwig

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSetRegularTabStops(t *testing.T) {
	cases := []struct {
		width int
		stops []int
	}{
		{8, []int{1, 9, 17}},
		{4, []int{1, 5, 9}},
		{1, []int{1, 3, 5}},   // clamped up to 2
		{20, []int{1, 9, 17}}, // clamped down to 8
	}
	for _, c := range cases {
		var d FrameDefaults
		d.SetRegularTabStops(c.width)
		for _, col := range c.stops {
			assert.True(t, d.RegularTabStops.has(col), "width %d: column %d", c.width, col)
			assert.True(t, d.TabStops.has(col), "width %d: default should match, column %d", c.width, col)
		}
		assert.False(t, d.RegularTabStops.has(2), "width %d: column 2", c.width)
	}
}

func TestSetupInitialValuesKeepsTabStops(t *testing.T) {
	saved := Defaults
	t.Cleanup(func() { Defaults = saved })

	setupInitialValues()

	assert.True(t, Defaults.TabStops.has(9), "a new frame should get a tab stop at column 9")
	assert.Equal(t, Defaults.RegularTabStops, Defaults.TabStops)
}
