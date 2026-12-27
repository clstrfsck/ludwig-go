// This module chooses the theme syntax highlighting draws with, and maps its
// colours onto a terminal's palette.

package highlight

import (
	"errors"
	"fmt"
	"math"
)

// Color is a colour in a theme: an index into the terminal's palette, a
// red-green-blue value, or the terminal's default.
type Color struct {
	Index   int // palette index, or -1 when RGB is set or for the default
	RGB     bool
	R, G, B int
}

// DefaultColor is the terminal's own foreground or background.
var DefaultColor = Color{Index: -1}

// Exact returns c as red, green and blue, for a screen that can show any
// colour, and false if c is the default. A palette colour is the usual
// xterm one.
func (c Color) Exact() (r, g, b uint8, ok bool) {
	switch {
	case c.RGB:
		return uint8(c.R), uint8(c.G), uint8(c.B), true
	case c.Index >= 0 && c.Index < 256:
		r, g, b := paletteRGB(c.Index)
		return uint8(r), uint8(g), uint8(b), true
	}
	return 0, 0, 0, false
}

// Style is how a token is drawn.
type Style struct {
	FG, BG                  Color
	Bold, Italic, Underline bool
}

// DefaultTheme returns the theme used when none is chosen: one that needs
// 256 colours if the terminal has them, and one written in the terminal's
// first 8 colours otherwise.
func DefaultTheme(colors int) string {
	if colors >= 256 {
		return "catppuccin-mocha"
	}
	return "basic"
}

// ChooseTheme loads the theme name, or the default theme for a terminal of
// colors colours if name is empty. An unknown name is reported in the
// error, and the default used instead. So is a theme that cannot be read,
// unless a shipped theme has the name, which is used instead.
func ChooseTheme(name string, colors int) (*Theme, error) {
	return chooseTheme(name, DefaultTheme(colors), userThemeDir())
}

// chooseTheme loads the theme name, or defaultName if name is empty, and
// returns an error to show if it falls back to another. A user theme that
// cannot be read falls back to the shipped theme that name chooses, if
// there is one. Otherwise the fallback is the shipped theme defaultName,
// which a broken user theme of that name cannot replace.
func chooseTheme(name, defaultName, userDir string) (*Theme, error) {
	if name == "" {
		name = defaultName
	}
	theme, err := loadTheme(name, userDir)
	if err == nil {
		return theme, nil
	}
	if errors.Is(err, ErrUnknownTheme) {
		fallback, _ := loadTheme(defaultName, "")
		return fallback, fmt.Errorf("Unknown theme (%s); using the default.", name)
	}
	if shipped, shippedErr := loadTheme(name, ""); shippedErr == nil {
		return shipped, fmt.Errorf("Cannot read theme (%s): %v; using the shipped one.", name, err)
	}
	fallback, _ := loadTheme(defaultName, "")
	return fallback, fmt.Errorf("Cannot read theme (%s): %v; using the default.", name, err)
}

// paletteRGB returns the usual xterm colour for palette index i.
func paletteRGB(i int) (int, int, int) {
	base := [16][3]int{
		{0, 0, 0}, {205, 0, 0}, {0, 205, 0}, {205, 205, 0},
		{0, 0, 238}, {205, 0, 205}, {0, 205, 205}, {229, 229, 229},
		{127, 127, 127}, {255, 0, 0}, {0, 255, 0}, {255, 255, 0},
		{92, 92, 255}, {255, 0, 255}, {0, 255, 255}, {255, 255, 255},
	}
	switch {
	case i < 16:
		return base[i][0], base[i][1], base[i][2]
	case i < 232:
		steps := [6]int{0, 95, 135, 175, 215, 255}
		i -= 16
		return steps[i/36], steps[i/6%6], steps[i%6]
	default:
		v := 8 + (i-232)*10
		return v, v, v
	}
}

// TerminalColor returns the palette index that best shows c on a terminal
// with the given number of colours, or -1 for the terminal's default. On a
// terminal with 256 colours or more, an RGB colour is matched only against
// the colour cube and grey ramp, as terminals often change the first 16.
func TerminalColor(c Color, colors int) int {
	switch {
	case !c.RGB && c.Index < 0:
		return -1
	case !c.RGB && c.Index < colors:
		return c.Index
	case !c.RGB:
		r, g, b := paletteRGB(c.Index)
		return nearestColor(r, g, b, 0, colors)
	case colors >= 256:
		return nearestColor(c.R, c.G, c.B, 16, 256)
	default:
		return nearestColor(c.R, c.G, c.B, 0, colors)
	}
}

// nearestColor finds the palette colour from first up to end closest to
// r,g,b. Closeness is measured in OKLab, where equal distances look about
// equally different, so that a colour keeps its hue and lightness better
// than it does by distance in sRGB, which overweights green and blue.
func nearestColor(r, g, b, first, end int) int {
	target := toOklab(r, g, b)
	best, bestDist := first, math.Inf(1)
	for i := first; i < min(end, 256); i++ {
		if d := target.distance(paletteOklab[i]); d < bestDist {
			best, bestDist = i, d
		}
	}
	return best
}

type oklab struct{ l, a, b float64 }

var paletteOklab = func() (lab [256]oklab) {
	for i := range lab {
		lab[i] = toOklab(paletteRGB(i))
	}
	return lab
}()

func (c oklab) distance(o oklab) float64 {
	dl, da, db := c.l-o.l, c.a-o.a, c.b-o.b
	return dl*dl + da*da + db*db
}

// toOklab converts an sRGB colour to OKLab, by Björn Ottosson's matrices.
func toOklab(r, g, b int) oklab {
	lr, lg, lb := linearSRGB(r), linearSRGB(g), linearSRGB(b)
	l := math.Cbrt(0.4122214708*lr + 0.5363325363*lg + 0.0514459929*lb)
	m := math.Cbrt(0.2119034982*lr + 0.6806995451*lg + 0.1073969566*lb)
	s := math.Cbrt(0.0883024619*lr + 0.2817188376*lg + 0.6299787005*lb)
	return oklab{
		l: 0.2104542553*l + 0.7936177850*m - 0.0040720468*s,
		a: 1.9779984951*l - 2.4285922050*m + 0.4505937099*s,
		b: 0.0259040371*l + 0.7827717662*m - 0.8086757660*s,
	}
}

func linearSRGB(v int) float64 {
	c := float64(v) / 255
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}
