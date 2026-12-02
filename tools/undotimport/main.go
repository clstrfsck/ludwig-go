// Command undotimport rewrites a package that dot-imports another so that
// the import is named. It finds every identifier the type checker resolves
// to the dot-imported package and prefixes it with the qualifier, then
// leaves the import line for a person to rename, so the change is easy to
// review.
//
//	undotimport -dir ./cmd/ludwig -pkg ludwig-go/internal/ludwig -as ludwig
//
// It rewrites references only; it does not touch the import declaration.
package main

import (
	"flag"
	"fmt"
	"os"
	"sort"

	"golang.org/x/tools/go/packages"
)

func main() {
	dir := flag.String("dir", ".", "directory of the package to rewrite")
	pkgPath := flag.String("pkg", "", "import path of the dot-imported package")
	as := flag.String("as", "", "qualifier to add (e.g. ludwig)")
	flag.Parse()
	if *pkgPath == "" || *as == "" {
		fatalf("-pkg and -as are required")
	}

	cfg := &packages.Config{
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedSyntax |
			packages.NeedTypes | packages.NeedTypesInfo | packages.NeedImports |
			packages.NeedDeps,
		Dir:   *dir,
		Tests: true,
	}
	pkgs, err := packages.Load(cfg, ".")
	if err != nil {
		fatalf("%v", err)
	}

	edits := map[string][]int{} // file -> byte offsets to prefix
	seen := map[string]bool{}
	for _, pkg := range pkgs {
		if pkg.TypesInfo == nil {
			continue
		}
		for ident, obj := range pkg.TypesInfo.Uses {
			if obj == nil || obj.Pkg() == nil || obj.Pkg().Path() != *pkgPath {
				continue
			}
			// A selector's field or method is not a package-level name, so
			// skip anything that is not declared at package scope.
			if obj.Parent() != obj.Pkg().Scope() {
				continue
			}
			pos := pkg.Fset.Position(ident.Pos())
			key := fmt.Sprintf("%s:%d", pos.Filename, pos.Offset)
			if seen[key] {
				continue
			}
			seen[key] = true
			edits[pos.Filename] = append(edits[pos.Filename], pos.Offset)
		}
	}

	total := 0
	for file, offsets := range edits {
		src, err := os.ReadFile(file)
		if err != nil {
			fatalf("%v", err)
		}
		sort.Sort(sort.Reverse(sort.IntSlice(offsets)))
		out := src
		for _, off := range offsets {
			out = append(out[:off:off], append([]byte(*as+"."), out[off:]...)...)
		}
		if err := os.WriteFile(file, out, 0o644); err != nil {
			fatalf("%v", err)
		}
		fmt.Printf("%s: %d references\n", file, len(offsets))
		total += len(offsets)
	}
	fmt.Printf("total: %d\n", total)
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
