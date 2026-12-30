package codegen

import (
	"testing"

	"github.com/yzzyx/xt/internal/parser"
)

func TestLowerExpr(t *testing.T) {
	tests := []struct {
		src  string
		want string
	}{
		// Literals.
		{"42", "42"},
		{"3.14", "3.14"},
		{"3.0", "3.0"}, // stays a float literal, not "3"
		{`"hi"`, `"hi"`},
		{`"a\tb"`, `"a\tb"`},
		{"true", "true"},
		{"false", "false"},

		// Go keywords and nil lower verbatim; "null" is an alias for "nil".
		{"nil", "nil"},
		{"null", "nil"},
		{"Value == nil", "Value == nil"},
		{"Value != null", "Value != nil"},

		// Access — verbatim member, [...] for maps/slices.
		{"user.name", "user.name"},
		{"user.Name", "user.Name"},
		{"user.profile.city", "user.profile.city"},
		{`dict["key"]`, `dict["key"]`},
		{"items[0]", "items[0]"},
		{"user.Get()", "user.Get()"},
		{"f(a, b)", "f(a, b)"},
		{"obj.method(x, 1)", "obj.method(x, 1)"},

		// "."-prefix binds a name to the receiver; "&" is Go's address-of
		// operator, and the two combine.
		{".Number", "t.Number"},
		{".Number == 1", "t.Number == 1"},
		{"&x", "&x"},
		{"&user.Name", "&user.Name"},
		{"&.Buf", "&t.Buf"},
		{"&.A.B", "&t.A.B"},
		{"f(&x, &.Buf)", "f(&x, &t.Buf)"},

		// Unary.
		{"not x", "!x"},
		{"not a == b", "!(a == b)"},
		{"-x", "-x"},
		{"-a * b", "(-a) * b"},

		// Binary / logical with precedence-preserving parens.
		{"a + b * c", "a + (b * c)"},
		{"(a + b) * c", "(a + b) * c"},
		{"a == b", "a == b"},
		{"a and b or c", "(a && b) || c"},
		{"a < b", "a < b"},

		// Stubbed runtime forms.
		{"2 ^ 3", "xt.Pow(2, 3)"},
		{"-2 ^ 2", "-xt.Pow(2, 2)"},
		{"a in items", "xt.In(a, items)"},
		{"a not in items", "!xt.In(a, items)"},
		{"range(1, n)", "xt.Range(1, n)"},
		{"[1, 2, 3]", "[]any{1, 2, 3}"},
		{"[]", "[]any{}"},

		// Filters: convention calls the author defines (not a runtime stub).
		{"value|upper", `FilterUpper(ctx, value)`},
		{"value|default:0", `FilterDefault(ctx, value, 0)`},
		{"user.name|upper", `FilterUpper(ctx, user.name)`},
		{"a|add:1|add:2", `FilterAdd(ctx, FilterAdd(ctx, a, 1), 2)`},
	}
	for _, tt := range tests {
		t.Run(tt.src, func(t *testing.T) {
			e, err := parser.ParseExpression("t", tt.src)
			if err != nil {
				t.Fatalf("parse %q: %v", tt.src, err)
			}
			got, err := LowerExpr(e)
			if err != nil {
				t.Fatalf("lower %q: %v", tt.src, err)
			}
			if got != tt.want {
				t.Errorf("lower %q => %q, want %q", tt.src, got, tt.want)
			}
		})
	}
}

// TestLowerDivergenceItemsDotZero - Django's dot-index form is not supported and is rejected before codegen.
func TestLowerDivergenceItemsDotZero(t *testing.T) {
	if _, err := parser.ParseExpression("t", "items.0"); err == nil {
		t.Fatal("items.0 should be rejected (use items[0]); got no error")
	}
}
