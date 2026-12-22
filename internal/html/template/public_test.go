// Copyright 2011 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package template

import (
	"slices"
	"testing"
)

func TestContextAPI(t *testing.T) {
	cases := []struct {
		name string
		kind string
		text string
		want []string
	}{
		{"html text", "html", "<p>", []string{"HTMLEscaper"}},
		{"quoted attr", "html", `<div title="`, []string{"AttrEscaper"}},
		{"url attr", "html", `<a href="`, []string{"URLFilter", "URLNormalizer", "AttrEscaper"}},
		{"script body", "html", "<script>", []string{"JSValEscaper"}},
		{"style body", "html", "<style>", []string{"CSSValueFilter"}},
		{"css kind", "css", "", []string{"CSSValueFilter"}},
		{"js kind", "js", "", []string{"JSValEscaper"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := Start(c.kind).Text(c.text)
			if err := ctx.Err(); err != nil {
				t.Fatalf("context error: %v", err)
			}
			_, got, err := ctx.Escapers()
			if err != nil {
				t.Fatalf("Escapers: %v", err)
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("escapers = %v, want %v", got, c.want)
			}
		})
	}
}

func TestContextEqual(t *testing.T) {
	a := Start("html").Text("<p>")
	b := Start("html").Text("<p>")
	if !a.Equal(b) {
		t.Errorf("identical walks not equal: %v vs %v", a, b)
	}
	if a.Equal(Start("html").Text("<a href=\"")) {
		t.Errorf("text and url-attr contexts compared equal")
	}
}
