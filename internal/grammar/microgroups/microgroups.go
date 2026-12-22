// Package microgroups names the TextMate scope that a grammar converted from
// a micro syntax file gives each of micro's groups, so that themes colour
// converted grammars as they colour real ones. cmd/ludwiggrambld converts
// by it, and the tests compare converted grammars with micro by it.
package microgroups

import "strings"

// groupScopes gives the scope of each group a converted syntax file uses,
// or "" for a group whose text keeps the scope around it.
var groupScopes = map[string]string{
	"comment":                "comment",
	"comment.line":           "comment.line",
	"comment.block":          "comment.block",
	"comment.bright":         "comment.line.documentation",
	"todo":                   "comment.todo",
	"constant.string":        "string.quoted",
	"constant.string.char":   "string.quoted.single",
	"constant.specialChar":   "constant.character.escape",
	"constant.unicode":       "constant.character.escape",
	"constant.interpolation": "constant.other.placeholder",
	"constant.number":        "constant.numeric",
	"constant.bool":          "constant.language",
	"constant.bool.true":     "constant.language",
	"constant.bool.false":    "constant.language",
	"constant.bool.none":     "constant.language",
	"constant":               "constant.other",
	"constant.macro":         "constant.other",
	"constant.builtin":       "support.function",
	"statement":              "keyword.control",
	"statement.reserved":     "keyword.control",
	"statement.built_in":     "keyword.control",
	"preproc":                "keyword.control.directive",
	"type":                   "storage.type",
	"type.storage":           "storage.type",
	"type.keyword":           "storage.modifier",
	"identifier":             "entity.name.function",
	"identifier.function":    "entity.name.function",
	"identifier.class":       "entity.name.type",
	"identifier.var":         "variable.other",
	"identifier.macro":       "entity.name.function.preprocessor",
	"symbol.operator":        "keyword.operator",
	"symbol.brackets":        "punctuation.bracket",
	// Syntax files use symbol mostly for operators, such as "==" and "->".
	"symbol":                 "keyword.operator",
	"symbol.tag":             "entity.name.tag",
	"error":                  "invalid.illegal",
	"default":                "",
	"indent-char":            "",
	"indent-char.whitespace": "",
}

// languageScopes gives, by file type, the scopes of groups that mean
// something particular in its syntax file: special, which each file uses
// for something of its own, colour names, and groups a file uses for what
// the group does not describe.
var languageScopes = map[string]map[string]string{
	"ATS":         {"special": "keyword.other"},
	"crontab":     {"special": "keyword.operator"},
	"cython":      {"special": "keyword.control.flow", "identifier.macro": "storage.modifier"},
	"ebuild":      {"special": "variable.language"},
	"etc-portage": {"special": "constant.numeric.version"},
	"forth":       {"special": "support.function"},
	// Headings and preformatted text are both special, and so are drawn
	// alike, as micro draws them.
	"gemini":     {"special": "markup.heading"},
	"git-config": {"type.keyword": "variable.other.key"},
	"golo":       {"special": "keyword.control.flow", "identifier.class": "support.function"},
	"hare":       {"special": "storage.type"},
	"keymap":     {"special": "keyword.operator.assignment"},
	"kickstart": {
		"special":     "entity.name.section",
		"brightblack": "entity.name.type",
		"brightred":   "markup.deleted",
		"red":         "markup.deleted",
	},
	"kvlang":   {"special": "entity.other.attribute-name"},
	"ledger":   {"special": "entity.name.section"},
	"lfe":      {"special": "constant.other.symbol"},
	"lilypond": {"special": "punctuation.bracket"},
	// Every request is a control line to roff, whatever colour micro gives
	// it. The rest of a line that sets text in bold or italic takes neither,
	// as one rule covers both.
	"man": {
		"green":       "markup.heading",
		"brightgreen": "keyword.control.directive",
		"brightblue":  "keyword.control.directive",
		"yellow":      "keyword.control.directive",
		"brightred":   "string.unquoted",
		"brightwhite": "constant.character.escape",
	},
	"mpd":        {"special": "entity.name.section"},
	"nanorc":     {"special": "keyword.other"},
	"nftables":   {"special": "keyword.other"},
	"peg":        {"special": "constant.other.character-class"},
	"pov":        {"special": "keyword.other"},
	"renpy":      {"special": "keyword.other"},
	"rpmspec":    {"special": "entity.name.section"},
	"salt":       {"special": "variable.language"},
	"unknown":    {"special": "markup.underline.link", "identifier": "markup.underline.link"},
	"xresources": {"special": "entity.name.type"},
	"zscript":    {"special": "keyword.control.flow"},
	// colortest shows micro's colour names, which a theme has no way to
	// name.
	"colortest": {
		"black": "", "red": "", "green": "", "yellow": "", "blue": "",
		"magenta": "", "cyan": "", "brightred": "", "brightgreen": "",
		"brightyellow": "", "brightblue": "", "brightmagenta": "",
		"brightcyan": "",
	},
}

// Scope returns the scope that the grammar converted from fileType's syntax
// file gives text of group, ending in the file type in lower case, such as
// string.quoted.crontab. It returns "" for text that keeps the scope around
// it, and ok false if group has no scope for fileType.
func Scope(fileType, group string) (scope string, ok bool) {
	scope, ok = languageScopes[fileType][group]
	if !ok {
		scope, ok = groupScopes[group]
	}
	if !ok || scope == "" {
		return "", ok
	}
	return scope + "." + strings.ToLower(fileType), true
}
