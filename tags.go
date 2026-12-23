package xt

// Each user defined tag must be defined as follows (XXX is the name of the tag)
// func TagXXX(ctx context.Context, w *Writer, namedArgs TagArgs, posArg1 type, posArg2 type ...)
//
// In order to accept any number of arguments, make the last argument variadic.
// Otherwise all arguments will be required - missing arguments will result in a compile error
//
// Example for a tag that only accepts one argument that is a string (used as {% greet "string" %})
// func TagGreet(ctx context.Context, w *Writer, namedArgs []NamedArg, name string)
//
// Example for a tag that accepts any number of arguments, of any type (used as {% my_tag "pos1" N1=75 N2=def N3="test" %})
// Named arguments are supplied as part of args, but in order to get the name related to the argument namedArgs must be used.
//
//	func TagMyTag(ctx context.Context, w *Writer, namedArgs TagArgs, requiredArg string) {
//	   n1 := namedArgs.Get("N1", args)
//	   n2 := namedArgs.Get("N2", args)
//	   n3 := namedArgs.Get("N3", args)
//
//		  requiredArg string
type NamedArg struct {
	Name  string
	Value any
}

type NamedArgs []NamedArg

func (ta NamedArgs) Has(name string) bool {
	for _, a := range ta {
		if a.Name == name {
			return true
		}
	}
	return false
}

func (ta NamedArgs) Get(name string) any {
	for _, a := range ta {
		if a.Name == name {
			return a.Value
		}
	}
	return nil
}
