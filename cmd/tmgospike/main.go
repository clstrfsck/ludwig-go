// Command tmgospike runs github.com/eugenioenko/textmate-go over sample
// files, to compare it with vscode-textmate and with the editor's current
// highlighter, and converts micro syntax files into TextMate grammars.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	textmate "github.com/eugenioenko/textmate-go"

	"ludwig-go/internal/highlight"
)

func main() {
	switch {
	case len(os.Args) >= 2 && os.Args[1] == "convert-all":
		out := ""
		if len(os.Args) > 2 {
			out = os.Args[2]
		}
		convertAll(out)
		return
	case len(os.Args) == 4 && os.Args[1] == "compare-micro":
		compareMicro(os.Args[2], os.Args[3])
		return
	}
	if len(os.Args) == 4 && os.Args[1] == "micro" {
		timeMicro(os.Args[2], os.Args[3])
		return
	}
	if len(os.Args) < 5 {
		fmt.Fprintln(os.Stderr, "usage: tmgospike tokenize|time grammar-dir scope file")
		fmt.Fprintln(os.Stderr, "       tmgospike micro syntax-name file")
		fmt.Fprintln(os.Stderr, "       tmgospike convert-all [out-dir]")
		fmt.Fprintln(os.Stderr, "       tmgospike compare-micro syntax-name file")
		os.Exit(2)
	}
	files := scopeFiles(os.Args[2])
	reg := textmate.NewRegistry(textmate.RegistryOptions{
		LoadGrammar: func(scope string) (*textmate.RawGrammar, error) {
			f, ok := files[scope]
			if !ok {
				return nil, nil
			}
			data, err := os.ReadFile(f)
			if err != nil {
				return nil, err
			}
			return textmate.ParseRawGrammar(data)
		},
	})
	g, err := reg.LoadGrammar(os.Args[3])
	if err != nil || g == nil {
		fmt.Fprintln(os.Stderr, "no grammar", os.Args[3], err)
		os.Exit(1)
	}
	lines := readLines(os.Args[4])

	switch os.Args[1] {
	case "tokenize":
		out := bufio.NewWriter(os.Stdout)
		defer out.Flush()
		var state *textmate.StateStack
		for _, line := range lines {
			r := g.TokenizeLine(line, state)
			state = r.RuleStack
			n := len([]rune(line))
			row := make([][]any, 0, len(r.Tokens))
			for _, t := range r.Tokens {
				// Tokens may cover the newline the tokenizer appends.
				end := min(t.End, n)
				if end > t.Start {
					row = append(row, []any{t.Start, end, strings.Join(t.Scopes, " ")})
				}
			}
			b, _ := json.Marshal(row)
			out.Write(b)
			out.WriteByte('\n')
		}
	case "time":
		start := time.Now()
		var state *textmate.StateStack
		for _, line := range lines {
			state = g.TokenizeLine(line, state).RuleStack
		}
		d := time.Since(start)
		fmt.Printf("%d lines in %v: %.1f µs/line\n", len(lines), d.Round(time.Millisecond),
			float64(d.Microseconds())/float64(len(lines)))
	}
	for _, d := range g.Diagnostics() {
		fmt.Fprintf(os.Stderr, "diagnostic: %+v\n", d)
	}
}

// timeMicro times the editor's current highlighter, adopted from micro, on
// file with the embedded syntax file name.yaml, for comparison.
func timeMicro(name, file string) {
	def, err := microDef(name)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	src, err := os.ReadFile(file)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	n := strings.Count(string(src), "\n")
	h := highlight.NewHighlighter(def)
	start := time.Now()
	h.HighlightString(string(src))
	d := time.Since(start)
	fmt.Printf("%d lines in %v: %.1f µs/line\n", n, d.Round(time.Millisecond),
		float64(d.Microseconds())/float64(n))
}

func microDef(name string) (*highlight.Def, error) {
	data, err := highlight.SyntaxFiles.ReadFile("syntax/" + name + ".yaml")
	if err != nil {
		return nil, err
	}
	hdr, err := highlight.MakeHeaderYaml(data)
	if err != nil {
		return nil, err
	}
	f, err := highlight.ParseFile(data)
	if err != nil {
		return nil, err
	}
	def, err := highlight.ParseDef(f, hdr)
	if err != nil {
		return nil, err
	}
	if highlight.HasIncludes(def) {
		var all []*highlight.File
		entries, _ := highlight.SyntaxFiles.ReadDir("syntax")
		for _, e := range entries {
			if d, err := highlight.SyntaxFiles.ReadFile("syntax/" + e.Name()); err == nil {
				if pf, err := highlight.ParseFile(d); err == nil {
					all = append(all, pf)
				}
			}
		}
		highlight.ResolveIncludes(def, all)
	}
	return def, nil
}

func readLines(name string) []string {
	data, err := os.ReadFile(name)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var lines []string
	for l := range strings.SplitSeq(strings.TrimSuffix(string(data), "\n"), "\n") {
		lines = append(lines, strings.TrimSuffix(l, "\r"))
	}
	return lines
}

func scopeFiles(dir string) map[string]string {
	out := map[string]string{}
	names, _ := filepath.Glob(filepath.Join(dir, "*.json"))
	for _, n := range names {
		data, err := os.ReadFile(n)
		if err != nil {
			continue
		}
		var head struct {
			ScopeName string `json:"scopeName"`
		}
		if json.Unmarshal(data, &head) == nil && head.ScopeName != "" {
			out[head.ScopeName] = n
		}
	}
	return out
}
