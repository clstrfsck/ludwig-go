package main

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"

	textmate "github.com/eugenioenko/textmate-go"
	"github.com/eugenioenko/textmate-go/oniguruma"

	"ludwig-go/internal/highlight"
)

// convertedGrammars converts every embedded micro syntax file, keyed by
// scope name, and returns the file type of each syntax file, by its name.
func convertedGrammars() (map[string]*tmGrammar, map[string]string) {
	sources := map[string][]byte{}
	fileTypes := map[string]string{}
	entries, _ := highlight.SyntaxFiles.ReadDir("syntax")
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".yaml") {
			continue
		}
		data, _ := highlight.SyntaxFiles.ReadFile("syntax/" + e.Name())
		hdr, err := highlight.MakeHeaderYaml(data)
		if err != nil {
			fmt.Fprintln(os.Stderr, e.Name(), err)
			continue
		}
		sources[hdr.FileType] = data
		fileTypes[strings.TrimSuffix(e.Name(), ".yaml")] = hdr.FileType
	}
	converted, err := convertAllMicro(sources)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	grammars := map[string]*tmGrammar{}
	for _, g := range converted {
		grammars[g.ScopeName] = g
	}
	return grammars, fileTypes
}

// convertAll converts every syntax file and compiles each pattern, reporting
// those the TextMate engine cannot compile exactly. If outDir is not empty,
// the grammars are written there.
func convertAll(outDir string) {
	grammars, _ := convertedGrammars()
	files, patterns, bad := 0, 0, 0
	kinds := map[string]int{}
	for _, g := range grammars {
		files++
		var sources []string
		var walk func([]tmRule)
		walk = func(rules []tmRule) {
			for _, r := range rules {
				for _, s := range []string{r.Match, r.Begin, r.End} {
					if s != "" {
						sources = append(sources, s)
					}
				}
				walk(r.Patterns)
			}
		}
		walk(g.Patterns)
		for _, r := range g.Repository {
			walk([]tmRule{r})
		}
		patterns += len(sources)
		for i, s := range sources {
			oniguruma.NewScanner([]string{s}, oniguruma.WithDiagnosticHandler(func(d oniguruma.Diagnostic) {
				bad++
				kinds[string(d.Kind)]++
				fmt.Printf("%s pattern %d: %s\n    %.120s\n", g.Name, i, d.Message, s)
			}))
		}
		if outDir != "" {
			data, _ := json.MarshalIndent(g, "", "  ")
			os.WriteFile(outDir+"/"+g.Name+".json", data, 0o644)
		}
	}
	fmt.Printf("%d files, %d patterns, %d with diagnostics %v\n", files, patterns, bad, kinds)
}

// compareMicro highlights file with micro's syntax file name and with the
// grammar converted from it, and reports how far they agree, character by
// character, leaving out spaces and tabs.
func compareMicro(name, file string) {
	def, err := microDef(name)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	src := strings.ReplaceAll(string(data), "\r\n", "\n")
	lines := strings.Split(strings.TrimSuffix(src, "\n"), "\n")

	start := time.Now()
	want := microGroups(def, src)
	microTime := time.Since(start)

	grammars, fileTypes := convertedGrammars()
	reg := textmate.NewRegistry(textmate.RegistryOptions{
		LoadGrammar: func(scope string) (*textmate.RawGrammar, error) {
			g, ok := grammars[scope]
			if !ok {
				return nil, nil
			}
			b, _ := json.Marshal(g)
			return textmate.ParseRawGrammar(b)
		},
	})
	root := microScope(fileTypes[name])
	g, err := reg.LoadGrammar(root)
	if err != nil || g == nil {
		fmt.Fprintln(os.Stderr, "no grammar", root, err)
		os.Exit(1)
	}
	start = time.Now()
	got := make([][]string, len(lines))
	var state *textmate.StateStack
	for i, line := range lines {
		r := g.TokenizeLine(line, state)
		state = r.RuleStack
		groups := make([]string, len([]rune(line)))
		for _, t := range r.Tokens {
			inner := t.Scopes[len(t.Scopes)-1]
			if strings.HasPrefix(inner, "source.micro.") {
				inner = ""
			}
			for c := t.Start; c < min(t.End, len(groups)); c++ {
				groups[c] = inner
			}
		}
		got[i] = groups
	}
	tmTime := time.Since(start)
	for _, d := range g.Diagnostics() {
		fmt.Fprintf(os.Stderr, "diagnostic: %s: %.100s\n", d.Message, d.Pattern)
	}

	total, same, badLines := 0, 0, 0
	diffs := map[[2]string]int{}
	var examples []string
	for i, line := range lines {
		runes := []rune(line)
		lineBad := false
		for c, r := range runes {
			if r == ' ' || r == '\t' {
				continue
			}
			total++
			if want[i][c] == got[i][c] {
				same++
				continue
			}
			lineBad = true
			diffs[[2]string{want[i][c], got[i][c]}]++
			if len(examples) < 6 && showDifference(want[i][c], got[i][c]) && (len(examples) == 0 || !strings.HasPrefix(examples[len(examples)-1], fmt.Sprintf("line %d ", i+1))) {
				examples = append(examples, fmt.Sprintf("line %d col %d: %.70s\n      micro %q, converted %q",
					i+1, c+1, strings.TrimLeftFunc(line, unicode.IsSpace), want[i][c], got[i][c]))
			}
		}
		if lineBad {
			badLines++
		}
	}
	perLine := func(d time.Duration) float64 { return float64(d.Microseconds()) / float64(len(lines)) }
	fmt.Printf("%s on %s: %d/%d characters agree (%.2f%%), %d/%d lines differ; micro %.1f µs/line, converted %.1f µs/line\n",
		name, file[strings.LastIndex(file, "/")+1:], same, total, 100*float64(same)/float64(max(total, 1)),
		badLines, len(lines), perLine(microTime), perLine(tmTime))
	keys := make([][2]string, 0, len(diffs))
	for k := range diffs {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(a, b int) bool { return diffs[keys[a]] > diffs[keys[b]] })
	for _, k := range keys[:min(len(keys), 6)] {
		fmt.Printf("  %7d  micro %q, converted %q\n", diffs[k], k[0], k[1])
	}
	for _, e := range examples {
		fmt.Println("  " + e)
	}
}

// showDifference reports whether to show an example of a character micro
// gives group want and the converted grammar got, which is all of them
// unless TMGO_ONLY is a regular expression, matched against "want|got".
func showDifference(want, got string) bool {
	only := os.Getenv("TMGO_ONLY")
	if only == "" {
		return true
	}
	ok, _ := regexp.MatchString(only, want+"|"+got)
	return ok
}
