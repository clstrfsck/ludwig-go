// Command depsurvey measures references between the files of one Go package,
// to plan splitting it. It type-checks the package, maps each package-level
// declaration and method to its file, and counts every use from other
// files. A layers file groups files into proposed packages, so the report
// shows references between layers and the cycles a split would create.
//
// Modes:
//
//	layers   matrix of references between layers, and the cycles (default)
//	edges    for each cycle, the symbols behind the upward direction
//	symbols  symbols used outside their layer, optionally only -layer's
//	home     for -file, which layer uses each of its declarations most
//	owned    for -file, the declarations that only one other layer uses
//	needs    for -layer, the symbols it uses from outside itself
//	unused   exported symbols used only within their own layer
//	files    references between individual files
package main

import (
	"flag"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

type symbol struct {
	file string
	kind string
}

func main() {
	dir := flag.String("dir", ".", "package directory")
	layerFile := flag.String("layers", "", "file of 'layer: file.go file.go' lines")
	mode := flag.String("mode", "layers", "layers, files, symbols, edges, home, owned, needs, or unused")
	homeFile := flag.String("file", "", "file to analyse for mode=home")
	layer := flag.String("layer", "", "restrict symbols/unused output to this layer")
	flag.Parse()

	cfg := &packages.Config{
		Mode:  packages.NeedName | packages.NeedFiles | packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo,
		Dir:   *dir,
		Tests: true,
	}
	pkgs, err := packages.Load(cfg, ".")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// The test variant of the package contains every file, so it is the one
	// to analyse; the plain variant is a subset of it.
	var pkg *packages.Package
	for _, p := range pkgs {
		if pkg == nil || len(p.Syntax) > len(pkg.Syntax) {
			if !strings.HasSuffix(p.PkgPath, "_test") && !strings.HasSuffix(p.ID, ".test") {
				pkg = p
			}
		}
	}
	if pkg == nil {
		fmt.Fprintln(os.Stderr, "package not found")
		os.Exit(1)
	}
	fset := pkg.Fset
	scope := pkg.Types.Scope()

	fileOf := func(pos token.Pos) string {
		name := filepath.Base(fset.Position(pos).Filename)
		if strings.HasSuffix(name, "_test.go") {
			return "TEST:" + name
		}
		return name
	}
	symbols := map[string]symbol{}
	keyOf := func(obj types.Object) (string, bool) {
		if obj == nil || obj.Pkg() != pkg.Types {
			return "", false
		}
		switch o := obj.(type) {
		case *types.Func:
			sig := o.Type().(*types.Signature)
			if recv := sig.Recv(); recv != nil {
				t := recv.Type()
				if p, ok := t.(*types.Pointer); ok {
					t = p.Elem()
				}
				if n, ok := t.(*types.Named); ok {
					return n.Obj().Name() + "." + o.Name(), true
				}
				return "", false
			}
			if scope.Lookup(o.Name()) == o {
				return o.Name(), true
			}
		case *types.Var:
			if o.IsField() {
				return "", false
			}
			if scope.Lookup(o.Name()) == o {
				return o.Name(), true
			}
		case *types.TypeName, *types.Const:
			if scope.Lookup(obj.Name()) == obj {
				return obj.Name(), true
			}
		}
		return "", false
	}
	kindOf := func(obj types.Object) string {
		switch o := obj.(type) {
		case *types.Func:
			if o.Type().(*types.Signature).Recv() != nil {
				return "method"
			}
			return "func"
		case *types.TypeName:
			return "type"
		case *types.Const:
			return "const"
		}
		return "var"
	}
	for ident, obj := range pkg.TypesInfo.Defs {
		if key, ok := keyOf(obj); ok {
			file := fileOf(ident.Pos())
			if strings.HasPrefix(file, "TEST:") {
				continue
			}
			symbols[key] = symbol{file, kindOf(obj)}
		}
	}

	layers, order := readLayers(*layerFile, symbols)

	refs := map[string]map[string]int{}
	uses := map[string]map[string]int{}
	for ident, obj := range pkg.TypesInfo.Uses {
		key, ok := keyOf(obj)
		if !ok {
			continue
		}
		sym, ok := symbols[key]
		if !ok {
			continue
		}
		from := fileOf(ident.Pos())
		bump(uses, key, from)
		if from != sym.file {
			bump(refs, from, sym.file)
		}
	}

	switch *mode {
	case "files":
		reportFiles(refs)
	case "home":
		reportHome(symbols, uses, layers, *homeFile)
	case "needs":
		reportNeeds(symbols, uses, layers, *layer)
	case "owned":
		reportOwned(symbols, uses, layers, *homeFile)
	case "edges":
		reportEdges(symbols, uses, layers, order)
	case "symbols":
		reportSymbols(symbols, uses, layers, *layer)
	case "unused":
		reportUnused(symbols, uses, layers, *layer)
	default:
		reportLayers(refs, layers, order)
	}
}

func bump(m map[string]map[string]int, a, b string) {
	if m[a] == nil {
		m[a] = map[string]int{}
	}
	m[a][b]++
}

func readLayers(path string, symbols map[string]symbol) (map[string]string, []string) {
	layers := map[string]string{}
	var order []string
	if path == "" {
		return layers, order
	}
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		name, files, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		order = append(order, name)
		for _, f := range strings.Fields(files) {
			layers[f] = name
		}
	}
	return layers, order
}

func layerOf(layers map[string]string, file string) string {
	if strings.HasPrefix(file, "TEST:") {
		return "test"
	}
	if l, ok := layers[file]; ok {
		return l
	}
	return "unassigned"
}

func reportFiles(refs map[string]map[string]int) {
	type edge struct {
		from, to string
		n        int
	}
	var edges []edge
	for from, tos := range refs {
		for to, n := range tos {
			edges = append(edges, edge{from, to, n})
		}
	}
	sort.Slice(edges, func(i, j int) bool { return edges[i].n > edges[j].n })
	for _, e := range edges {
		fmt.Printf("%6d  %s -> %s\n", e.n, e.from, e.to)
	}
}

func reportLayers(refs map[string]map[string]int, layers map[string]string, order []string) {
	counts := map[string]map[string]int{}
	detail := map[string]map[string]int{}
	for from, tos := range refs {
		lf := layerOf(layers, from)
		for to, n := range tos {
			lt := layerOf(layers, to)
			if lf == lt {
				continue
			}
			bumpN(counts, lf, lt, n)
			bumpN(detail, lf+" -> "+lt, from+" -> "+to, n)
		}
	}
	if len(order) == 0 {
		for l := range counts {
			order = append(order, l)
		}
		sort.Strings(order)
	}
	order = append(order, "unassigned", "test")

	fmt.Println("Cross-layer references (rows reference columns):")
	fmt.Printf("%-14s", "")
	for _, l := range order {
		fmt.Printf("%10s", short(l))
	}
	fmt.Println()
	for _, from := range order {
		fmt.Printf("%-14s", short(from))
		for _, to := range order {
			if n := counts[from][to]; n > 0 {
				fmt.Printf("%10d", n)
			} else {
				fmt.Printf("%10s", ".")
			}
		}
		fmt.Println()
	}

	fmt.Println("\nCycles between layers (both directions non-zero):")
	for i, a := range order {
		for _, b := range order[i+1:] {
			if counts[a][b] > 0 && counts[b][a] > 0 {
				fmt.Printf("  %s <-> %s: %d / %d\n", a, b, counts[a][b], counts[b][a])
			}
		}
	}
}

func bumpN(m map[string]map[string]int, a, b string, n int) {
	if m[a] == nil {
		m[a] = map[string]int{}
	}
	m[a][b] += n
}

func short(s string) string {
	if len(s) > 9 {
		return s[:9]
	}
	return s
}

func reportSymbols(symbols map[string]symbol, uses map[string]map[string]int, layers map[string]string, only string) {
	type row struct {
		name    string
		kind    string
		home    string
		outside int
		readers []string
	}
	var rows []row
	for name, sym := range symbols {
		home := layerOf(layers, sym.file)
		if only != "" && home != only {
			continue
		}
		seen := map[string]int{}
		for file, n := range uses[name] {
			l := layerOf(layers, file)
			if l != home && l != "test" {
				seen[l] += n
			}
		}
		if len(seen) == 0 {
			continue
		}
		total := 0
		var readers []string
		for l, n := range seen {
			total += n
			readers = append(readers, fmt.Sprintf("%s(%d)", l, n))
		}
		sort.Strings(readers)
		rows = append(rows, row{name, sym.kind, home, total, readers})
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].outside != rows[j].outside {
			return rows[i].outside > rows[j].outside
		}
		return rows[i].name < rows[j].name
	})
	fmt.Printf("Symbols referenced from outside their layer (%d):\n", len(rows))
	for _, r := range rows {
		fmt.Printf("%5d  %-28s %-7s %-10s %s\n", r.outside, r.name, r.kind, r.home, strings.Join(r.readers, " "))
	}
}

func reportUnused(symbols map[string]symbol, uses map[string]map[string]int, layers map[string]string, only string) {
	type row struct {
		name, kind, home string
		inTests          bool
	}
	var rows []row
	for name, sym := range symbols {
		home := layerOf(layers, sym.file)
		_, member, isMethod := strings.Cut(name, ".")
		if !isMethod {
			member = name
		}
		if (only != "" && home != only) || !ast.IsExported(member) {
			continue
		}
		outside, tests := false, false
		for file := range uses[name] {
			switch layerOf(layers, file) {
			case "test":
				tests = true
			case home:
			default:
				outside = true
			}
		}
		if !outside {
			rows = append(rows, row{name, sym.kind, home, tests})
		}
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].home != rows[j].home {
			return rows[i].home < rows[j].home
		}
		return rows[i].name < rows[j].name
	})
	fmt.Printf("Exported symbols used only inside their own layer (%d):\n", len(rows))
	for _, r := range rows {
		note := ""
		if r.inTests {
			note = " (tests)"
		}
		fmt.Printf("  %-28s %-7s %s%s\n", r.name, r.kind, r.home, note)
	}
}

// reportEdges lists, for each pair of layers referencing each other, the
// symbols behind the smaller direction, which are the ones to move or invert.
func reportEdges(symbols map[string]symbol, uses map[string]map[string]int, layers map[string]string, order []string) {
	type key struct{ from, to string }
	counts := map[key]int{}
	syms := map[key]map[string]int{}
	files := map[key]map[string]int{}
	for name, sym := range symbols {
		to := layerOf(layers, sym.file)
		for file, n := range uses[name] {
			from := layerOf(layers, file)
			if from == to || from == "test" {
				continue
			}
			k := key{from, to}
			counts[k] += n
			if syms[k] == nil {
				syms[k] = map[string]int{}
				files[k] = map[string]int{}
			}
			syms[k][name] += n
			files[k][file+" -> "+sym.file] += n
		}
	}
	rank := map[string]int{}
	for i, l := range order {
		rank[l] = i
	}
	var ks []key
	for k := range counts {
		if rank[k.from] < rank[k.to] {
			ks = append(ks, k)
		}
	}
	sort.Slice(ks, func(i, j int) bool { return counts[ks[i]] < counts[ks[j]] })
	for _, k := range ks {
		fmt.Printf("\n%s -> %s (upward, %d refs):\n", k.from, k.to, counts[k])
		type kv struct {
			k string
			v int
		}
		var list []kv
		for s, n := range syms[k] {
			list = append(list, kv{s, n})
		}
		sort.Slice(list, func(i, j int) bool { return list[i].v > list[j].v })
		for i, e := range list {
			if i == 12 {
				fmt.Printf("    ... %d more\n", len(list)-12)
				break
			}
			fmt.Printf("  %4d %s\n", e.v, e.k)
		}
		var fl []kv
		for s, n := range files[k] {
			fl = append(fl, kv{s, n})
		}
		sort.Slice(fl, func(i, j int) bool { return fl[i].v > fl[j].v })
		var parts []string
		for i, e := range fl {
			if i == 6 {
				break
			}
			parts = append(parts, fmt.Sprintf("%s(%d)", e.k, e.v))
		}
		fmt.Printf("  files: %s\n", strings.Join(parts, ", "))
	}
}

// reportHome shows, for each symbol declared in one file, which layers use
// it, to suggest where the declaration belongs.
func reportHome(symbols map[string]symbol, uses map[string]map[string]int, layers map[string]string, file string) {
	type row struct {
		name, kind, best string
		counts           map[string]int
	}
	var rows []row
	for name, sym := range symbols {
		if sym.file != file {
			continue
		}
		counts := map[string]int{}
		for f, n := range uses[name] {
			l := layerOf(layers, f)
			if l == "test" {
				continue
			}
			counts[l] += n
		}
		best, bestN := "-", 0
		for l, n := range counts {
			if n > bestN || (n == bestN && l < best) {
				best, bestN = l, n
			}
		}
		rows = append(rows, row{name, sym.kind, best, counts})
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].best != rows[j].best {
			return rows[i].best < rows[j].best
		}
		return rows[i].name < rows[j].name
	})
	byLayer := map[string]int{}
	for _, r := range rows {
		byLayer[r.best]++
		var parts []string
		for l, n := range r.counts {
			parts = append(parts, fmt.Sprintf("%s(%d)", l, n))
		}
		sort.Strings(parts)
		fmt.Printf("%-10s %-30s %-6s %s\n", r.best, r.name, r.kind, strings.Join(parts, " "))
	}
	fmt.Printf("\n%d symbols in %s, by most-using layer:\n", len(rows), file)
	var ls []string
	for l := range byLayer {
		ls = append(ls, l)
	}
	sort.Slice(ls, func(i, j int) bool { return byLayer[ls[i]] > byLayer[ls[j]] })
	for _, l := range ls {
		fmt.Printf("  %-10s %d\n", l, byLayer[l])
	}
}

// reportOwned lists the declarations in file whose every non-test use is in
// a single layer other than the file's own, grouped by that layer. These can
// move to that layer without creating a new reference between layers.
// Methods follow their type, so they are not listed.
func reportOwned(symbols map[string]symbol, uses map[string]map[string]int, layers map[string]string, file string) {
	home := layerOf(layers, file)
	owned := map[string][]string{}
	for name, sym := range symbols {
		if sym.file != file || sym.kind == "method" {
			continue
		}
		users := map[string]bool{}
		for f := range uses[name] {
			if l := layerOf(layers, f); l != "test" {
				users[l] = true
			}
		}
		if f, ok := firstOther(users, home); ok {
			owned[f] = append(owned[f], name)
		}
	}
	var ls []string
	for l := range owned {
		ls = append(ls, l)
	}
	sort.Strings(ls)
	for _, l := range ls {
		sort.Strings(owned[l])
		fmt.Printf("%s: %s\n", l, strings.Join(owned[l], " "))
	}
}

func firstOther(users map[string]bool, home string) (string, bool) {
	if len(users) != 1 {
		return "", false
	}
	for l := range users {
		if l != home {
			return l, true
		}
	}
	return "", false
}

// reportNeeds lists every symbol defined outside layer that files in layer
// use, which is the API a package made from layer would import.
func reportNeeds(symbols map[string]symbol, uses map[string]map[string]int, layers map[string]string, layer string) {
	type row struct {
		name, kind, file string
		n                int
	}
	var rows []row
	for name, sym := range symbols {
		if layerOf(layers, sym.file) == layer {
			continue
		}
		n := 0
		for f, c := range uses[name] {
			if layerOf(layers, f) == layer {
				n += c
			}
		}
		if n > 0 {
			rows = append(rows, row{name, sym.kind, sym.file, n})
		}
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].file != rows[j].file {
			return rows[i].file < rows[j].file
		}
		return rows[i].name < rows[j].name
	})
	for _, r := range rows {
		fmt.Printf("%-16s %-28s %-7s %d\n", r.file, r.name, r.kind, r.n)
	}
}
