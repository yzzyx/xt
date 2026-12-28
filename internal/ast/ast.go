// Package ast defines the template syntax tree and a debug printer.
//
// Every node embeds Pos and satisfies Node; expression nodes also satisfy
// Expr. The printer (see printer.go) reconstructs canonical template source,
// which the tests use to check the tree round-trips.
package ast

// Pos is a 1-based source position. It is embedded in every node.
type Pos struct {
	Line int
	Col  int
}

// Position returns the node's position. Embedding Pos satisfies Node's
// Position method.
func (p Pos) Position() Pos { return p }

// Node is any syntax-tree node.
type Node interface {
	Position() Pos
	node()
}

// Expr is an expression node.
type Expr interface {
	Node
	expr()
}

// Template is the root of a parsed template: its source name and its nodes.
type Template struct {
	Name  string
	Nodes []Node
}

// Text is literal template text outside any delimiter.
type Text struct {
	Pos
	Text string
}

// Output is an output expression: "{{ Expr }}".
type Output struct {
	Pos
	Expr Expr
}

// CondBody pairs a condition with the body guarded by it (an if or elif arm).
type CondBody struct {
	Cond Expr
	Body []Node
}

// If is "{% if %}…{% elif %}…{% else %}…{% endif %}". Branches holds the if
// arm followed by any elif arms; Else is the optional else body.
type If struct {
	Pos
	Branches []CondBody
	Else     []Node
}

// For is "{% for Vars in Seq %}…{% else %}…{% endfor %}". Vars has one name,
// or two for "key, value" iteration. Else is the optional empty-sequence body.
type For struct {
	Pos
	Vars []string
	Seq  Expr
	Body []Node
	Else []Node
}

// Assign is a single "name = value" binding inside a with tag.
type Assign struct {
	Name  string
	Value Expr
}

// With is "{% with A=… B=… %}…{% endwith %}".
type With struct {
	Pos
	Assigns []Assign
	Body    []Node
}

// IncludeArg is one "name=value" binding in an include's with-clause. Name is a
// field on the included template's struct (verbatim); Value is evaluated in the
// including template's scope.
type IncludeArg struct {
	Name  string
	Value Expr
}

// Include is "{% include Source %}" or "{% include Source with k=expr … %}".
// Source is a string literal naming the included template; Args are the keyed
// with-clause bindings, each setting a field on the included template's struct.
// A with-less include renders a zero-value struct.
type Include struct {
	Pos
	Source Expr
	Args   []IncludeArg
}

// Extends is "{% extends Source %}".
type Extends struct {
	Pos
	Source Expr
}

type Import struct {
	Pos
	Path string
	Name string
}

// Block is "{% block Name %}…{% endblock %}".
type Block struct {
	Pos
	Name string
	Body []Node
}

// Tag is a custom tag the author implements as a Go function.
// A self-closing "{% name a, b %}" has Body == nil; a block
// "{% name %}…{% endname %}" carries its Body (non-nil, possibly empty). Args
// are positional expressions.
type Tag struct {
	Pos
	Name string
	Args []Assign
	Body []Node // nil for a self-closing tag
}

func (*Text) node()    {}
func (*Output) node()  {}
func (*If) node()      {}
func (*For) node()     {}
func (*With) node()    {}
func (*Include) node() {}
func (*Extends) node() {}
func (*Import) node()  {}
func (*Block) node()   {}
func (*Tag) node()     {}

// UnaryOp is a prefix operator.
type UnaryOp int

const (
	OpNot UnaryOp = iota // not
	OpNeg                // -
)

func (o UnaryOp) String() string {
	switch o {
	case OpNot:
		return "not"
	case OpNeg:
		return "-"
	default:
		return "?unary?"
	}
}

// BinaryOp is an arithmetic or comparison operator.
type BinaryOp int

const (
	OpAdd BinaryOp = iota // +
	OpSub                 // -
	OpMul                 // *
	OpDiv                 // /
	OpMod                 // %
	OpPow                 // ^
	OpEq                  // ==
	OpNeq                 // !=
	OpLt                  // <
	OpLte                 // <=
	OpGt                  // >
	OpGte                 // >=
)

func (o BinaryOp) String() string {
	switch o {
	case OpAdd:
		return "+"
	case OpSub:
		return "-"
	case OpMul:
		return "*"
	case OpDiv:
		return "/"
	case OpMod:
		return "%"
	case OpPow:
		return "^"
	case OpEq:
		return "=="
	case OpNeq:
		return "!="
	case OpLt:
		return "<"
	case OpLte:
		return "<="
	case OpGt:
		return ">"
	case OpGte:
		return ">="
	default:
		return "?binary?"
	}
}

// LogicalOp is a short-circuiting boolean operator.
type LogicalOp int

const (
	OpAnd LogicalOp = iota // and
	OpOr                   // or
)

func (o LogicalOp) String() string {
	switch o {
	case OpAnd:
		return "and"
	case OpOr:
		return "or"
	default:
		return "?logical?"
	}
}
