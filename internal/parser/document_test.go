package parser

import (
	"strings"
	"testing"

	"github.com/yzzyx/xt/internal/ast"
)

func TestTypeName(t *testing.T) {
	cases := []struct {
		in, sep, want string
		ok            bool
	}{
		{"base.html", "_", "BaseHTML", true},
		{"my_template.html", "_", "MyTemplateHTML", true},
		{"info/view.html", "_", "Info_ViewHTML", true},
		{"admin/roles/list.html", "_", "Admin_Roles_ListHTML", true},
		{"partials/something.js", "_", "Partials_SomethingJS", true},
		{"styles/main.css", "_", "Styles_MainCSS", true},
		{"order-summary.tmpl", "_", "OrderSummaryTMPL", true},
		{"info/view.html", "X", "InfoXViewHTML", true},
		// Invalid Go identifiers -> ok == false.
		{"123.html", "_", "123HTML", false},
		{"info/view.html", "-", "Info-ViewHTML", false},
	}
	for _, c := range cases {
		got, ok := TypeName(c.in, c.sep)
		if got != c.want || ok != c.ok {
			t.Errorf("TypeName(%q, %q) = %q, %v; want %q, %v", c.in, c.sep, got, ok, c.want, c.ok)
		}
	}
}

func TestParseDocumentBody(t *testing.T) {
	doc, err := ParseDocument("t.html", "<p>{{ x }}</p>")
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Nodes) != 3 {
		t.Fatalf("got %d nodes %v, want 3", len(doc.Nodes), doc.Nodes)
	}
	if txt, ok := doc.Nodes[0].(*ast.Text); !ok || txt.Text != "<p>" {
		t.Errorf("node 0 = %#v, want Text %q", doc.Nodes[0], "<p>")
	}
	if out, ok := doc.Nodes[1].(*ast.Output); !ok {
		t.Errorf("node 1 = %#v, want Output", doc.Nodes[1])
	} else if id, ok := out.Expr.(*ast.Ident); !ok || id.Name != "x" {
		t.Errorf("output expr = %#v, want Ident x", out.Expr)
	}
	if txt, ok := doc.Nodes[2].(*ast.Text); !ok || txt.Text != "</p>" {
		t.Errorf("node 2 = %#v, want Text %q", doc.Nodes[2], "</p>")
	}
}

func TestParseIf(t *testing.T) {
	doc, err := ParseDocument("t.html", "{% if a %}A{% elif b %}B{% else %}C{% endif %}")
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Nodes) != 1 {
		t.Fatalf("got %d nodes, want 1", len(doc.Nodes))
	}
	n, ok := doc.Nodes[0].(*ast.If)
	if !ok {
		t.Fatalf("node 0 = %#v, want *ast.If", doc.Nodes[0])
	}
	if len(n.Branches) != 2 {
		t.Fatalf("got %d branches, want 2", len(n.Branches))
	}
	assertIdentBranch(t, n.Branches[0], "a", "A")
	assertIdentBranch(t, n.Branches[1], "b", "B")
	if len(n.Else) != 1 {
		t.Fatalf("got %d else nodes, want 1", len(n.Else))
	}
	if txt, ok := n.Else[0].(*ast.Text); !ok || txt.Text != "C" {
		t.Errorf("else = %#v, want Text %q", n.Else[0], "C")
	}
}

func assertIdentBranch(t *testing.T, br ast.CondBody, cond, body string) {
	t.Helper()
	if id, ok := br.Cond.(*ast.Ident); !ok || id.Name != cond {
		t.Errorf("cond = %#v, want Ident %q", br.Cond, cond)
	}
	if len(br.Body) != 1 {
		t.Fatalf("branch %q: got %d body nodes, want 1", cond, len(br.Body))
	}
	if txt, ok := br.Body[0].(*ast.Text); !ok || txt.Text != body {
		t.Errorf("branch %q body = %#v, want Text %q", cond, br.Body[0], body)
	}
}

func TestParseIfNested(t *testing.T) {
	doc, err := ParseDocument("t.html", "{% if a %}{% if b %}x{% endif %}{% endif %}")
	if err != nil {
		t.Fatal(err)
	}
	outer, ok := doc.Nodes[0].(*ast.If)
	if !ok || len(outer.Branches) != 1 {
		t.Fatalf("node 0 = %#v, want single-branch If", doc.Nodes[0])
	}
	if _, ok := outer.Branches[0].Body[0].(*ast.If); !ok {
		t.Fatalf("inner node = %#v, want nested *ast.If", outer.Branches[0].Body[0])
	}
}

func TestParseIfErrors(t *testing.T) {
	cases := []struct {
		name string
		src  string
		msg  string
	}{
		{"missing endif", "{% if a %}A", "unexpected end of file in {% if %}"},
		{"dangling endif", "{% endif %}", `unexpected tag "endif"`},
		{"dangling else", "x{% else %}y", `unexpected tag "else"`},
		{"elif after else", "{% if a %}{% else %}x{% elif b %}y{% endif %}", "expected {% endif %} after {% else %}"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := ParseDocument("t.html", c.src)
			if err == nil {
				t.Fatalf("expected error for %q", c.src)
			}
			se, ok := err.(*SyntaxError)
			if !ok {
				t.Fatalf("error %v is not *SyntaxError", err)
			}
			if se.Msg != c.msg {
				t.Errorf("msg = %q, want %q", se.Msg, c.msg)
			}
		})
	}
}

func TestParseFor(t *testing.T) {
	t.Run("single var", func(t *testing.T) {
		doc, err := ParseDocument("t.html", "{% for x in items %}B{% endfor %}")
		if err != nil {
			t.Fatal(err)
		}
		n, ok := doc.Nodes[0].(*ast.For)
		if !ok {
			t.Fatalf("node 0 = %#v, want *ast.For", doc.Nodes[0])
		}
		if len(n.Vars) != 1 || n.Vars[0] != "x" {
			t.Errorf("vars = %v, want [x]", n.Vars)
		}
		if id, ok := n.Seq.(*ast.Ident); !ok || id.Name != "items" {
			t.Errorf("seq = %#v, want Ident items", n.Seq)
		}
		if len(n.Body) != 1 {
			t.Fatalf("got %d body nodes, want 1", len(n.Body))
		}
		if txt, ok := n.Body[0].(*ast.Text); !ok || txt.Text != "B" {
			t.Errorf("body = %#v, want Text B", n.Body[0])
		}
		if n.Else != nil {
			t.Errorf("else = %v, want nil", n.Else)
		}
	})

	t.Run("two vars", func(t *testing.T) {
		doc, err := ParseDocument("t.html", "{% for k, v in m %}{% endfor %}")
		if err != nil {
			t.Fatal(err)
		}
		n := doc.Nodes[0].(*ast.For)
		if len(n.Vars) != 2 || n.Vars[0] != "k" || n.Vars[1] != "v" {
			t.Errorf("vars = %v, want [k v]", n.Vars)
		}
	})

	t.Run("empty", func(t *testing.T) {
		doc, err := ParseDocument("t.html", "{% for x in xs %}A{% empty %}E{% endfor %}")
		if err != nil {
			t.Fatal(err)
		}
		n := doc.Nodes[0].(*ast.For)
		if len(n.Else) != 1 {
			t.Fatalf("got %d empty nodes, want 1", len(n.Else))
		}
		if txt, ok := n.Else[0].(*ast.Text); !ok || txt.Text != "E" {
			t.Errorf("empty body = %#v, want Text E", n.Else[0])
		}
	})
}

func TestParseForErrors(t *testing.T) {
	cases := []struct {
		name string
		src  string
		msg  string
	}{
		{"missing endfor", "{% for x in xs %}A", "unexpected end of file in {% for %}"},
		{"dangling endfor", "{% endfor %}", `unexpected tag "endfor"`},
		{"dangling empty", "{% empty %}", `unexpected tag "empty"`},
		{"missing var", "{% for in xs %}{% endfor %}", "expected a loop variable"},
		{"missing in", "{% for x xs %}{% endfor %}", `expected "in"`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := ParseDocument("t.html", c.src)
			if err == nil {
				t.Fatalf("expected error for %q", c.src)
			}
			se, ok := err.(*SyntaxError)
			if !ok {
				t.Fatalf("error %v is not *SyntaxError", err)
			}
			if se.Msg != c.msg {
				t.Errorf("msg = %q, want %q", se.Msg, c.msg)
			}
		})
	}
}

func TestParseWith(t *testing.T) {
	doc, err := ParseDocument("t.html", "{% with a = 1 b = x %}B{% endwith %}")
	if err != nil {
		t.Fatal(err)
	}
	n, ok := doc.Nodes[0].(*ast.With)
	if !ok {
		t.Fatalf("node 0 = %#v, want *ast.With", doc.Nodes[0])
	}
	if len(n.Assigns) != 2 {
		t.Fatalf("got %d assigns, want 2", len(n.Assigns))
	}
	if n.Assigns[0].Name != "a" {
		t.Errorf("assign 0 name = %q, want a", n.Assigns[0].Name)
	}
	if lit, ok := n.Assigns[0].Value.(*ast.IntLit); !ok || lit.Value != 1 {
		t.Errorf("assign 0 value = %#v, want IntLit 1", n.Assigns[0].Value)
	}
	if n.Assigns[1].Name != "b" {
		t.Errorf("assign 1 name = %q, want b", n.Assigns[1].Name)
	}
	if id, ok := n.Assigns[1].Value.(*ast.Ident); !ok || id.Name != "x" {
		t.Errorf("assign 1 value = %#v, want Ident x", n.Assigns[1].Value)
	}
	if len(n.Body) != 1 {
		t.Fatalf("got %d body nodes, want 1", len(n.Body))
	}
}

func TestParseWithErrors(t *testing.T) {
	cases := []struct {
		name string
		src  string
		msg  string
	}{
		{"no assignment", "{% with %}x{% endwith %}", "{% with %} needs at least one assignment"},
		{"missing value", "{% with a = %}x{% endwith %}", "expected an expression"},
		{"missing equals", "{% with a 1 %}x{% endwith %}", `expected "="`},
		{"missing endwith", "{% with a = 1 %}x", "unexpected end of file in {% with %}"},
		{"dangling endwith", "{% endwith %}", `unexpected tag "endwith"`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := ParseDocument("t.html", c.src)
			if err == nil {
				t.Fatalf("expected error for %q", c.src)
			}
			se, ok := err.(*SyntaxError)
			if !ok {
				t.Fatalf("error %v is not *SyntaxError", err)
			}
			if se.Msg != c.msg {
				t.Errorf("msg = %q, want %q", se.Msg, c.msg)
			}
		})
	}
}

func TestParseInclude(t *testing.T) {
	t.Run("no args", func(t *testing.T) {
		doc, err := ParseDocument("t.html", `{% include "footer.html" %}`)
		if err != nil {
			t.Fatal(err)
		}
		n, ok := doc.Nodes[0].(*ast.Include)
		if !ok {
			t.Fatalf("node 0 = %#v, want *ast.Include", doc.Nodes[0])
		}
		if s, ok := n.Source.(*ast.StringLit); !ok || s.Value != "footer.html" {
			t.Errorf("source = %#v, want StringLit footer.html", n.Source)
		}
		if len(n.Args) != 0 {
			t.Errorf("args = %v, want none", n.Args)
		}
	})

	t.Run("with keyed args", func(t *testing.T) {
		doc, err := ParseDocument("t.html", `{% include "card.html" with user=u n=42 %}`)
		if err != nil {
			t.Fatal(err)
		}
		n := doc.Nodes[0].(*ast.Include)
		if len(n.Args) != 2 {
			t.Fatalf("got %d args, want 2", len(n.Args))
		}
		if n.Args[0].Name != "user" {
			t.Errorf("arg 0 name = %q, want user", n.Args[0].Name)
		}
		if id, ok := n.Args[0].Value.(*ast.Ident); !ok || id.Name != "u" {
			t.Errorf("arg 0 value = %#v, want Ident u", n.Args[0].Value)
		}
		if n.Args[1].Name != "n" {
			t.Errorf("arg 1 name = %q, want n", n.Args[1].Name)
		}
		if lit, ok := n.Args[1].Value.(*ast.IntLit); !ok || lit.Value != 42 {
			t.Errorf("arg 1 value = %#v, want IntLit 42", n.Args[1].Value)
		}
	})
}

func TestParseExtends(t *testing.T) {
	doc, err := ParseDocument("child.html",
		`{% extends "base.html" %}{% block title %}Hi{% endblock %}`)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Extends == nil {
		t.Fatal("doc.Extends is nil")
	}
	if s, ok := doc.Extends.Source.(*ast.StringLit); !ok || s.Value != "base.html" {
		t.Errorf("extends source = %#v, want StringLit base.html", doc.Extends.Source)
	}
	// The node also appears in Nodes (freevars/printer walk it there).
	if _, ok := doc.Nodes[0].(*ast.Extends); !ok {
		t.Errorf("node 0 = %#v, want *ast.Extends", doc.Nodes[0])
	}
}

func TestParseExtendsErrors(t *testing.T) {
	cases := []struct {
		name string
		src  string
		msg  string
	}{
		{"non-string source", "{% extends base %}", "expected a template path string"},
		{"missing source", "{% extends %}", "expected a template path string"},
		{"duplicate", `{% extends "a.html" %}{% extends "b.html" %}`, "duplicate {% extends %}; a template may extend only one base"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := ParseDocument("t.html", c.src)
			if err == nil {
				t.Fatalf("expected error for %q", c.src)
			}
			se, ok := err.(*SyntaxError)
			if !ok {
				t.Fatalf("error %v is not *SyntaxError", err)
			}
			if se.Msg != c.msg {
				t.Errorf("msg = %q, want %q", se.Msg, c.msg)
			}
		})
	}
}

func TestParseImport(t *testing.T) {
	doc, err := ParseDocument("child.html",
		`{% import "github.com/yzzyx/xt" %}{% import "strings" %}`)
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Imports) != 2 {
		t.Fatalf("Expected 2 imports, got %d", len(doc.Imports))
	}

	if doc.Imports[0].Path != "github.com/yzzyx/xt" {
		t.Fatalf("Expected import argument to be 'github.com/yzzyx/xt', got %s", doc.Imports[0].Path)
	}
	if doc.Imports[1].Path != "strings" {
		t.Fatalf("Expected import argument to be 'strings', got %s", doc.Imports[0].Path)
	}
}

func TestParseIncludeErrors(t *testing.T) {
	cases := []struct {
		name string
		src  string
		msg  string
	}{
		{"non-string source", "{% include x %}", "expected a template path string"},
		{"missing source", "{% include %}", "expected a template path string"},
		{"empty with", `{% include "a.html" with %}`, "{% include %} with-clause needs at least one binding"},
		{"missing =", `{% include "a.html" with x %}`, `expected "="`},
		{"missing value", `{% include "a.html" with x= %}`, "expected an expression"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := ParseDocument("t.html", c.src)
			if err == nil {
				t.Fatalf("expected error for %q", c.src)
			}
			se, ok := err.(*SyntaxError)
			if !ok {
				t.Fatalf("error %v is not *SyntaxError", err)
			}
			if se.Msg != c.msg {
				t.Errorf("msg = %q, want %q", se.Msg, c.msg)
			}
		})
	}
}

func TestParseTag(t *testing.T) {
	t.Run("self-closing no args", func(t *testing.T) {
		doc, err := ParseDocument("t.html", "{% greet %}")
		if err != nil {
			t.Fatal(err)
		}
		n, ok := doc.Nodes[0].(*ast.Tag)
		if !ok {
			t.Fatalf("node 0 = %#v, want *ast.Tag", doc.Nodes[0])
		}
		if n.Name != "greet" || len(n.Args) != 0 || n.Body != nil {
			t.Errorf("got %#v, want self-closing greet with no args", n)
		}
	})

	t.Run("self-closing with args", func(t *testing.T) {
		doc, err := ParseDocument("t.html", "{% greet user 42 %}")
		if err != nil {
			t.Fatal(err)
		}
		n := doc.Nodes[0].(*ast.Tag)
		if len(n.Args) != 2 {
			t.Fatalf("got %d args, want 2", len(n.Args))
		}
		if id, ok := n.Args[0].Value.(*ast.Ident); !ok || id.Name != "user" {
			t.Errorf("arg 0 = %#v, want Ident user", n.Args[0])
		}
		if lit, ok := n.Args[1].Value.(*ast.IntLit); !ok || lit.Value != 42 {
			t.Errorf("arg 1 = %#v, want IntLit 42", n.Args[1])
		}
	})

	t.Run("self-closing with named args", func(t *testing.T) {
		doc, err := ParseDocument("t.html", "{% greet user=42 %}")
		if err != nil {
			t.Fatal(err)
		}
		n := doc.Nodes[0].(*ast.Tag)
		if len(n.Args) != 1 {
			t.Fatalf("got %d args, want 1", len(n.Args))
		}
		if n.Args[0].Name != "user" {
			t.Errorf("arg 0 has name %s, want user", n.Args[0].Name)
		}
		if lit, ok := n.Args[0].Value.(*ast.IntLit); !ok || lit.Value != 42 {
			t.Errorf("arg 0 = %#v, want IntLit 42", n.Args[0].Value)
		}
	})

	t.Run("block tag", func(t *testing.T) {
		doc, err := ParseDocument("t.html", "{% wrap %}X{% endwrap %}", "wrap")
		if err != nil {
			t.Fatal(err)
		}
		n := doc.Nodes[0].(*ast.Tag)
		if n.Name != "wrap" || n.Body == nil {
			t.Fatalf("got %#v, want block wrap with a body", n)
		}
		if len(n.Body) != 1 {
			t.Fatalf("body has %d nodes, want 1", len(n.Body))
		}
		if txt, ok := n.Body[0].(*ast.Text); !ok || txt.Text != "X" {
			t.Errorf("body[0] = %#v, want Text X", n.Body[0])
		}
	})

	t.Run("block tag empty body", func(t *testing.T) {
		doc, err := ParseDocument("t.html", "{% wrap %}{% endwrap %}", "wrap")
		if err != nil {
			t.Fatal(err)
		}
		n := doc.Nodes[0].(*ast.Tag)
		if n.Body == nil {
			t.Errorf("empty block body is nil, want non-nil (marks a block tag)")
		}
		if len(n.Body) != 0 {
			t.Errorf("body has %d nodes, want 0", len(n.Body))
		}
	})

	t.Run("block tag with args", func(t *testing.T) {
		doc, err := ParseDocument("t.html", "{% wrap 1 %}B{% endwrap %}", "wrap")
		if err != nil {
			t.Fatal(err)
		}
		n := doc.Nodes[0].(*ast.Tag)
		if len(n.Args) != 1 || n.Body == nil {
			t.Fatalf("got %#v, want block wrap with one arg", n)
		}
	})

	t.Run("nested", func(t *testing.T) {
		doc, err := ParseDocument("t.html", "{% wrap %}{% greet %}{% endwrap %}", "wrap")
		if err != nil {
			t.Fatal(err)
		}
		n := doc.Nodes[0].(*ast.Tag)
		if len(n.Body) != 1 {
			t.Fatalf("body has %d nodes, want 1", len(n.Body))
		}
		inner, ok := n.Body[0].(*ast.Tag)
		if !ok || inner.Name != "greet" || inner.Body != nil {
			t.Errorf("body[0] = %#v, want self-closing greet", n.Body[0])
		}
	})
}

func TestParseTagErrors(t *testing.T) {
	cases := []struct {
		name      string
		src       string
		blockTags []string
		msg       string
	}{
		{"stray end tag", "{% endwrap %}", []string{"wrap"}, `unexpected tag "endwrap"`},
		{"unterminated block", "{% wrap %}X", []string{"wrap"}, "unexpected end of file in {% wrap %}"},
		{"bad arg", "{% greet , %}", nil, "expected an expression"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := ParseDocument("t.html", c.src, c.blockTags...)
			if err == nil {
				t.Fatalf("expected error for %q", c.src)
			}
			se, ok := err.(*SyntaxError)
			if !ok {
				t.Fatalf("error %v is not *SyntaxError", err)
			}
			if se.Msg != c.msg {
				t.Errorf("msg = %q, want %q", se.Msg, c.msg)
			}
		})
	}
}

func TestTagName(t *testing.T) {
	cases := []struct{ in, want string }{
		{"greet", "TagGreet"},
		{"my_tag", "TagMyTag"},
		{"wrap", "TagWrap"},
	}
	for _, c := range cases {
		if got := TagName(c.in); got != c.want {
			t.Errorf("TagName(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestBlockName(t *testing.T) {
	cases := []struct{ in, want string }{
		{"title", "BlockTitle"},
		{"main_content", "BlockMainContent"},
	}
	for _, c := range cases {
		if got := BlockName(c.in); got != c.want {
			t.Errorf("BlockName(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// A {% block %} parses to a Block node carrying its name and body; two blocks
// and a block with an empty body are fine.
func TestParseBlock(t *testing.T) {
	doc, err := ParseDocument("base.html",
		`<title>{% block title %}Home{% endblock %}</title>
		{% block body %}{% endblock %}
		{% block nn %}{% endblock nn %}`)
	if err != nil {
		t.Fatal(err)
	}
	var blocks []*ast.Block
	for _, n := range doc.Nodes {
		if b, ok := n.(*ast.Block); ok {
			blocks = append(blocks, b)
		}
	}
	if len(blocks) != 3 {
		t.Fatalf("got %d blocks, want 3", len(blocks))
	}
	if blocks[0].Name != "title" || len(blocks[0].Body) != 1 {
		t.Errorf("block 0 = %q with %d nodes, want title/1", blocks[0].Name, len(blocks[0].Body))
	}
	if blocks[1].Name != "body" || blocks[1].Body == nil || len(blocks[1].Body) != 0 {
		t.Errorf("block 1 = %q with body %v, want body/empty-non-nil", blocks[1].Name, blocks[1].Body)
	}
}

// A {% comment %}…{% endcomment %} block produces no nodes; the surrounding
// text is parsed as usual.
func TestParseComment(t *testing.T) {
	t.Run("between text", func(t *testing.T) {
		doc, err := ParseDocument("t.html", "a{% comment %}hidden{% endcomment %}b")
		if err != nil {
			t.Fatal(err)
		}
		if len(doc.Nodes) != 2 {
			t.Fatalf("got %d nodes %v, want 2", len(doc.Nodes), doc.Nodes)
		}
		if txt, ok := doc.Nodes[0].(*ast.Text); !ok || txt.Text != "a" {
			t.Errorf("node 0 = %#v, want Text %q", doc.Nodes[0], "a")
		}
		if txt, ok := doc.Nodes[1].(*ast.Text); !ok || txt.Text != "b" {
			t.Errorf("node 1 = %#v, want Text %q", doc.Nodes[1], "b")
		}
	})

	t.Run("empty", func(t *testing.T) {
		doc, err := ParseDocument("t.html", "{% comment %}{% endcomment %}")
		if err != nil {
			t.Fatal(err)
		}
		if len(doc.Nodes) != 0 {
			t.Errorf("got %d nodes %v, want 0", len(doc.Nodes), doc.Nodes)
		}
	})

	// The body is skipped, not parsed: template syntax inside is ignored even
	// when it is malformed or unbalanced (e.g. commenting out a work in
	// progress). None of these should error or produce nodes.
	t.Run("ignores body content", func(t *testing.T) {
		cases := []struct{ name, src string }{
			{"output expr", "{% comment %}{{ x }}{% endcomment %}"},
			{"nested tags", "{% comment %}{% if a %}x{% endif %}{% endcomment %}"},
			{"malformed expr", "{% comment %}{{ 1 + }}{% endcomment %}"},
			{"unbalanced tag", "{% comment %}{% if a %}{% endcomment %}"},
			{"dangling end tag", "{% comment %}{% endfor %}{% endcomment %}"},
			{"line comment", "{% comment %}{# note #}{% endcomment %}"},
			{"duplicate block names", "{% comment %}{% block x %}{% endblock %}{% block x %}{% endblock %}{% endcomment %}"},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				doc, err := ParseDocument("t.html", c.src)
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if len(doc.Nodes) != 0 {
					t.Errorf("got %d nodes %v, want 0", len(doc.Nodes), doc.Nodes)
				}
			})
		}
	})

	// Comments do not nest: an inner {% comment %} is skipped like any other
	// content, and the first {% endcomment %} closes the whole block.
	t.Run("does not nest", func(t *testing.T) {
		doc, err := ParseDocument("t.html",
			"{% comment %}{% comment %}hidden{% endcomment %}after")
		if err != nil {
			t.Fatal(err)
		}
		if len(doc.Nodes) != 1 {
			t.Fatalf("got %d nodes %v, want 1", len(doc.Nodes), doc.Nodes)
		}
		if txt, ok := doc.Nodes[0].(*ast.Text); !ok || txt.Text != "after" {
			t.Errorf("node 0 = %#v, want Text %q", doc.Nodes[0], "after")
		}
	})

	// A {% block %} buried in a comment is skipped, so its name is free to use
	// outside the comment (the comment does not register block names).
	t.Run("does not register block names", func(t *testing.T) {
		doc, err := ParseDocument("t.html",
			"{% comment %}{% block title %}{% endblock %}{% endcomment %}{% block title %}Hi{% endblock %}")
		if err != nil {
			t.Fatal(err)
		}
		if len(doc.Nodes) != 1 {
			t.Fatalf("got %d nodes %v, want 1", len(doc.Nodes), doc.Nodes)
		}
		if b, ok := doc.Nodes[0].(*ast.Block); !ok || b.Name != "title" {
			t.Errorf("node 0 = %#v, want Block title", doc.Nodes[0])
		}
	})
}

func TestParseCommentErrors(t *testing.T) {
	cases := []struct{ name, src, msg string }{
		{"unterminated", "{% comment %}hi", "unexpected end of file in {% comment %}"},
		{"unterminated empty", "{% comment %}", "unexpected end of file in {% comment %}"},
		{"dangling endcomment", "{% endcomment %}", `unexpected tag "endcomment"`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := ParseDocument("t.html", c.src)
			if err == nil {
				t.Fatalf("expected error for %q", c.src)
			}
			se, ok := err.(*SyntaxError)
			if !ok {
				t.Fatalf("error %v is not *SyntaxError", err)
			}
			if se.Msg != c.msg {
				t.Errorf("msg = %q, want %q", se.Msg, c.msg)
			}
		})
	}
}

func TestParseBlockErrors(t *testing.T) {
	cases := []struct{ name, src, want string }{
		{"duplicate", `{% block a %}{% endblock %}{% block a %}{% endblock %}`, `duplicate {% block a %}`},
		{"nested", `{% block a %}{% block b %}{% endblock %}{% endblock %}`, "nested {% block %} is not supported"},
		{"unclosed", `{% block a %}x`, "unexpected end of file in {% block %}"},
		{"no name", `{% block %}{% endblock %}`, "a block name"},
		{"name mismatch", `{% block something %}{% endblock other %}`, "expected endblock with name something"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := ParseDocument("base.html", c.src)
			if err == nil {
				t.Fatalf("expected error for %q", c.src)
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Errorf("error %q does not contain %q", err.Error(), c.want)
			}
		})
	}
}
