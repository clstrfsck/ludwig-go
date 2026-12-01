// Command fieldmethod rewrites field selections into method calls. It
// resolves each selection with the type checker and compares it against the
// field object declared by the named type, so promoted fields reached through
// an embedded struct are rewritten too, and fields of the same name on other
// types are left alone.
//
//	fieldmethod -pkg ludwig-go/internal/text Line.FLink=Next Line.BLink=Prev
//
// Each argument is Type.Field=Method, where Type is a named struct in the
// package given by -pkg. Run it while the field is still exported and the
// packages still compile, then add the methods and unexport the field.
package main

import (
	"flag"
	"fmt"
	"go/ast"
	"go/types"
	"os"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

func main() {
	dir := flag.String("dir", ".", "directory to load packages from")
	patterns := flag.String("patterns", "./...", "comma-separated package patterns to rewrite")
	pkgPath := flag.String("pkg", "", "import path of the package declaring the types")
	skip := flag.String("skip", "", "comma-separated file names left unedited")
	flag.Parse()

	type target struct {
		spec   string
		method string
	}
	wanted := map[string]target{}
	for _, arg := range flag.Args() {
		spec, method, ok := strings.Cut(arg, "=")
		if !ok {
			fatalf("argument %q is not Type.Field=Method", arg)
		}
		if _, _, ok := strings.Cut(spec, "."); !ok {
			fatalf("argument %q is not Type.Field=Method", arg)
		}
		wanted[spec] = target{spec, method}
	}
	if len(wanted) == 0 {
		fatalf("no rewrite rules given")
	}
	if *pkgPath == "" {
		fatalf("-pkg is required")
	}

	skipped := map[string]bool{}
	for f := range strings.SplitSeq(*skip, ",") {
		if f != "" {
			skipped[f] = true
		}
	}

	cfg := &packages.Config{
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedSyntax |
			packages.NeedTypes | packages.NeedTypesInfo | packages.NeedDeps |
			packages.NeedImports,
		Dir:   *dir,
		Tests: true,
	}
	pkgs, err := packages.Load(cfg, strings.Split(*patterns, ",")...)
	if err != nil {
		fatalf("%v", err)
	}

	// Resolve each Type.Field to the single field object the checker created
	// for it, so comparisons are by identity rather than by name.
	fields := map[*types.Var]target{}
	resolve := func(pkg *packages.Package) {
		if pkg.Types == nil || pkg.PkgPath != *pkgPath {
			return
		}
		for spec, t := range wanted {
			typeName, fieldName, _ := strings.Cut(spec, ".")
			obj := pkg.Types.Scope().Lookup(typeName)
			if obj == nil {
				continue
			}
			strct, ok := obj.Type().Underlying().(*types.Struct)
			if !ok {
				fatalf("%s is not a struct", spec)
			}
			for f := range strct.Fields() {
				if f.Name() == fieldName {
					fields[f] = t
				}
			}
		}
	}
	packages.Visit(pkgs, nil, resolve)
	// The package is type-checked once per variant (plain and test), so a
	// field resolves to one object per variant; every spec needs at least one.
	resolved := map[string]bool{}
	for _, t := range fields {
		resolved[t.spec] = true
	}
	for spec := range wanted {
		if !resolved[spec] {
			fatalf("could not resolve %s in %s", spec, *pkgPath)
		}
	}

	type edit struct {
		start, end int
		text       string
	}
	edits := map[string][]edit{}
	seen := map[string]bool{}
	counts := map[string]int{}

	for _, pkg := range pkgs {
		if pkg.TypesInfo == nil {
			continue
		}
		for _, file := range pkg.Syntax {
			ast.Inspect(file, func(n ast.Node) bool {
				sel, ok := n.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				field, ok := pkg.TypesInfo.Uses[sel.Sel].(*types.Var)
				if !ok {
					return true
				}
				t, ok := fields[field]
				if !ok {
					return true
				}
				pos := pkg.Fset.Position(sel.Sel.Pos())
				end := pkg.Fset.Position(sel.Sel.End())
				if skipped[base(pos.Filename)] {
					return true
				}
				key := fmt.Sprintf("%s:%d", pos.Filename, pos.Offset)
				if seen[key] {
					return true
				}
				seen[key] = true
				edits[pos.Filename] = append(edits[pos.Filename],
					edit{pos.Offset, end.Offset, t.method + "()"})
				counts[t.spec]++
				return true
			})
		}
	}

	for file, fileEdits := range edits {
		src, err := os.ReadFile(file)
		if err != nil {
			fatalf("%v", err)
		}
		sort.Slice(fileEdits, func(i, j int) bool {
			return fileEdits[i].start > fileEdits[j].start
		})
		out := src
		for _, e := range fileEdits {
			out = append(out[:e.start:e.start], append([]byte(e.text), out[e.end:]...)...)
		}
		if err := os.WriteFile(file, out, 0o644); err != nil {
			fatalf("%v", err)
		}
		fmt.Printf("%s: %d rewrites\n", file, len(fileEdits))
	}

	var keys []string
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Printf("  %s: %d\n", k, counts[k])
	}
}

func base(p string) string {
	return p[strings.LastIndex(p, "/")+1:]
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
