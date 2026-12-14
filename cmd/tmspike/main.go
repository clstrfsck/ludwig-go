// Command tmspike measures the TextMate tokenizer against grammars and
// sample files: how many patterns translate, the tokens it gives, and how
// fast it runs.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"ludwig-go/internal/textmate"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: tmspike census|tokenize|time grammar-dir [args]")
		os.Exit(2)
	}
	dir := os.Args[2]
	files := scopeFiles(dir)
	reg := textmate.NewRegistry(func(scope string) ([]byte, error) {
		f, ok := files[scope]
		if !ok {
			return nil, nil
		}
		return os.ReadFile(f)
	})
	switch os.Args[1] {
	case "census":
		census(dir, os.Args[3:])
	case "tokenize":
		g := grammar(reg, os.Args[3])
		lines := readLines(os.Args[4])
		out := bufio.NewWriter(os.Stdout)
		defer out.Flush()
		var state *textmate.State
		for _, line := range lines {
			var tokens []textmate.Token
			tokens, state = g.TokenizeLine(line, state)
			row := make([][]any, 0, len(tokens))
			for _, t := range tokens {
				row = append(row, []any{t.Start, t.End, strings.Join(t.Scopes, " ")})
			}
			b, _ := json.Marshal(row)
			out.Write(b)
			out.WriteByte('\n')
		}
	case "time":
		g := grammar(reg, os.Args[3])
		lines := readLines(os.Args[4])
		start := time.Now()
		var state *textmate.State
		for _, line := range lines {
			_, state = g.TokenizeLine(line, state)
		}
		d := time.Since(start)
		fmt.Printf("%d lines in %v: %.1f µs/line\n", len(lines), d.Round(time.Millisecond), float64(d.Microseconds())/float64(len(lines)))
	}
}

func grammar(reg *textmate.Registry, scope string) *textmate.Grammar {
	g, err := reg.Grammar(scope)
	if err != nil || g == nil {
		fmt.Fprintln(os.Stderr, "no grammar", scope, err)
		os.Exit(1)
	}
	return g
}

func readLines(name string) [][]rune {
	data, err := os.ReadFile(name)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var lines [][]rune
	for _, l := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
		lines = append(lines, []rune(strings.TrimSuffix(l, "\r")))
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

func census(dir string, names []string) {
	total, failed := 0, 0
	reasons := map[string]int{}
	examples := map[string]string{}
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(dir, name+".json"))
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			continue
		}
		var raw any
		json.Unmarshal(data, &raw)
		n, bad := 0, 0
		walk(raw, func(pattern string) {
			n++
			if err := textmate.CheckPattern(pattern); err != nil {
				bad++
				reason := err.Error()
				if i := strings.Index(reason, ": "); i > 0 && strings.HasPrefix(reason, "error parsing regexp") {
					reason = reason[:min(len(reason), 60)]
				}
				reasons[reason]++
				if _, ok := examples[reason]; !ok {
					examples[reason] = name + ": " + pattern[:min(len(pattern), 120)]
				}
			}
		})
		fmt.Printf("%-12s %5d patterns, %3d fail\n", name, n, bad)
		total += n
		failed += bad
	}
	fmt.Printf("%-12s %5d patterns, %3d fail\n", "total", total, failed)
	keys := make([]string, 0, len(reasons))
	for k := range reasons {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return reasons[keys[i]] > reasons[keys[j]] })
	for _, k := range keys {
		fmt.Printf("  %4d %s\n       e.g. %s\n", reasons[k], k, examples[k])
	}
}

func walk(v any, visit func(string)) {
	switch v := v.(type) {
	case map[string]any:
		for k, x := range v {
			if s, ok := x.(string); ok && (k == "match" || k == "begin" || k == "end" || k == "while") {
				visit(s)
				continue
			}
			walk(x, visit)
		}
	case []any:
		for _, x := range v {
			walk(x, visit)
		}
	}
}
