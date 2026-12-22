package lexer

import "testing"

// assertItems checks type, value, line, and column for a full token stream.
func assertItems(t *testing.T, input string, want []Item) {
	t.Helper()
	got := collect(New("pos", input))
	if len(got) != len(want) {
		t.Fatalf("got %d items %v, want %d %v", len(got), got, len(want), want)
	}
	for i, w := range want {
		g := got[i]
		if g.Type != w.Type || g.Val != w.Val || g.Line != w.Line || g.Col != w.Col {
			t.Errorf("item %d = %s(%q) at %d:%d, want %s(%q) at %d:%d",
				i, g.Type, g.Val, g.Line, g.Col, w.Type, w.Val, w.Line, w.Col)
		}
	}
}

func TestPositionMultiLine(t *testing.T) {
	// Columns are 1-based and reset after each newline; each token's position
	// is the first rune of its value.
	assertItems(t, "<p>\n{{ user.name }}\n</p>", []Item{
		{ItemText, "<p>\n", 1, 1},
		{ItemVarStart, "{{", 2, 1},
		{ItemIdent, "user", 2, 4},
		{ItemDot, ".", 2, 8},
		{ItemIdent, "name", 2, 9},
		{ItemVarEnd, "}}", 2, 14},
		{ItemText, "\n</p>", 2, 16},
		{ItemEOF, "", 3, 5},
	})
}

func TestPositionTabsCountAsOneColumn(t *testing.T) {
	assertItems(t, "\t{{x}}", []Item{
		{ItemText, "\t", 1, 1},
		{ItemVarStart, "{{", 1, 2},
		{ItemIdent, "x", 1, 4},
		{ItemVarEnd, "}}", 1, 5},
		{ItemEOF, "", 1, 7},
	})
}

func TestPositionUnicodeColumns(t *testing.T) {
	// "é" and "é" are multi-byte; columns count runes, not bytes, so the
	// tokens after a unicode run still land on the right column.
	assertItems(t, "{{ café }}", []Item{
		{ItemVarStart, "{{", 1, 1},
		{ItemIdent, "café", 1, 4},
		{ItemVarEnd, "}}", 1, 9},
		{ItemEOF, "", 1, 11},
	})
}

func TestPositionStringAtOpeningQuote(t *testing.T) {
	assertItems(t, `{{ "hi" }}`, []Item{
		{ItemVarStart, "{{", 1, 1},
		{ItemString, "hi", 1, 4},
		{ItemVarEnd, "}}", 1, 9},
		{ItemEOF, "", 1, 11},
	})
}

func TestPositionErrorMidLine(t *testing.T) {
	// An unexpected-character error points at the offending rune.
	got := collect(New("err", "{{ @ }}"))
	last := got[len(got)-1]
	if last.Type != ItemError {
		t.Fatalf("last item %s, want Error", last.Type)
	}
	if last.Line != 1 || last.Col != 4 {
		t.Errorf("error at %d:%d, want 1:4", last.Line, last.Col)
	}
}
