package codegen

import (
	"sort"

	"github.com/yzzyx/xt/internal/ast"
)

// freeVars returns the sorted, deduplicated set of free identifiers in nodes:
// names that are referenced but not bound by an enclosing binder.
// These are the receiver fields a generated method reads, so each
// method opens with a shim per free var (`name := t.name; _ = name`).
//
// Binders: a `{% for x in S %}` binds its loop var(s) and the implicit `forloop`
// inside its main body (but not its `{% empty %}` body); a `{% with a=… %}` binds
// its names (sequentially — a later value sees an earlier name) inside its body.
// Filter and tag names are not variables. An `{% include … with … %}` contributes
// only its argument expressions.
func freeVars(nodes []ast.Node) []string {
	free := map[string]bool{}
	collectNodes(nodes, map[string]bool{}, free)
	out := make([]string, 0, len(free))
	for name := range free {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

func collectNodes(nodes []ast.Node, bound, free map[string]bool) {
	for _, n := range nodes {
		collectNode(n, bound, free)
	}
}

func collectNode(n ast.Node, bound, free map[string]bool) {
	switch n := n.(type) {
	case *ast.Text:
		// no expressions
	case *ast.Output:
		collectExpr(n.Expr, bound, free)
	case *ast.If:
		for _, br := range n.Branches {
			collectExpr(br.Cond, bound, free)
			collectNodes(br.Body, bound, free)
		}
		collectNodes(n.Else, bound, free)
	case *ast.For:
		collectExpr(n.Seq, bound, free)
		inner := withNames(bound, append(append([]string{}, n.Vars...), "forloop")...)
		collectNodes(n.Body, inner, free)
		// The {% empty %} body runs with no iteration, so the loop vars and
		// forloop are not in scope there.
		collectNodes(n.Else, bound, free)
	case *ast.With:
		inner := copySet(bound)
		for _, a := range n.Assigns {
			collectExpr(a.Value, inner, free) // sequential: sees earlier names
			inner[a.Name] = true
		}
		collectNodes(n.Body, inner, free)
	case *ast.Include:
		for _, a := range n.Args {
			collectExpr(a.Value, bound, free)
		}
	case *ast.Extends, *ast.Import:
		// Source is a string literal; nothing to collect.
	case *ast.Block:
		collectNodes(n.Body, bound, free)
	case *ast.Tag:
		for _, a := range n.Args {
			collectExpr(a.Value, bound, free)
		}
		collectNodes(n.Body, bound, free) // nil for a self-closing tag
	}
}

func collectExpr(e ast.Expr, bound, free map[string]bool) {
	switch e := e.(type) {
	case *ast.Ident:
		if !bound[e.Name] {
			free[e.Name] = true
		}
	case *ast.Member:
		collectExpr(e.X, bound, free)
	case *ast.Index:
		collectExpr(e.X, bound, free)
		collectExpr(e.Index, bound, free)
	case *ast.Call:
		collectExpr(e.Fn, bound, free)
		collectExprs(e.Args, bound, free)
	case *ast.Unary:
		collectExpr(e.X, bound, free)
	case *ast.Binary:
		collectExpr(e.L, bound, free)
		collectExpr(e.R, bound, free)
	case *ast.Logical:
		collectExpr(e.L, bound, free)
		collectExpr(e.R, bound, free)
	case *ast.In:
		collectExpr(e.X, bound, free)
		collectExpr(e.Seq, bound, free)
	case *ast.ArrayLit:
		collectExprs(e.Elems, bound, free)
	case *ast.Range:
		collectExprs(e.Args, bound, free)
	case *ast.Group:
		collectExpr(e.X, bound, free)
	case *ast.Filter:
		// Name is the filter function, not a variable.
		collectExpr(e.X, bound, free)
		collectExprs(e.Args, bound, free)
	}
	// StringLit/IntLit/FloatLit/BoolLit contribute nothing.
}

func collectExprs(es []ast.Expr, bound, free map[string]bool) {
	for _, e := range es {
		collectExpr(e, bound, free)
	}
}

func copySet(s map[string]bool) map[string]bool {
	out := make(map[string]bool, len(s))
	for k := range s {
		out[k] = true
	}
	return out
}

// withNames returns a copy of bound with each name added.
func withNames(bound map[string]bool, names ...string) map[string]bool {
	out := copySet(bound)
	for _, n := range names {
		out[n] = true
	}
	return out
}
