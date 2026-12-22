package highlight

import (
	"slices"
	"strings"
	"testing"
)

func TestEveryShippedThemeLoads(t *testing.T) {
	names := ThemeNames()
	if !slices.IsSorted(names) {
		t.Errorf("names are not sorted: %v", names)
	}
	for _, want := range []string{"catppuccin-mocha", "catppuccin-latte", "basic", "simple"} {
		if !slices.Contains(names, want) {
			t.Errorf("no theme %s", want)
		}
	}
	if slices.Contains(names, "aurora-x") {
		t.Error("aurora-x is GPL-3.0, and must not be shipped")
	}
	for _, name := range names {
		theme, err := LoadTheme(name)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if theme.Type != "dark" && theme.Type != "light" {
			t.Errorf("%s: type %q", name, theme.Type)
		}
	}
}

func TestLoadThemeRefusesUnknownNames(t *testing.T) {
	for _, name := range []string{"no-such-theme", "../data/dracula", "", "aurora-x"} {
		if _, err := LoadTheme(name); err == nil {
			t.Errorf("%q loaded", name)
		}
	}
}

func TestDefaultThemesExist(t *testing.T) {
	for _, colors := range []int{8, 16, 256} {
		if !slices.Contains(ThemeNames(), DefaultTheme(colors)) {
			t.Errorf("%d colours: no theme %s", colors, DefaultTheme(colors))
		}
	}
}

func TestOldSchemeNamesLoadTheirThemes(t *testing.T) {
	names := ThemeNames()
	for alias, name := range themeAliases {
		if slices.Contains(names, alias) {
			t.Errorf("%s is a theme's name, and cannot be an alias", alias)
		}
		if !slices.Contains(names, name) {
			t.Errorf("%s names %s, which is not shipped", alias, name)
			continue
		}
		got, err := LoadTheme(alias)
		if err != nil {
			t.Errorf("%s: %v", alias, err)
			continue
		}
		want, _ := LoadTheme(name)
		if got.Name != want.Name {
			t.Errorf("%s loaded %q, not %q", alias, got.Name, want.Name)
		}
	}
}

// The palette themes draw as micro's schemes basic and simple did: the
// colours are palette indices, and the default colour is the terminal's.
func TestPaletteThemes(t *testing.T) {
	palette := func(i int) Color { return Color{Index: i} }
	for _, c := range []struct {
		theme, path string
		want        Style
	}{
		{"basic", "source.go", Style{FG: DefaultColor, BG: DefaultColor}},
		{"basic", "source.go comment.line.double-slash.go", Style{FG: palette(6), BG: DefaultColor}},
		{"basic", "source.go comment.line.double-slash.go comment.todo.ludwig", Style{FG: palette(7), BG: DefaultColor, Bold: true}},
		{"basic", "source.go string.quoted.double.go", Style{FG: palette(2), BG: DefaultColor}},
		{"basic", "source.go string.quoted.double.go constant.character.escape.go", Style{FG: palette(7), BG: DefaultColor}},
		{"basic", "source.go keyword.control.go", Style{FG: palette(3), BG: DefaultColor}},
		{"basic", "source.go storage.type.numeric.go", Style{FG: palette(4), BG: DefaultColor}},
		{"basic", "source.diff markup.inserted.diff", Style{FG: palette(10), BG: DefaultColor}},
		{"basic", "source.c meta.preprocessor.c punctuation.section.parens.begin.bracket.round.c", Style{FG: DefaultColor, BG: DefaultColor}},
		{"simple", "source.go comment.line.double-slash.go comment.todo.ludwig", Style{FG: DefaultColor, BG: palette(11), Bold: true}},
		{"simple", "source.go invalid.illegal.go", Style{FG: DefaultColor, BG: palette(9)}},
		{"simple", "source.go entity.name.function.go", Style{FG: palette(6), BG: DefaultColor}},
		{"simple", "source.go keyword.operator.go", Style{FG: palette(3), BG: DefaultColor}},
		{"simple", "source.micro.ada constant.numeric.ada", Style{FG: palette(1), BG: DefaultColor}},
	} {
		theme, err := LoadTheme(c.theme)
		if err != nil {
			t.Fatal(err)
		}
		if got := pushPath(theme, c.path).Style(); got != c.want {
			t.Errorf("%s: %s is %+v, want %+v", c.theme, c.path, got, c.want)
		}
	}
}

func TestShippedThemesMakeTodoBold(t *testing.T) {
	theme, err := LoadTheme("catppuccin-mocha")
	if err != nil {
		t.Fatal(err)
	}
	comment := pushPath(theme, "source.go comment.line.double-slash.go").Style()
	todo := pushPath(theme, "source.go comment.line.double-slash.go comment.todo.ludwig").Style()
	if !todo.Bold {
		t.Error("TODO is not bold")
	}
	if todo.FG != comment.FG {
		t.Errorf("TODO is %+v, not the comment's colour %+v", todo.FG, comment.FG)
	}
}

func TestThemeRuleWinsOverLudwigs(t *testing.T) {
	theme, err := parseTheme([]byte(`{"tokenColors": [
		{"scope": "comment.todo", "settings": {"fontStyle": "italic", "foreground": "#ff0000"}}
	]}`), ludwigRules)
	if err != nil {
		t.Fatal(err)
	}
	got := pushPath(theme, "source.go comment.todo.ludwig").Style()
	want := Style{FG: rgb(0xff, 0, 0), BG: rgb(0x1e, 0x1e, 0x1e), Italic: true}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// greenscreen tells its greens apart by weight and slant as much as by
// brightness, so its font styles matter as much as its colours.
func TestGreenscreen(t *testing.T) {
	theme, err := LoadTheme("greenscreen")
	if err != nil {
		t.Fatal(err)
	}
	black := rgb(0, 0, 0)
	for _, c := range []struct {
		path string
		want Style
	}{
		{"source.go", Style{FG: rgb(0, 0xd7, 0), BG: black}},
		{"source.go comment.line.double-slash.go", Style{FG: rgb(0, 0x87, 0), BG: black, Italic: true}},
		{"source.go comment.line.double-slash.go comment.todo.ludwig", Style{FG: rgb(0xaf, 0xff, 0xaf), BG: black, Bold: true}},
		{"source.go keyword.control.go", Style{FG: rgb(0x5f, 0xff, 0x5f), BG: black, Bold: true}},
		{"source.go keyword.operator.assignment.go", Style{FG: rgb(0, 0xff, 0), BG: black}},
		{"source.css constant.numeric.css keyword.other.unit.px.css", Style{FG: rgb(0xaf, 0xff, 0xaf), BG: black}},
		{"source.go constant.language.go", Style{FG: rgb(0xaf, 0xff, 0xaf), BG: black, Bold: true}},
		{"source.go variable.parameter.go", Style{FG: rgb(0, 0xd7, 0), BG: black, Italic: true}},
		{"source.go variable.other.go", Style{FG: rgb(0, 0xd7, 0), BG: black}},
		{"source.go entity.name.function.support.go", Style{FG: rgb(0x87, 0xff, 0x87), BG: black}},
		{"source.go string.quoted.double.go constant.character.escape.go", Style{FG: rgb(0xaf, 0xff, 0xaf), BG: black}},
		{"text.html.markdown markup.underline.link.markdown", Style{FG: rgb(0x5f, 0xff, 0x5f), BG: black, Underline: true}},
		{"text.html.markdown markup.quote.markdown", Style{FG: rgb(0x5f, 0xd7, 0x87), BG: black, Italic: true}},
		{"source.go invalid.illegal.go", Style{FG: black, BG: rgb(0, 0xff, 0), Bold: true}},
	} {
		if got := pushPath(theme, c.path).Style(); got != c.want {
			t.Errorf("%s is %+v, want %+v", c.path, got, c.want)
		}
	}
}

// greenscreen underlines a function's name where it is defined, and only
// where the grammar tells a definition from a call.
func TestGreenscreenUnderlinesFunctionDefinitions(t *testing.T) {
	theme, err := LoadTheme("greenscreen")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		path      string
		underline bool
	}{
		{"source.go entity.name.function.go", true},
		{"source.go entity.name.function.support.go", false},
		{"source.c meta.function.c meta.function.definition.parameters.c entity.name.function.c", true},
		{"source.c meta.block.c meta.function-call.c entity.name.function.c", false},
		{"source.cpp meta.function.definition.cpp meta.head.function.definition.cpp entity.name.function.definition.cpp", true},
		{"source.python meta.function.python entity.name.function.python", true},
		{"source.rust meta.function.definition.rust entity.name.function.rust", true},
		{"source.rust meta.function.call.rust entity.name.function.rust", false},
		{"source.js meta.function.js meta.definition.function.js entity.name.function.js", true},
		{"source.js meta.function.js meta.block.js meta.function-call.js entity.name.function.js", false},
		{"source.java meta.class.java meta.class.body.java meta.method.java meta.method.identifier.java entity.name.function.java", true},
		{"source.java meta.method.java meta.method.body.java meta.method-call.java entity.name.function.java", false},
		{"source.kotlin entity.name.function.declaration.kotlin", true},
		{"source.kotlin entity.name.function.call.kotlin", false},
		{"source.objc meta.function.objc meta.return-type.objc entity.name.function.objc", true},
		{"source.ballerina meta.function.ballerina meta.block.ballerina meta.type.annotation.ballerina entity.name.function.ballerina", false},
		{"source.cs entity.name.function.cs", false},
		{"text.csv entity.name.function.rainbow3", false},
	} {
		style := pushPath(theme, c.path).Style()
		if style.Underline != c.underline {
			t.Errorf("%s: underline %v, want %v", c.path, style.Underline, c.underline)
		}
		if style.FG != rgb(0x87, 0xff, 0x87) && !strings.HasPrefix(c.path, "text.csv") {
			t.Errorf("%s: colour %+v, not a function's", c.path, style.FG)
		}
	}
}

// oblivion draws each kind of token in the legend colour of the keycap that
// names it: red for RET and JMP, lavender for CALL, amber for ADD, blue for
// PUSH and POP.
func TestOblivion(t *testing.T) {
	theme, err := LoadTheme("oblivion")
	if err != nil {
		t.Fatal(err)
	}
	gew := rgb(0x24, 0x27, 0x26)
	red, lavender, amber := rgb(0xf5, 0x55, 0x3a), rgb(0xa3, 0x99, 0xc2), rgb(0xf0, 0xa9, 0x00)
	blue, green := rgb(0x00, 0xaf, 0xc8), rgb(0x9d, 0xcd, 0x38)
	for _, c := range []struct {
		path string
		want Style
	}{
		{"source.go", Style{FG: rgb(0xd1, 0xce, 0xc5), BG: gew}},
		{"source.go comment.line.double-slash.go", Style{FG: rgb(0x8a, 0x8d, 0x87), BG: gew, Italic: true}},
		{"source.go comment.line.double-slash.go comment.todo.ludwig", Style{FG: amber, BG: gew, Bold: true}},
		{"source.go keyword.control.go", Style{FG: red, BG: gew}},
		{"source.go storage.type.numeric.go", Style{FG: blue, BG: gew}},
		{"source.go entity.name.type.go", Style{FG: blue, BG: gew}},
		{"source.go entity.name.function.go", Style{FG: lavender, BG: gew}},
		{"source.go string.quoted.double.go", Style{FG: green, BG: gew}},
		{"source.go string.quoted.double.go constant.character.escape.go", Style{FG: amber, BG: gew}},
		{"source.go constant.numeric.decimal.go", Style{FG: amber, BG: gew}},
		{"source.go constant.language.go", Style{FG: amber, BG: gew, Italic: true}},
		{"source.go keyword.operator.assignment.go", Style{FG: rgb(0xb4, 0xb1, 0xa9), BG: gew}},
		{"source.go variable.parameter.go", Style{FG: rgb(0xd1, 0xce, 0xc5), BG: gew, Italic: true}},
		{"text.html.markdown markup.heading.markdown", Style{FG: red, BG: gew, Bold: true}},
		{"text.html.markdown markup.underline.link.markdown", Style{FG: blue, BG: gew, Underline: true}},
		{"source.diff markup.inserted.diff", Style{FG: green, BG: gew}},
		{"source.diff markup.deleted.diff", Style{FG: red, BG: gew}},
		{"source.go invalid.illegal.go", Style{FG: rgb(0xec, 0xe9, 0xe1), BG: rgb(0xd9, 0x31, 0x0c)}},
	} {
		if got := pushPath(theme, c.path).Style(); got != c.want {
			t.Errorf("%s is %+v, want %+v", c.path, got, c.want)
		}
	}
}
