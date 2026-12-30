package parser

import (
	"strconv"

	"github.com/yzzyx/xt/internal/ast"
	"github.com/yzzyx/xt/internal/lexer"
)

// Expression grammar, lowest precedence first:
//
//	or    -> and  ("or" and)*
//	and   -> not  ("and" not)*
//	not   -> "not" not | compare
//	compare -> add ( (== != <> < <= > >= | "in" | "not" "in") add )*   (left-assoc)
//	add   -> mul  ( (+ -) mul )*
//	mul   -> unary ( (* / %) unary )*
//	unary -> (+ -) unary | pow        ("+" is dropped; "-" => Unary(neg))
//	pow   -> factor ( "^" unary )?    (right-assoc)
//	factor-> operand postfix*         (.name, [expr], (args), |filter[:arg])
//	operand -> "(" expr ")" | array | range(args) | literal | ident

// parseExpression parses one full expression.
func (p *parser) parseExpression() (ast.Expr, error) {
	p.depth++
	if p.depth > maxDepth {
		return nil, p.errorf(p.peek(), "expression nested too deeply")
	}
	defer func() { p.depth-- }()
	return p.parseOr()
}

func (p *parser) parseOr() (ast.Expr, error) {
	left, err := p.parseAnd()
	if err != nil {
		return nil, err
	}
	for p.at(lexer.ItemOr) {
		op := p.next()
		right, err := p.parseAnd()
		if err != nil {
			return nil, err
		}
		left = &ast.Logical{Pos: pos(op), Op: ast.OpOr, L: left, R: right}
	}
	return left, nil
}

func (p *parser) parseAnd() (ast.Expr, error) {
	left, err := p.parseNot()
	if err != nil {
		return nil, err
	}
	for p.at(lexer.ItemAnd) {
		op := p.next()
		right, err := p.parseNot()
		if err != nil {
			return nil, err
		}
		left = &ast.Logical{Pos: pos(op), Op: ast.OpAnd, L: left, R: right}
	}
	return left, nil
}

func (p *parser) parseNot() (ast.Expr, error) {
	if p.at(lexer.ItemNot) {
		op := p.next()
		x, err := p.parseNot()
		if err != nil {
			return nil, err
		}
		return &ast.Unary{Pos: pos(op), Op: ast.OpNot, X: x}, nil
	}
	return p.parseCompare()
}

func (p *parser) parseCompare() (ast.Expr, error) {
	left, err := p.parseAdd()
	if err != nil {
		return nil, err
	}
	for {
		it := p.peek()
		switch {
		case it.Type == lexer.ItemNot && p.peekN(1).Type == lexer.ItemIn:
			p.next()
			p.next()
			right, err := p.parseAdd()
			if err != nil {
				return nil, err
			}
			left = &ast.Unary{Pos: pos(it), Op: ast.OpNot,
				X: &ast.In{Pos: pos(it), X: left, Seq: right}}
		case it.Type == lexer.ItemIn:
			p.next()
			right, err := p.parseAdd()
			if err != nil {
				return nil, err
			}
			left = &ast.In{Pos: pos(it), X: left, Seq: right}
		default:
			op, ok := compareOp(it.Type)
			if !ok {
				return left, nil
			}
			p.next()
			right, err := p.parseAdd()
			if err != nil {
				return nil, err
			}
			left = &ast.Binary{Pos: pos(it), Op: op, L: left, R: right}
		}
	}
}

func (p *parser) parseAdd() (ast.Expr, error) {
	left, err := p.parseMul()
	if err != nil {
		return nil, err
	}
	for {
		var op ast.BinaryOp
		switch p.peek().Type {
		case lexer.ItemPlus:
			op = ast.OpAdd
		case lexer.ItemMinus:
			op = ast.OpSub
		default:
			return left, nil
		}
		it := p.next()
		right, err := p.parseMul()
		if err != nil {
			return nil, err
		}
		left = &ast.Binary{Pos: pos(it), Op: op, L: left, R: right}
	}
}

func (p *parser) parseMul() (ast.Expr, error) {
	left, err := p.parseUnary()
	if err != nil {
		return nil, err
	}
	for {
		var op ast.BinaryOp
		switch p.peek().Type {
		case lexer.ItemStar:
			op = ast.OpMul
		case lexer.ItemSlash:
			op = ast.OpDiv
		case lexer.ItemPercent:
			op = ast.OpMod
		default:
			return left, nil
		}
		it := p.next()
		right, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		left = &ast.Binary{Pos: pos(it), Op: op, L: left, R: right}
	}
}

func (p *parser) parseUnary() (ast.Expr, error) {
	switch p.peek().Type {
	case lexer.ItemPlus:
		p.next() // unary "+" is a no-op
		return p.parseUnary()
	case lexer.ItemMinus:
		op := p.next()
		x, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		return &ast.Unary{Pos: pos(op), Op: ast.OpNeg, X: x}, nil
	}
	return p.parsePow()
}

func (p *parser) parsePow() (ast.Expr, error) {
	base, err := p.parseFactor()
	if err != nil {
		return nil, err
	}
	if p.at(lexer.ItemCaret) {
		op := p.next()
		exp, err := p.parseUnary() // right-associative
		if err != nil {
			return nil, err
		}
		return &ast.Binary{Pos: pos(op), Op: ast.OpPow, L: base, R: exp}, nil
	}
	return base, nil
}

func (p *parser) parseFactor() (ast.Expr, error) {
	base, err := p.parseOperand()
	if err != nil {
		return nil, err
	}
	return p.parsePostfix(base, true)
}

// parsePostfix applies member, index, call, and (when allowFilter) filter
// operators to base, left to right. Filters are disallowed inside a filter
// argument so "x|a:y|b" parses the second filter against x, not the argument.
func (p *parser) parsePostfix(base ast.Expr, allowFilter bool) (ast.Expr, error) {
	for {
		switch p.peek().Type {
		case lexer.ItemDot:
			dot := p.next()
			name, err := p.expect(lexer.ItemIdent, "a field or method name after '.'")
			if err != nil {
				return nil, err
			}
			base = &ast.Member{Pos: pos(dot), X: base, Name: name.Val}
		case lexer.ItemLbracket:
			lb := p.next()
			idx, err := p.parseExpression()
			if err != nil {
				return nil, err
			}
			if _, err := p.expect(lexer.ItemRbracket, "']' to close index"); err != nil {
				return nil, err
			}
			base = &ast.Index{Pos: pos(lb), X: base, Index: idx}
		case lexer.ItemLparen:
			lp := p.next()
			args, err := p.parseArgs(lexer.ItemRparen, "')'")
			if err != nil {
				return nil, err
			}
			base = &ast.Call{Pos: pos(lp), Fn: base, Args: args}
		case lexer.ItemPipe:
			if !allowFilter {
				return base, nil
			}
			bar := p.next()
			name, err := p.expect(lexer.ItemIdent, "a filter name after '|'")
			if err != nil {
				return nil, err
			}
			var fargs []ast.Expr
			if p.at(lexer.ItemColon) {
				p.next()
				arg, err := p.parseFilterArg()
				if err != nil {
					return nil, err
				}
				fargs = []ast.Expr{arg}
			}
			base = &ast.Filter{Pos: pos(bar), X: base, Name: name.Val, Args: fargs}
		default:
			return base, nil
		}
	}
}

// parseFilterArg parses a filter's single argument: a primary with member,
// index, and call postfix, but no further filters or operators.
func (p *parser) parseFilterArg() (ast.Expr, error) {
	base, err := p.parseOperand()
	if err != nil {
		return nil, err
	}
	return p.parsePostfix(base, false)
}

func (p *parser) parseOperand() (ast.Expr, error) {
	dotPrefix := false

	it := p.peek()
	switch it.Type {
	case lexer.ItemLparen:
		p.next()
		e, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(lexer.ItemRparen, "')' to close '('"); err != nil {
			return nil, err
		}
		return &ast.Group{Pos: pos(it), X: e}, nil
	case lexer.ItemLbracket:
		lb := p.next()
		elems, err := p.parseArgs(lexer.ItemRbracket, "']'")
		if err != nil {
			return nil, err
		}
		return &ast.ArrayLit{Pos: pos(lb), Elems: elems}, nil
	case lexer.ItemString:
		p.next()
		return &ast.StringLit{Pos: pos(it), Value: it.Val}, nil
	case lexer.ItemInt:
		p.next()
		v, err := strconv.ParseInt(it.Val, 10, 64)
		if err != nil {
			return nil, p.errorf(it, "invalid integer %q", it.Val)
		}
		return &ast.IntLit{Pos: pos(it), Value: v}, nil
	case lexer.ItemFloat:
		p.next()
		v, err := strconv.ParseFloat(it.Val, 64)
		if err != nil {
			return nil, p.errorf(it, "invalid float %q", it.Val)
		}
		return &ast.FloatLit{Pos: pos(it), Value: v}, nil
	case lexer.ItemBool:
		p.next()
		return &ast.BoolLit{Pos: pos(it), Value: it.Val == "true"}, nil
	case lexer.ItemAmp:
		// '&' before an identifier (optionally '.'-prefixed) passes through
		// verbatim as Go's address-of operator: {{ &x }} becomes &x and
		// {{ &.Buf }} becomes &t.Buf. Anything else leaves '&' unconsumed and
		// falls through to the error below.
		dotted := p.peekN(1).Type == lexer.ItemDot
		identAt := 1
		if dotted {
			identAt = 2
		}
		if p.peekN(identAt).Type != lexer.ItemIdent {
			break
		}
		amp := p.next() // '&'
		if dotted {
			p.next() // '.'
		}
		id := p.next() // identifier
		prefix := "&"
		if dotted {
			prefix = "&."
		}
		if name, ok := goKeyword(id.Val); ok {
			return &ast.Keyword{Pos: pos(amp), Name: prefix + name}, nil
		}
		return &ast.Ident{Pos: pos(amp), Name: prefix + id.Val}, nil
	case lexer.ItemDot:
		next := p.peekN(1)
		if next.Type != lexer.ItemIdent {
			break
		}
		p.next()
		it = next
		dotPrefix = true
		fallthrough
	case lexer.ItemIdent:
		if !dotPrefix && it.Val == "range" && p.peekN(1).Type == lexer.ItemLparen {
			kw := p.next()
			p.next() // "("
			args, err := p.parseArgs(lexer.ItemRparen, "')'")
			if err != nil {
				return nil, err
			}
			return &ast.Range{Pos: pos(kw), Args: args}, nil
		}
		prefix := ""
		if dotPrefix {
			prefix = "."
		}

		if name, ok := goKeyword(it.Val); ok {
			p.next()
			return &ast.Keyword{Pos: pos(it), Name: prefix + name}, nil
		}
		p.next()
		return &ast.Ident{Pos: pos(it), Name: prefix + it.Val}, nil
	}
	return nil, p.errorf(it, "expected an expression")
}

// parseArgs parses a comma-separated, possibly empty expression list up to and
// including the closing token. closeDesc names the close token for errors.
func (p *parser) parseArgs(close lexer.ItemType, closeDesc string) ([]ast.Expr, error) {
	var args []ast.Expr
	if p.at(close) {
		p.next()
		return args, nil
	}
	for {
		e, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		args = append(args, e)
		if p.at(lexer.ItemComma) {
			p.next()
			continue
		}
		break
	}
	if _, err := p.expect(close, closeDesc+" or ',' to continue the list"); err != nil {
		return nil, err
	}
	return args, nil
}

// goKeywords maps a bare identifier that is a Go keyword, or the predeclared
// "nil", to the text it lowers to verbatim. Such a name is emitted into the
// generated code unchanged and is never collected as a template variable; no Go
// struct field can be named a keyword, so this never shadows a real field.
// "null" is accepted as an alias for "nil". ("true"/"false" and the word
// operators and/or/not/in are separate lexer tokens and never reach here.)
var goKeywords = map[string]struct{}{
	"break":       {},
	"case":        {},
	"chan":        {},
	"const":       {},
	"continue":    {},
	"default":     {},
	"defer":       {},
	"else":        {},
	"fallthrough": {},
	"for":         {},
	"func":        {},
	"go":          {},
	"goto":        {},
	"if":          {},
	"import":      {},
	"interface":   {},
	"map":         {},
	"package":     {},
	"range":       {},
	"return":      {},
	"select":      {},
	"struct":      {},
	"switch":      {},
	"type":        {},
	"var":         {},
	"nil":         {},
	"null":        {},
}

// goKeyword reports whether name is a Go keyword or predeclared "nil" (or its
// "null" alias), returning the verbatim text it lowers to.
func goKeyword(name string) (string, bool) {
	_, ok := goKeywords[name]
	if ok && name == "null" {
		return "nil", ok
	}
	return name, ok
}

func compareOp(t lexer.ItemType) (ast.BinaryOp, bool) {
	switch t {
	case lexer.ItemEq:
		return ast.OpEq, true
	case lexer.ItemNeq:
		return ast.OpNeq, true
	case lexer.ItemLt:
		return ast.OpLt, true
	case lexer.ItemLte:
		return ast.OpLte, true
	case lexer.ItemGt:
		return ast.OpGt, true
	case lexer.ItemGte:
		return ast.OpGte, true
	}
	return 0, false
}
