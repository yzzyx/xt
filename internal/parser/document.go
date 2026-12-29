package parser

import (
	"path/filepath"
	"strings"
	"unicode"

	"github.com/yzzyx/xt/internal/ast"
	"github.com/yzzyx/xt/internal/lexer"
)

// Document is a parsed template file: the Go function it compiles to and the
// parsed body nodes. A template's inputs are the free variables of its body
// and any supporting Go lives in a hand-written file beside the generated one.
type Document struct {
	Name  string
	Nodes []ast.Node
	// Extends, when non-nil, is the "{% extends %}" this template declares: it
	// makes the template a child whose content outside {% block %}s is ignored
	// and whose blocks override the base chain. The node also appears in
	// Nodes. A template may declare at most one.
	Extends *ast.Extends

	// Imports lists any imports defined in the document
	Imports []ast.Import
}

// ParseDocument parses a whole template file. name is the source name (its
// path), used both for diagnostics and to derive FuncName. It parses the body
// into Nodes. blockTags names the custom tags that have an end tag; any other
// unknown tag is treated as self-closing.
func ParseDocument(name, src string, blockTags ...string) (*Document, error) {
	items := collect(lexer.New(name, src))
	p := newParser(name, items)
	if len(blockTags) > 0 {
		p.blockTags = make(map[string]bool, len(blockTags))
		for _, t := range blockTags {
			p.blockTags[t] = true
		}
	}
	doc := &Document{Name: name}
	p.doc = doc

	nodes, err := p.parseBody(true, nil, "")
	if err != nil {
		return nil, err
	}
	doc.Nodes = nodes
	return doc, nil
}

// ifStop names the tags that close a branch of an "{% if %}", and forStop those
// that close part of a "{% for %}". The body parser stops at them and leaves the
// tag for parseIf / parseFor to dispatch on.
var (
	ifStop   = map[string]bool{"elif": true, "else": true, "endif": true}
	forStop  = map[string]bool{"empty": true, "endfor": true}
	withStop = map[string]bool{"endwith": true}
)

// parseBody parses body nodes until EOF or until a "{% %}" tag whose name is in
// stop (that closing tag is left unconsumed for the caller). root marks the
// top-level call, where EOF is the natural end; inside a block (root false, stop
// non-nil) EOF is an error naming the construct what.
func (p *parser) parseBody(root bool, stop map[string]bool, what string) ([]ast.Node, error) {
	var nodes []ast.Node
	for {
		it := p.peek()
		switch it.Type {
		case lexer.ItemError:
			return nil, p.errorf(it, "")
		case lexer.ItemEOF:
			if !root {
				return nil, p.errorf(it, "unexpected end of file in {%% %s %%}", what)
			}
			return nodes, nil
		case lexer.ItemText:
			p.next()
			nodes = append(nodes, &ast.Text{Pos: pos(it), Text: it.Val})
			continue
		case lexer.ItemComment:
			p.next() // comments produce no output
			continue
		case lexer.ItemVarStart:
			out, err := p.parseOutput()
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, out)
			continue
		}

		if it.Type != lexer.ItemTagStart || p.peekN(1).Type != lexer.ItemIdent {
			return nil, p.errorf(it, "unexpected %s", it.Type)
		}
		name := p.peekN(1).Val
		if stop[name] {
			return nodes, nil // leave the closing tag for the caller
		}
		switch name {
		case "if":
			n, err := p.parseIf()
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, n)
		case "for":
			n, err := p.parseFor()
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, n)
		case "with":
			n, err := p.parseWith()
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, n)
		case "include":
			n, err := p.parseInclude()
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, n)
		case "block":
			n, err := p.parseBlock()
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, n)
		case "extends":
			n, err := p.parseExtends()
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, n)
		case "import":
			// Note that we currently don't use the ast.Import node
			_, err := p.parseImport()
			if err != nil {
				return nil, err
			}
		case "comment":
			err := p.parseComment()
			if err != nil {
				return nil, err
			}
		case "endblock":
			// A bare "endblock" with no opener is a stray tag.
			return nil, p.errorf(p.peekN(1), "unexpected tag %q", name)
		case "elif", "else", "endif", "empty", "endfor", "endwith", "endcomment":
			return nil, p.errorf(p.peekN(1), "unexpected tag %q", name)
		default:
			n, err := p.parseTag(name)
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, n)
		}
	}
}

// parseIf parses "{% if C %}…{% elif C %}…{% else %}…{% endif %}" into an If
// node, recursing through parseBody for each branch body.
func (p *parser) parseIf() (*ast.If, error) {
	start := p.next() // ItemTagStart
	p.next()          // ItemIdent "if"
	node := &ast.If{Pos: pos(start)}

	for {
		cond, err := p.parseTagExpr()
		if err != nil {
			return nil, err
		}
		body, err := p.parseBody(false, ifStop, "if")
		if err != nil {
			return nil, err
		}
		node.Branches = append(node.Branches, ast.CondBody{Cond: cond, Body: body})

		switch p.peekN(1).Val { // the closing tag parseBody stopped at
		case "elif":
			p.next() // ItemTagStart
			p.next() // ItemIdent "elif"
			continue // loop parses its condition and body
		case "else":
			if err := p.consumeTag("else"); err != nil {
				return nil, err
			}
			elseBody, err := p.parseBody(false, ifStop, "if")
			if err != nil {
				return nil, err
			}
			node.Else = elseBody
			if p.peekN(1).Val != "endif" {
				return nil, p.errorf(p.peekN(1), "expected {%% endif %%} after {%% else %%}")
			}
			if err := p.consumeTag("endif"); err != nil {
				return nil, err
			}
			return node, nil
		case "endif":
			if err := p.consumeTag("endif"); err != nil {
				return nil, err
			}
			return node, nil
		}
	}
}

// parseFor parses "{% for x in S %}…{% empty %}…{% endfor %}" (one loop
// variable, or two for "k, v") into a For node, recursing through parseBody for
// the loop body and the optional empty body.
func (p *parser) parseFor() (*ast.For, error) {
	start := p.next() // ItemTagStart
	p.next()          // ItemIdent "for"
	node := &ast.For{Pos: pos(start)}

	v1, err := p.expect(lexer.ItemIdent, "a loop variable")
	if err != nil {
		return nil, err
	}
	node.Vars = append(node.Vars, v1.Val)
	if p.at(lexer.ItemComma) {
		p.next()
		v2, err := p.expect(lexer.ItemIdent, "a loop variable")
		if err != nil {
			return nil, err
		}
		node.Vars = append(node.Vars, v2.Val)
	}
	if _, err := p.expect(lexer.ItemIn, `"in"`); err != nil {
		return nil, err
	}
	seq, err := p.parseTagExpr()
	if err != nil {
		return nil, err
	}
	node.Seq = seq

	body, err := p.parseBody(false, forStop, "for")
	if err != nil {
		return nil, err
	}
	node.Body = body

	if p.peekN(1).Val == "empty" {
		if err := p.consumeTag("empty"); err != nil {
			return nil, err
		}
		emptyBody, err := p.parseBody(false, forStop, "for")
		if err != nil {
			return nil, err
		}
		node.Else = emptyBody
		if p.peekN(1).Val != "endfor" {
			return nil, p.errorf(p.peekN(1), "expected {%% endfor %%} after {%% empty %%}")
		}
	}
	if err := p.consumeTag("endfor"); err != nil {
		return nil, err
	}
	return node, nil
}

// parseWith parses "{% with A=… B=… %}…{% endwith %}" into a With node. One or
// more "name = expr" bindings fill the tag, separated by whitespace; the body
// sees them as Go locals.
func (p *parser) parseWith() (*ast.With, error) {
	start := p.next() // ItemTagStart
	p.next()          // ItemIdent "with"
	node := &ast.With{Pos: pos(start)}

	for !p.at(lexer.ItemTagEnd) {
		name, err := p.expect(lexer.ItemIdent, "a variable name")
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(lexer.ItemAssign, `"="`); err != nil {
			return nil, err
		}
		val, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		node.Assigns = append(node.Assigns, ast.Assign{Name: name.Val, Value: val})
	}
	if len(node.Assigns) == 0 {
		return nil, p.errorf(p.peek(), "{%% with %%} needs at least one assignment")
	}
	p.next() // consume ItemTagEnd

	body, err := p.parseBody(false, withStop, "with")
	if err != nil {
		return nil, err
	}
	node.Body = body
	if err := p.consumeTag("endwith"); err != nil {
		return nil, err
	}
	return node, nil
}

// parseBlock parses "{% block Name %}…{% endblock [Name] %}" into a Block node. The
// name must be an identifier and unique within the file.
func (p *parser) parseBlock() (*ast.Block, error) {
	start := p.next() // ItemTagStart
	p.next()          // ItemIdent "block"

	nameItem, err := p.expect(lexer.ItemIdent, "a block name")
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(lexer.ItemTagEnd, `"%}"`); err != nil {
		return nil, err
	}

	if p.blockDepth > 0 {
		return nil, p.errorf(nameItem, "nested {%% block %%} is not supported; a block must be at the top level")
	}
	if p.blockNames[nameItem.Val] {
		return nil, p.errorf(nameItem, "duplicate {%% block %s %%}", nameItem.Val)
	}
	if p.blockNames == nil {
		p.blockNames = make(map[string]bool)
	}
	p.blockNames[nameItem.Val] = true

	node := &ast.Block{Pos: pos(start), Name: nameItem.Val}
	p.blockDepth++
	body, err := p.parseBody(false, map[string]bool{"endblock": true}, "block")
	p.blockDepth--
	if err != nil {
		return nil, err
	}
	if body == nil {
		body = []ast.Node{} // non-nil marks a parsed block even when empty
	}
	node.Body = body

	err = p.consumeEndBlock(nameItem.Val)
	if err != nil {
		return nil, err
	}
	return node, nil
}

// parseComment parses "{% comment %}…{% endcomment %}". Everything between the
// tags is ignored: the body is skipped token by token without being parsed, so
// it may hold malformed or unbalanced template code — handy for commenting out
// a work in progress. Comments do not nest; the first "{% endcomment %}" closes
// the block.
func (p *parser) parseComment() error {
	p.next() // ItemTagStart
	p.next() // ItemIdent "comment"
	if _, err := p.expect(lexer.ItemTagEnd, `"%}"`); err != nil {
		return err
	}

	for {
		it := p.peek()
		switch it.Type {
		case lexer.ItemError:
			return p.errorf(it, "")
		case lexer.ItemEOF:
			return p.errorf(it, "unexpected end of file in {%% comment %%}")
		case lexer.ItemTagStart:
			if p.peekN(1).Type == lexer.ItemIdent && p.peekN(1).Val == "endcomment" {
				p.next() // ItemTagStart
				p.next() // ItemIdent "endcomment"
				_, err := p.expect(lexer.ItemTagEnd, `"%}"`)
				return err
			}
		}
		p.next() // ignore everything else
	}
}

// parseInclude parses "{% include \"path\" %}" or
// "{% include \"path\" with k=expr … %}". The source is a string literal (it
// must resolve to a generated type name at codegen time). The with-clause holds
// one or more whitespace-separated "name = expr" bindings (like {% with %}),
// each setting a field on the included template's struct
func (p *parser) parseInclude() (*ast.Include, error) {
	start := p.next() // ItemTagStart
	p.next()          // ItemIdent "include"

	src, err := p.expect(lexer.ItemString, "a template path string")
	if err != nil {
		return nil, err
	}
	node := &ast.Include{
		Pos:    pos(start),
		Source: &ast.StringLit{Pos: pos(src), Value: src.Val},
	}

	if p.at(lexer.ItemIdent) && p.peek().Val == "with" {
		p.next() // consume "with"
		for !p.at(lexer.ItemTagEnd) {
			name, err := p.expect(lexer.ItemIdent, "a field name")
			if err != nil {
				return nil, err
			}
			if _, err := p.expect(lexer.ItemAssign, `"="`); err != nil {
				return nil, err
			}
			val, err := p.parseExpression()
			if err != nil {
				return nil, err
			}
			node.Args = append(node.Args, ast.IncludeArg{Name: name.Val, Value: val})
		}
		if len(node.Args) == 0 {
			return nil, p.errorf(p.peek(), "{%% include %%} with-clause needs at least one binding")
		}
	}
	if _, err := p.expect(lexer.ItemTagEnd, `"%}"`); err != nil {
		return nil, err
	}
	return node, nil
}

// parseExtends parses "{% extends \"path\" %}" into an Extends node and records
// it on the document. The source is a string literal naming the base template
// (it resolves to a generated type name at codegen time). A template may declare
// at most one {% extends %}.
func (p *parser) parseExtends() (*ast.Extends, error) {
	start := p.next() // ItemTagStart
	p.next()          // ItemIdent "extends"

	if p.doc.Extends != nil {
		return nil, p.errorf(start, "duplicate {%% extends %%}; a template may extend only one base")
	}

	src, err := p.expect(lexer.ItemString, "a template path string")
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(lexer.ItemTagEnd, `"%}"`); err != nil {
		return nil, err
	}

	node := &ast.Extends{
		Pos:    pos(start),
		Source: &ast.StringLit{Pos: pos(src), Value: src.Val},
	}
	p.doc.Extends = node
	return node, nil
}

// parseImport parses "{% import ["alias"] <"pkg"> %}" into an Import node and records
// it on the document. The pkg is a string literal naming the package to import.
// An optional "alias" can be supplied for specifying an import alias.
// {% import %} tags are only allowed on the root of the document
func (p *parser) parseImport() (*ast.Import, error) {
	start := p.next() // ItemTagStart
	p.next()          // ItemIdent "import"

	node := ast.Import{
		Pos: pos(start),
	}

	var args []string
	for {
		n := p.peek()
		if n.Type == lexer.ItemTagEnd {
			break
		}

		if n.Type != lexer.ItemString {
			return nil, p.errorf(n, "expected import string literal")
		}
		p.next()
		args = append(args, n.Val)
	}

	_, err := p.expect(lexer.ItemTagEnd, `"%}"`)
	if err != nil {
		return nil, err
	}

	if len(args) > 2 {
		return nil, p.errorf(start, "expected one or two arguments, got %d", len(args))
	}

	if len(args) == 1 {
		node.Path = args[0]
	} else if len(args) == 2 {
		node.Name = args[0]
		node.Path = args[1]
	}

	p.doc.Imports = append(p.doc.Imports, node)
	return &node, nil
}

// parseTag parses a custom tag (any tag name that is not a builtin). It lowers
// to a "Tag<Name>" Go call the author defines beside the generated code. A tag
// whose name is in blockTags reads its body until "{% end<name> %}"; any other
// tag is self-closing. Arguments can be positional or named: "{% name arg1 A=... B=... %}"
func (p *parser) parseTag(name string) (*ast.Tag, error) {
	// A bare "{% end<x> %}" for a declared block tag, reached here, has no
	// matching opener (an opener would have consumed it via parseBody's stop).
	if strings.HasPrefix(name, "end") && p.blockTags[name[len("end"):]] {
		return nil, p.errorf(p.peekN(1), "unexpected tag %q", name)
	}

	start := p.next() // ItemTagStart
	p.next()          // ItemIdent name
	node := &ast.Tag{Pos: pos(start), Name: name}

	for !p.at(lexer.ItemTagEnd) {

		// Check if we have a named argument
		if p.peek().Type == lexer.ItemIdent &&
			p.peekN(1).Type == lexer.ItemAssign {

			argName, err := p.expect(lexer.ItemIdent, "a variable name")
			if err != nil {
				return nil, err
			}
			p.next() // Skip ItemAssign
			val, err := p.parseExpression()
			if err != nil {
				return nil, err
			}
			node.Args = append(node.Args, ast.Assign{Name: argName.Val, Value: val})
			continue
		}

		arg, err := p.parseExpression()
		if err != nil {
			return nil, err
		}

		node.Args = append(node.Args, ast.Assign{Name: "", Value: arg})
	}
	if _, err := p.expect(lexer.ItemTagEnd, `"%}"`); err != nil {
		return nil, err
	}

	if p.blockTags[name] {
		end := "end" + name
		body, err := p.parseBody(false, map[string]bool{end: true}, name)
		if err != nil {
			return nil, err
		}
		if body == nil {
			body = []ast.Node{} // non-nil marks a block tag even with an empty body
		}
		node.Body = body
		if err := p.consumeTag(end); err != nil {
			return nil, err
		}
	}
	return node, nil
}

// parseTagExpr parses an expression that fills the rest of a tag and consumes
// the tag's closing "%}".
func (p *parser) parseTagExpr() (ast.Expr, error) {
	e, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(lexer.ItemTagEnd, `"%}"`); err != nil {
		return nil, err
	}
	return e, nil
}

// consumeTag consumes a bare, argument-less tag "{% name %}".
func (p *parser) consumeTag(name string) error {
	if _, err := p.expect(lexer.ItemTagStart, `"{%"`); err != nil {
		return err
	}
	it := p.peek()
	if it.Type != lexer.ItemIdent || it.Val != name {
		return p.errorf(it, "expected {%% %s %%}", name)
	}
	p.next()
	_, err := p.expect(lexer.ItemTagEnd, `"%}"`)
	return err
}

// consumeEndBlock consumes an endblock-tag, with or without name argument
// "{% endblock %}" or "{% endblock name %}".
func (p *parser) consumeEndBlock(name string) error {
	if _, err := p.expect(lexer.ItemTagStart, `"{%"`); err != nil {
		return err
	}
	it := p.peek()
	if it.Type != lexer.ItemIdent || it.Val != "endblock" {
		return p.errorf(it, "expected {%% endblock %%}")
	}
	p.next()

	it = p.peek()
	if it.Type == lexer.ItemTagEnd {
		p.next()
		return nil
	}

	if it.Type != lexer.ItemIdent {
		return p.errorf(it, "unexpected %s (expected ident or %%}", it)
	}

	if it.Val != name {
		return p.errorf(it, "expected endblock with name %s (was %s)", name, it.Val)
	}
	p.next()

	_, err := p.expect(lexer.ItemTagEnd, `"%}"`)
	return err
}

// parseOutput parses an output expression "{{ expr }}" into an Output node. The
// node's position is the opening "{{", used for a //line directive in codegen.
func (p *parser) parseOutput() (*ast.Output, error) {
	start := p.next() // ItemVarStart
	e, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(lexer.ItemVarEnd, `"}}"`); err != nil {
		return nil, err
	}
	return &ast.Output{Pos: pos(start), Expr: e}, nil
}

// TypeName derives the user-defined struct type name for a template path.
// Each path component is title-cased over its alphanumeric runs,
// directory components are joined with dirSeparator (default "_"), and the file's
// extension is uppercased and appended to the file-stem component with no
// separator. For example, with dirSeparator "_":
//
//	"base.html"              -> "BaseHTML"
//	"my_template.html"       -> "MyTemplateHTML"
//	"info/view.html"         -> "Info_ViewHTML"
//	"admin/roles/list.html"  -> "Admin_Roles_ListHTML"
//	"partials/something.js"  -> "Partials_SomethingJS"
//
// The "valid" result is false when the derived name is not a valid Go identifier
// (e.g. "123.html" -> "123HTML"), so the caller can skip the file with a warning.
func TypeName(path, dirSeparator string) (name string, valid bool) {
	path = filepath.ToSlash(path)
	dir, file := filepath.Split(path)

	stem, ext := file, ""
	if i := strings.LastIndex(file, "."); i >= 0 {
		stem, ext = file[:i], file[i+1:]
	}

	var parts []string
	for comp := range strings.SplitSeq(strings.Trim(dir, "/"), "/") {
		if comp == "" {
			continue
		}
		parts = append(parts, prefixCamel("", comp))
	}
	parts = append(parts, prefixCamel("", stem)+strings.ToUpper(ext))

	name = strings.Join(parts, dirSeparator)
	return name, isGoIdent(name)
}

// isGoIdent reports whether s is a valid Go identifier: non-empty, starting with
// a letter or underscore, with the rest letters, digits or underscores.
func isGoIdent(s string) bool {
	for i, r := range s {
		switch {
		case r == '_':
		case unicode.IsLetter(r):
		case unicode.IsDigit(r):
			if i == 0 {
				return false
			}
		default:
			return false
		}
	}
	return s != ""
}

// Wrappers for generating names for tags, filters and blocks
func TagName(name string) string    { return prefixCamel("Tag", name) }
func FilterName(name string) string { return prefixCamel("Filter", name) }
func BlockName(name string) string  { return prefixCamel("Block", name) }

// prefixCamel writes prefix, then name's alphanumeric runs title-cased (any
// other rune is a word break), e.g. prefixCamel("Tag", "my_tag") -> "TagMyTag".
func prefixCamel(prefix, name string) string {
	var b strings.Builder
	b.WriteString(prefix)
	upper := true
	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if upper {
				b.WriteRune(unicode.ToUpper(r))
				upper = false
			} else {
				b.WriteRune(r)
			}
			continue
		}
		upper = true // any other rune is a word break
	}
	return b.String()
}
