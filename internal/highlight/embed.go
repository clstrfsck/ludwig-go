package highlight

import "embed"

//go:embed syntax/*.yaml
var SyntaxFiles embed.FS

// ColorSchemes holds the colour schemes, in micro's format, one file for
// each scheme named after it.
//
//go:embed colorschemes/*.micro
var ColorSchemes embed.FS
