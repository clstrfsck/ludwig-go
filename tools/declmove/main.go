// Command declmove moves named package-level declarations from one Go file
// to another in the same package, keeping their doc comments. Names inside a
// grouped const, var or type block move as a new block in the destination,
// so iota-based groups must be moved whole.
//
//	declmove -from const.go -to pattern_const.go Name1 Name2 ...
//
// The destination may be in another directory, in which case it must
// already declare its own package clause. Check the result: a moved block
// keeps the blank lines between the specs that move, but a comment that
// documented the whole group stays behind.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"sort"
	"strings"
)

func main() {
	from := flag.String("from", "", "source file")
	to := flag.String("to", "", "destination file, created if missing")
	header := flag.String("header", "", "comment placed before a new block in the destination")
	flag.Parse()
	names := map[string]bool{}
	for _, n := range flag.Args() {
		names[n] = true
	}
	if err := run(*from, *to, *header, names); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

type span struct{ start, end int }

func run(from, to, header string, names map[string]bool) error {
	src, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, from, src, parser.ParseComments)
	if err != nil {
		return err
	}
	off := func(p token.Pos) int { return fset.Position(p).Offset }

	var cut []span
	var moved bytes.Buffer
	found := map[string]bool{}
	type pending struct {
		tok  token.Token
		text string
	}
	var groups []pending

	lineStart := func(o int) int {
		for o > 0 && src[o-1] != '\n' {
			o--
		}
		return o
	}
	lineEnd := func(o int) int {
		for o < len(src) && src[o] != '\n' {
			o++
		}
		if o < len(src) {
			o++
		}
		return o
	}

	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Recv != nil || !names[d.Name.Name] {
				continue
			}
			found[d.Name.Name] = true
			start := d.Pos()
			if d.Doc != nil {
				start = d.Doc.Pos()
			}
			s := span{lineStart(off(start)), lineEnd(off(d.End()))}
			cut = append(cut, s)
			moved.Write(src[s.start:s.end])
			moved.WriteString("\n")
		case *ast.GenDecl:
			var take []ast.Spec
			for _, spec := range d.Specs {
				if matches(spec, names, found) {
					take = append(take, spec)
				}
			}
			if len(take) == 0 {
				continue
			}
			whole := len(take) == len(d.Specs)
			if whole || !d.Lparen.IsValid() {
				start := d.Pos()
				if d.Doc != nil {
					start = d.Doc.Pos()
				}
				s := span{lineStart(off(start)), lineEnd(off(d.End()))}
				cut = append(cut, s)
				moved.Write(src[s.start:s.end])
				moved.WriteString("\n")
				continue
			}
			// Each source block becomes its own destination block, and a
			// blank line between two moved specs in the source is kept.
			var text strings.Builder
			prevEnd := -1
			for _, spec := range take {
				start, end := specRange(spec)
				s := span{lineStart(off(start)), lineEnd(off(end))}
				cut = append(cut, s)
				// Keep a blank line only where the source has one directly
				// between the two specs, not where specs in between stay put.
				if prevEnd >= 0 && isBlank(src[prevEnd:s.start]) && len(src[prevEnd:s.start]) > 0 {
					text.WriteString("\n")
				}
				text.Write(src[s.start:s.end])
				prevEnd = s.end
			}
			groups = append(groups, pending{d.Tok, text.String()})
		}
	}
	for n := range names {
		if !found[n] {
			return fmt.Errorf("%s: %s not found", from, n)
		}
	}
	for _, g := range groups {
		fmt.Fprintf(&moved, "%s (\n%s)\n\n", g.tok, g.text)
	}

	sort.Slice(cut, func(i, j int) bool { return cut[i].start < cut[j].start })
	var out bytes.Buffer
	last := 0
	for _, s := range cut {
		if s.start < last {
			continue
		}
		out.Write(src[last:s.start])
		last = s.end
	}
	out.Write(src[last:])

	dst, err := os.ReadFile(to)
	if os.IsNotExist(err) {
		dst = []byte("package " + f.Name.Name + "\n")
	} else if err != nil {
		return err
	}
	var buf bytes.Buffer
	buf.Write(bytes.TrimRight(dst, "\n"))
	buf.WriteString("\n\n")
	if header != "" {
		for _, line := range strings.Split(header, "\n") {
			buf.WriteString("// " + line + "\n")
		}
	}
	buf.Write(moved.Bytes())

	srcImports := importsOf(f)
	outBytes, err := fixImports(out.Bytes(), srcImports)
	if err != nil {
		return fmt.Errorf("imports in %s: %w", from, err)
	}
	dstBytes, err := fixImports(buf.Bytes(), srcImports)
	if err != nil {
		return fmt.Errorf("imports in %s: %w\n%s", to, err, buf.String())
	}
	out.Reset()
	out.Write(outBytes)
	buf.Reset()
	buf.Write(dstBytes)

	newSrc, err := format.Source(out.Bytes())
	if err != nil {
		return fmt.Errorf("formatting %s: %w", from, err)
	}
	newDst, err := format.Source(buf.Bytes())
	if err != nil {
		return fmt.Errorf("formatting %s: %w\n%s", to, err, buf.String())
	}
	if err := os.WriteFile(from, newSrc, 0o644); err != nil {
		return err
	}
	return os.WriteFile(to, newDst, 0o644)
}

func matches(spec ast.Spec, names, found map[string]bool) bool {
	switch s := spec.(type) {
	case *ast.TypeSpec:
		if names[s.Name.Name] {
			found[s.Name.Name] = true
			return true
		}
	case *ast.ValueSpec:
		all := true
		for _, n := range s.Names {
			if !names[n.Name] {
				all = false
			}
		}
		if all {
			for _, n := range s.Names {
				found[n.Name] = true
			}
			return true
		}
	}
	return false
}

func specRange(spec ast.Spec) (token.Pos, token.Pos) {
	switch s := spec.(type) {
	case *ast.TypeSpec:
		start := s.Pos()
		if s.Doc != nil {
			start = s.Doc.Pos()
		}
		end := s.End()
		if s.Comment != nil {
			end = s.Comment.End()
		}
		return start, end
	case *ast.ValueSpec:
		start := s.Pos()
		if s.Doc != nil {
			start = s.Doc.Pos()
		}
		end := s.End()
		if s.Comment != nil {
			end = s.Comment.End()
		}
		return start, end
	}
	return spec.Pos(), spec.End()
}

// importsOf maps each import's local name to its path.
func importsOf(f *ast.File) map[string]string {
	m := map[string]string{}
	for _, imp := range f.Imports {
		path := strings.Trim(imp.Path.Value, `"`)
		name := path[strings.LastIndex(path, "/")+1:]
		if imp.Name != nil {
			name = imp.Name.Name
		}
		m[name] = path
	}
	return m
}

// fixImports rewrites src's import list to exactly the packages it uses,
// drawing on its own imports and those of the file declarations came from.
// It only recognises packages used as qualifiers (pkg.Name), which is all
// that moving declarations can change.
func fixImports(src []byte, known map[string]string) ([]byte, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", src, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	avail := map[string]string{}
	for k, v := range known {
		avail[k] = v
	}
	blank := map[string]bool{}
	for _, imp := range f.Imports {
		path := strings.Trim(imp.Path.Value, `"`)
		if imp.Name != nil && (imp.Name.Name == "_" || imp.Name.Name == ".") {
			blank[path] = true
			continue
		}
		name := path[strings.LastIndex(path, "/")+1:]
		if imp.Name != nil {
			name = imp.Name.Name
		}
		avail[name] = path
	}
	used := map[string]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			if id, ok := sel.X.(*ast.Ident); ok && id.Obj == nil {
				if _, ok := avail[id.Name]; ok {
					used[id.Name] = true
				}
			}
		}
		return true
	})

	var start, end int
	if len(f.Imports) > 0 || hasImportDecl(f) {
		for _, d := range f.Decls {
			if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.IMPORT {
				if start == 0 {
					start = fset.Position(g.Pos()).Offset
				}
				end = fset.Position(g.End()).Offset
			}
		}
	} else {
		start = fset.Position(f.Name.End()).Offset
		end = start
	}

	var std, other []string
	for name := range used {
		path := avail[name]
		spec := fmt.Sprintf("%q", path)
		if name != path[strings.LastIndex(path, "/")+1:] {
			spec = name + " " + spec
		}
		if strings.Contains(strings.SplitN(path, "/", 2)[0], ".") || strings.HasPrefix(path, "ludwig-go") {
			other = append(other, spec)
		} else {
			std = append(std, spec)
		}
	}
	for path := range blank {
		other = append(other, "_ "+fmt.Sprintf("%q", path))
	}
	sort.Strings(std)
	sort.Strings(other)

	var decl string
	switch all := append(append([]string{}, std...), other...); len(all) {
	case 0:
		decl = ""
	case 1:
		decl = "import " + all[0]
	default:
		var b strings.Builder
		b.WriteString("import (\n")
		for _, s := range std {
			b.WriteString("\t" + s + "\n")
		}
		if len(std) > 0 && len(other) > 0 {
			b.WriteString("\n")
		}
		for _, s := range other {
			b.WriteString("\t" + s + "\n")
		}
		b.WriteString(")")
		decl = b.String()
	}
	if start == end {
		if decl == "" {
			return src, nil
		}
		decl = "\n\n" + decl
	}
	var out bytes.Buffer
	out.Write(src[:start])
	out.WriteString(decl)
	out.Write(src[end:])
	return out.Bytes(), nil
}

func hasImportDecl(f *ast.File) bool {
	for _, d := range f.Decls {
		if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.IMPORT {
			return true
		}
	}
	return false
}

// isBlank reports whether b is one or more blank lines.
func isBlank(b []byte) bool {
	return len(bytes.TrimSpace(b)) == 0 && bytes.Contains(b, []byte("\n"))
}
