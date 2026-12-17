package highlight

import (
	"slices"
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
		if !slices.Contains(ThemeNames(), DefaultScheme(colors)) {
			t.Errorf("%d colours: no theme %s", colors, DefaultScheme(colors))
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

func TestThemesEnabled(t *testing.T) {
	t.Setenv("LUD_THEMES", "")
	if ThemesEnabled() {
		t.Error("enabled with LUD_THEMES empty")
	}
	t.Setenv("LUD_THEMES", "1")
	if !ThemesEnabled() {
		t.Error("not enabled with LUD_THEMES set")
	}
}
