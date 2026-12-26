package parser

import (
	"strings"
	"testing"

	"github.com/yzzyx/xt/internal/ast"
)

// parseExpr parses src as one complete expression.
func parseExpr(src string) (ast.Expr, error) {
	return ParseExpression("t", src)
}

func TestParseExprPrecedence(t *testing.T) {
	// want is the canonical, fully-parenthesized printing of the parsed tree.
	tests := []struct {
		src  string
		want string
	}{
		{"a", "a"},
		{"a + b * c", "a + (b * c)"},
		{"a * b + c", "(a * b) + c"},
		{"a - b - c", "(a - b) - c"},       // left-associative
		{"2 ^ 3 ^ 2", "2 ^ (3 ^ 2)"},       // right-associative
		{"-2 ^ 2", "-(2 ^ 2)"},             // unary looser than power
		{"-a * b", "(-a) * b"},             // unary tighter than multiply
		{"a and b or c", "(a and b) or c"}, // and tighter than or
		{"a && b or c", "(a and b) or c"},  // and tighter than or
		{"a and b || c", "(a and b) or c"}, // and tighter than or
		{"a && b || c", "(a and b) or c"},  // and tighter than or
		{"not a and b", "(not a) and b"},   // not tighter than and
		{"!a and b", "(not a) and b"},      // ! (not) tighter than and
		{"not not x", "not (not x)"},
		{"a == b and c", "(a == b) and c"},
		{"a < b < c", "(a < b) < c"}, // comparisons left-assoc
		{"a in b or c", "(a in b) or c"},
		{"a not in b", "not (a in b)"},
		{"(a + b) * c", "(a + b) * c"},
		{"x | upper", "x|upper"},
		{"user.name | upper", "user.name|upper"},
		{"value | default:0", "value|default:0"},
		{"a | add:1 | add:2", "(a|add:1)|add:2"},
		{"items[0]", "items[0]"},
		{"m[k].name", "m[k].name"},
		{"f(a, b)", "f(a, b)"},
		{"a.b.c", "a.b.c"},
		{"obj.method(x)", "obj.method(x)"},
		{"range(1, n)", "range(1, n)"},
		{"[1, 2, 3]", "[1, 2, 3]"},
		{"[]", "[]"},
		{`"hi"`, `"hi"`},
		{"3.14", "3.14"},
		{"true and false", "true and false"},
		{"a + b | add:1", "a + (b|add:1)"}, // filter binds tighter than +
	}
	for _, tt := range tests {
		t.Run(tt.src, func(t *testing.T) {
			e, err := parseExpr(tt.src)
			if err != nil {
				t.Fatalf("parseExpr(%q) error: %v", tt.src, err)
			}
			if got := ast.String(e); got != tt.want {
				t.Errorf("parse %q => %q, want %q", tt.src, got, tt.want)
			}
		})
	}
}

// A bare Go keyword or "nil" parses to an *ast.Keyword (lowered verbatim),
// while an ordinary name parses to an *ast.Ident. "null" is an alias for "nil".
func TestParseKeyword(t *testing.T) {
	keyword := func(src, wantName string) func(*testing.T) {
		return func(t *testing.T) {
			e, err := parseExpr(src)
			if err != nil {
				t.Fatalf("parseExpr(%q): %v", src, err)
			}
			kw, ok := e.(*ast.Keyword)
			if !ok {
				t.Fatalf("parseExpr(%q) = %#v, want *ast.Keyword", src, e)
			}
			if kw.Name != wantName {
				t.Errorf("parseExpr(%q).Name = %q, want %q", src, kw.Name, wantName)
			}
		}
	}
	t.Run("nil", keyword("nil", "nil"))
	t.Run("null aliases nil", keyword("null", "nil"))
	t.Run("map keyword", keyword("map", "map"))
	t.Run("func keyword", keyword("func", "func"))

	t.Run("ordinary name is an Ident", func(t *testing.T) {
		e, err := parseExpr("Value")
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := e.(*ast.Ident); !ok {
			t.Fatalf("parseExpr(%q) = %#v, want *ast.Ident", "Value", e)
		}
	})

	// In an expression, nil/null lower verbatim (null canonicalizes to nil).
	t.Run("in comparison", func(t *testing.T) {
		for _, src := range []string{"Value == nil", "Value == null"} {
			e, err := parseExpr(src)
			if err != nil {
				t.Fatalf("parseExpr(%q): %v", src, err)
			}
			if got, want := ast.String(e), "Value == nil"; got != want {
				t.Errorf("parse %q => %q, want %q", src, got, want)
			}
		}
	})
}

func TestParseExprErrors(t *testing.T) {
	tests := []string{
		"a +",      // missing right operand
		"(a + b",   // unclosed paren
		"a b",      // trailing garbage
		"items[0",  // unclosed index
		"1.2.3",    // member access on a number literal
		"items.0",  // §2.2 divergence: Django's dot-index form is rejected
		"| upper",  // filter with no subject
		"f(a,",     // dangling comma / missing arg
		"user.",    // member with no name
		"value|",   // filter with no name
		"value|f:", // filter arg promised but missing
	}
	for _, src := range tests {
		t.Run(src, func(t *testing.T) {
			if e, err := parseExpr(src); err == nil {
				t.Errorf("parseExpr(%q) = %q, want error", src, ast.String(e))
			}
		})
	}
}

func TestParseExprDepthGuard(t *testing.T) {
	// Deeply nested parentheses must error, not overflow the stack.
	n := maxDepth + 5
	deep := strings.Repeat("(", n) + "a" + strings.Repeat(")", n)
	if _, err := parseExpr(deep); err == nil {
		t.Fatal("expected a depth-guard error for deeply nested parens")
	}
}
