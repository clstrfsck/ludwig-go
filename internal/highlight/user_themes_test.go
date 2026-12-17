package highlight

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const userTheme = `{
	"name": "Mine",
	"type": "dark",
	"colors": {"editor.background": "#102030", "editor.foreground": "#c0c0c0"},
	"tokenColors": [{"scope": "comment", "settings": {"foreground": "#ff0000"}}]
}`

func writeThemes(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func mustLoad(t *testing.T, name, dir string) *Theme {
	t.Helper()
	theme, err := loadTheme(name, dir)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return theme
}

func background(theme *Theme) Color { return theme.DefaultStyle().BG }

func TestUserThemeIsChosenByNameWithLudwigsRule(t *testing.T) {
	theme := mustLoad(t, "mine", writeThemes(t, map[string]string{"mine.json": userTheme}))
	if got := background(theme); got != rgb(0x10, 0x20, 0x30) {
		t.Errorf("background %+v", got)
	}
	got := pushPath(theme, "source.go comment.line.go comment.todo.ludwig").Style()
	want := Style{FG: rgb(0xff, 0, 0), BG: rgb(0x10, 0x20, 0x30), Bold: true}
	if got != want {
		t.Errorf("TODO is %+v, want %+v", got, want)
	}
}

func TestUserThemeReplacesShippedOne(t *testing.T) {
	dir := writeThemes(t, map[string]string{"dracula.json": userTheme})
	if got := background(mustLoad(t, "dracula", dir)); got != rgb(0x10, 0x20, 0x30) {
		t.Errorf("background %+v, not the user's", got)
	}
	if got := background(mustLoad(t, "dracula", "")); got == rgb(0x10, 0x20, 0x30) {
		t.Error("the shipped theme has the user's background")
	}
}

func TestAliasReadsTheUsersReplacementOfItsTheme(t *testing.T) {
	dir := writeThemes(t, map[string]string{"solarized-dark.json": userTheme})
	if got := background(mustLoad(t, "solarized-tc", dir)); got != rgb(0x10, 0x20, 0x30) {
		t.Errorf("background %+v, not the user's", got)
	}
}

func TestUserThemeWinsOverAnAliasOfItsName(t *testing.T) {
	dir := writeThemes(t, map[string]string{"solarized-tc.json": userTheme})
	if got := mustLoad(t, "solarized-tc", dir).Name; got != "Mine" {
		t.Errorf("loaded %q, not the user's theme", got)
	}
}

func TestIncludeOfAUserTheme(t *testing.T) {
	dir := writeThemes(t, map[string]string{
		"base.json": `{"name": "Base", "type": "light",
			"colors": {"editor.background": "#ffffff", "editor.foreground": "#000000"},
			"tokenColors": [
				{"scope": "comment", "settings": {"foreground": "#00ff00"}},
				{"scope": "string", "settings": {"foreground": "#0000ff"}}
			]}`,
		"mine.json": `{"include": "./base.json", "name": "Mine",
			"colors": {"editor.background": "#102030"},
			"tokenColors": [{"scope": "comment", "settings": {"foreground": "#ff0000"}}]}`,
	})
	theme := mustLoad(t, "mine", dir)
	if theme.Name != "Mine" || theme.Type != "light" {
		t.Errorf("name %q, type %q", theme.Name, theme.Type)
	}
	if got := theme.DefaultStyle(); got.FG != rgb(0, 0, 0) || got.BG != rgb(0x10, 0x20, 0x30) {
		t.Errorf("default style %+v: the background is the theme's own, the foreground its base's", got)
	}
	if got := pushPath(theme, "source.go comment.line.go").Style().FG; got != rgb(0xff, 0, 0) {
		t.Errorf("comment %+v: the theme's own rule comes after its base's, and wins", got)
	}
	if got := pushPath(theme, "source.go string.quoted.go").Style().FG; got != rgb(0, 0, 0xff) {
		t.Errorf("string %+v, not its base's", got)
	}
}

func TestIncludeOfAShippedTheme(t *testing.T) {
	dir := writeThemes(t, map[string]string{
		"mine.json": `{"include": "catppuccin-mocha.json",
			"tokenColors": [{"scope": "comment", "settings": {"foreground": "#ff0000"}}]}`,
	})
	theme := mustLoad(t, "mine", dir)
	shipped := mustLoad(t, "catppuccin-mocha", "")
	const str = "source.go string.quoted.double.go"
	if got, want := pushPath(theme, str).Style(), pushPath(shipped, str).Style(); got != want {
		t.Errorf("string %+v, not the shipped theme's %+v", got, want)
	}
	if background(theme) != background(shipped) {
		t.Error("the background is not the shipped theme's")
	}
}

func TestUserThemeCanBuildOnTheShippedThemeItReplaces(t *testing.T) {
	dir := writeThemes(t, map[string]string{
		"catppuccin-mocha.json": `{"include": "./catppuccin-mocha.json",
			"tokenColors": [{"scope": "comment", "settings": {"foreground": "#ff0000"}}]}`,
	})
	theme := mustLoad(t, "catppuccin-mocha", dir)
	shipped := mustLoad(t, "catppuccin-mocha", "")
	if got := pushPath(theme, "source.go comment.line.go").Style().FG; got != rgb(0xff, 0, 0) {
		t.Errorf("comment %+v, not the user's", got)
	}
	const str = "source.go string.quoted.double.go"
	if got, want := pushPath(theme, str).Style(), pushPath(shipped, str).Style(); got != want {
		t.Errorf("string %+v, not the shipped theme's %+v", got, want)
	}
}

func TestNonFilesLeaveNamesToShippedThemes(t *testing.T) {
	dir := writeThemes(t, map[string]string{
		"mine.json": `{"include": "./dracula.json", "tokenColors": []}`,
	})
	for _, name := range []string{"dracula.json", "solarized-tc.json", "solarized-dark.json"} {
		if err := os.Mkdir(filepath.Join(dir, name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(dir, "nowhere.json"), filepath.Join(dir, "monokai.json")); err != nil {
		t.Fatal(err)
	}
	for name, shipped := range map[string]string{
		"dracula":      "dracula",
		"solarized-tc": "solarized-dark",
		"monokai":      "monokai",
		"mine":         "dracula",
	} {
		got, err := loadTheme(name, dir)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if background(got) != background(mustLoad(t, shipped, "")) {
			t.Errorf("%s: not the shipped %s's background", name, shipped)
		}
	}
}

func TestThemesDirectoryThatIsAFileHasNoThemes(t *testing.T) {
	dir := writeThemes(t, map[string]string{"themes": userTheme})
	themes := filepath.Join(dir, "themes")
	if _, err := loadTheme("dracula", themes); err != nil {
		t.Error(err)
	}
	if names := userThemeNames(themes); names != nil {
		t.Errorf("names %v", names)
	}
}

func TestBrokenUserThemes(t *testing.T) {
	dir := writeThemes(t, map[string]string{
		"syntax.json":    "{\n  \"tokenColors\": [\n  }\n}",
		"type.json":      `{"colors": []}`,
		"no-rules.json":  `{"colors": {"editor.background": "#102030"}}`,
		"separate.json":  `{"tokenColors": "./rules.tmTheme"}`,
		"loop-a.json":    `{"include": "./loop-b.json", "tokenColors": []}`,
		"loop-b.json":    `{"include": "./loop-a.json", "tokenColors": []}`,
		"self.json":      `{"include": "./self.json", "tokenColors": []}`,
		"missing.json":   `{"include": "./nowhere.json", "tokenColors": []}`,
		"up.json":        `{"include": "../dracula.json", "tokenColors": []}`,
		"sub.json":       `{"include": "sub/dracula.json", "tokenColors": []}`,
		"plist.json":     `{"include": "./dracula.tmTheme", "tokenColors": []}`,
		"bad-base.json":  `{"include": "./syntax.json", "tokenColors": []}`,
		"list-base.json": `{"include": "./list.json", "tokenColors": []}`,
		"list.json":      userTheme,
	})
	for name, want := range map[string]string{
		"syntax":    "line 3: invalid character '}'",
		"type":      "line 1: json: cannot unmarshal array",
		"no-rules":  "no tokenColors",
		"separate":  "tokenColors in a separate file (./rules.tmTheme) are not supported",
		"loop-a":    "include (./loop-b.json): include loop (./loop-a.json)",
		"self":      "include loop (./self.json)",
		"missing":   "include (./nowhere.json) not found",
		"up":        "include (../dracula.json) is not a theme file in the same directory",
		"sub":       "include (sub/dracula.json) is not a theme file in the same directory",
		"plist":     "include (./dracula.tmTheme) is not a theme file in the same directory",
		"bad-base":  "include (./syntax.json): line 3:",
		"list-base": "include (./list.json) is not a theme file in the same directory",
	} {
		_, err := loadTheme(name, dir)
		if err == nil || !strings.HasPrefix(err.Error(), want) {
			t.Errorf("%s: error %v, want %q", name, err, want)
		}
	}
}

func TestUserThemeWithEmptyRulesIsPlain(t *testing.T) {
	theme := mustLoad(t, "plain", writeThemes(t, map[string]string{"plain.json": `{"tokenColors": []}`}))
	if got := pushPath(theme, "source.go comment.line.go").Style(); got != theme.DefaultStyle() {
		t.Errorf("comment %+v, not plain", got)
	}
}

func TestThemeNamesListUserThemesOnce(t *testing.T) {
	config := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", config)
	shipped := ThemeNames()
	dir := filepath.Join(config, "ludwig", "themes")
	if err := os.MkdirAll(filepath.Join(dir, "folder.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"mine.json", "dracula.json", "solarized-tc.json", "list.json", ".json", "notes.txt", `back\slash.json`} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(userTheme), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for link, target := range map[string]string{"linked.json": "mine.json", "folder-link.json": "folder.json", "dangling.json": "nowhere.json"} {
		if err := os.Symlink(target, filepath.Join(dir, link)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := LoadTheme("linked"); err != nil {
		t.Errorf("a link to a theme file: %v", err)
	}
	got := ThemeNames()
	want := append(slices.Clone(shipped), "linked", "mine", "solarized-tc")
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("got %v\nwant %v", got, want)
	}
	if _, err := LoadTheme("list"); err == nil {
		t.Error("a theme called list loaded")
	}
}

func TestMissingUserThemeDirectory(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(t.TempDir(), "nowhere"))
	if !slices.Equal(ThemeNames(), sortedShippedThemeNames()) {
		t.Errorf("names %v", ThemeNames())
	}
	if _, err := LoadTheme("dracula"); err != nil {
		t.Error(err)
	}
}

func sortedShippedThemeNames() []string {
	names := shippedThemeNames()
	slices.Sort(names)
	return names
}

func TestChooseTheme(t *testing.T) {
	dir := writeThemes(t, map[string]string{
		"catppuccin-mocha.json": "{",
		"dracula.json":          "{",
		"solarized-dark.json":   "{",
		"broken.json":           "{",
		"mine.json":             userTheme,
	})
	shipped := func(name string) Color { return background(mustLoad(t, name, "")) }
	const eof = "line 1: unexpected end of JSON input"
	for _, c := range []struct {
		name, err string
		bg        Color
	}{
		{"mine", "", rgb(0x10, 0x20, 0x30)},
		{"nosuch", "Unknown theme (nosuch); using the default.", shipped("catppuccin-mocha")},
		{"dracula", "Cannot read theme (dracula): " + eof + "; using the shipped one.", shipped("dracula")},
		{"solarized-tc", "Cannot read theme (solarized-tc): " + eof + "; using the shipped one.", shipped("solarized-dark")},
		{"", "Cannot read theme (catppuccin-mocha): " + eof + "; using the shipped one.", shipped("catppuccin-mocha")},
		{"broken", "Cannot read theme (broken): " + eof + "; using the default.", shipped("catppuccin-mocha")},
	} {
		theme, err := chooseTheme(c.name, "catppuccin-mocha", dir)
		gotErr := ""
		if err != nil {
			gotErr = err.Error()
		}
		if gotErr != c.err {
			t.Errorf("%q: error %q, want %q", c.name, gotErr, c.err)
		}
		if theme == nil || background(theme) != c.bg {
			t.Errorf("%q: not the expected theme", c.name)
		}
	}
}
