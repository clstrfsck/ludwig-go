package highlight

import (
	"bufio"
	"bytes"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Color is a colour in a scheme: an index into the terminal's palette, a
// red-green-blue value, or the terminal's default.
type Color struct {
	Index   int // palette index, or -1 when RGB is set or for the default
	RGB     bool
	R, G, B int
}

// DefaultColor is the terminal's own foreground or background.
var DefaultColor = Color{Index: -1}

// Style is how a syntax group is drawn.
type Style struct {
	FG, BG                           Color
	Bold, Italic, Underline, Reverse bool
}

// Scheme is a colour scheme: the style string, in micro's format, for each
// group it names.
type Scheme map[string]string

// SchemeNames returns the names of the colour schemes Ludwig has, sorted.
func SchemeNames() []string {
	entries, _ := ColorSchemes.ReadDir("colorschemes")
	var names []string
	for _, e := range entries {
		if name, ok := strings.CutSuffix(e.Name(), ".micro"); ok {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

// LoadScheme reads the colour scheme called name. It fails if there is no
// such scheme.
func LoadScheme(name string) (Scheme, error) {
	if strings.ContainsAny(name, `/\`) {
		return nil, fmt.Errorf("unknown colour scheme (%s)", name)
	}
	data, err := ColorSchemes.ReadFile(path.Join("colorschemes", name+".micro"))
	if err != nil {
		return nil, fmt.Errorf("unknown colour scheme (%s)", name)
	}
	return ParseScheme(data), nil
}

var colorLink = regexp.MustCompile(`^color-link\s+(\S+)\s+"(.*)"$`)

// ParseScheme reads a colour scheme in micro's format, taking its
// color-link lines; a later line for a group replaces an earlier one.
func ParseScheme(data []byte) Scheme {
	scheme := Scheme{}
	lines := bufio.NewScanner(bytes.NewReader(data))
	for lines.Scan() {
		if m := colorLink.FindStringSubmatch(strings.TrimSpace(lines.Text())); m != nil {
			scheme[m[1]] = m[2]
		}
	}
	return scheme
}

// Styles resolves the scheme's style strings. Colours a group leaves out,
// or gives as "default", are those of the scheme's "default" group, or the
// terminal's own if it has none. As in micro, a group named for a colour,
// such as "brightred", is drawn in that colour unless the scheme styles it;
// some syntax files, such as the one for patches, use only those.
func (s Scheme) Styles() map[string]Style {
	def := Style{FG: DefaultColor, BG: DefaultColor}
	if str, ok := s["default"]; ok {
		def = ParseStyle(str, def)
	}
	styles := map[string]Style{}
	for _, name := range colorNames {
		for _, group := range []string{name, "bright" + name} {
			styles[group] = ParseStyle(group, def)
		}
	}
	for group, str := range s {
		if group == "default" {
			styles[group] = def
		} else {
			styles[group] = ParseStyle(str, def)
		}
	}
	return styles
}

// GroupStyle returns the style styles gives a syntax group, or failing
// that the nearest group it belongs to: for "constant.string.char", that of
// "constant.string", then of "constant".
func GroupStyle[S any](styles map[string]S, group string) (S, bool) {
	for {
		if style, ok := styles[group]; ok {
			return style, true
		}
		i := strings.LastIndex(group, ".")
		if i < 0 {
			var none S
			return none, false
		}
		group = group[:i]
	}
}

// ParseStyle reads a style string as micro does: the colours are the last
// space-separated word, foreground and background split by a comma, and the
// attributes are any of "bold", "italic", "underline" and "reverse"
// anywhere in the string. A colour that is missing, "default" or not
// understood is taken from def.
func ParseStyle(str string, def Style) Style {
	words := strings.Split(str, " ")
	fg, bg, _ := strings.Cut(words[len(words)-1], ",")
	style := Style{FG: def.FG, BG: def.BG}
	if c, ok := ParseColor(strings.TrimSpace(fg)); ok {
		style.FG = c
	}
	if c, ok := ParseColor(strings.TrimSpace(bg)); ok {
		style.BG = c
	}
	style.Bold = strings.Contains(str, "bold")
	style.Italic = strings.Contains(str, "italic")
	style.Underline = strings.Contains(str, "underline")
	style.Reverse = strings.Contains(str, "reverse")
	return style
}

var colorNames = []string{
	"black", "red", "green", "yellow", "blue", "magenta", "cyan", "white",
}

// ParseColor reads a colour as micro's schemes write one: a name such as
// "red" or "brightred", a palette number from 1 to 255, or "#rrggbb". The
// number 0 is the terminal's own colour, as in micro, not palette black;
// "black" names that. It reports false for "default", an empty string, or
// anything else.
func ParseColor(str string) (Color, bool) {
	for i, name := range colorNames {
		switch str {
		case name:
			return Color{Index: i}, true
		case "bright" + name:
			return Color{Index: i + 8}, true
		}
	}
	if n, err := strconv.Atoi(str); err == nil && n >= 0 && n <= 255 {
		if n == 0 {
			return DefaultColor, true
		}
		return Color{Index: n}, true
	}
	if hex, ok := strings.CutPrefix(str, "#"); ok && len(hex) == 6 {
		if v, err := strconv.ParseUint(hex, 16, 32); err == nil {
			return Color{Index: -1, RGB: true, R: int(v >> 16), G: int(v >> 8 & 0xFF), B: int(v & 0xFF)}, true
		}
	}
	return DefaultColor, false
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

// nearestColor finds the palette colour from first up to end closest to r,g,b.
func nearestColor(r, g, b, first, end int) int {
	best, bestDist := first, -1
	for i := first; i < min(end, 256); i++ {
		pr, pg, pb := paletteRGB(i)
		d := (r-pr)*(r-pr) + (g-pg)*(g-pg) + (b-pb)*(b-pb)
		if bestDist < 0 || d < bestDist {
			best, bestDist = i, d
		}
	}
	return best
}
