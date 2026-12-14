package highlight

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEverySchemeLoads(t *testing.T) {
	names := SchemeNames()
	require.Len(t, names, 30)
	assert.Contains(t, names, "basic")
	for _, flavour := range []string{"frappe", "latte", "macchiato", "mocha"} {
		assert.Contains(t, names, "catppuccin-"+flavour)
	}
	for _, name := range names {
		scheme, err := LoadScheme(name)
		require.NoError(t, err, name)
		assert.NotEmpty(t, scheme, name)
		styles := scheme.Styles()
		require.Contains(t, styles, "comment", name)
		assert.NotEqual(t, styles["default"], styles["comment"], "%s: comments look like plain text", name)
	}
}

// upstreamColorMistakes are the colours in micro's own schemes that micro
// does not understand either, and so draws in the scheme's default colour.
var upstreamColorMistakes = map[string]string{
	"cmc-16 hlsearch":        "darkgreen",
	"geany color-column":     "geren",
	"simple preproc.shebang": "comment",
}

func TestEverySchemeColorParses(t *testing.T) {
	for _, name := range SchemeNames() {
		scheme, err := LoadScheme(name)
		require.NoError(t, err, name)
		for group, str := range scheme {
			words := strings.Split(str, " ")
			for _, color := range strings.Split(words[len(words)-1], ",") {
				color = strings.TrimSpace(color)
				if color == "" || color == "default" || upstreamColorMistakes[name+" "+group] == color {
					continue
				}
				_, ok := ParseColor(color)
				assert.True(t, ok, "%s: %s %q has the colour %q", name, group, str, color)
			}
		}
	}
}

func TestDefaultSchemesExist(t *testing.T) {
	for _, colors := range []int{8, 16, 256} {
		_, err := LoadScheme(DefaultScheme(colors))
		assert.NoError(t, err, "%d colours", colors)
	}
}

func TestUnknownScheme(t *testing.T) {
	for _, name := range []string{"nosuch", "../syntax/go", ""} {
		_, err := LoadScheme(name)
		assert.Error(t, err, name)
	}
}

func TestParseScheme(t *testing.T) {
	scheme := ParseScheme([]byte(`# a comment
color-link default "#F8F8F2,#282828"
color-link comment "#75715E"
color-link comment "bold #75715E"
color-link   type   "green"
include "other"
`))
	assert.Equal(t, Scheme{
		"default": "#F8F8F2,#282828",
		"comment": "bold #75715E",
		"type":    "green",
	}, scheme)
}

func rgb(r, g, b int) Color { return Color{Index: -1, RGB: true, R: r, G: g, B: b} }

func TestParseStyle(t *testing.T) {
	def := Style{FG: rgb(1, 2, 3), BG: rgb(4, 5, 6)}
	tests := []struct {
		in   string
		want Style
	}{
		{"#102030", Style{FG: rgb(16, 32, 48), BG: def.BG}},
		{"#102030,#405060", Style{FG: rgb(16, 32, 48), BG: rgb(64, 80, 96)}},
		{",brightred", Style{FG: def.FG, BG: Color{Index: 9}}},
		{"default,red", Style{FG: def.FG, BG: Color{Index: 1}}},
		{"bold italic 196", Style{FG: Color{Index: 196}, BG: def.BG, Bold: true, Italic: true}},
		{"underline reverse black,white", Style{FG: Color{Index: 0}, BG: Color{Index: 7}, Underline: true, Reverse: true}},
		// As in micro: only the last word holds colours, so the space here
		// leaves just a foreground; and an unknown colour is the default.
		{"231, 196", Style{FG: Color{Index: 196}, BG: def.BG}},
		{"bold geren", Style{FG: def.FG, BG: def.BG, Bold: true}},
		// 0 is the terminal's own colour, not the scheme's default, as
		// sunny-day's "0,230" relies on.
		{"0,230", Style{FG: DefaultColor, BG: Color{Index: 230}}},
		{"black,0", Style{FG: Color{Index: 0}, BG: DefaultColor}},
	}
	for _, tc := range tests {
		assert.Equal(t, tc.want, ParseStyle(tc.in, def), tc.in)
	}
}

func TestParseColor(t *testing.T) {
	tests := []struct {
		in     string
		want   Color
		wantOK bool
	}{
		{"0", DefaultColor, true},
		{"black", Color{Index: 0}, true},
		{"brightblack", Color{Index: 8}, true},
		{"red", Color{Index: 1}, true},
		{"brightred", Color{Index: 9}, true},
		{"white", Color{Index: 7}, true},
		{"brightwhite", Color{Index: 15}, true},
		{"42", Color{Index: 42}, true},
		{"darkgreen", DefaultColor, false},
		{"Red", DefaultColor, false},
		{"1", Color{Index: 1}, true},
		{"255", Color{Index: 255}, true},
		{"256", DefaultColor, false},
		{"-1", DefaultColor, false},
		{"default", DefaultColor, false},
		{"", DefaultColor, false},
		{"#00Ff80", rgb(0, 255, 128), true},
		{"#00ff8", DefaultColor, false},
	}
	for _, tc := range tests {
		got, ok := ParseColor(tc.in)
		assert.Equal(t, tc.want, got, tc.in)
		assert.Equal(t, tc.wantOK, ok, tc.in)
	}
}

func TestSunnyDayUsesTheTerminalForeground(t *testing.T) {
	scheme, err := LoadScheme("sunny-day")
	require.NoError(t, err)
	styles := scheme.Styles()
	for _, group := range []string{"default", "statement", "hlsearch"} {
		assert.Equal(t, DefaultColor, styles[group].FG, group)
	}
}

func TestStylesUseTheDefaultGroup(t *testing.T) {
	styles := Scheme{"default": "#ffffff,#000010", "comment": "#808080"}.Styles()
	assert.Equal(t, rgb(0, 0, 16), styles["comment"].BG, "a group without a background takes the default's")

	plain := Scheme{"comment": "blue"}.Styles()
	assert.Equal(t, DefaultColor, plain["comment"].BG, "with no default group, the terminal's own background")
}

func TestTerminalColor(t *testing.T) {
	tests := []struct {
		c      Color
		colors int
		want   int
	}{
		{DefaultColor, 256, -1},
		{Color{Index: 0}, 256, 0},
		{Color{Index: 0}, 8, 0},
		{Color{Index: 3}, 8, 3},
		{Color{Index: 9}, 16, 9},
		{Color{Index: 9}, 8, 1},
		{Color{Index: 196}, 8, 1},
		{rgb(0x1e, 0x1e, 0x2e), 256, 235},
		{rgb(0xff, 0x00, 0x00), 256, 196},
		{rgb(0xe0, 0xe0, 0xe0), 8, 7},
		{rgb(0x10, 0x10, 0x10), 8, 0},
	}
	for _, tc := range tests {
		assert.Equal(t, tc.want, TerminalColor(tc.c, tc.colors), "%+v on %d colours", tc.c, tc.colors)
	}
}
