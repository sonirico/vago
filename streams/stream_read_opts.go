package streams

type ReadOpt func(*readOpts)

type readOpts struct {
	eofIsError bool
}

func (fn ReadOpt) apply(o *readOpts) {
	fn(o)
}

// WithReadEOFError makes io.EOF from next an error of the stream like any
// other, instead of its clean end.
func WithReadEOFError() ReadOpt {
	return func(o *readOpts) {
		o.eofIsError = true
	}
}
