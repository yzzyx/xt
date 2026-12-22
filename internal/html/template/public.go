// Copyright 2011 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package template

// Context is the HTML/JS/CSS parser context at a point in a template's output.
// It is an opaque handle over this package's internal state machine, used by
// the xt compiler to track where each emitted value lands and to decide how to
// escape it. The zero Context is the HTML-text start context.
type Context struct {
	c context
}

// Start returns the entry context for a template of the given kind: "css",
// "js", or anything else (the default) for HTML text. It is the context an
// HTML/CSS/JS parser begins a document in.
func Start(kind string) Context {
	switch kind {
	case "css":
		return Context{context{state: stateCSS}}
	case "js":
		return Context{context{state: stateJS}}
	default:
		return Context{context{}}
	}
}

// Text returns the context after the literal template text s is parsed starting
// from x. Malformed input the state machine cannot advance past yields an error
// context (see Err).
func (x Context) Text(s string) Context {
	c := x.c
	b := []byte(s)
	for i := 0; i != len(b); {
		c1, nread := contextAfterText(c, b[i:])
		i1 := i + nread
		if i == i1 && c.state == c1.state {
			return Context{context{
				state: stateError,
				err:   errorf(ErrEndContext, nil, 0, "cannot parse template text %q", s),
			}}
		}
		c, i = c1, i1
	}
	return Context{c}
}

// Escapers returns the escaper function names that must wrap a value emitted at
// x, in application order (the first is innermost), together with the context
// that follows the value. Each name is the name of an exported escaper function
// in this package. A non-nil error means a value may not safely appear here.
func (x Context) Escapers() (Context, []string, error) {
	c, s, err := escapersForContext(x.c)
	if err != nil {
		return Context{c}, nil, err
	}
	return Context{c}, s, nil
}

// Equal reports whether x and y are the same context.
func (x Context) Equal(y Context) bool { return x.c.eq(y.c) }

// Err returns the error carried by an error context, or nil.
func (x Context) Err() error {
	if x.c.err != nil {
		return x.c.err
	}
	return nil
}

// String renders the context for diagnostics.
func (x Context) String() string { return x.c.String() }

// CSSEscaper escapes HTML and CSS special characters using \<hex>+ escapes.
func CSSEscaper(args ...any) string {
	return cssEscaper(args...)
}

// CSSValueFilter allows innocuous CSS values in the output including CSS
// quantities (10px or 25%), ID or class literals (#foo, .bar), keyword values
// (inherit, blue), and colors (#888).
// It filters out unsafe values, such as those that affect token boundaries,
// and anything that might execute scripts.
func CSSValueFilter(args ...any) string {
	return cssValueFilter(args...)
}

// NoSpaceEscaper escapes for inclusion in unquoted attribute values.
func NoSpaceEscaper(args ...any) string {
	return htmlNospaceEscaper(args...)
}

// AttrEscaper escapes for inclusion in quoted attribute values.
func AttrEscaper(args ...any) string {
	return attrEscaper(args...)
}

// RCDataEscaper escapes for inclusion in an RCDATA element body.
func RCDataEscaper(args ...any) string {
	return rcdataEscaper(args...)
}

// HTMLEscaper escapes for inclusion in HTML text.
func HTMLEscaper(args ...any) string {
	return htmlEscaper(args...)
}

// HTMLNameFilter accepts valid parts of an HTML attribute or tag name or
// a known-safe HTML attribute.
func HTMLNameFilter(args ...any) string {
	return htmlNameFilter(args...)
}

// CommentEscaper returns the empty string regardless of input.
// Comment content does not correspond to any parsed structure or
// human-readable content, so the simplest and most secure policy is to drop
// content interpolated into comments.
// This approach is equally valid whether or not static comment content is
// removed from the template.
func CommentEscaper(args ...any) string {
	return commentEscaper(args...)
}

// JSValEscaper escapes its inputs to a JS Expression (section 11.14) that has
// neither side-effects nor free variables outside (NaN, Infinity).
func JSValEscaper(args ...any) string {
	return jsValEscaper(args...)
}

// JSStrEscaper produces a string that can be included between quotes in
// JavaScript source, in JavaScript embedded in an HTML5 <script> element,
// or in an HTML5 event handler attribute such as onclick.
func JSStrEscaper(args ...any) string {
	return jsStrEscaper(args...)
}

func JSTmplLitEscaper(args ...any) string {
	return jsTmplLitEscaper(args...)
}

// JSRegexpEscaper behaves like jsStrEscaper but escapes regular expression
// specials so the result is treated literally when included in a regular
// expression literal. /foo{{.X}}bar/ matches the string "foo" followed by
// the literal text of {{.X}} followed by the string "bar".
func JSRegexpEscaper(args ...any) string {
	return jsRegexpEscaper(args...)
}

// URLFilter returns its input unless it contains an unsafe scheme in which
// case it defangs the entire URL.
//
// Schemes that cause unintended side effects that are irreversible without user
// interaction are considered unsafe. For example, clicking on a "javascript:"
// link can immediately trigger JavaScript code execution.
//
// This filter conservatively assumes that all schemes other than the following
// are unsafe:
//   - http:   Navigates to a new website, and may open a new window or tab.
//     These side effects can be reversed by navigating back to the
//     previous website, or closing the window or tab. No irreversible
//     changes will take place without further user interaction with
//     the new website.
//   - https:  Same as http.
//   - mailto: Opens an email program and starts a new draft. This side effect
//     is not irreversible until the user explicitly clicks send; it
//     can be undone by closing the email program.
//
// To allow URLs containing other schemes to bypass this filter, developers must
// explicitly indicate that such a URL is expected and safe by encapsulating it
// in a template.URL value.
func URLFilter(args ...any) string {
	return urlFilter(args...)
}

// URLEscaper produces an output that can be embedded in a URL query.
// The output can be embedded in an HTML attribute without further escaping.
func URLEscaper(args ...any) string {
	return urlEscaper(args...)
}

// URLNormalizer normalizes URL content so it can be embedded in a quote-delimited
// string or parenthesis delimited url(...).
// The normalizer does not encode all HTML specials. Specifically, it does not
// encode '&' so correct embedding in an HTML attribute requires escaping of
// '&' to '&amp;'.
func URLNormalizer(args ...any) string {
	return urlNormalizer(args...)
}

// Filters and normalizes srcset values which are comma separated
// URLs followed by metadata.
func SrcsetEscaper(args ...any) string {
	return srcsetFilterAndEscaper(args...)
}
