// Copyright 2011 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package template

import (
	"slices"
	"testing"
)

func TestEscapersForContext(t *testing.T) {
	tests := []struct {
		name string
		c    context
		want []string
	}{
		{"text", context{state: stateText}, []string{"HTMLEscaper"}},
		{"quoted attr text", context{state: stateText, delim: delimDoubleQuote}, []string{"HTMLEscaper", "AttrEscaper"}},
		{"unquoted attr text", context{state: stateText, delim: delimSpaceOrTagEnd}, []string{"HTMLEscaper", "NoSpaceEscaper"}},
		{"url path in quotes", context{state: stateURL, urlPart: urlPartNone, delim: delimDoubleQuote}, []string{"URLFilter", "URLNormalizer", "AttrEscaper"}},
		{"url query", context{state: stateURL, urlPart: urlPartQueryOrFrag, delim: delimDoubleQuote}, []string{"URLEscaper", "AttrEscaper"}},
		{"js value", context{state: stateJS}, []string{"JSValEscaper"}},
		{"js string", context{state: stateJSDqStr}, []string{"JSStrEscaper"}},
		{"css value", context{state: stateCSS}, []string{"CSSValueFilter"}},
		{"rcdata", context{state: stateRCDATA}, []string{"RCDataEscaper"}},
		{"attr name", context{state: stateTag}, []string{"HTMLNameFilter"}},
		{"srcset", context{state: stateSrcset}, []string{"SrcsetEscaper"}},
		// CSSEscaper makes a following AttrEscaper redundant, so it is dropped.
		{"css url in dq string", context{state: stateCSSDqStr, urlPart: urlPartNone, delim: delimDoubleQuote}, []string{"URLFilter", "CSSEscaper"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, got, err := escapersForContext(test.c)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !slices.Equal(got, test.want) {
				t.Errorf("escapers = %v, want %v", got, test.want)
			}
		})
	}
}

func TestEscapersForContextAmbiguousURL(t *testing.T) {
	_, _, err := escapersForContext(context{state: stateURL, urlPart: urlPartUnknown})
	if err == nil {
		t.Fatal("expected an error for an ambiguous URL context")
	}
	if err.ErrorCode != ErrAmbigContext {
		t.Errorf("code = %v, want ErrAmbigContext", err.ErrorCode)
	}
}
