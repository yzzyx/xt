// Package lexer turns template source into a stream of tokens.
//
// The lexer is pull-based: callers drive it with Next, which runs the state
// machine synchronously until the next token is ready.
package lexer

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

const eof = -1

// spaceChars are the whitespace runes skipped inside delimiters and trimmed by
// whitespace-control markers.
const spaceChars = " \t\r\n"

// stateFn is one step of the state machine; it returns the next step, or nil
// when lexing is complete.
type stateFn func(*Lexer) stateFn

// Lexer scans template source into Items. Create one with New and drive it
// with Next.
type Lexer struct {
	name  string // source name, for diagnostics
	input string // the whole template

	start int // byte offset of the current item's first rune
	pos   int // byte offset of the scan head

	// 1-based line/col of start and of pos, kept in step as the head moves.
	startLine, startCol int
	line, col           int
	openLine, openCol   int // position of the open delimiter now being scanned

	// The delimiter currently being scanned, set by lexDelimiter.
	openDelim  string   // "{{" or "{%"
	closeDelim string   // "}}" or "%}"
	closeType  ItemType // ItemVarEnd or ItemTagEnd

	// trimLeading records that the previous close carried a "-" marker, so the
	// next run of text has its leading whitespace stripped.
	trimLeading bool

	state   stateFn
	pending []Item
}

// New returns a lexer over input. name is used only in diagnostics.
func New(name, input string) *Lexer {
	return &Lexer{
		name:      name,
		input:     input,
		line:      1,
		col:       1,
		startLine: 1,
		startCol:  1,
		state:     lexText,
	}
}

// Next returns the next token. After ItemError or the final ItemEOF it keeps
// returning ItemEOF.
func (l *Lexer) Next() Item {
	for len(l.pending) == 0 && l.state != nil {
		l.state = l.state(l)
	}
	if len(l.pending) == 0 {
		return Item{Type: ItemEOF, Line: l.line, Col: l.col}
	}
	it := l.pending[0]
	l.pending = l.pending[1:]
	return it
}

// next consumes and returns the next rune, or eof.
func (l *Lexer) next() rune {
	if l.pos >= len(l.input) {
		return eof
	}
	r, w := utf8.DecodeRuneInString(l.input[l.pos:])
	l.pos += w
	if r == '\n' {
		l.line++
		l.col = 1
	} else {
		l.col++
	}
	return r
}

// peek returns the next rune without consuming it, or eof.
func (l *Lexer) peek() rune {
	if l.pos >= len(l.input) {
		return eof
	}
	r, _ := utf8.DecodeRuneInString(l.input[l.pos:])
	return r
}

// accept consumes s if it is the exact prefix at the scan head and returns
// whether it did. s must be ASCII without newlines (true for every delimiter).
func (l *Lexer) accept(s string) bool {
	if !strings.HasPrefix(l.input[l.pos:], s) {
		return false
	}
	l.pos += len(s)
	l.col += len(s)
	return true
}

// emit appends the pending item spanning [start, pos) and advances start.
func (l *Lexer) emit(t ItemType) {
	l.pending = append(l.pending, Item{
		Type: t,
		Val:  l.input[l.start:l.pos],
		Line: l.startLine,
		Col:  l.startCol,
	})
	l.start = l.pos
	l.startLine = l.line
	l.startCol = l.col
}

// emitValue appends an item carrying an explicit value (e.g. a decoded string)
// rather than the raw lexeme, then advances start.
func (l *Lexer) emitValue(t ItemType, val string) {
	l.pending = append(l.pending, Item{
		Type: t,
		Val:  val,
		Line: l.startLine,
		Col:  l.startCol,
	})
	l.start = l.pos
	l.startLine = l.line
	l.startCol = l.col
}

// ignore discards the span before the scan head, starting a fresh item there.
func (l *Lexer) ignore() {
	l.start = l.pos
	l.startLine = l.line
	l.startCol = l.col
}

// errorAt emits an ItemError at the given position and ends lexing.
func (l *Lexer) errorAt(line, col int, format string, args ...any) stateFn {
	l.pending = append(l.pending, Item{
		Type: ItemError,
		Val:  fmt.Sprintf(format, args...),
		Line: line,
		Col:  col,
	})
	return nil
}

// atDelimiter reports whether an open delimiter begins at the scan head.
func (l *Lexer) atDelimiter() bool {
	s := l.input[l.pos:]
	return strings.HasPrefix(s, "{{") ||
		strings.HasPrefix(s, "{%") ||
		strings.HasPrefix(s, "{#")
}

// openTrimsLeft reports whether the open delimiter at the scan head carries a
// "-" marker ({{-, {%-, {#-), which trims the preceding text's trailing space.
func (l *Lexer) openTrimsLeft() bool {
	s := l.input[l.pos:]
	return strings.HasPrefix(s, "{{-") ||
		strings.HasPrefix(s, "{%-") ||
		strings.HasPrefix(s, "{#-")
}

// atClose reports whether the current close delimiter begins at the scan head,
// optionally preceded by a "-"/"+" marker. marker is '-', '+', or 0 for none.
func (l *Lexer) atClose() (marker byte, ok bool) {
	s := l.input[l.pos:]
	switch {
	case strings.HasPrefix(s, "-"+l.closeDelim):
		return '-', true
	case strings.HasPrefix(s, "+"+l.closeDelim):
		return '+', true
	case strings.HasPrefix(s, l.closeDelim):
		return 0, true
	}
	return 0, false
}

// emitText emits the pending text span as ItemText, applying a left-trim
// marker's trailing-whitespace trim. Text that trims away entirely is dropped.
func (l *Lexer) emitText() {
	val := l.input[l.start:l.pos]
	if l.openTrimsLeft() {
		val = strings.TrimRight(val, spaceChars)
	}
	if val == "" {
		l.ignore()
		return
	}
	l.emitValue(ItemText, val)
}

func lexText(l *Lexer) stateFn {
	// A "-" marker on the previous close trims this run's leading whitespace.
	if l.trimLeading {
		for isSpace(l.peek()) {
			l.next()
		}
		l.ignore()
		l.trimLeading = false
	}
	for {
		if l.atDelimiter() {
			if l.pos > l.start {
				l.emitText()
			}
			return lexDelimiter
		}
		if l.next() == eof {
			break
		}
	}
	if l.pos > l.start {
		l.emitText()
	}
	l.emit(ItemEOF)
	return nil
}

func lexDelimiter(l *Lexer) stateFn {
	// Remember where the delimiter opened so an unclosed-delimiter error can
	// point at the opener rather than at the body or at EOF.
	l.openLine, l.openCol = l.startLine, l.startCol
	switch {
	case l.accept("{{"):
		l.openMarker()
		l.emit(ItemVarStart)
		l.openDelim, l.closeDelim, l.closeType = "{{", "}}", ItemVarEnd
		return lexInside
	case l.accept("{%"):
		l.openMarker()
		l.emit(ItemTagStart)
		l.openDelim, l.closeDelim, l.closeType = "{%", "%}", ItemTagEnd
		return lexInside
	case l.accept("{#"):
		l.openMarker()
		// Do not emit yet: ItemComment covers the whole "{# ... #}", so
		// start stays at the opening delimiter.
		return lexComment
	}
	return l.errorAt(l.startLine, l.startCol, "expected a delimiter")
}

// openMarker consumes an optional "-"/"+" whitespace-control marker right after
// the open delimiter, folding it into the delimiter token's lexeme. The "-"
// trim of the preceding text is applied in lexText (look-ahead); here the
// marker is only consumed. "+" is an explicit keep, a no-op until
// TrimBlocks/LStripBlocks exist.
func (l *Lexer) openMarker() {
	if !l.accept("-") {
		l.accept("+")
	}
}

// lexInside scans one token inside the current "{{ … }}" or "{% … %}"
// delimiter. It skips insignificant whitespace, emits the close delimiter at
// the end, and dispatches on the next rune otherwise. It returns itself so the
// caller keeps scanning until the delimiter closes.
func lexInside(l *Lexer) stateFn {
	for isSpace(l.peek()) {
		l.next()
	}
	l.ignore()

	if marker, ok := l.atClose(); ok {
		if marker != 0 {
			l.accept(string(marker))
		}
		l.accept(l.closeDelim)
		l.emit(l.closeType)
		if marker == '-' {
			l.trimLeading = true
		}
		return lexText
	}

	r := l.peek()
	switch {
	case r == eof:
		return l.errorAt(l.openLine, l.openCol, "unclosed %q", l.openDelim)
	case isDigit(r):
		return lexNumber(l)
	case r == '"' || r == '\'':
		return lexString(l)
	case isIdentStart(r):
		return lexIdent(l)
	default:
		return lexOperator(l)
	}
}

// lexIdent scans an identifier, resolving the operator words and booleans to
// their own token types.
func lexIdent(l *Lexer) stateFn {
	for isIdentPart(l.peek()) {
		l.next()
	}
	switch l.input[l.start:l.pos] {
	case "and":
		l.emit(ItemAnd)
	case "or":
		l.emit(ItemOr)
	case "not":
		l.emit(ItemNot)
	case "in":
		l.emit(ItemIn)
	case "true", "false":
		l.emit(ItemBool)
	default:
		l.emit(ItemIdent)
	}
	return lexInside
}

// lexNumber scans a decimal int, or a float when a '.' is followed by a digit.
func lexNumber(l *Lexer) stateFn {
	for isDigit(l.peek()) {
		l.next()
	}
	// A '.' is part of the number only when a digit follows; otherwise it is
	// the member-access operator (e.g. the ".foo" in "3.foo").
	if l.pos+1 < len(l.input) && l.input[l.pos] == '.' && isDigitByte(l.input[l.pos+1]) {
		l.next() // consume '.'
		for isDigit(l.peek()) {
			l.next()
		}
		l.emit(ItemFloat)
		return lexInside
	}
	l.emit(ItemInt)
	return lexInside
}

// lexString scans a single- or double-quoted string and emits its decoded
// value. Strings may not span lines.
func lexString(l *Lexer) stateFn {
	quote := l.next() // opening quote
	var b strings.Builder
	for {
		switch r := l.next(); r {
		case eof, '\n':
			return l.errorAt(l.startLine, l.startCol, "unterminated string")
		case quote:
			l.emitValue(ItemString, b.String())
			return lexInside
		case '\\':
			switch e := l.next(); e {
			case '\\':
				b.WriteByte('\\')
			case '"':
				b.WriteByte('"')
			case '\'':
				b.WriteByte('\'')
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			case 'r':
				b.WriteByte('\r')
			case eof, '\n':
				return l.errorAt(l.startLine, l.startCol, "unterminated string")
			default:
				return l.errorAt(l.startLine, l.startCol, "unknown escape %q", "\\"+string(e))
			}
		default:
			b.WriteRune(r)
		}
	}
}

// lexOperator scans one operator or punctuation token, longest match first.
func lexOperator(l *Lexer) stateFn {
	if l.pos+1 < len(l.input) {
		switch l.input[l.pos : l.pos+2] {
		case "&&":
			l.accept("&&")
			l.emit(ItemAnd)
			return lexInside
		case "||":
			l.accept("||")
			l.emit(ItemOr)
			return lexInside
		case "==":
			l.accept("==")
			l.emit(ItemEq)
			return lexInside
		case "!=":
			l.accept("!=")
			l.emit(ItemNeq)
			return lexInside
		case "<>":
			l.accept("<>")
			l.emit(ItemNeq)
			return lexInside
		case "<=":
			l.accept("<=")
			l.emit(ItemLte)
			return lexInside
		case ">=":
			l.accept(">=")
			l.emit(ItemGte)
			return lexInside
		}
	}

	switch r := l.next(); r {
	case '<':
		l.emit(ItemLt)
	case '>':
		l.emit(ItemGt)
	case '+':
		l.emit(ItemPlus)
	case '-':
		l.emit(ItemMinus)
	case '*':
		l.emit(ItemStar)
	case '/':
		l.emit(ItemSlash)
	case '%':
		l.emit(ItemPercent)
	case '^':
		l.emit(ItemCaret)
	case '|':
		l.emit(ItemPipe)
	case ':':
		l.emit(ItemColon)
	case '(':
		l.emit(ItemLparen)
	case ')':
		l.emit(ItemRparen)
	case '[':
		l.emit(ItemLbracket)
	case ']':
		l.emit(ItemRbracket)
	case '.':
		l.emit(ItemDot)
	case ',':
		l.emit(ItemComma)
	case '=':
		l.emit(ItemAssign)
	case '&':
		l.emit(ItemAmp)
	case '!':
		l.emit(ItemNot)
	default:
		return l.errorAt(l.startLine, l.startCol, "unexpected character %q", r)
	}
	return lexInside
}

func isSpace(r rune) bool { return r == ' ' || r == '\t' || r == '\n' || r == '\r' }
func isDigit(r rune) bool { return r >= '0' && r <= '9' }

func isDigitByte(b byte) bool { return b >= '0' && b <= '9' }

func isIdentStart(r rune) bool { return r == '_' || unicode.IsLetter(r) }

func isIdentPart(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

// lexComment scans "{# … #}" and emits it whole as one ItemComment, honoring a
// "-"/"+" marker before the close.
func lexComment(l *Lexer) stateFn {
	for {
		s := l.input[l.pos:]
		switch {
		case strings.HasPrefix(s, "-#}"):
			l.accept("-#}")
			l.emit(ItemComment)
			l.trimLeading = true
			return lexText
		case strings.HasPrefix(s, "+#}"):
			l.accept("+#}")
			l.emit(ItemComment)
			return lexText
		case strings.HasPrefix(s, "#}"):
			l.accept("#}")
			l.emit(ItemComment)
			return lexText
		}
		if l.next() == eof {
			return l.errorAt(l.openLine, l.openCol, "unclosed %q", "{#")
		}
	}
}
