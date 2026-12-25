package main

import (
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/yzzyx/xt/internal/codegen"
)

// renderTypesFile assembles a complete, formatted types.go: the package clause
// followed by each type's struct declaration.
func renderTypesFile(pkg string, infos []codegen.TypeInfo) ([]byte, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "package %s\n\n", pkg)
	for _, info := range infos {
		b.WriteString(info.Render())
		b.WriteString("\n")
	}
	return format.Source([]byte(b.String()))
}

// updateTypesFile merges the generated type definitions into the user-maintained
// file at path. It only adds fields that a template now references and that the
// existing struct lacks; every existing field — including ones the user retyped
// or added by hand — is left byte-for-byte untouched by splicing new lines in
// textually rather than reprinting the file (which would disturb comments). A
// type absent from the file is appended whole. Fields present in a type but no
// longer referenced by any template are reported to warn; they are never removed.
func updateTypesFile(path string, infos []codegen.TypeInfo, warn io.Writer) ([]byte, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, src, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("parsing %s: %w", path, err)
	}

	existing := map[string]*ast.StructType{}
	for _, d := range file.Decls {
		gd, ok := d.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}
		for _, spec := range gd.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}
			if st, ok := ts.Type.(*ast.StructType); ok {
				existing[ts.Name.Name] = st
			}
		}
	}

	type insertion struct {
		off  int
		text string
	}
	var inserts []insertion
	var newDecls []string

	for _, info := range infos {
		st, ok := existing[info.Name]
		if !ok {
			newDecls = append(newDecls, info.Render())
			continue
		}

		have := structFieldKeys(st)

		// want holds every key the template contributes, so any existing field
		// outside it can be reported as no longer referenced.
		want := map[string]bool{}
		var add strings.Builder
		if info.Parent != "" {
			want[info.Parent] = true
			if !have[info.Parent] {
				fmt.Fprintf(&add, "\t*%s\n", info.Parent)
			}
		}
		for _, v := range info.Vars {
			want[v] = true
			if !have[v] {
				fmt.Fprintf(&add, "\t%s any\n", v)
			}
		}
		if add.Len() > 0 {
			inserts = append(inserts, insertion{
				off:  fset.Position(st.Fields.Closing).Offset,
				text: add.String(),
			})
		}

		for _, key := range orderedFieldKeys(st) {
			if !want[key] {
				fmt.Fprintf(warn, "xtc: %s.%s is not referenced by any template; left unchanged\n", info.Name, key)
			}
		}
	}

	sort.Slice(inserts, func(i, j int) bool { return inserts[i].off > inserts[j].off })
	out := append([]byte(nil), src...)
	for _, in := range inserts {
		out = append(out[:in.off], append([]byte(in.text), out[in.off:]...)...)
	}
	for _, decl := range newDecls {
		out = append(out, '\n')
		out = append(out, decl...)
		out = append(out, '\n')
	}

	return format.Source(out)
}

// orderedFieldKeys lists the identifying names of st's fields in declaration
// order: each field name, or for an embedded field the embedded type's name. A
// field declaring several names at once yields one entry per name.
func orderedFieldKeys(st *ast.StructType) []string {
	var out []string
	for _, f := range st.Fields.List {
		if len(f.Names) == 0 {
			out = append(out, typeKey(f.Type))
			continue
		}
		for _, n := range f.Names {
			out = append(out, n.Name)
		}
	}
	return out
}

// structFieldKeys is orderedFieldKeys as a set, for membership tests.
func structFieldKeys(st *ast.StructType) map[string]bool {
	keys := map[string]bool{}
	for _, key := range orderedFieldKeys(st) {
		keys[key] = true
	}
	return keys
}

// typeKey returns the bare name an embedded field is keyed by, unwrapping a
// pointer or package qualifier (so "*pkg.Base" keys as "Base").
func typeKey(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return typeKey(t.X)
	case *ast.SelectorExpr:
		return t.Sel.Name
	default:
		return ""
	}
}
