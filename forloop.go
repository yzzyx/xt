package xt

// ForLoop holds the per-iteration loop state a "{% for %}" exposes to the
// template as the magic variable "forloop". Fields are addressed with Go-style
// names, since member access lowers verbatim, e.g. "{{ forloop.Counter }}".
type ForLoop struct {
	Counter     int  // 1-based iteration number
	Counter0    int  // 0-based iteration number
	Revcounter  int  // iterations remaining including this one (n .. 1)
	Revcounter0 int  // iterations remaining after this one (n-1 .. 0)
	First       bool // true on the first iteration
	Last        bool // true on the last iteration
}
