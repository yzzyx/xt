package escape

import "github.com/yzzyx/xt/internal/html/template"

// Context is the HTML/JS/CSS parser context at a point in a template's output.
// It is an opaque handle over this package's internal state machine, used by
// the xt compiler to track where each emitted value lands and to decide how to
// escape it. The zero Context is the HTML-text start context.
type Context = template.Context

// CSS encapsulates known safe content that matches any of:
//  1. The CSS3 stylesheet production, such as `p { color: purple }`.
//  2. The CSS3 rule production, such as `a[href=~"https:"].foo#bar`.
//  3. CSS3 declaration productions, such as `color: red; margin: 2px`.
//  4. The CSS3 value production, such as `rgba(0, 0, 255, 127)`.
//
// See https://www.w3.org/TR/css3-syntax/#parsing and
// https://web.archive.org/web/20090211114933/http://w3.org/TR/css3-syntax#style
//
// Use of this type presents a security risk:
// the encapsulated content should come from a trusted source,
// as it will be included verbatim in the template output.
type CSS = template.CSS

// HTML encapsulates a known safe HTML document fragment.
// It should not be used for HTML from a third-party, or HTML with
// unclosed tags or comments. The outputs of a sound HTML sanitizer
// and a template escaped by this package are fine for use with HTML.
//
// Use of this type presents a security risk:
// the encapsulated content should come from a trusted source,
// as it will be included verbatim in the template output.
type HTML = template.HTML

// HTMLAttr encapsulates an HTML attribute from a trusted source,
// for example, ` dir="ltr"`.
//
// Use of this type presents a security risk:
// the encapsulated content should come from a trusted source,
// as it will be included verbatim in the template output.
type HTMLAttr = template.HTMLAttr

// JS encapsulates a known safe EcmaScript5 Expression, for example,
// `(x + y * z())`.
// Template authors are responsible for ensuring that typed expressions
// do not break the intended precedence and that there is no
// statement/expression ambiguity as when passing an expression like
// "{ foo: bar() }\n['foo']()", which is both a valid Expression and a
// valid Program with a very different meaning.
//
// Use of this type presents a security risk:
// the encapsulated content should come from a trusted source,
// as it will be included verbatim in the template output.
//
// Using JS to include valid but untrusted JSON is not safe.
// A safe alternative is to parse the JSON with json.Unmarshal and then
// pass the resultant object into the template, where it will be
// converted to sanitized JSON when presented in a JavaScript context.
type JS = template.JS

// JSStr encapsulates a sequence of characters meant to be embedded
// between quotes in a JavaScript expression.
// The string must match a series of StringCharacters:
//
//	StringCharacter :: SourceCharacter but not `\` or LineTerminator
//	                 | EscapeSequence
//
// Note that LineContinuations are not allowed.
// JSStr("foo\\nbar") is fine, but JSStr("foo\\\nbar") is not.
//
// Use of this type presents a security risk:
// the encapsulated content should come from a trusted source,
// as it will be included verbatim in the template output.
type JSStr = template.JSStr

// URL encapsulates a known safe URL or URL substring (see RFC 3986).
// A URL like `javascript:checkThatFormNotEditedBeforeLeavingPage()`
// from a trusted source should go in the page, but by default dynamic
// `javascript:` URLs are filtered out since they are a frequently
// exploited injection vector.
//
// Use of this type presents a security risk:
// the encapsulated content should come from a trusted source,
// as it will be included verbatim in the template output.
type URL = template.URL

// Srcset encapsulates a known safe srcset attribute
// (see https://w3c.github.io/html/semantics-embedded-content.html#element-attrdef-img-srcset).
//
// Use of this type presents a security risk:
// the encapsulated content should come from a trusted source,
// as it will be included verbatim in the template output.
type Srcset = template.Srcset

// Start returns the entry context for a template of the given kind: "css",
// "js", or anything else (the default) for HTML text. It is the context an
// HTML/CSS/JS parser begins a document in.
func Start(kind string) Context {
	return template.Start(kind)
}

// CSSEscaper escapes HTML and CSS special characters using \<hex>+ escapes.
func CSSEscaper(args ...any) string {
	return template.CSSEscaper(args...)
}

// CSSValueFilter allows innocuous CSS values in the output including CSS
// quantities (10px or 25%), ID or class literals (#foo, .bar), keyword values
// (inherit, blue), and colors (#888).
// It filters out unsafe values, such as those that affect token boundaries,
// and anything that might execute scripts.
func CSSValueFilter(args ...any) string {
	return template.CSSValueFilter(args...)
}

// NoSpaceEscaper escapes for inclusion in unquoted attribute values.
func NoSpaceEscaper(args ...any) string {
	return template.NoSpaceEscaper(args...)
}

// AttrEscaper escapes for inclusion in quoted attribute values.
func AttrEscaper(args ...any) string {
	return template.AttrEscaper(args...)
}

// RCDataEscaper escapes for inclusion in an RCDATA element body.
func RCDataEscaper(args ...any) string {
	return template.RCDataEscaper(args...)
}

// HTMLEscaper escapes for inclusion in HTML text.
func HTMLEscaper(args ...any) string {
	return template.HTMLEscaper(args...)
}

// HTMLNameFilter accepts valid parts of an HTML attribute or tag name or
// a known-safe HTML attribute.
func HTMLNameFilter(args ...any) string {
	return template.HTMLNameFilter(args...)
}

// CommentEscaper returns the empty string regardless of input.
// Comment content does not correspond to any parsed structure or
// human-readable content, so the simplest and most secure policy is to drop
// content interpolated into comments.
// This approach is equally valid whether or not static comment content is
// removed from the template.
func CommentEscaper(args ...any) string {
	return template.CommentEscaper(args...)
}

// JSValEscaper escapes its inputs to a JS Expression (section 11.14) that has
// neither side-effects nor free variables outside (NaN, Infinity).
func JSValEscaper(args ...any) string {
	return template.JSValEscaper(args...)
}

// JSStrEscaper produces a string that can be included between quotes in
// JavaScript source, in JavaScript embedded in an HTML5 <script> element,
// or in an HTML5 event handler attribute such as onclick.
func JSStrEscaper(args ...any) string {
	return template.JSStrEscaper(args...)
}

func JSTmplLitEscaper(args ...any) string {
	return template.JSTmplLitEscaper(args...)
}

// JSRegexpEscaper behaves like jsStrEscaper but escapes regular expression
// specials so the result is treated literally when included in a regular
// expression literal. /foo{{.X}}bar/ matches the string "foo" followed by
// the literal text of {{.X}} followed by the string "bar".
func JSRegexpEscaper(args ...any) string {
	return template.JSRegexpEscaper(args...)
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
	return template.URLFilter(args...)
}

// URLEscaper produces an output that can be embedded in a URL query.
// The output can be embedded in an HTML attribute without further escaping.
func URLEscaper(args ...any) string {
	return template.URLEscaper(args...)
}

// URLNormalizer normalizes URL content so it can be embedded in a quote-delimited
// string or parenthesis delimited url(...).
// The normalizer does not encode all HTML specials. Specifically, it does not
// encode '&' so correct embedding in an HTML attribute requires escaping of
// '&' to '&amp;'.
func URLNormalizer(args ...any) string {
	return template.URLNormalizer(args...)
}

// Filters and normalizes srcset values which are comma separated
// URLs followed by metadata.
func SrcsetEscaper(args ...any) string {
	return template.SrcsetEscaper(args...)
}
