package highlight

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func loadTestTheme(t *testing.T, name string) *Theme {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "themes", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	theme, err := ParseTheme(data)
	if err != nil {
		t.Fatal(err)
	}
	return theme
}

func pushPath(theme *Theme, path string) *ScopePath {
	var p *ScopePath
	for scope := range strings.SplitSeq(path, " ") {
		p = theme.Push(p, scope)
	}
	return p
}

// goldenColor writes a theme colour as VS Code passes it to vscode-textmate.
func goldenColor(theme *Theme, id int) string {
	c := theme.colors[id]
	if c.a == 0xff {
		return fmt.Sprintf("#%02X%02X%02X", c.r, c.g, c.b)
	}
	return fmt.Sprintf("#%02X%02X%02X%02X", c.r, c.g, c.b, c.a)
}

func goldenFontStyle(font fontStyle) string {
	var words []string
	for i, word := range []string{"italic", "bold", "underline", "strikethrough"} {
		if font&(1<<i) != 0 {
			words = append(words, word)
		}
	}
	if len(words) == 0 {
		return "none"
	}
	return strings.Join(words, ",")
}

// TestThemeMatchesVSCode compares the style each theme gives each scope
// path with vscode-textmate's, from golden files made by
// tools/theme_golden.js.
func TestThemeMatchesVSCode(t *testing.T) {
	goldens, err := filepath.Glob(filepath.Join("testdata", "golden", "*.golden"))
	if err != nil || len(goldens) == 0 {
		t.Fatalf("no golden files: %v", err)
	}
	for _, golden := range goldens {
		name := strings.TrimSuffix(filepath.Base(golden), ".golden")
		t.Run(name, func(t *testing.T) {
			theme := loadTestTheme(t, name)
			f, err := os.Open(golden)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			lines := bufio.NewScanner(f)
			failures := 0
			for lines.Scan() {
				fields := strings.Split(lines.Text(), "\t")
				if len(fields) != 4 {
					t.Fatalf("bad golden line %q", lines.Text())
				}
				attrs := pushPath(theme, fields[3]).attrs
				got := []string{goldenColor(theme, attrs.fg), goldenColor(theme, attrs.bg), goldenFontStyle(attrs.font)}
				if want := fields[:3]; strings.Join(got, " ") != strings.Join(want, " ") {
					t.Errorf("%s:\n got %v\nwant %v", fields[3], got, want)
					if failures++; failures >= 10 {
						t.Fatal("too many differences")
					}
				}
			}
			if err := lines.Err(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func parseTestTheme(t *testing.T, json string) *Theme {
	t.Helper()
	theme, err := ParseTheme([]byte(json))
	if err != nil {
		t.Fatal(err)
	}
	return theme
}

func TestThemeDefaultStyle(t *testing.T) {
	tests := []struct {
		name, json string
		want       Style
	}{
		{"editor colours", `{"colors": {"editor.foreground": "#123456", "editor.background": "#abc"}}`,
			Style{FG: rgb(0x12, 0x34, 0x56), BG: rgb(0xaa, 0xbb, 0xcc)}},
		{"dark without colours", `{"type": "dark"}`, Style{FG: rgb(0xbb, 0xbb, 0xbb), BG: rgb(0x1e, 0x1e, 0x1e)}},
		{"light without colours", `{"type": "light"}`, Style{FG: rgb(0x33, 0x33, 0x33), BG: rgb(0xff, 0xff, 0xff)}},
		{"invalid colour", `{"type": "light", "colors": {"editor.foreground": "red"}}`,
			Style{FG: rgb(0x33, 0x33, 0x33), BG: rgb(0xff, 0xff, 0xff)}},
		{"rule without a scope is ignored", `{"colors": {"editor.foreground": "#111111"},
			"tokenColors": [{"settings": {"foreground": "#222222", "fontStyle": "bold"}}]}`,
			Style{FG: rgb(0x11, 0x11, 0x11), BG: rgb(0x1e, 0x1e, 0x1e)}},
		{"selector empty once trimmed sets the defaults", `{"colors": {"editor.foreground": "#111111"},
			"tokenColors": [{"scope": "string, ", "settings": {"foreground": "#222222", "fontStyle": "bold"}}]}`,
			Style{FG: rgb(0x22, 0x22, 0x22), BG: rgb(0x1e, 0x1e, 0x1e), Bold: true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parseTestTheme(t, tt.json).DefaultStyle(); got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestThemeLineNumberStyle(t *testing.T) {
	tests := []struct {
		name, json string
		want       Style
	}{
		{"gutter colours", `{"colors": {"editor.background": "#000000",
			"editorLineNumber.foreground": "#123456", "editorGutter.background": "#abc"}}`,
			Style{FG: rgb(0x12, 0x34, 0x56), BG: rgb(0xaa, 0xbb, 0xcc)}},
		{"gutter takes the editor background", `{"colors": {"editor.background": "#102030"}}`,
			Style{FG: rgb(0x85, 0x85, 0x85), BG: rgb(0x10, 0x20, 0x30)}},
		{"dark without colours", `{"type": "dark"}`, Style{FG: rgb(0x85, 0x85, 0x85), BG: rgb(0x1e, 0x1e, 0x1e)}},
		{"light without colours", `{"type": "light"}`, Style{FG: rgb(0x23, 0x78, 0x93), BG: rgb(0xff, 0xff, 0xff)}},
		{"alpha blends into the editor background", `{"colors": {"editor.background": "#000000",
			"editorLineNumber.foreground": "#ffffff80"}}`,
			Style{FG: rgb(0x80, 0x80, 0x80), BG: rgb(0, 0, 0)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parseTestTheme(t, tt.json).LineNumberStyle(); got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestThemeCursorColor(t *testing.T) {
	tests := []struct {
		name, json string
		want       Color
		ok         bool
	}{
		{"cursor colour", `{"colors": {"editorCursor.foreground": "#dc8a78"}}`, rgb(0xdc, 0x8a, 0x78), true},
		{"alpha blends into the editor background", `{"colors": {"editor.background": "#000000",
			"editorCursor.foreground": "#ffffff80"}}`, rgb(0x80, 0x80, 0x80), true},
		{"none", `{"colors": {"editor.background": "#000000"}}`, Color{}, false},
		{"palette colour", `{"colors": {"editorCursor.foreground": "#03000000"}}`, Color{Index: 3}, false},
		{"terminal default", `{"colors": {"editorCursor.foreground": "#00000001"}}`, DefaultColor, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parseTestTheme(t, tt.json).CursorColor()
			if ok != tt.ok || (ok && got != tt.want) {
				t.Errorf("got %+v, %v; want %+v, %v", got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestThemeColors(t *testing.T) {
	tests := []struct {
		color string
		want  Color
	}{
		{"#102030", rgb(0x10, 0x20, 0x30)},
		{"#1a2", rgb(0x11, 0xaa, 0x22)},
		{"#102030ff", rgb(0x10, 0x20, 0x30)},
		{"#ffffff80", rgb(0x80, 0x80, 0x80)},
		{"#f008", rgb(0x88, 0x00, 0x00)},
		{"#02000000", Color{Index: 2}},
		{"#c4000000", Color{Index: 196}},
		{"#00000001", DefaultColor},
		{"red", rgb(0xcc, 0xcc, 0xcc)},
		{"#12345", rgb(0xcc, 0xcc, 0xcc)},
		{"#12345g", rgb(0xcc, 0xcc, 0xcc)},
	}
	for _, tt := range tests {
		t.Run(tt.color, func(t *testing.T) {
			theme := parseTestTheme(t, `{
				"colors": {"editor.foreground": "#cccccc", "editor.background": "#000000"},
				"tokenColors": [{"scope": "string", "settings": {"foreground": "`+tt.color+`"}}]}`)
			if got := theme.Push(nil, "string").Style().FG; got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestThemeAlphaOnPaletteBackground(t *testing.T) {
	theme := parseTestTheme(t, `{
		"colors": {"editor.background": "#00000001"},
		"tokenColors": [{"scope": "string", "settings": {"foreground": "#ff000080"}}]}`)
	if got, want := theme.Push(nil, "string").Style().FG, rgb(0xff, 0, 0); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// selectorTheme has rules that exercise how selectors match and which rule
// wins. The last byte of each colour is the rule's number, so a test can
// tell them apart.
const selectorTheme = `{
	"colors": {"editor.foreground": "#000000", "editor.background": "#ffffff"},
	"tokenColors": [
		{"scope": "string", "settings": {"foreground": "#000001"}},
		{"scope": "string.quoted", "settings": {"fontStyle": "italic"}},
		{"scope": "meta.x string", "settings": {"foreground": "#000003"}},
		{"scope": "meta.call > meta.args string.unquoted", "settings": {"foreground": "#000004"}},
		{"scope": "source -comment.line", "settings": {"foreground": "#000005"}},
		{"scope": ",keyword.control,  keyword.operator ,", "settings": {"foreground": "#000006", "fontStyle": "bold underline"}},
		{"scope": ["keyword.other, storage"], "settings": {"foreground": "#000007"}},
		{"scope": "keyword.control.flow", "settings": {"fontStyle": ""}},
		{"scope": "keyword.operator.new", "settings": {"fontStyle": "normal"}},
		{"scope": "entity", "settings": {"fontStyle": "strikethrough bold"}},
		{"scope": "entity.name", "settings": {"foreground": "#00000b"}},
		{"scope": "entity.name", "settings": {"foreground": "#00000c"}},
		{"scope": "str", "settings": {"foreground": "#00000d"}},
		{"scope": "markup", "settings": {"background": "#00000e"}},
		{"scope": "markup.bold", "settings": {"fontStyle": "bold"}},
		{"scope": "constant", "settings": {"fontStyle": "italic"}},
		{"scope": "meta.function constant", "settings": {"foreground": "#000010"}},
		{"scope": "meta constant", "settings": {"foreground": "#000011"}},
		{"scope": "source meta constant", "settings": {"foreground": "#000012"}}
	]}`

func TestThemeSelectors(t *testing.T) {
	theme := parseTestTheme(t, selectorTheme)
	tests := []struct {
		path      string
		fg        int // the rule's number, or 0 for the default
		bg        int
		bold      bool
		italic    bool
		underline bool
	}{
		{path: "source.go", fg: 0},
		{path: "source.go string.quoted.double.go", fg: 1, italic: true},
		{path: "source.go meta.x string.unquoted", fg: 3},
		// The deeper scope of string.quoted beats the parent scope of meta.x string.
		{path: "source.go meta.x string.quoted.double", fg: 1, italic: true},
		{path: "source.go meta.call meta.args string.unquoted", fg: 4},
		{path: "source.go meta.call meta.other meta.args string.unquoted", fg: 1},
		{path: "source.go comment.line", fg: 0},
		{path: "source.go keyword.control.go", fg: 6, bold: true, underline: true},
		{path: "source.go keyword.operator.go", fg: 6, bold: true, underline: true},
		// A list's items are not split at commas, so this rule has the
		// parent scope "keyword.other," and matches nothing.
		{path: "source.go keyword.other.go", fg: 0},
		{path: "source.go keyword.other, storage.type", fg: 7},
		{path: "source.go keyword.control.flow.go", fg: 6},
		{path: "source.go keyword.operator.new.go", fg: 6},
		// Strikethrough is dropped, as Ludwig does not draw it.
		{path: "source.go entity.other", fg: 0, bold: true},
		{path: "source.go entity.name.function", fg: 12, bold: true},
		{path: "source.go string.quoted str", fg: 13, italic: true},
		{path: "source.go strong", fg: 0},
		{path: "source.go markup.bold", fg: 0, bg: 14, bold: true},
		// Styles are inherited from outer scopes field by field.
		{path: "source.go markup.bold string.quoted", fg: 1, bg: 14, bold: false, italic: true},
		{path: "source.go markup.bold string.other", fg: 1, bg: 14, bold: true},
		// Of the rules whose parent scopes match, the one with the longer
		// innermost parent scope wins, then the one with more parent scopes.
		// A rule with parent scopes takes what it leaves unset from the rule
		// for its scope alone.
		{path: "source.go meta.function constant.numeric", fg: 16, italic: true},
		{path: "source.go meta.block constant.numeric", fg: 18, italic: true},
		{path: "meta.block constant.numeric", fg: 17, italic: true},
	}
	color := func(rule int, def Color) Color {
		if rule == 0 {
			return def
		}
		return rgb(0, 0, rule)
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			def := theme.DefaultStyle()
			want := Style{FG: color(tt.fg, def.FG), BG: color(tt.bg, def.BG), Bold: tt.bold, Italic: tt.italic, Underline: tt.underline}
			if got := pushPath(theme, tt.path).Style(); got != want {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
	}
}

func TestParseThemeErrors(t *testing.T) {
	tests := []struct{ name, json, want string }{
		{"invalid JSON", `{"tokenColors": [}`, "invalid character"},
		{"separate file", `{"tokenColors": "./theme.tmTheme"}`, "separate file"},
		{"not a list", `{"tokenColors": 3}`, "list of rules"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseTheme([]byte(tt.json))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("got error %v, want one containing %q", err, tt.want)
			}
		})
	}
}

func TestParseThemeSkipsMalformedRules(t *testing.T) {
	theme := parseTestTheme(t, `{"tokenColors": [null, 3, {"scope": "string"}, {"scope": 4, "settings": {}},
		{"scope": "string", "settings": {"foreground": 5, "fontStyle": 6}},
		{"scope": "string", "settings": {"foreground": "#010203"}}]}`)
	if got, want := theme.Push(nil, "string").Style().FG, rgb(1, 2, 3); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
