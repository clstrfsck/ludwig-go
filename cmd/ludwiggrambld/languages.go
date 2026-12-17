package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/eugenioenko/textmate-go/grammars"
	"github.com/eugenioenko/textmate-go/oniguruma"
)

// textMateFileTypes maps each file type highlighted by a real TextMate
// grammar, from textmate-go's grammars package or from grammars/, to that
// grammar's scope.
var textMateFileTypes = map[string]string{
	"apacheconf":      "source.apacheconf",
	"asciidoc":        "text.asciidoc",
	"asm":             "source.asm.x86_64",
	"awk":             "source.awk",
	"batch":           "source.batchfile",
	"c":               "source.c",
	"c++":             "source.cpp",
	"cake":            "source.cs",
	"clojure":         "source.clojure",
	"cmake":           "source.cmake",
	"coffeescript":    "source.coffee",
	"crystal":         "source.crystal",
	"csharp":          "source.cs",
	"csharp-script":   "source.cs",
	"css":             "source.css",
	"cuda":            "source.cuda-cpp",
	"d":               "source.d",
	"dart":            "source.dart",
	"dockerfile":      "source.dockerfile",
	"elixir":          "source.elixir",
	"elm":             "source.elm",
	"erb":             "text.html.erb",
	"erlang":          "source.erlang",
	"fish":            "source.fish",
	"fortran":         "source.fortran.free",
	"fsharp":          "source.fsharp",
	"gdscript":        "source.gdscript",
	"git-commit":      "text.git-commit",
	"git-rebase-todo": "text.git-rebase",
	"gleam":           "source.gleam",
	"go":              "source.go",
	"gomod":           "go.mod",
	"graphql":         "source.graphql",
	"groovy":          "source.groovy",
	"haml":            "text.haml",
	"haskell":         "source.haskell",
	"html":            "text.html.basic",
	"html4":           "text.html.basic",
	"html5":           "text.html.basic",
	"ini":             "source.ini",
	"ino":             "source.cpp",
	"java":            "source.java",
	"javascript":      "source.js",
	"jinja2":          "text.html.jinja",
	"json":            "source.json",
	"jsonnet":         "source.jsonnet",
	"julia":           "source.julia",
	"justfile":        "source.just",
	"kotlin":          "source.kotlin",
	"lisp":            "source.commonlisp",
	"log":             "text.log",
	"lua":             "source.lua",
	"makefile":        "source.makefile",
	"markdown":        "text.html.markdown",
	"msbuild":         "text.xml",
	"nim":             "source.nim",
	"nix":             "source.nix",
	"nu":              "source.nushell",
	"objective-c":     "source.objc",
	"ocaml":           "source.ocaml",
	"odin":            "source.odin",
	"OpenSCAD":        "source.scad",
	"pascal":          "source.pascal",
	"patch":           "source.diff",
	"perl":            "source.perl",
	"php":             "text.html.php",
	"po":              "source.po",
	"powershell":      "source.powershell",
	"proto":           "source.proto",
	"puppet":          "source.puppet",
	"python":          "source.python",
	"python2":         "source.python",
	"r":               "source.r",
	"raku":            "source.perl.6",
	"rst":             "source.rst",
	"ruby":            "source.ruby",
	"rust":            "source.rust",
	"sage":            "source.python",
	"scala":           "source.scala",
	"shell":           "source.shell",
	"smalltalk":       "source.smalltalk.gnu",
	"solidity":        "source.solidity",
	"sql":             "source.sql",
	"stata":           "source.stata",
	"svelte":          "source.svelte",
	"swift":           "source.swift",
	"systemd":         "source.systemd",
	"terraform":       "source.hcl.terraform",
	"tex":             "text.tex",
	"toml":            "source.toml",
	"twig":            "text.html.twig",
	"typescript":      "source.ts",
	"v":               "source.v",
	"vala":            "source.vala",
	"verilog":         "source.verilog",
	"vhdl":            "source.vhdl",
	"vi":              "source.viml",
	"vue":             "text.html.vue",
	"xml":             "text.xml",
	"yaml":            "source.yaml",
	"zig":             "source.zig",
	"zsh":             "source.shell",
}

// supportGrammars are grammars that other grammars include, and that are
// not languages of their own.
var supportGrammars = []string{"text.html.derivative", "source.cpp.embedded.macro"}

// textMateOnlyDetection holds rules, as micro's syntax files give them, for
// detecting languages that no file type has. Fixed-form Fortran shares
// micro's file type with free form, and so its file names; its signature
// is a comment, or a label or a statement, in the columns fixed form keeps
// them in.
var textMateOnlyDetection = map[string]language{
	"fortran-fixed-form": {
		Filename:  `(?i)\.(f|for|f77|fpp|ftn)$`,
		Signature: `^(?:[cC*](?:\s|$)|[ 0-9]{5} \S)`,
	},
}

// firstLineOverrides replaces the firstLineMatch of some grammars, which
// otherwise match lines that are often in files of other languages.
var firstLineOverrides = map[string]func(original string) string{
	// Twig's also takes a line with "<html" or a DOCTYPE anywhere in it.
	"text.html.twig": func(string) string { return `^(?:\{\{|\{%|\{#)` },
	// Gherkin's takes the word "Feature", in any of its languages, anywhere
	// in a line, as its alternatives are not grouped. A feature is
	// declared at the start of a line, followed by a colon.
	"text.gherkin.feature": func(original string) string {
		return `^\s*(?:` + strings.TrimSuffix(original, "(.*)") + `):`
	},
}

// grammarFor returns the scope of the grammar that highlights fileType,
// whether it is converted from fileType's syntax file, and false if no
// grammar has been chosen for it.
func grammarFor(fileType string) (scope string, converted, ok bool) {
	if slices.Contains(convertedFileTypes, fileType) {
		return grammarScope(fileType), true, true
	}
	scope, ok = textMateFileTypes[fileType]
	return scope, false, ok
}

// checkLanguageChoices returns a problem for each file type of fileTypes
// that is not in exactly one of convertedFileTypes and textMateFileTypes,
// for each entry of those lists that is not one of fileTypes, and for each
// scope of textMateFileTypes that is not one of the grammars available.
func checkLanguageChoices(fileTypes []string, available vendoredGrammars) []string {
	var problems []string
	lists := map[string]int{}
	for _, fileType := range convertedFileTypes {
		lists[fileType]++
	}
	for fileType, scope := range textMateFileTypes {
		lists[fileType]++
		if !available.has(scope) {
			problems = append(problems, fmt.Sprintf("file type %s: no grammar %s", fileType, scope))
		}
	}
	for _, fileType := range fileTypes {
		switch lists[fileType] {
		case 0:
			problems = append(problems, fmt.Sprintf("file type %s: no grammar chosen", fileType))
		case 1:
		default:
			problems = append(problems, fmt.Sprintf("file type %s: more than one grammar chosen", fileType))
		}
		delete(lists, fileType)
	}
	for _, fileType := range slices.Sorted(maps.Keys(lists)) {
		problems = append(problems, fmt.Sprintf("file type %s: no syntax file", fileType))
	}
	slices.Sort(problems)
	return problems
}

// textMateOnlyLanguages returns a language for each grammar, in
// textmate-go's grammars package or vendored, that no file type uses,
// apart from support grammars. A grammar of the package is named by its ID,
// and a vendored one by its file's name. Detection finds them by
// textMateOnlyDetection, by the package's file names, and by their
// grammars' first lines. taken holds the names, in lower case, that file
// types already have.
func textMateOnlyLanguages(taken map[string]bool, vendored vendoredGrammars) ([]language, []string) {
	used := map[string]bool{}
	for _, scope := range textMateFileTypes {
		used[scope] = true
	}
	type candidate struct{ name, scope string }
	var candidates []candidate
	for _, info := range grammars.Infos() {
		candidates = append(candidates, candidate{info.ID, info.ScopeName})
	}
	for _, scope := range slices.Sorted(maps.Keys(vendored)) {
		candidates = append(candidates, candidate{vendored[scope].name, scope})
	}
	var languages []language
	var problems []string
	for _, c := range candidates {
		if used[c.scope] || slices.Contains(supportGrammars, c.scope) {
			continue
		}
		if taken[strings.ToLower(c.name)] {
			problems = append(problems, fmt.Sprintf("grammar %s: its name is a file type's", c.name))
			continue
		}
		taken[strings.ToLower(c.name)] = true
		lang := textMateOnlyDetection[c.name]
		lang.FileType, lang.Grammar = c.name, c.scope
		languages = append(languages, lang)
	}
	for name := range textMateOnlyDetection {
		if !slices.ContainsFunc(languages, func(l language) bool { return l.FileType == name }) {
			problems = append(problems, fmt.Sprintf("detection for %s, which is no TextMate-only language", name))
		}
	}
	return languages, problems
}

// addFirstLines sets the FirstLine of each language with a real grammar to
// the grammar's firstLineMatch, or its override, and returns a problem for
// each that does not compile.
func addFirstLines(languages []language, available vendoredGrammars) []string {
	var problems []string
	for i := range languages {
		lang := &languages[i]
		if lang.Grammar == "" || lang.Converted {
			continue
		}
		raw, err := available.load(lang.Grammar)
		if err != nil {
			problems = append(problems, fmt.Sprintf("grammar %s: cannot load: %v", lang.Grammar, err))
			continue
		}
		lang.FirstLine = string(raw.FirstLineMatch)
		if override := firstLineOverrides[lang.Grammar]; override != nil {
			lang.FirstLine = override(lang.FirstLine)
		}
		if lang.FirstLine == "" {
			continue
		}
		oniguruma.NewScanner([]string{lang.FirstLine}, oniguruma.WithDiagnosticHandler(func(d oniguruma.Diagnostic) {
			problems = append(problems, fmt.Sprintf("grammar %s: firstLineMatch: %s: %s", lang.Grammar, d.Kind, d.Message))
		}))
	}
	return problems
}
