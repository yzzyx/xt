// Command xtc compiles xt templates into Go source.
//
// Usage:
//
//	xtc [flags] <dir>
//
// xtc walks <dir> recursively and compiles each template file (.html, .css,
// .js, .mjs) into a sibling "<source>.go" in package -package. Each template
// becomes methods on the user-defined struct named for its path (see
// parser.TypeName); the user writes those structs, and any supporting Go, in a
// hand-written file in the same package. A file whose path yields no valid Go
// type name is skipped with a warning.
//
// Templates reference one another by path relative to <dir>: {% extends %} and
// {% include %} resolve there, so a child and its base can live in the tree and
// recompile independently.
//
// With -types, xtc also writes "types.go": one struct per template, each
// template variable a placeholder field of type "any" for the user to retype.
// It will not clobber an existing types.go unless -f is given. With -update
// (which implies -types), xtc instead merges into an existing types.go: fields
// the user retyped or added by hand are kept verbatim, variables a template now
// references but the struct lacks are appended as "any", a new template's whole
// struct is appended, and any field no longer referenced by a template is left
// in place but reported as a warning.
package main

import (
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/yzzyx/xt/internal/codegen"
	"github.com/yzzyx/xt/internal/parser"
)

// options holds the resolved command-line configuration.
type options struct {
	pkg           string
	blockTags     []string
	out           string
	verbose       bool
	generateTypes bool
	force         bool
	update        bool
}

func main() {
	opt := options{pkg: "templates"}
	var blockTags stringList

	fset := flag.NewFlagSet("xtc", flag.ExitOnError)
	fset.StringVar(&opt.pkg, "package", opt.pkg, "go package name for generated files")
	fset.StringVar(&opt.out, "o", "", "output directory (default is the same as <dir>)")
	fset.BoolVar(&opt.verbose, "v", false, "verbose output")
	fset.BoolVar(&opt.generateTypes, "types", false, "write type definition to 'types.go'")
	fset.BoolVar(&opt.force, "f", false, "force writing of types file (overwrite existing)")
	fset.BoolVar(&opt.update, "update", false, "merge new template variables into an existing types.go, keeping user edits (requires -types)")
	fset.Var(&blockTags, "block-tag", "name of a custom block tag with an end tag (repeatable)")
	fset.Usage = func() {
		fmt.Fprintf(os.Stderr, "usage: xtc [flags] <dir>\n\n")
		fmt.Fprintf(os.Stderr, "xtc compiles all templates available under <dir> into Go source.\n\n")
		fmt.Fprintf(os.Stderr, "flags:\n")
		fset.PrintDefaults()
	}
	if err := fset.Parse(os.Args[1:]); err != nil {
		os.Exit(2)
	}
	if fset.NArg() != 1 {
		fset.Usage()
		os.Exit(2)
	}
	if opt.update && !opt.generateTypes {
		fmt.Fprintln(os.Stderr, "xtc: -update requires -types")
		os.Exit(2)
	}
	opt.blockTags = blockTags

	if err := run(fset.Arg(0), opt, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "xtc:", err)
		os.Exit(1)
	}
}

// templateExts is the set of extensions xtc treats as templates.
var templateExts = map[string]bool{
	".html": true,
	".svg":  true,
	".css":  true,
	".js":   true,
	".mjs":  true,
}

// run walks dir and compiles every template under it, writing each result
// beside its source. Warnings (e.g. skipped files) go to warn.
func run(dir string, opt options, warn io.Writer) error {
	tags, err := loadBlockTags(dir, opt.blockTags)
	if err != nil {
		return err
	}
	ld := &loader{root: dir, blockTags: tags, cache: map[string]*parser.Document{}}

	outDir := ld.root
	if opt.out != "" {
		outDir = opt.out
	}

	var infos []codegen.TypeInfo

	replacer := strings.NewReplacer(string([]rune{filepath.Separator}), "__")
	err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !templateExts[strings.ToLower(filepath.Ext(path))] {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)

		if name, ok := parser.TypeName(rel, "_"); !ok {
			fmt.Fprintf(warn, "xtc: skipping %s: %q is not a valid Go type name\n", rel, name)
			return nil
		}

		if opt.verbose {
			fmt.Printf("Processing %s\n", rel)
		}

		doc, err := ld.load(rel)
		if err != nil {
			return err
		}
		gen, info, err := codegen.GenerateWith(doc, opt.pkg, ld.resolve)
		if err != nil {
			return err
		}

		if opt.generateTypes {
			infos = append(infos, info)
		}

		fname := strings.ToLower(replacer.Replace(rel))
		return os.WriteFile(filepath.Join(outDir, fname+".go"), gen, 0o644)
	})

	if err != nil {
		return err
	}

	if opt.generateTypes {
		path := filepath.Join(outDir, "types.go")

		// -update merges into an existing file, preserving user edits; it
		// implies writing even though the file is already there. Without an
		// existing file there is nothing to merge, so it falls back to a
		// normal write.
		st, statErr := os.Stat(path)
		if statErr != nil && !os.IsNotExist(statErr) {
			return fmt.Errorf("could not stat file %s: %v", path, statErr)
		}
		if opt.update && statErr == nil && !st.IsDir() {
			merged, err := updateTypesFile(path, infos, warn)
			if err != nil {
				return err
			}
			return os.WriteFile(path, merged, 0o644)
		}

		fresh, err := renderTypesFile(opt.pkg, infos)
		if err != nil {
			return err
		}
		fd, err := openFile(path, opt.force)
		if err != nil {
			return err
		}
		if fd != nil {
			fd.Write(fresh)
			fd.Close()
		}
	}

	return nil
}

func openFile(fname string, force bool) (*os.File, error) {
	var exists bool
	st, err := os.Stat(fname)
	if err != nil {
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("could not stat file %s: %v", fname, err)
		}
	} else {
		exists = true
		if st.IsDir() {
			return nil, fmt.Errorf("cannot write to %s - it's a directory", fname)
		}
	}
	if exists && !force {
		return nil, nil
	}

	f, err := os.OpenFile(fname, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, err
	}

	return f, nil
}

// loader reads and parses templates under root, caching by their root-relative
// (slash) path so a shared base is read once. Its resolve method is the
// codegen.Resolver for {% extends %}/{% include %} references.
type loader struct {
	root      string
	blockTags []string
	cache     map[string]*parser.Document
}

func (l *loader) load(rel string) (*parser.Document, error) {
	rel = filepath.ToSlash(rel)
	if doc, ok := l.cache[rel]; ok {
		return doc, nil
	}
	src, err := os.ReadFile(filepath.Join(l.root, filepath.FromSlash(rel)))
	if err != nil {
		return nil, err
	}
	doc, err := parser.ParseDocument(rel, string(src), l.blockTags...)
	if err != nil {
		return nil, err
	}
	l.cache[rel] = doc
	return doc, nil
}

func (l *loader) resolve(path string) (*parser.Document, error) { return l.load(path) }

// loadBlockTags merges the -block-tag flags with the names in an optional
// "xt.blocktags" file at the root (one tag name per line; blank lines and lines
// starting with "#" are ignored). A missing file is not an error.
func loadBlockTags(dir string, flags []string) ([]string, error) {
	tags := append([]string(nil), flags...)
	data, err := os.ReadFile(filepath.Join(dir, "xt.blocktags"))
	if err != nil {
		if os.IsNotExist(err) {
			return tags, nil
		}
		return nil, err
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		tags = append(tags, line)
	}
	return tags, nil
}

// stringList is a repeatable string flag.
type stringList []string

func (s *stringList) String() string     { return strings.Join(*s, ",") }
func (s *stringList) Set(v string) error { *s = append(*s, v); return nil }
