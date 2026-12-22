package lexer

import "testing"

// TestWhitespaceMarkers reproduces the trim/keep table for the "-"/"+" markers.
//
// Rules:
//   - "-" on an open delimiter ({{-, {%-, {#-) trims the trailing whitespace of
//     the preceding text; text that trims to nothing is dropped entirely.
//   - "-" on a close delimiter (-}}, -%}, -#}) trims the leading whitespace of
//     the following text.
//   - "+" is an explicit keep: equivalent to no marker today (there is no
//     auto-trim mode yet), but accepted so it is not mis-lexed.
func TestWhitespaceMarkers(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []tok
	}{
		{
			name:  "left trim on open",
			input: "a  {{- x }}",
			want: []tok{
				{ItemText, "a"},
				{ItemVarStart, "{{-"},
				{ItemIdent, "x"},
				{ItemVarEnd, "}}"},
				{ItemEOF, ""},
			},
		},
		{
			name:  "right trim on close",
			input: "{{ x -}}  b",
			want: []tok{
				{ItemVarStart, "{{"},
				{ItemIdent, "x"},
				{ItemVarEnd, "-}}"},
				{ItemText, "b"},
				{ItemEOF, ""},
			},
		},
		{
			name:  "trim both sides",
			input: "a\n  {{- x -}}\n  b",
			want: []tok{
				{ItemText, "a"},
				{ItemVarStart, "{{-"},
				{ItemIdent, "x"},
				{ItemVarEnd, "-}}"},
				{ItemText, "b"},
				{ItemEOF, ""},
			},
		},
		{
			name:  "keep marker on open preserves space",
			input: "a  {{+ x }}",
			want: []tok{
				{ItemText, "a  "},
				{ItemVarStart, "{{+"},
				{ItemIdent, "x"},
				{ItemVarEnd, "}}"},
				{ItemEOF, ""},
			},
		},
		{
			name:  "keep marker on close preserves space",
			input: "{{ x +}}  b",
			want: []tok{
				{ItemVarStart, "{{"},
				{ItemIdent, "x"},
				{ItemVarEnd, "+}}"},
				{ItemText, "  b"},
				{ItemEOF, ""},
			},
		},
		{
			name:  "tag markers",
			input: "a  {%- if x -%}  b",
			want: []tok{
				{ItemText, "a"},
				{ItemTagStart, "{%-"},
				{ItemIdent, "if"},
				{ItemIdent, "x"},
				{ItemTagEnd, "-%}"},
				{ItemText, "b"},
				{ItemEOF, ""},
			},
		},
		{
			name:  "comment markers",
			input: "a  {#- note -#}  b",
			want: []tok{
				{ItemText, "a"},
				{ItemComment, "{#- note -#}"},
				{ItemText, "b"},
				{ItemEOF, ""},
			},
		},
		{
			name:  "fully-trimmed text between blocks is dropped",
			input: "{{ x -}}   {{- y }}",
			want: []tok{
				{ItemVarStart, "{{"},
				{ItemIdent, "x"},
				{ItemVarEnd, "-}}"},
				{ItemVarStart, "{{-"},
				{ItemIdent, "y"},
				{ItemVarEnd, "}}"},
				{ItemEOF, ""},
			},
		},
		{
			name:  "minus with trailing space is an operator, not a marker",
			input: "{{ x - 1 }}",
			want: []tok{
				{ItemVarStart, "{{"},
				{ItemIdent, "x"},
				{ItemMinus, "-"},
				{ItemInt, "1"},
				{ItemVarEnd, "}}"},
				{ItemEOF, ""},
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
