// Package parser builds an AST from the lexer's token stream.
package parser

import (
	"fmt"

	"github.com/yzzyx/xt/internal/ast"
	"github.com/yzzyx/xt/internal/lexer"
)

// maxDepth bounds expression-nesting recursion so pathological input (deeply
// nested parentheses, say) cannot overflow the parser stack
const maxDepth = 50

// SyntaxError is a parse error carrying a source position.
type SyntaxError struct {
	Name string
	Line int
	Col  int
	Msg  string
}

func (e *SyntaxError) Error() string {
	return fmt.Sprintf("%s:%d:%d: %s", e.Name, e.Line, e.Col, e.Msg)
}

// parser consumes a finite slice of items. The slice always ends with an
// ItemEOF (or an ItemError), so peeking past the end is safe.
type parser struct {
	name  string
	items []lexer.Item
	pos   int
	depth int

	// Set only during ParseDocument, so the body parser can record the
	// "{% extends %}" it finds at the top level.
	doc *Document

	// blockTags names the custom tags that have an end tag, so the body parser
	// reads their body until "{% end<name> %}". Any other unknown tag is
	// self-closing.
	blockTags map[string]bool

	// blockNames records the "{% block %}" names seen, so a duplicate is an
	// error; blockDepth > 0 means parsing is inside a block body, so a nested
	// block is rejected
	blockNames map[string]bool
	blockDepth int
}

// collect drains a lexer into a slice, which always ends with ItemEOF or
// ItemError.
func collect(l *lexer.Lexer) []lexer.Item {
	var out []lexer.Item
	for {
		it := l.Next()
		out = append(out, it)
		if it.Type == lexer.ItemEOF || it.Type == lexer.ItemError {
			return out
		}
	}
}

func newParser(name string, items []lexer.Item) *parser {
	return &parser{name: name, items: items}
}

// ParseExpression parses src as a single complete expression and returns its
// AST. src is the expression text without surrounding delimiters (e.g.
// "user.name|upper"). It errors if src is not one well-formed expression.
func ParseExpression(name, src string) (ast.Expr, error) {
	// The lexer only tokenizes expression syntax inside delimiters, so wrap
	// src in an output delimiter to drive it.
	items := collect(lexer.New(name, "{{ "+src+" }}"))
	p := newParser(name, items)
	p.next() // consume the ItemVarStart the wrapper produced
	e, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	if !p.at(lexer.ItemVarEnd) {
		return nil, p.errorf(p.peek(), "unexpected %s after expression", p.peek().Type)
	}
	return e, nil
}

// peek returns the current item without consuming it.
func (p *parser) peek() lexer.Item { return p.items[p.pos] }

// peekN returns the item n ahead, clamped to the terminating item.
func (p *parser) peekN(n int) lexer.Item {
	i := p.pos + n
	if i >= len(p.items) {
		return p.items[len(p.items)-1]
	}
	return p.items[i]
}

// next consumes and returns the current item, never advancing past the
// terminating item.
func (p *parser) next() lexer.Item {
	it := p.items[p.pos]
	if p.pos < len(p.items)-1 {
		p.pos++
	}
	return it
}

// at reports whether the current item is of type t.
func (p *parser) at(t lexer.ItemType) bool { return p.peek().Type == t }

// errorf builds a SyntaxError at it's position. If it is an ItemError, its
// message is used verbatim so lexer errors surface unchanged.
func (p *parser) errorf(it lexer.Item, format string, args ...any) error {
	msg := fmt.Sprintf(format, args...)
	if it.Type == lexer.ItemError {
		msg = it.Val
	}
	return &SyntaxError{Name: p.name, Line: it.Line, Col: it.Col, Msg: msg}
}

// expect consumes an item of type t, or errors describing what was wanted.
func (p *parser) expect(t lexer.ItemType, what string) (lexer.Item, error) {
	it := p.peek()
	if it.Type != t {
		return it, p.errorf(it, "expected %s", what)
	}
	return p.next(), nil
}

func pos(it lexer.Item) ast.Pos { return ast.Pos{Line: it.Line, Col: it.Col} }
