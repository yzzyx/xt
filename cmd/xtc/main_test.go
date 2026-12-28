package main

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/yzzyx/xt/internal/parser"
)

// moduleRoot returns the module root (the directory holding go.mod), found by
// walking up from the test's working directory. Generated code imports the xt
// module, so a temp tree must live inside the module to build offline.
func moduleRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found above working directory")
		}
		dir = parent
	}
}

// Running xtc on a tree (a base, a child that extends it, a plain template, and
// a file whose name is not a Go identifier) writes a ".go" beside each valid
// template, skips the bad-named one with a warning, and the result builds
// against hand-written structs.
func TestRunGeneratesAndBuilds(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping go-build integration test in -short mode")
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go toolchain not available")
	}

	dir, err := os.MkdirTemp(moduleRoot(t), "xtc_gen_")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	files := map[string]string{
		"base.html":     `<title>{% block title %}Base{% endblock %}</title><body>{% block body %}{% endblock %}</body>`,
		"child.html":    `{% extends "base.html" %}{% block title %}Hi {{ .name }}{% endblock %}`,
		"hello.html":    `Hello {{ .who }}`,
		"sub/test.html": "This is in a subfolder",
		"123.html":      `nope`, // "123HTML" is not a valid Go identifier
	}
	err = os.Mkdir(filepath.Join(dir, "sub"), 0o755)
	if err != nil {
		t.Fatal(err)
	}

	for name, src := range files {
		err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644)
		if err != nil {
			t.Fatal(err)
		}
	}

	var warn bytes.Buffer
	if err := run(dir, options{pkg: "xtcgen"}, &warn); err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.Contains(warn.String(), "123.html") {
		t.Errorf("expected a skip warning for 123.html, got %q", warn.String())
	}

	for _, f := range []string{"base.html.go", "child.html.go", "hello.html.go", "sub__test.html.go"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Errorf("expected generated %s: %v", f, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "123.html.go")); err == nil {
		t.Error("123.html should have been skipped, but 123.html.go exists")
	}

	// The hand-written structs the generated methods hang off; ChildHTML embeds
	// BaseHTML so the child's Stream can delegate to the base.
	structs := `package xtcgen

type BaseHTML struct{}

type ChildHTML struct {
	BaseHTML
	name string
}

type HelloHTML struct{ who string }

type Sub_TestHTML struct {}
`
	if err := os.WriteFile(filepath.Join(dir, "structs.go"), []byte(structs), 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("go", "build", ".")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build failed: %v\n%s", err, out)
	}
}

// The errors xtc surfaces carry the template's path:line:col: a bad template, a
// reference to a missing base, and a reference to a base that itself has a parse
// error (which points at the base, not the child).
func TestRunLocatedErrors(t *testing.T) {
	// requireSyntaxError runs xtc over a one- or two-file tree and returns the
	// *parser.SyntaxError it fails with.
	requireSyntaxError := func(t *testing.T, files map[string]string) *parser.SyntaxError {
		t.Helper()
		dir := t.TempDir()
		for name, src := range files {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		err := run(dir, options{pkg: "p"}, io.Discard)
		if err == nil {
			t.Fatal("expected an error, got nil")
		}
		se, ok := err.(*parser.SyntaxError)
		if !ok {
			t.Fatalf("error %v (%T) is not *parser.SyntaxError", err, err)
		}
		if se.Line < 1 || se.Col < 1 {
			t.Errorf("error has no source position: %q", se.Error())
		}
		return se
	}

	t.Run("bad template", func(t *testing.T) {
		se := requireSyntaxError(t, map[string]string{
			"bad.html": "{% if %}oops{% endif %}", // missing condition
		})
		if se.Name != "bad.html" {
			t.Errorf("error cites %q, want bad.html: %s", se.Name, se.Error())
		}
	})

	t.Run("missing base located at child", func(t *testing.T) {
		se := requireSyntaxError(t, map[string]string{
			"child.html": `{% extends "nope.html" %}{% block x %}y{% endblock %}`,
		})
		if se.Name != "child.html" {
			t.Errorf("error cites %q, want child.html: %s", se.Name, se.Error())
		}
	})

	t.Run("base parse error located at base", func(t *testing.T) {
		se := requireSyntaxError(t, map[string]string{
			"child.html": `{% extends "base.html" %}{% block x %}y{% endblock %}`,
			"base.html":  "{% if %}{% endif %}", // bad base
		})
		if se.Name != "base.html" {
			t.Errorf("error cites %q, want base.html (passthrough): %s", se.Name, se.Error())
		}
	})
}

func TestLoadBlockTags(t *testing.T) {
	dir := t.TempDir()
	const file = "# a comment\nwrap\n\n  spin  \n"
	if err := os.WriteFile(filepath.Join(dir, "xt.blocktags"), []byte(file), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := loadBlockTags(dir, []string{"flagtag"})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"flagtag", "wrap", "spin"}; !reflect.DeepEqual(got, want) {
		t.Errorf("tags = %v, want %v", got, want)
	}

	// A missing file is not an error; the flag tags come through unchanged.
	got, err = loadBlockTags(t.TempDir(), []string{"only"})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"only"}; !reflect.DeepEqual(got, want) {
		t.Errorf("tags = %v, want %v", got, want)
	}
}
