package lexer

import "testing"

// tok is a compact expected token: type plus value. Positions are checked
// separately by the position tests.
type tok struct {
	typ ItemType
	val string
}

// collect drains the lexer, returning every item up to and including the
// terminating ItemEOF or ItemError.
func collect(l *Lexer) []Item {
	var out []Item
	for {
		it := l.Next()
		out = append(out, it)
		if it.Type == ItemEOF || it.Type == ItemError {
			return out
		}
	}
}

func TestDelimiterScanning(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []tok
	}{
		{
			name:  "plain text",
			input: "hello world",
			want:  []tok{{ItemText, "hello world"}, {ItemEOF, ""}},
		},
		{
			name:  "empty input",
			input: "",
			want:  []tok{{ItemEOF, ""}},
		},
		{
			name:  "output expression",
			input: "{{ x }}",
			want: []tok{
				{ItemVarStart, "{{"},
				{ItemIdent, "x"},
				{ItemVarEnd, "}}"},
				{ItemEOF, ""},
			},
		},
		{
			name:  "empty output expression",
			input: "{{}}",
			want: []tok{
				{ItemVarStart, "{{"},
				{ItemVarEnd, "}}"},
				{ItemEOF, ""},
			},
		},
		{
			name:  "tag",
			input: "{% if x %}",
			want: []tok{
				{ItemTagStart, "{%"},
				{ItemIdent, "if"},
				{ItemIdent, "x"},
				{ItemTagEnd, "%}"},
				{ItemEOF, ""},
			},
		},
		{
			name:  "tag",
			input: "{% if !x %}",
			want: []tok{
				{ItemTagStart, "{%"},
				{ItemIdent, "if"},
				{ItemNot, "!"},
				{ItemIdent, "x"},
				{ItemTagEnd, "%}"},
				{ItemEOF, ""},
			},
		},
		{
			name:  "comment",
			input: "{# a note #}",
			want: []tok{
				{ItemComment, "{# a note #}"},
				{ItemEOF, ""},
			},
		},
		{
			name:  "text around delimiters",
			input: "a{{b}}c{%d%}e{#f#}g",
			want: []tok{
				{ItemText, "a"},
				{ItemVarStart, "{{"},
				{ItemIdent, "b"},
				{ItemVarEnd, "}}"},
				{ItemText, "c"},
				{ItemTagStart, "{%"},
				{ItemIdent, "d"},
				{ItemTagEnd, "%}"},
				{ItemText, "e"},
				{ItemComment, "{#f#}"},
				{ItemText, "g"},
				{ItemEOF, ""},
			},
		},
		{
			name:  "lone brace is text",
			input: "a { b } c",
			want:  []tok{{ItemText, "a { b } c"}, {ItemEOF, ""}},
		},
		{
			name:  "brace then non-delimiter is text",
			input: "{x}",
			want:  []tok{{ItemText, "{x}"}, {ItemEOF, ""}},
		},
		{
			name:  "unterminated output",
			input: "{{ x",
			want: []tok{
				{ItemVarStart, "{{"},
				{ItemIdent, "x"},
				{ItemError, `unclosed "{{"`},
			},
		},
		{
			name:  "unterminated tag",
			input: "{% if x",
			want: []tok{
				{ItemTagStart, "{%"},
				{ItemIdent, "if"},
				{ItemIdent, "x"},
				{ItemError, `unclosed "{%"`},
			},
		},
		{
			name:  "unterminated comment",
			input: "{# note",
			want: []tok{
				{ItemError, `unclosed "{#"`},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := collect(New(tt.name, tt.input))
			if len(got) != len(tt.want) {
				t.Fatalf("got %d items %v, want %d %v", len(got), got, len(tt.want), tt.want)
			}
			for i, w := range tt.want {
				if got[i].Type != w.typ || got[i].Val != w.val {
					t.Errorf("item %d = %s(%q), want %s(%q)",
						i, got[i].Type, got[i].Val, w.typ, w.val)
				}
			}
		})
	}
}

func TestPositions(t *testing.T) {
	// Lines and columns are 1-based; Col points at the first rune of Val.
	input := "ab\ncd{{x}}"
	got := collect(New("pos", input))

	want := []Item{
		{ItemText, "ab\ncd", 1, 1},
		{ItemVarStart, "{{", 2, 3},
		{ItemIdent, "x", 2, 5},
		{ItemVarEnd, "}}", 2, 6},
		{ItemEOF, "", 2, 8},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d items %v, want %d", len(got), got, len(want))
	}
	for i, w := range want {
		g := got[i]
		if g.Type != w.Type || g.Val != w.Val || g.Line != w.Line || g.Col != w.Col {
			t.Errorf("item %d = %s(%q) at %d:%d, want %s(%q) at %d:%d",
				i, g.Type, g.Val, g.Line, g.Col, w.Type, w.Val, w.Line, w.Col)
		}
	}
}

func TestErrorPosition(t *testing.T) {
	// The error points at the opening delimiter, not at EOF.
	got := collect(New("err", "xy\n{{ oops"))
	last := got[len(got)-1]
	if last.Type != ItemError {
		t.Fatalf("last item = %s, want Error", last.Type)
	}
	if last.Line != 2 || last.Col != 1 {
		t.Errorf("error at %d:%d, want 2:1", last.Line, last.Col)
	}
}

func TestNextKeepsReturningEOF(t *testing.T) {
	l := New("eof", "hi")
	// Drain to EOF.
	for l.Next().Type != ItemEOF {
	}
	// Further calls must stay at EOF, not panic or advance.
	for range 3 {
		if it := l.Next(); it.Type != ItemEOF {
			t.Fatalf("extra Next() = %s, want EOF", it.Type)
		}
	}
}
