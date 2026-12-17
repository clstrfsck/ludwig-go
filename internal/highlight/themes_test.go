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
	for _, want := range []string{"catppuccin-mocha", "catppuccin-latte", defaultTheme} {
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
