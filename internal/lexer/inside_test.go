package lexer

import "testing"

// bodyTokens lexes "{{ <input> }}" and returns the tokens strictly between the
// VarStart and VarEnd delimiters, failing if the surrounding structure is off.
func bodyTokens(t *testing.T, input string) []Item {
	t.Helper()
	got := collect(New("t", "{{ "+input+" }}"))
	if len(got) < 3 {
		t.Fatalf("too few items for %q: %v", input, got)
	}
	if got[0].Type != ItemVarStart {
		t.Fatalf("%q: first item %s, want VarStart", input, got[0].Type)
	}
	end := len(got) - 2 // last two are VarEnd, EOF
	if got[end].Type != ItemVarEnd || got[end+1].Type != ItemEOF {
		t.Fatalf("%q: tail %v, want VarEnd, EOF", input, got[end:])
	}
	return got[1:end]
}

func TestInsideSingleTokens(t *testing.T) {
	cases := []struct {
		body string
		typ  ItemType
		val  string
	}{
		{"foo", ItemIdent, "foo"},
		{"_x1", ItemIdent, "_x1"},
		{"användare", ItemIdent, "användare"}, // unicode identifier
		{"42", ItemInt, "42"},
		{"3.14", ItemFloat, "3.14"},
		{"true", ItemBool, "true"},
		{"false", ItemBool, "false"},
		{`"hi"`, ItemString, "hi"},
		{`'x'`, ItemString, "x"},
		{`"a\tb\n\"c\\"`, ItemString, "a\tb\n\"c\\"},
		{"and", ItemAnd, "and"},
		{"&&", ItemAnd, "&&"},
		{"or", ItemOr, "or"},
		{"||", ItemOr, "||"},
		{"not", ItemNot, "not"},
		{"in", ItemIn, "in"},
		{"==", ItemEq, "=="},
		{"!=", ItemNeq, "!="},
		{"<>", ItemNeq, "<>"},
		{"<", ItemLt, "<"},
		{"<=", ItemLte, "<="},
		{">", ItemGt, ">"},
		{">=", ItemGte, ">="},
		{"+", ItemPlus, "+"},
		{"-", ItemMinus, "-"},
		{"*", ItemStar, "*"},
		{"/", ItemSlash, "/"},
		{"%", ItemPercent, "%"},
		{"^", ItemCaret, "^"},
		{"|", ItemPipe, "|"},
		{":", ItemColon, ":"},
		{"(", ItemLparen, "("},
		{")", ItemRparen, ")"},
		{"[", ItemLbracket, "["},
		{"]", ItemRbracket, "]"},
		{".", ItemDot, "."},
		{",", ItemComma, ","},
		{"=", ItemAssign, "="},
		{"&", ItemAmp, "&"},
	}
	for _, c := range cases {
		t.Run(c.body, func(t *testing.T) {
			body := bodyTokens(t, c.body)
			if len(body) != 1 {
				t.Fatalf("got %d tokens %v, want 1", len(body), body)
			}
			if body[0].Type != c.typ || body[0].Val != c.val {
				t.Errorf("got %s(%q), want %s(%q)", body[0].Type, body[0].Val, c.typ, c.val)
			}
		})
	}
}

func TestInsideSequences(t *testing.T) {
	tests := []struct {
		name string
		body string
		want []tok
	}{
		{
			name: "member access",
			body: "user.name",
			want: []tok{{ItemIdent, "user"}, {ItemDot, "."}, {ItemIdent, "name"}},
		},
		{
			name: "index with string key",
			body: `m["k"]`,
			want: []tok{
				{ItemIdent, "m"}, {ItemLbracket, "["},
				{ItemString, "k"}, {ItemRbracket, "]"},
			},
		},
		{
			name: "float vs member dot",
			body: "3.foo",
			want: []tok{{ItemInt, "3"}, {ItemDot, "."}, {ItemIdent, "foo"}},
		},
		{
			name: "call and filter with arg",
			body: "f(a, b) | g:1",
			want: []tok{
				{ItemIdent, "f"}, {ItemLparen, "("}, {ItemIdent, "a"},
				{ItemComma, ","}, {ItemIdent, "b"}, {ItemRparen, ")"},
				{ItemPipe, "|"}, {ItemIdent, "g"}, {ItemColon, ":"}, {ItemInt, "1"},
			},
		},
		{
			name: "logical and membership",
			body: "a and b or not c in d",
			want: []tok{
				{ItemIdent, "a"}, {ItemAnd, "and"}, {ItemIdent, "b"},
				{ItemOr, "or"}, {ItemNot, "not"}, {ItemIdent, "c"},
				{ItemIn, "in"}, {ItemIdent, "d"},
			},
		},
		{
			name: "no spaces",
			body: "a==b",
			want: []tok{{ItemIdent, "a"}, {ItemEq, "=="}, {ItemIdent, "b"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := bodyTokens(t, tt.body)
			if len(body) != len(tt.want) {
				t.Fatalf("got %d tokens %v, want %d %v", len(body), body, len(tt.want), tt.want)
			}
			for i, w := range tt.want {
				if body[i].Type != w.typ || body[i].Val != w.val {
					t.Errorf("token %d = %s(%q), want %s(%q)",
						i, body[i].Type, body[i].Val, w.typ, w.val)
				}
			}
		})
	}
}

func TestInsideTagAssignment(t *testing.T) {
	// Assignment is a tag-body construct; confirm it lexes inside "{% %}".
	got := collect(New("t", "{% with x = 1 %}"))
	want := []tok{
		{ItemTagStart, "{%"},
		{ItemIdent, "with"},
		{ItemIdent, "x"},
		{ItemAssign, "="},
		{ItemInt, "1"},
		{ItemTagEnd, "%}"},
		{ItemEOF, ""},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d items %v, want %d", len(got), got, len(want))
	}
	for i, w := range want {
		if got[i].Type != w.typ || got[i].Val != w.val {
			t.Errorf("item %d = %s(%q), want %s(%q)", i, got[i].Type, got[i].Val, w.typ, w.val)
		}
	}
}

func TestInsideErrors(t *testing.T) {
	tests := []struct {
		name  string
		input string
		msg   string
	}{
		{"unexpected char", "{{ @ }}", `unexpected character '@'`},
		{"unterminated string", `{{ "abc }}`, "unterminated string"},
		{"unterminated string via newline", "{{ \"ab\nc\" }}", "unterminated string"},
		{"unknown escape", `{{ "a\q" }}`, `unknown escape "\\q"`},
		{"unclosed delimiter after tokens", "{{ foo", `unclosed "{{"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := collect(New("t", tt.input))
			last := got[len(got)-1]
			if last.Type != ItemError {
				t.Fatalf("last item %s, want Error; items: %v", last.Type, got)
			}
			if last.Val != tt.msg {
				t.Errorf("error = %q, want %q", last.Val, tt.msg)
			}
		})
	}
}
