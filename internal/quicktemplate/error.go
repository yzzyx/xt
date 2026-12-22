package quicktemplate

// Err returns the first error encountered while writing through either the
// escaping or non-escaping QWriter, or nil. Generated template functions return
// it so a failing destination writer is reported to the caller.
func (qw *Writer) Err() error {
	if qw.n.err != nil {
		return qw.n.err
	}
	return qw.e.err
}
