package codegen

import (
	"reflect"
	"testing"

	"github.com/yzzyx/xt/internal/parser"
)

func TestFreeVars(t *testing.T) {
	cases := []struct {
		name      string
		src       string
		blockTags []string
		want      []string
	}{
		{
			name: "output member index",
			src:  "{{ Title }}{{ user.Name }}{{ m[k] }}",
			want: []string{"Title", "k", "m", "user"},
		},
		{
			name: "call and args",
			src:  "{{ user.Get(arg) }}{{ Fn(a, b) }}",
			want: []string{"Fn", "a", "arg", "b", "user"},
		},
		{
			name: "for binds loop var and forloop",
			src:  "{% for x in Items %}{{ x }}{{ x.Y }}{{ forloop.Counter }}{{ Extra }}{% endfor %}",
			want: []string{"Extra", "Items"},
		},
		{
			name: "for two vars",
			src:  "{% for k, v in M %}{{ k }}{{ v }}{{ Z }}{% endfor %}",
			want: []string{"M", "Z"},
		},
		{
			name: "empty body does not see loop var",
			src:  "{% for x in Items %}{{ x }}{% empty %}{{ x }}{% endfor %}",
			want: []string{"Items", "x"},
		},
		{
			name: "with is sequential",
			src:  "{% with a=Base b=a %}{{ a }}{{ b }}{{ C }}{% endwith %}",
			want: []string{"Base", "C"},
		},
		{
			name: "nested shadowing",
			src:  "{% for x in Xs %}{% with x=Other %}{{ x }}{% endwith %}{% endfor %}",
			want: []string{"Other", "Xs"},
		},
		{
			name: "if elif else",
			src:  "{% if Cond %}{{ A }}{% elif Other %}{{ B }}{% else %}{{ C }}{% endif %}",
			want: []string{"A", "B", "C", "Cond", "Other"},
		},
		{
			name: "filters skip filter names",
			src:  "{{ x|upper }}{{ y|slice:n }}",
			want: []string{"n", "x", "y"},
		},
		{
			name: "include collects arg values only",
			src:  `{% include "p.html" with a=Foo b=bar.Baz %}`,
			want: []string{"Foo", "bar"},
		},
		{
			name:      "custom tags: args and body, not tag name",
			src:       "{% greet Name %}{% wrap A %}{{ B }}{% endwrap %}",
			blockTags: []string{"wrap"},
			want:      []string{"A", "B", "Name"},
		},
		{
			name: "literals only",
			src:  `{{ 1 + 2 }}{{ "s" }}{{ true }}`,
			want: []string{},
		},
		{
			// Go keywords and nil (with its null alias) are emitted verbatim,
			// never collected as receiver fields.
			name: "keywords and nil are not free vars",
			src:  `{% if Value == nil %}{{ Other }}{% endif %}{% if X != null %}{% endif %}`,
			want: []string{"Other", "Value", "X"},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			doc, err := parser.ParseDocument("fv.html", c.src, c.blockTags...)
			if err != nil {
				t.Fatalf("ParseDocument: %v", err)
			}
			got := freeVars(doc.Nodes)
			if len(got) == 0 {
				got = []string{}
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("freeVars = %v, want %v", got, c.want)
			}
		})
	}
}
