package lexer

import "fmt"

// ItemType classifies a lexer token.
type ItemType int

const (
	// ItemError is a lexing error. Val holds the message. It is always the
	// last item; nothing follows it.
	ItemError ItemType = iota
	// ItemEOF marks the end of input.
	ItemEOF
	// ItemText is raw template text outside any delimiter.
	ItemText
	// ItemVarStart is the "{{" output-expression open delimiter.
	ItemVarStart
	// ItemVarEnd is the "}}" output-expression close delimiter.
	ItemVarEnd
	// ItemTagStart is the "{%" tag open delimiter.
	ItemTagStart
	// ItemTagEnd is the "%}" tag close delimiter.
	ItemTagEnd
	// ItemComment is a whole "{# ... #}" comment, delimiters included.
	ItemComment

	// Tokens inside "{{ }}" and "{% %}".

	// ItemIdent is an identifier: a name, filter name, or tag name. The parser
	// decides which reserved tag words (if, for, block, …) it recognizes.
	ItemIdent
	// ItemString is a quoted string literal; Val is the decoded value.
	ItemString
	// ItemInt is a decimal integer literal; Val is its digits.
	ItemInt
	// ItemFloat is a decimal float literal; Val is its text.
	ItemFloat
	// ItemBool is the literal "true" or "false".
	ItemBool

	// Operator words.
	ItemAnd // and
	ItemOr  // or
	ItemNot // not
	ItemIn  // in

	// Comparison operators.
	ItemEq  // ==
	ItemNeq // != or <>
	ItemLt  // <
	ItemLte // <=
	ItemGt  // >
	ItemGte // >=

	// Arithmetic operators.
	ItemPlus    // +
	ItemMinus   // -
	ItemStar    // *
	ItemSlash   // /
	ItemPercent // %
	ItemCaret   // ^

	// Punctuation.
	ItemPipe     // |
	ItemColon    // :
	ItemLparen   // (
	ItemRparen   // )
	ItemLbracket // [
	ItemRbracket // ]
	ItemDot      // .
	ItemComma    // ,
	ItemAssign   // =
	ItemAmp      // &
)

// Item is a single token produced by the lexer. Line and Col are 1-based and
// point at the first rune of Val.
type Item struct {
	Type ItemType
	Val  string
	Line int
	Col  int
}

func (t ItemType) String() string {
	switch t {
	case ItemError:
		return "Error"
	case ItemEOF:
		return "EOF"
	case ItemText:
		return "Text"
	case ItemVarStart:
		return "VarStart"
	case ItemVarEnd:
		return "VarEnd"
	case ItemTagStart:
		return "TagStart"
	case ItemTagEnd:
		return "TagEnd"
	case ItemComment:
		return "Comment"
	case ItemIdent:
		return "Ident"
	case ItemString:
		return "String"
	case ItemInt:
		return "Int"
	case ItemFloat:
		return "Float"
	case ItemBool:
		return "Bool"
	case ItemAnd:
		return "And"
	case ItemOr:
		return "Or"
	case ItemNot:
		return "Not"
	case ItemIn:
		return "In"
	case ItemEq:
		return "Eq"
	case ItemNeq:
		return "Neq"
	case ItemLt:
		return "Lt"
	case ItemLte:
		return "Lte"
	case ItemGt:
		return "Gt"
	case ItemGte:
		return "Gte"
	case ItemPlus:
		return "Plus"
	case ItemMinus:
		return "Minus"
	case ItemStar:
		return "Star"
	case ItemSlash:
		return "Slash"
	case ItemPercent:
		return "Percent"
	case ItemCaret:
		return "Caret"
	case ItemPipe:
		return "Pipe"
	case ItemColon:
		return "Colon"
	case ItemLparen:
		return "Lparen"
	case ItemRparen:
		return "Rparen"
	case ItemLbracket:
		return "Lbracket"
	case ItemRbracket:
		return "Rbracket"
	case ItemDot:
		return "Dot"
	case ItemComma:
		return "Comma"
	case ItemAssign:
		return "Assign"
	case ItemAmp:
		return "Amp"
	default:
		return fmt.Sprintf("ItemType(%d)", int(t))
	}
}

func (i Item) String() string {
	switch i.Type {
	case ItemEOF:
		return "EOF"
	case ItemError:
		return fmt.Sprintf("Error(%q)", i.Val)
	default:
		return fmt.Sprintf("%s(%q)", i.Type, i.Val)
	}
}
