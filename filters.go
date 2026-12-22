package xt

import (
	"context"
	"fmt"
	"reflect"
	"strings"

	"github.com/yzzyx/xt/escape"
)

// Builtin filters

// FilterSafe marks a value as trusted HTML so the HTML escapers emit it
// verbatim instead of escaping it. It is the "safe" builtin: "{{ x|safe }}"
// lowers to xt.FilterSafe(x).
//
// Safety is HTML-only. A value marked safe is still escaped when used in a
// URL, JavaScript or CSS context. For those contexts hand the template a value
// of the escape package's JS, JSStr, CSS, URL, or Srcset type instead.
//
// To expose data to a script, emit it in JavaScript value context
// ("var x = {{ data }}"), where it is encoded as JSON automatically.
func FilterSafe(ctx context.Context, x any) escape.HTML {
	return escape.HTML(fmt.Sprint(x))
}

// FilterLength is the "length" builtin, used as "{{ x|length }}".
// It returns the number of elements in a string (bytes),
// slice, array, map, or channel, and 0 for anything else (including nil). Native
// len(x) also works in an expression; this filter is the familiar pongo2 form
// and accepts any container kind uniformly.
func FilterLength(ctx context.Context, x any) int {
	if x == nil {
		return 0
	}

	// Avoid reflection for builtins
	switch v := x.(type) {
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64,
		float32, float64, bool:
		return 0
	case []int:
		return len(v)
	case []int8:
		return len(v)
	case []int16:
		return len(v)
	case []int64:
		return len(v)
	case []uint:
		return len(v)
	case []uint8: // []byte
		return len(v)
	case []uint16:
		return len(v)
	case []uint32:
		return len(v)
	case []uint64:
		return len(v)
	case []float32:
		return len(v)
	case []float64:
		return len(v)
	case []bool:
		return len(v)
	case []rune:
		return len(v)
	case []string:
		return len(v)
	case string:
		return len([]rune(v))
	}
	v := reflect.ValueOf(x)
	switch v.Kind() {
	case reflect.String, reflect.Slice, reflect.Array, reflect.Map, reflect.Chan:
		return v.Len()
	default:
		return 0
	}
}

// FilterJoin is the "join" builtin: "{{ list|join:sep }}" lowers to
// xt.FilterJoin(list, sep). It stringifies each element of a slice or array
// (with fmt.Sprint) and joins them with sep; a nil value yields "", and any
// other value is stringified as-is. The result is raw text — the output site's
// context escaper still runs on it.
func FilterJoin(ctx context.Context, x any, sep string) string {
	if x == nil {
		return ""
	}
	v := reflect.ValueOf(x)
	switch v.Kind() {
	case reflect.Slice, reflect.Array:
		parts := make([]string, v.Len())
		for i := range parts {
			parts[i] = fmt.Sprint(v.Index(i).Interface())
		}
		return strings.Join(parts, sep)
	default:
		return fmt.Sprint(x)
	}
}
