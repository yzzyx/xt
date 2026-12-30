package codegen

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/yzzyx/xt/internal/ast"
	"github.com/yzzyx/xt/internal/parser"
)

// builtinFilters names the filters the xt runtime provides. They lower to
// qualified xt.Filter<Name> calls; every other filter name is a custom filter
// the author defines unqualified in the generated code's own package. A custom
// filter cannot reuse a builtin name. (key/add were dropped: native "m[k]"
// indexing and the "+" operator already cover them, with full type-checking.)
var builtinFilters = map[string]bool{
	"safe":   true,
	"length": true,
	"join":   true,
}

// LowerExpr renders an expression as Go code.
//
// Member access lowers verbatim — "user.name" becomes "user.name" — so authors
// write the exact Go name, including case. Map and slice access use "[...]".
//
// Forms with no direct Go equivalent lower to stub calls into the xt runtime —
// "^" power, "in"/"not in", range() — plus array literals as []any{...}. These
// stubs are finalized in later phases. Filters lower to "Filter<Name>" calls
// the author defines beside the generated code, not a runtime stub.
func LowerExpr(e ast.Expr) (string, error) {
	switch e := e.(type) {
	case *ast.IntLit:
		return strconv.FormatInt(e.Value, 10), nil
	case *ast.FloatLit:
		return floatLit(e.Value), nil
	case *ast.StringLit:
		return strconv.Quote(e.Value), nil
	case *ast.BoolLit:
		return strconv.FormatBool(e.Value), nil
	case *ast.Ident:
		return lowerName(e.Name), nil
	case *ast.Keyword:
		return lowerName(e.Name), nil

	case *ast.Member:
		x, err := LowerExpr(e.X)
		if err != nil {
			return "", err
		}
		return x + "." + e.Name, nil

	case *ast.Index:
		x, err := LowerExpr(e.X)
		if err != nil {
			return "", err
		}
		i, err := LowerExpr(e.Index)
		if err != nil {
			return "", err
		}
		return x + "[" + i + "]", nil

	case *ast.Call:
		fn, err := LowerExpr(e.Fn)
		if err != nil {
			return "", err
		}
		args, err := lowerList(e.Args)
		if err != nil {
			return "", err
		}
		return fn + "(" + args + ")", nil

	case *ast.Unary:
		x, err := operand(e.X)
		if err != nil {
			return "", err
		}
		switch e.Op {
		case ast.OpNot:
			return "!" + x, nil
		case ast.OpNeg:
			return "-" + x, nil
		}
		return "", fmt.Errorf("codegen: unknown unary op %v", e.Op)

	case *ast.Binary:
		if e.Op == ast.OpPow {
			l, err := LowerExpr(e.L)
			if err != nil {
				return "", err
			}
			r, err := LowerExpr(e.R)
			if err != nil {
				return "", err
			}
			return "xt.Pow(" + l + ", " + r + ")", nil
		}
		l, err := operand(e.L)
		if err != nil {
			return "", err
		}
		r, err := operand(e.R)
		if err != nil {
			return "", err
		}
		return l + " " + goBinOp(e.Op) + " " + r, nil

	case *ast.Logical:
		l, err := operand(e.L)
		if err != nil {
			return "", err
		}
		r, err := operand(e.R)
		if err != nil {
			return "", err
		}
		op := "&&"
		if e.Op == ast.OpOr {
			op = "||"
		}
		return l + " " + op + " " + r, nil

	case *ast.In:
		x, err := LowerExpr(e.X)
		if err != nil {
			return "", err
		}
		s, err := LowerExpr(e.Seq)
		if err != nil {
			return "", err
		}
		return "xt.In(" + x + ", " + s + ")", nil

	case *ast.ArrayLit:
		els, err := lowerList(e.Elems)
		if err != nil {
			return "", err
		}
		return "[]any{" + els + "}", nil

	case *ast.Range:
		args, err := lowerList(e.Args)
		if err != nil {
			return "", err
		}
		return "xt.Range(" + args + ")", nil

	case *ast.Group:
		x, err := LowerExpr(e.X)
		if err != nil {
			return "", err
		}
		return "(" + x + ")", nil

	case *ast.Filter:
		// A filter lowers to a Go call: the filtered value first, filter args
		// after. Chains nest through this recursion, e.g. x|a|b:1 ->
		// FilterB(FilterA(x), 1). A builtin filter is provided by the xt runtime
		// and is called qualified (xt.Filter<Name>); a custom filter is defined
		// by the author in the generated code's own package and is unqualified
		x, err := LowerExpr(e.X)
		if err != nil {
			return "", err
		}
		parts := []string{"ctx", x}
		for _, a := range e.Args {
			s, err := LowerExpr(a)
			if err != nil {
				return "", err
			}
			parts = append(parts, s)
		}
		fn := parser.FilterName(e.Name)
		if builtinFilters[e.Name] {
			fn = "xt." + fn
		}
		return fn + "(" + strings.Join(parts, ", ") + ")", nil
	}

	return "", fmt.Errorf("codegen: cannot lower %T", e)
}

// lowerName renders an identifier or keyword name, resolving its optional
// prefixes: a leading "." binds the name to the receiver (".Buf" -> "t.Buf"),
// and a leading "&" passes through as Go's address-of operator ("&x" -> "&x",
// "&.Buf" -> "&t.Buf").
func lowerName(name string) string {
	amp := ""
	if strings.HasPrefix(name, "&") {
		amp = "&"
		name = name[len("&"):]
	}
	if strings.HasPrefix(name, ".") {
		return amp + receiverName + name
	}
	return amp + name
}

// operand lowers e, wrapping it in parentheses when it lowers to a Go infix or
// prefix operator expression, so the emitted Go keeps the AST's grouping.
func operand(e ast.Expr) (string, error) {
	s, err := LowerExpr(e)
	if err != nil {
		return "", err
	}
	if isInfix(e) {
		return "(" + s + ")", nil
	}
	return s, nil
}

// isInfix reports whether e lowers to an un-parenthesized operator expression
// (so it needs wrapping when used as a sub-expression). Pow/In/Range and
// filters lower to calls, which are atomic.
func isInfix(e ast.Expr) bool {
	switch e := e.(type) {
	case *ast.Logical, *ast.Unary:
		return true
	case *ast.Binary:
		return e.Op != ast.OpPow
	}
	return false
}

func lowerList(es []ast.Expr) (string, error) {
	parts := make([]string, len(es))
	for i, e := range es {
		s, err := LowerExpr(e)
		if err != nil {
			return "", err
		}
		parts[i] = s
	}
	return strings.Join(parts, ", "), nil
}

// floatLit formats v as a Go float literal, keeping it recognizably floating
// point (e.g. "3" becomes "3.0") so it is not inferred as an int constant.
func floatLit(v float64) string {
	s := strconv.FormatFloat(v, 'g', -1, 64)
	if !strings.ContainsAny(s, ".eE") {
		s += ".0"
	}
	return s
}

func goBinOp(op ast.BinaryOp) string {
	switch op {
	case ast.OpAdd:
		return "+"
	case ast.OpSub:
		return "-"
	case ast.OpMul:
		return "*"
	case ast.OpDiv:
		return "/"
	case ast.OpMod:
		return "%"
	case ast.OpEq:
		return "=="
	case ast.OpNeq:
		return "!="
	case ast.OpLt:
		return "<"
	case ast.OpLte:
		return "<="
	case ast.OpGt:
		return ">"
	case ast.OpGte:
		return ">="
	default:
		// OpPow is handled before this is called.
		panic(fmt.Sprintf("codegen: no infix form for %v", op))
	}
}
