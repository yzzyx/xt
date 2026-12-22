package ast

import "testing"

func TestPrintExpr(t *testing.T) {
	// Handy constructors to keep the table readable.
	id := func(name string) Expr { return &Ident{Name: name} }
	str := func(s string) Expr { return &StringLit{Value: s} }
	i := func(n int64) Expr { return &IntLit{Value: n} }

	tests := []struct {
		name string
		expr Expr
		want string
	}{
		{"ident", id("user"), "user"},
		{"string literal", str("hi"), `"hi"`},
		{"int literal", i(42), "42"},
		{"float literal", &FloatLit{Value: 3.14}, "3.14"},
		{"bool literal", &BoolLit{Value: true}, "true"},
		{"member", &Member{X: id("user"), Name: "name"}, "user.name"},
		{"index", &Index{X: id("m"), Index: str("k")}, `m["k"]`},
		{"call", &Call{Fn: id("f"), Args: []Expr{id("a"), i(1)}}, "f(a, 1)"},
		{"unary not", &Unary{Op: OpNot, X: id("x")}, "not x"},
		{"unary neg", &Unary{Op: OpNeg, X: id("x")}, "-x"},
		{"in", &In{X: id("x"), Seq: id("items")}, "x in items"},
		{"array", &ArrayLit{Elems: []Expr{i(1), i(2)}}, "[1, 2]"},
		{"range", &Range{Args: []Expr{i(1), id("n")}}, "range(1, n)"},
		{"group", &Group{X: &Binary{Op: OpAdd, L: id("a"), R: id("b")}}, "(a + b)"},
		{"filter no args", &Filter{X: &Member{X: id("user"), Name: "name"}, Name: "upper"}, "user.name|upper"},
		{"filter with arg", &Filter{X: id("value"), Name: "default", Args: []Expr{i(0)}}, "value|default:0"},
		{
			name: "precedence: add then mul",
			// a + b * c  =>  a + (b * c)
			expr: &Binary{Op: OpAdd, L: id("a"),
				R: &Binary{Op: OpMul, L: id("b"), R: id("c")}},
			want: "a + (b * c)",
		},
		{
			name: "precedence: and then or",
			// a and b or c  =>  (a and b) or c
			expr: &Logical{Op: OpOr,
				L: &Logical{Op: OpAnd, L: id("a"), R: id("b")},
				R: id("c")},
			want: "(a and b) or c",
		},
		{
			name: "compound member base is parenthesized",
			expr: &Member{X: &Binary{Op: OpAdd, L: id("a"), R: id("b")}, Name: "x"},
			want: "(a + b).x",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := String(tt.expr); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPrintStatements(t *testing.T) {
	id := func(name string) Expr { return &Ident{Name: name} }
	out := func(e Expr) Node { return &Output{Expr: e} }
	txt := func(s string) Node { return &Text{Text: s} }

	tests := []struct {
		name string
		node Node
		want string
	}{
		{"text", txt("hello"), "hello"},
		{"output", out(&Member{X: id("user"), Name: "name"}), "{{ user.name }}"},
		{
			name: "if/elif/else",
			node: &If{
				Branches: []CondBody{
					{Cond: id("a"), Body: []Node{txt("A")}},
					{Cond: id("b"), Body: []Node{txt("B")}},
				},
				Else: []Node{txt("C")},
			},
			want: "{% if a %}A{% elif b %}B{% else %}C{% endif %}",
		},
		{
			name: "for",
			node: &For{Vars: []string{"x"}, Seq: id("items"), Body: []Node{out(id("x"))}},
			want: "{% for x in items %}{{ x }}{% endfor %}",
		},
		{
			name: "for key,value with else",
			node: &For{
				Vars: []string{"k", "v"}, Seq: id("m"),
				Body: []Node{out(id("v"))},
				Else: []Node{txt("none")},
			},
			want: "{% for k, v in m %}{{ v }}{% else %}none{% endfor %}",
		},
		{
			name: "with",
			node: &With{
				Assigns: []Assign{{Name: "x", Value: &IntLit{Value: 1}}},
				Body:    []Node{out(id("x"))},
			},
			want: "{% with x=1 %}{{ x }}{% endwith %}",
		},
		{"include", &Include{Source: &StringLit{Value: "foot.html"}}, `{% include "foot.html" %}`},
		{"extends", &Extends{Source: &StringLit{Value: "base.html"}}, `{% extends "base.html" %}`},
		{
			name: "block",
			node: &Block{Name: "content", Body: []Node{txt("hi")}},
			want: "{% block content %}hi{% endblock %}",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := String(tt.node); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPrintTemplate(t *testing.T) {
	// A whole template reconstructs as canonical source.
	tmpl := &Template{
		Name: "page.html",
		Nodes: []Node{
			&Text{Text: "<h1>"},
			&Output{Expr: &Filter{X: &Ident{Name: "title"}, Name: "upper"}},
			&Text{Text: "</h1>"},
			&For{
				Vars: []string{"item"},
				Seq:  &Ident{Name: "items"},
				Body: []Node{&Output{Expr: &Ident{Name: "item"}}},
			},
		},
	}
	want := "<h1>{{ title|upper }}</h1>{% for item in items %}{{ item }}{% endfor %}"
	if got := tmpl.String(); got != want {
		t.Errorf("Template.String() =\n  %q\nwant\n  %q", got, want)
	}
}
