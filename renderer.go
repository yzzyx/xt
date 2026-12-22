package xt

import (
	"context"
	"io"

	"github.com/valyala/bytebufferpool"
	qt "github.com/yzzyx/xt/internal/quicktemplate"
)

type Writer = qt.Writer
type QWriter = qt.QWriter
type ByteBuffer = bytebufferpool.ByteBuffer

// AcquireByteBuffer returns new ByteBuffer from the pool.
//
// Return unneeded buffers to the pool by calling ReleaseByteBuffer
// in order to reduce memory allocations.
func AcquireByteBuffer() *ByteBuffer {
	return bytebufferpool.Get()
}

// ReleaseByteBuffer retruns byte buffer to the pool.
//
// Do not access byte buffer after returning it to the pool,
// otherwise data races may occur.
func ReleaseByteBuffer(b *ByteBuffer) {
	bytebufferpool.Put(b)
}

// AcquireWriter returns new writer from the pool.
//
// Return unneeded writer to the pool by calling ReleaseWriter
// in order to reduce memory allocations.
func AcquireWriter(w io.Writer) *Writer {
	return qt.AcquireWriter(w)
}

// ReleaseWriter returns the writer to the pool.
//
// Do not access released writer, otherwise data races may occur.
func ReleaseWriter(qw *Writer) {
	qt.ReleaseWriter(qw)
}

// TemplateRenderer is the interface implemented by every type xt generates
// render methods for. A template file compiles to methods on a user-defined
// struct; those methods satisfy this interface.
//
//   - Stream is the renderer. It writes to a *Writer and threads the runtime
//     context.Context through rendering. The variadic overrides carry the
//     inheritance chain: each template extending another appends itself, and a
//     base resolves each block against the first override that implements it.
//   - Write and Render are convenience wrappers around Stream: Write acquires a
//     *Writer over an io.Writer, and Render renders to a string.
type TemplateRenderer interface {
	Stream(ctx context.Context, w *Writer, overrides ...any) error
	Write(ctx context.Context, w io.Writer) error
	Render(ctx context.Context) (string, error)
}
