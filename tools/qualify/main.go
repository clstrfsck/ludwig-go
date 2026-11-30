// Command qualify rewrites references to symbols that have moved to another
// package, adding the package qualifier. It resolves identifiers with the
// type checker, so it only rewrites real references to the named symbols and
// leaves fields, locals and unrelated names of the same spelling alone.
//
//	qualify -dir . -as text -skip str.go Str TPar Error ...
//
// Run it while the symbols are still declared in the package, listing in
// -skip the files that are about to move, then move them and add the
// import. Identifiers resolve only while the package still compiles.
package main

import (
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

func main() {
	dir := flag.String("dir", ".", "package directory")
	as := flag.String("as", "", "package name to qualify with")
	skip := flag.String("skip", "", "comma-separated file names that are moving, left unedited")
	flag.Parse()
	skipped := map[string]bool{}
	for _, f := range strings.Split(*skip, ",") {
		if f != "" {
			skipped[f] = true
		}
	}
	names := map[string]bool{}
	for _, n := range flag.Args() {
		names[n] = true
	}

	cfg := &packages.Config{
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedSyntax |
			packages.NeedTypes | packages.NeedTypesInfo,
		Dir:   *dir,
		Tests: true,
	}
	pkgs, err := packages.Load(cfg, ".")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// edits[file] holds the byte offsets at which to insert the qualifier.
	edits := map[string][]int{}
	seen := map[string]bool{}
	for _, pkg := range pkgs {
		if pkg.Types == nil {
			continue
		}
		scope := pkg.Types.Scope()
		for ident, obj := range pkg.TypesInfo.Uses {
			if !names[ident.Name] || obj == nil || obj.Pkg() == nil {
				continue
			}
			if obj.Pkg() != pkg.Types || scope.Lookup(obj.Name()) != obj {
				continue
			}
			pos := pkg.Fset.Position(ident.Pos())
			if skipped[filepathBase(pos.Filename)] {
				continue
			}
			key := fmt.Sprintf("%s:%d", pos.Filename, pos.Offset)
			if seen[key] {
				continue
			}
			seen[key] = true
			edits[pos.Filename] = append(edits[pos.Filename], pos.Offset)
		}
	}

	for file, offsets := range edits {
		src, err := os.ReadFile(file)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		sort.Sort(sort.Reverse(sort.IntSlice(offsets)))
		out := src
		for _, off := range offsets {
			out = append(out[:off:off], append([]byte(*as+"."), out[off:]...)...)
		}
		if err := os.WriteFile(file, out, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("%s: %d references\n", file, len(offsets))
	}
}

func filepathBase(p string) string {
	return p[strings.LastIndex(p, "/")+1:]
}
