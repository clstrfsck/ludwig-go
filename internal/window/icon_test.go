package window

import (
	"bytes"
	"image/png"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTheIconIsLargeEnoughForAnApplication(t *testing.T) {
	config, err := png.DecodeConfig(bytes.NewReader(iconPNG))
	require.NoError(t, err)
	assert.Equal(t, 1024, config.Width)
	assert.Equal(t, 1024, config.Height)
}
