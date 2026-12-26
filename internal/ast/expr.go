package ast

// Expression nodes.

// StringLit is a string literal; Value is the decoded text.
type StringLit struct {
	Pos
	Value string
}

// IntLit is an integer literal.
type IntLit struct {
	Pos
	Value int64
}

// FloatLit is a floating-point literal.
type FloatLit struct {
	Pos
	Value float64
}

// BoolLit is the literal true or false.
type BoolLit struct {
	Pos
	Value bool
}

// Ident is a bare name: a variable, filter, or tag name.
type Ident struct {
	Pos
	Name string
}

// Keyword is a Go keyword or predeclared identifier used verbatim as a value,
// such as "nil". It lowers to its Name unchanged and is never treated as a
// template variable (free variable): no Go struct field can be named a keyword,
// so this never shadows a real field. The parser accepts "null" as an alias for
// "nil".
type Keyword struct {
	Pos
	Name string
}

// Member is field or method access: "X.Name".
type Member struct {
	Pos
	X    Expr
	Name string
}

// Index is subscripting: "X[Index]".
type Index struct {
	Pos
	X     Expr
	Index Expr
}

// Call is a function or method call: "Fn(Args...)".
type Call struct {
	Pos
	Fn   Expr
	Args []Expr
}

// Unary is a prefix operation: "not X" or "-X".
type Unary struct {
	Pos
	Op UnaryOp
	X  Expr
}

// Binary is an arithmetic or comparison operation: "L Op R".
type Binary struct {
	Pos
	Op   BinaryOp
	L, R Expr
}

// Logical is a short-circuiting boolean operation: "L and R" / "L or R".
type Logical struct {
	Pos
	Op   LogicalOp
	L, R Expr
}

// In is a membership test: "X in Seq".
type In struct {
	Pos
	X   Expr
	Seq Expr
}

// ArrayLit is an array literal: "[Elems...]".
type ArrayLit struct {
	Pos
	Elems []Expr
}

// Range is a range expression: "range(Args...)".
type Range struct {
	Pos
	Args []Expr
}

// Group is a parenthesized expression: "(X)".
type Group struct {
	Pos
	X Expr
}

// Filter is a filter application: "X|Name" or "X|Name:Args...".
type Filter struct {
	Pos
	X    Expr
	Name string
	Args []Expr
}

func (*StringLit) node() {}
func (*IntLit) node()    {}
func (*FloatLit) node()  {}
func (*BoolLit) node()   {}
func (*Ident) node()     {}
func (*Keyword) node()   {}
func (*Member) node()    {}
func (*Index) node()     {}
func (*Call) node()      {}
func (*Unary) node()     {}
func (*Binary) node()    {}
func (*Logical) node()   {}
func (*In) node()        {}
func (*ArrayLit) node()  {}
func (*Range) node()     {}
func (*Group) node()     {}
func (*Filter) node()    {}

func (*StringLit) expr() {}
func (*IntLit) expr()    {}
func (*FloatLit) expr()  {}
func (*BoolLit) expr()   {}
func (*Ident) expr()     {}
func (*Keyword) expr()   {}
func (*Member) expr()    {}
func (*Index) expr()     {}
func (*Call) expr()      {}
func (*Unary) expr()     {}
func (*Binary) expr()    {}
func (*Logical) expr()   {}
func (*In) expr()        {}
func (*ArrayLit) expr()  {}
func (*Range) expr()     {}
func (*Group) expr()     {}
func (*Filter) expr()    {}
