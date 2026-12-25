package codegen

import (
	"fmt"
	"testing"

	"github.com/yzzyx/xt/internal/parser"
)

// mapResolver returns a Resolver backed by an in-memory path→source map, for
// tests. A path not in the map is an error, like a missing file would be.
func mapResolver(sources map[string]string) Resolver {
	return func(path string) (*parser.Document, error) {
		src, ok := sources[path]
		if !ok {
			return nil, fmt.Errorf("resolve: no such template %q", path)
		}
		return parser.ParseDocument(path, src)
	}
}

// A resolver resolves a referenced template path and parses it into a Document
// whose nodes codegen can inspect.
func TestResolver(t *testing.T) {
	resolve := mapResolver(map[string]string{
		"base.html": "<title>{% block title %}{% endblock %}</title>",
	})

	doc, err := resolve("base.html")
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if doc.Name != "base.html" {
		t.Errorf("doc.Name = %q, want base.html", doc.Name)
	}
	if !hasTopLevelBlocks(doc.Nodes) {
		t.Errorf("resolved base has no top-level block:\n%#v", doc.Nodes)
	}

	if _, err := resolve("missing.html"); err == nil {
		t.Error("expected an error resolving a missing template")
	}
}

// GenerateWith with a nil resolver matches Generate for a template that
// references nothing, so Generate stays a thin wrapper over GenerateWith.
func TestGenerateWithNilResolver(t *testing.T) {
	doc, err := parser.ParseDocument("t.html", "<p>{{ x }}</p>")
	if err != nil {
		t.Fatal(err)
	}
	a, _, err := Generate(doc, "tmpl")
	if err != nil {
		t.Fatal(err)
	}
	b, _, err := GenerateWith(doc, "tmpl", nil)
	if err != nil {
		t.Fatal(err)
	}
	if string(a) != string(b) {
		t.Errorf("Generate and GenerateWith(nil) differ:\n--- Generate ---\n%s\n--- GenerateWith ---\n%s", a, b)
	}
}
