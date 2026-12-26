package ast

import (
	"fmt"
	"strconv"
	"strings"
)

// String renders a node as canonical template source. It is primarily a debug
// and test aid: compound expressions are fully parenthesized so the tree
// structure (and operator precedence) is unambiguous.
func String(n Node) string {
	var p printer
	p.node(n)
	return p.b.String()
}

// String renders a whole template as canonical source.
func (t *Template) String() string {
	var p printer
	p.body(t.Nodes)
	return p.b.String()
}

type printer struct {
	b strings.Builder
}

func (p *printer) body(nodes []Node) {
	for _, n := range nodes {
		p.node(n)
	}
}

func (p *printer) node(n Node) {
	switch n := n.(type) {
	case *Text:
		p.b.WriteString(n.Text)
	case *Output:
		p.b.WriteString("{{ ")
		p.expr(n.Expr)
		p.b.WriteString(" }}")
	case *If:
		for i, br := range n.Branches {
			if i == 0 {
				p.b.WriteString("{% if ")
			} else {
				p.b.WriteString("{% elif ")
			}
			p.expr(br.Cond)
			p.b.WriteString(" %}")
			p.body(br.Body)
		}
		if n.Else != nil {
			p.b.WriteString("{% else %}")
			p.body(n.Else)
		}
		p.b.WriteString("{% endif %}")
	case *For:
		p.b.WriteString("{% for ")
		p.b.WriteString(strings.Join(n.Vars, ", "))
		p.b.WriteString(" in ")
		p.expr(n.Seq)
		p.b.WriteString(" %}")
		p.body(n.Body)
		if n.Else != nil {
			p.b.WriteString("{% else %}")
			p.body(n.Else)
		}
		p.b.WriteString("{% endfor %}")
	case *With:
		p.b.WriteString("{% with")
		for _, a := range n.Assigns {
			p.b.WriteString(" ")
			p.b.WriteString(a.Name)
			p.b.WriteString("=")
			p.expr(a.Value)
		}
		p.b.WriteString(" %}")
		p.body(n.Body)
		p.b.WriteString("{% endwith %}")
	case *Include:
		p.b.WriteString("{% include ")
		p.expr(n.Source)
		for i, a := range n.Args {
			if i == 0 {
				p.b.WriteString(" with ")
			} else {
				p.b.WriteString(" ")
			}
			p.b.WriteString(a.Name)
			p.b.WriteString("=")
			p.expr(a.Value)
		}
		p.b.WriteString(" %}")
	case *Extends:
		p.b.WriteString("{% extends ")
		p.expr(n.Source)
		p.b.WriteString(" %}")
	case *Block:
		p.b.WriteString("{% block ")
		p.b.WriteString(n.Name)
		p.b.WriteString(" %}")
		p.body(n.Body)
		p.b.WriteString("{% endblock %}")
	case *Tag:
		p.b.WriteString("{% ")
		p.b.WriteString(n.Name)
		for _, a := range n.Args {
			p.b.WriteString(" ")
			if a.Name != "" {
				p.b.WriteString(a.Name)
				p.b.WriteString("=")
				p.expr(a.Value)
			} else {
				p.expr(a.Value)
			}
		}
		p.b.WriteString(" %}")
		if n.Body != nil { // a block tag; nil Body means self-closing
			p.body(n.Body)
			p.b.WriteString("{% end")
			p.b.WriteString(n.Name)
			p.b.WriteString(" %}")
		}
	case Expr:
		p.expr(n)
	default:
		panic(fmt.Sprintf("ast.printer: unknown node %T", n))
	}
}

// operand prints e, wrapping it in parentheses when it is a compound
// expression used as a sub-expression, so precedence stays explicit.
func (p *printer) operand(e Expr) {
	if isCompound(e) {
		p.b.WriteString("(")
		p.expr(e)
		p.b.WriteString(")")
		return
	}
	p.expr(e)
}

func (p *printer) expr(e Expr) {
	switch e := e.(type) {
	case *StringLit:
		p.b.WriteString(strconv.Quote(e.Value))
	case *IntLit:
		p.b.WriteString(strconv.FormatInt(e.Value, 10))
	case *FloatLit:
		p.b.WriteString(strconv.FormatFloat(e.Value, 'g', -1, 64))
	case *BoolLit:
		p.b.WriteString(strconv.FormatBool(e.Value))
	case *Ident:
		p.b.WriteString(e.Name)
	case *Keyword:
		p.b.WriteString(e.Name)
	case *Member:
		p.operand(e.X)
		p.b.WriteString(".")
		p.b.WriteString(e.Name)
	case *Index:
		p.operand(e.X)
		p.b.WriteString("[")
		p.expr(e.Index)
		p.b.WriteString("]")
	case *Call:
		p.operand(e.Fn)
		p.b.WriteString("(")
		p.exprList(e.Args)
		p.b.WriteString(")")
	case *Unary:
		if e.Op == OpNot {
			p.b.WriteString("not ")
		} else {
			p.b.WriteString(e.Op.String())
		}
		p.operand(e.X)
	case *Binary:
		p.operand(e.L)
		p.b.WriteString(" " + e.Op.String() + " ")
		p.operand(e.R)
	case *Logical:
		p.operand(e.L)
		p.b.WriteString(" " + e.Op.String() + " ")
		p.operand(e.R)
	case *In:
		p.operand(e.X)
		p.b.WriteString(" in ")
		p.operand(e.Seq)
	case *ArrayLit:
		p.b.WriteString("[")
		p.exprList(e.Elems)
		p.b.WriteString("]")
	case *Range:
		p.b.WriteString("range(")
		p.exprList(e.Args)
		p.b.WriteString(")")
	case *Group:
		p.b.WriteString("(")
		p.expr(e.X)
		p.b.WriteString(")")
	case *Filter:
		p.operand(e.X)
		p.b.WriteString("|")
		p.b.WriteString(e.Name)
		for _, a := range e.Args {
			p.b.WriteString(":")
			p.operand(a)
		}
	default:
		panic(fmt.Sprintf("ast.printer: unknown expr %T", e))
	}
}

func (p *printer) exprList(es []Expr) {
	for i, e := range es {
		if i > 0 {
			p.b.WriteString(", ")
		}
		p.expr(e)
	}
}

// isCompound reports whether e needs parentheses when used as a sub-expression.
func isCompound(e Expr) bool {
	switch e.(type) {
	case *Binary, *Logical, *Unary, *In, *Filter:
		return true
	}
	return false
}
