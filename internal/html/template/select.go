// Copyright 2011 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package template

// This file is derived from html/template's escapeAction (escape.go). It is the
// bridge between the context state machine and the runtime escaper functions:
// given the context at an output site, escapersForContext reports which escaper
// functions must be applied, in order, to a value emitted there. The template
// compiler uses it to decide what to emit; the named escapers are the exported
// functions in this package (HTMLEscaper, URLFilter, ...).

// escapersForContext returns the ordered escaper function names that must wrap a
// value emitted in context c, together with the context that follows the value.
// Each name is the name of an exported escaper function in this package. A nil
// error means c is a context a value may appear in; a non-nil *Error describes
// why it is not (for example, an ambiguous URL context).
func escapersForContext(c context) (context, []string, *Error) {
	s := make([]string, 0, 3)
	switch c.state {
	case stateError:
		return c, nil, c.err
	case stateURL, stateCSSDqStr, stateCSSSqStr, stateCSSDqURL, stateCSSSqURL, stateCSSURL:
		switch c.urlPart {
		case urlPartNone:
			s = appendEscaper(s, "URLFilter")
			fallthrough
		case urlPartPreQuery:
			switch c.state {
			case stateCSSDqStr, stateCSSSqStr:
				s = appendEscaper(s, "CSSEscaper")
			default:
				s = appendEscaper(s, "URLNormalizer")
			}
		case urlPartQueryOrFrag:
			s = appendEscaper(s, "URLEscaper")
		case urlPartUnknown:
			return c, nil, errorf(ErrAmbigContext, nil, 0,
				"appears in an ambiguous context within a URL")
		default:
			panic(c.urlPart.String())
		}
	case stateMetaContent:
		// Handled below in the delim check.
	case stateMetaContentURL:
		s = appendEscaper(s, "URLFilter")
	case stateJS:
		s = appendEscaper(s, "JSValEscaper")
		// A slash after a value starts a div operator.
		c.jsCtx = jsCtxDivOp
	case stateJSDqStr, stateJSSqStr:
		s = appendEscaper(s, "JSStrEscaper")
	case stateJSTmplLit:
		s = appendEscaper(s, "JSTmplLitEscaper")
	case stateJSRegexp:
		s = appendEscaper(s, "JSRegexpEscaper")
	case stateCSS:
		s = appendEscaper(s, "CSSValueFilter")
	case stateText:
		s = appendEscaper(s, "HTMLEscaper")
	case stateRCDATA:
		s = appendEscaper(s, "RCDataEscaper")
	case stateAttr:
		// Handled below in the delim check.
	case stateAttrName, stateTag:
		c.state = stateAttrName
		s = appendEscaper(s, "HTMLNameFilter")
	case stateSrcset:
		s = appendEscaper(s, "SrcsetEscaper")
	default:
		if isComment(c.state) {
			s = appendEscaper(s, "CommentEscaper")
		} else {
			panic("unexpected state " + c.state.String())
		}
	}
	switch c.delim {
	case delimNone:
		// No extra-escaping needed for raw text content.
	case delimSpaceOrTagEnd:
		s = appendEscaper(s, "NoSpaceEscaper")
	default:
		s = appendEscaper(s, "AttrEscaper")
	}
	return c, s, nil
}

// redundantFuncs[a][b] implies that b(a(x)) == a(x) for all x, so b may be
// dropped when it would follow a.
var redundantFuncs = map[string]map[string]bool{
	"CommentEscaper": {
		"AttrEscaper": true,
		"HTMLEscaper": true,
	},
	"CSSEscaper": {
		"AttrEscaper": true,
	},
	"JSRegexpEscaper": {
		"AttrEscaper": true,
	},
	"JSStrEscaper": {
		"AttrEscaper": true,
	},
	"JSTmplLitEscaper": {
		"AttrEscaper": true,
	},
	"URLEscaper": {
		"URLNormalizer": true,
	},
}

// appendEscaper appends name to s unless it is redundant with the last escaper
// already in s.
func appendEscaper(s []string, name string) []string {
	if n := len(s); n > 0 && redundantFuncs[s[n-1]][name] {
		return s
	}
	return append(s, name)
}
