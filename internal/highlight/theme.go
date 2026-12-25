package highlight

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Theme is a TextMate theme in the JSON form VS Code uses. It styles a
// token by the scope path a grammar gives it, as VS Code does with
// semantic highlighting off; the rules for that follow vscode-textmate's
// theme.ts. A Theme does not change once parsed, so it may be shared.
type Theme struct {
	Name string
	Type string // "dark" or "light", as the theme says

	colors []rgba // by colour ID; ID 0 is no colour
	styles []Color

	defaults    attributes
	lineNumbers attributes
	cursor      int // colour ID
	root        *trieNode
}

// ScopePath is a scope and the scopes it is nested in, outermost first,
// with the style a theme gives a token that has them.
type ScopePath struct {
	parent *ScopePath
	scope  string
	attrs  attributes
	style  Style
}

// Style returns how a token with the scopes of p is drawn.
func (p *ScopePath) Style() Style { return p.style }

type fontStyle int8

const (
	fontNotSet fontStyle = -1
	fontNone   fontStyle = 0

	fontItalic        fontStyle = 1
	fontBold          fontStyle = 2
	fontUnderline     fontStyle = 4
	fontStrikethrough fontStyle = 8
)

type attributes struct {
	font   fontStyle
	fg, bg int
}

type rgba struct{ r, g, b, a uint8 }

type themeFile struct {
	Name        string         `json:"name"`
	Type        string         `json:"type"`
	Include     string         `json:"include"`
	Colors      map[string]any `json:"colors"`
	TokenColors any            `json:"tokenColors"`
}

// ParseTheme reads a theme in VS Code's JSON form. Of its "colors" it reads
// only "editor.foreground", "editor.background",
// "editorLineNumber.foreground", "editorGutter.background" and
// "editorCursor.foreground"; a theme without the first four gets VS Code's
// defaults for its type, and one without a cursor colour leaves the
// terminal's. Rules without a scope are ignored,
// as VS Code ignores them, and so is "include", as there is no directory to
// find the file in. It fails if the JSON does not parse, or if
// "tokenColors" names a separate file, which Ludwig cannot read.
func ParseTheme(data []byte) (*Theme, error) {
	return parseTheme(data, nil)
}

// parseTheme is ParseTheme with extraRules put before the theme's own, so
// that a rule of the theme for the same selector wins over one of them.
func parseTheme(data []byte, extraRules []any) (*Theme, error) {
	file, err := parseThemeFile(data)
	if err != nil {
		return nil, err
	}
	return file.build(extraRules)
}

// parseThemeFile reads a theme's JSON, giving the line of a syntax error.
func parseThemeFile(data []byte) (themeFile, error) {
	var file themeFile
	err := json.Unmarshal(data, &file)
	var offset int64
	var syntaxErr *json.SyntaxError
	var typeErr *json.UnmarshalTypeError
	switch {
	case errors.As(err, &syntaxErr):
		offset = syntaxErr.Offset
	case errors.As(err, &typeErr):
		offset = typeErr.Offset
	default:
		return file, err
	}
	line := 1 + bytes.Count(data[:min(int(offset), len(data))], []byte("\n"))
	return file, fmt.Errorf("line %d: %w", line, err)
}

// tokenRules returns a theme's rules, failing if they are kept in a
// separate file or are not a list.
func tokenRules(tokenColors any) ([]any, error) {
	switch tc := tokenColors.(type) {
	case nil:
		return nil, nil
	case []any:
		return tc, nil
	case string:
		return nil, fmt.Errorf("tokenColors in a separate file (%s) are not supported", tc)
	}
	return nil, fmt.Errorf("tokenColors must be a list of rules")
}

// includedIn returns file as VS Code reads it when it includes base: base's
// rules come before file's own, and file's colours, name and type override
// base's.
func (file themeFile) includedIn(base themeFile) (themeFile, error) {
	baseRules, err := tokenRules(base.TokenColors)
	if err != nil {
		return file, err
	}
	rules, err := tokenRules(file.TokenColors)
	if err != nil {
		return file, err
	}
	merged := base
	merged.Include = ""
	if file.Name != "" {
		merged.Name = file.Name
	}
	if file.Type != "" {
		merged.Type = file.Type
	}
	merged.Colors = maps.Clone(base.Colors)
	if merged.Colors == nil {
		merged.Colors = map[string]any{}
	}
	maps.Copy(merged.Colors, file.Colors)
	if base.TokenColors != nil || file.TokenColors != nil {
		merged.TokenColors = append(slices.Clone(baseRules), rules...)
	}
	return merged, nil
}

func (file themeFile) build(extraRules []any) (*Theme, error) {
	rules, err := tokenRules(file.TokenColors)
	if err != nil {
		return nil, err
	}
	rules = append(slices.Clone(extraRules), rules...)

	t := &Theme{Name: file.Name, Type: file.Type, colors: []rgba{{}}}
	ids := map[rgba]int{}
	colorID := func(c rgba, ok bool) int {
		if !ok {
			return 0
		}
		if id, seen := ids[c]; seen {
			return id
		}
		ids[c] = len(t.colors)
		t.colors = append(t.colors, c)
		return ids[c]
	}

	fg, bg := rgba{0xbb, 0xbb, 0xbb, 0xff}, rgba{0x1e, 0x1e, 0x1e, 0xff}
	if file.Type == "light" {
		fg, bg = rgba{0x33, 0x33, 0x33, 0xff}, rgba{0xff, 0xff, 0xff, 0xff}
	}
	if c, ok := parseThemeColor(file.Colors["editor.foreground"]); ok {
		fg = c
	}
	if c, ok := parseThemeColor(file.Colors["editor.background"]); ok {
		bg = c
	}
	t.defaults = attributes{font: fontNone, fg: colorID(fg, true), bg: colorID(bg, true)}

	lineNrFG, gutterBG := rgba{0x85, 0x85, 0x85, 0xff}, bg
	if file.Type == "light" {
		lineNrFG = rgba{0x23, 0x78, 0x93, 0xff}
	}
	if c, ok := parseThemeColor(file.Colors["editorLineNumber.foreground"]); ok {
		lineNrFG = c
	}
	if c, ok := parseThemeColor(file.Colors["editorGutter.background"]); ok {
		gutterBG = c
	}
	t.lineNumbers = attributes{font: fontNone, fg: colorID(lineNrFG, true), bg: colorID(gutterBG, true)}
	t.cursor = colorID(parseThemeColor(file.Colors["editorCursor.foreground"]))

	var parsed []parsedRule
	for i, entry := range rules {
		rule, _ := entry.(map[string]any)
		settings, ok := rule["settings"].(map[string]any)
		if !ok || !hasScope(rule["scope"]) {
			continue
		}
		attrs := attributes{
			font: parseFontStyle(settings["fontStyle"]),
			fg:   colorID(parseThemeColor(settings["foreground"])),
			bg:   colorID(parseThemeColor(settings["background"])),
		}
		for _, selector := range selectors(rule["scope"]) {
			segments := strings.Split(strings.TrimSpace(selector), " ")
			if len(segments) == 1 && segments[0] == "" {
				// vscode-textmate makes a selector that is empty once
				// trimmed, as in "string, ", change the defaults.
				t.defaults.overwrite(attrs)
				continue
			}
			var parents []string
			if len(segments) > 1 {
				parents = slices.Clone(segments[:len(segments)-1])
				slices.Reverse(parents)
			}
			parsed = append(parsed, parsedRule{segments[len(segments)-1], parents, i, attrs})
		}
	}
	t.root = buildTrie(parsed)
	t.styles = make([]Color, len(t.colors))
	for id := range t.colors {
		t.styles[id] = t.terminalColor(t.colors[id])
	}
	return t, nil
}

// hasScope reports whether a rule has a scope as VS Code sees one: a
// string that is not empty, or a list.
func hasScope(scope any) bool {
	switch s := scope.(type) {
	case string:
		return s != ""
	case []any:
		return true
	}
	return false
}

var edgeCommas = regexp.MustCompile(`^,+|,+$`)

// selectors splits a rule's scope into selectors. Only a string is split at
// commas, as in vscode-textmate; the items of a list are taken whole.
func selectors(scope any) []string {
	if s, ok := scope.(string); ok {
		return strings.Split(edgeCommas.ReplaceAllString(s, ""), ",")
	}
	var list []string
	for _, item := range scope.([]any) {
		if s, ok := item.(string); ok {
			list = append(list, s)
		}
	}
	return list
}

// parseFontStyle reads a space-separated list of font styles. Any string,
// even one with no word it knows, such as "normal", sets the style, so
// clears what an outer scope set.
func parseFontStyle(v any) fontStyle {
	s, ok := v.(string)
	if !ok {
		return fontNotSet
	}
	style := fontNone
	for word := range strings.SplitSeq(s, " ") {
		switch word {
		case "italic":
			style |= fontItalic
		case "bold":
			style |= fontBold
		case "underline":
			style |= fontUnderline
		case "strikethrough":
			style |= fontStrikethrough
		}
	}
	return style
}

// parseThemeColor reads "#RGB", "#RGBA", "#RRGGBB" or "#RRGGBBAA". It
// reports false for anything else, which a theme then treats as missing.
func parseThemeColor(v any) (rgba, bool) {
	s, ok := v.(string)
	if !ok {
		return rgba{}, false
	}
	hex, ok := strings.CutPrefix(s, "#")
	if !ok {
		return rgba{}, false
	}
	if len(hex) == 3 || len(hex) == 4 {
		var long strings.Builder
		for _, c := range hex {
			long.WriteRune(c)
			long.WriteRune(c)
		}
		hex = long.String()
	}
	if len(hex) == 6 {
		hex += "ff"
	}
	if len(hex) != 8 {
		return rgba{}, false
	}
	v64, err := strconv.ParseUint(hex, 16, 32)
	if err != nil {
		return rgba{}, false
	}
	return rgba{uint8(v64 >> 24), uint8(v64 >> 16), uint8(v64 >> 8), uint8(v64)}, true
}

// terminalColor turns a theme's colour into one a terminal can show. Alpha
// 00 and 01 follow bat's convention for themes written in the terminal's
// palette: 00 makes the red byte a palette index, and 01 means the
// terminal's default colour. Other alpha is blended into the theme's
// background, as the terminal cannot blend, unless that background is a
// palette or default colour, when the alpha is dropped.
func (t *Theme) terminalColor(c rgba) Color {
	switch c.a {
	case 0x00:
		return Color{Index: int(c.r)}
	case 0x01:
		return DefaultColor
	case 0xff:
		return rgbColor(c.r, c.g, c.b)
	}
	bg := t.colors[t.defaults.bg]
	if bg.a <= 0x01 {
		return rgbColor(c.r, c.g, c.b)
	}
	blend := func(fg, bg uint8) uint8 {
		return uint8((int(fg)*int(c.a) + int(bg)*(255-int(c.a)) + 127) / 255)
	}
	return rgbColor(blend(c.r, bg.r), blend(c.g, bg.g), blend(c.b, bg.b))
}

func rgbColor(r, g, b uint8) Color {
	return Color{Index: -1, RGB: true, R: int(r), G: int(g), B: int(b)}
}

// DefaultStyle returns how text with no scope the theme styles is drawn:
// the editor's foreground on its background.
func (t *Theme) DefaultStyle() Style {
	return t.style(t.defaults)
}

// LineNumberStyle returns how line numbers are drawn in the gutter beside
// the text.
func (t *Theme) LineNumberStyle() Style {
	return t.style(t.lineNumbers)
}

// CursorColor returns the colour the theme draws the cursor in, and whether
// it gives one as a red-green-blue value. A terminal's palette colours and
// its default are not given, as a terminal is told its cursor colour as a
// red-green-blue value.
func (t *Theme) CursorColor() (Color, bool) {
	c := t.styles[t.cursor]
	return c, t.cursor != 0 && c.RGB
}

func (t *Theme) style(a attributes) Style {
	return Style{
		FG:        t.styles[a.fg],
		BG:        t.styles[a.bg],
		Bold:      a.font&fontBold != 0,
		Italic:    a.font&fontItalic != 0,
		Underline: a.font&fontUnderline != 0,
	}
}

// Push returns the path of scope nested in parent, or of scope alone if
// parent is nil, with its style resolved. It allocates a new path on each
// call: a caller that pushes the same scopes often should cache the result
// by parent and scope.
func (t *Theme) Push(parent *ScopePath, scope string) *ScopePath {
	attrs := t.defaults
	if parent != nil {
		attrs = parent.attrs
	}
	for _, rule := range t.root.match(scope) {
		if parentScopesMatch(parent, rule.parentScopes) {
			attrs.overwrite(rule.attributes)
			break
		}
	}
	return &ScopePath{parent: parent, scope: scope, attrs: attrs, style: t.style(attrs)}
}

// parentScopesMatch reports whether the path matches a rule's parent
// scopes, given deepest first. Each must match a scope of the path, in
// order outwards, and one after ">" must match the scope just outside the
// one before.
func parentScopesMatch(path *ScopePath, parentScopes []string) bool {
	for i := 0; i < len(parentScopes); i++ {
		pattern := parentScopes[i]
		mustMatch := false
		if pattern == ">" {
			if i == len(parentScopes)-1 {
				return false
			}
			i++
			pattern = parentScopes[i]
			mustMatch = true
		}
		for path != nil && !scopeMatches(path.scope, pattern) {
			if mustMatch {
				return false
			}
			path = path.parent
		}
		if path == nil {
			return false
		}
		path = path.parent
	}
	return true
}

// scopeMatches reports whether pattern is scope or a prefix of it of whole
// dot-separated segments.
func scopeMatches(scope, pattern string) bool {
	return scope == pattern || strings.HasPrefix(scope, pattern) && len(scope) > len(pattern) && scope[len(pattern)] == '.'
}

type parsedRule struct {
	scope   string
	parents []string // deepest first
	index   int
	attrs   attributes
}

type trieRule struct {
	attributes
	scopeDepth   int
	parentScopes []string
}

// trieNode holds the rules for a scope prefix, one segment deeper than its
// parent. Each node starts with copies of its parent's rules, so that a
// rule inherits what a less specific rule sets and it leaves unset.
type trieNode struct {
	main        trieRule
	withParents []trieRule
	children    map[string]*trieNode
	ranked      []trieRule
}

func buildTrie(rules []parsedRule) *trieNode {
	slices.SortStableFunc(rules, func(a, b parsedRule) int {
		if c := strings.Compare(a.scope, b.scope); c != 0 {
			return c
		}
		if c := compareParents(a.parents, b.parents); c != 0 {
			return c
		}
		return a.index - b.index
	})
	root := &trieNode{main: trieRule{attributes: attributes{font: fontNotSet}}}
	for _, rule := range rules {
		root.insert(0, rule.scope, rule.parents, rule.attrs)
	}
	root.rank()
	return root
}

// compareParents orders rules with no parent scopes first, then by the
// number of parent scopes, then by the scopes themselves.
func compareParents(a, b []string) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return -1
	case b == nil:
		return 1
	case len(a) != len(b):
		return len(a) - len(b)
	}
	return slices.Compare(a, b)
}

func (n *trieNode) insert(depth int, scope string, parents []string, attrs attributes) {
	if scope == "" {
		n.insertHere(depth, parents, attrs)
		return
	}
	head, tail, _ := strings.Cut(scope, ".")
	child, ok := n.children[head]
	if !ok {
		child = &trieNode{main: n.main, withParents: slices.Clone(n.withParents)}
		if n.children == nil {
			n.children = map[string]*trieNode{}
		}
		n.children[head] = child
	}
	child.insert(depth+1, tail, parents, attrs)
}

func (n *trieNode) insertHere(depth int, parents []string, attrs attributes) {
	if parents == nil {
		n.main.overwrite(depth, attrs)
		return
	}
	for i := range n.withParents {
		if slices.Equal(n.withParents[i].parentScopes, parents) {
			n.withParents[i].overwrite(depth, attrs)
			return
		}
	}
	if attrs.font == fontNotSet {
		attrs.font = n.main.font
	}
	if attrs.fg == 0 {
		attrs.fg = n.main.fg
	}
	if attrs.bg == 0 {
		attrs.bg = n.main.bg
	}
	n.withParents = append(n.withParents, trieRule{attributes: attrs, scopeDepth: depth, parentScopes: parents})
}

func (r *trieRule) overwrite(depth int, attrs attributes) {
	r.scopeDepth = max(r.scopeDepth, depth)
	r.attributes.overwrite(attrs)
}

// overwrite sets the fields of a that b sets.
func (a *attributes) overwrite(b attributes) {
	if b.font != fontNotSet {
		a.font = b.font
	}
	if b.fg != 0 {
		a.fg = b.fg
	}
	if b.bg != 0 {
		a.bg = b.bg
	}
}

// rank orders each node's rules from the most specific: the deeper scope,
// then the longer parent scopes, deepest first, then the more of them.
func (n *trieNode) rank() {
	n.ranked = append(slices.Clone(n.withParents), n.main)
	slices.SortStableFunc(n.ranked, compareSpecificity)
	for _, child := range n.children {
		child.rank()
	}
}

func compareSpecificity(a, b trieRule) int {
	if a.scopeDepth != b.scopeDepth {
		return b.scopeDepth - a.scopeDepth
	}
	ai, bi := 0, 0
	for {
		// A child combinator does not make a rule more specific.
		if ai < len(a.parentScopes) && a.parentScopes[ai] == ">" {
			ai++
		}
		if bi < len(b.parentScopes) && b.parentScopes[bi] == ">" {
			bi++
		}
		if ai >= len(a.parentScopes) || bi >= len(b.parentScopes) {
			break
		}
		if d := len(b.parentScopes[bi]) - len(a.parentScopes[ai]); d != 0 {
			return d
		}
		ai++
		bi++
	}
	return len(b.parentScopes) - len(a.parentScopes)
}

// match returns the rules that may style scope, most specific first: those
// of the deepest node its segments lead to.
func (n *trieNode) match(scope string) []trieRule {
	for scope != "" {
		head, tail, _ := strings.Cut(scope, ".")
		child, ok := n.children[head]
		if !ok {
			break
		}
		n, scope = child, tail
	}
	return n.ranked
}
