package xt

import (
	"context"
	"testing"
)

func TestFilterLength(t *testing.T) {
	cases := []struct {
		in   any
		want int
	}{
		{"hello", 5},
		{"", 0},
		{[]int{1, 2, 3}, 3},
		{[3]string{"a", "b", "c"}, 3},
		{map[string]int{"a": 1, "b": 2}, 2},
		{nil, 0},
		{42, 0},   // no length
		{true, 0}, // no length
	}
	ctx := context.Background()
	for _, c := range cases {
		if got := FilterLength(ctx, c.in); got != c.want {
			t.Errorf("FilterLength(%#v) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestFilterJoin(t *testing.T) {
	cases := []struct {
		in   any
		sep  string
		want string
	}{
		{[]string{"a", "b", "c"}, "-", "a-b-c"},
		{[]int{1, 2, 3}, ", ", "1, 2, 3"},
		{[]string{}, ",", ""},
		{[]string{"solo"}, ",", "solo"},
		{nil, ",", ""},
		{"plain", ",", "plain"}, // not a slice: stringified as-is
	}
	ctx := context.Background()
	for _, c := range cases {
		if got := FilterJoin(ctx, c.in, c.sep); got != c.want {
			t.Errorf("FilterJoin(%#v, %q) = %q, want %q", c.in, c.sep, got, c.want)
		}
	}
}
