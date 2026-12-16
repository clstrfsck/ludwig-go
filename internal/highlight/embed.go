package highlight

import "embed"

// ColorSchemes holds the colour schemes, in micro's format, one file for
// each scheme named after it.
//
//go:embed colorschemes/*.micro
var ColorSchemes embed.FS
