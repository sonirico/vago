package streams

type ScanOpt func(*scanOpts)

type scanOpts struct {
	maxBytes int
}

func (fn ScanOpt) apply(o *scanOpts) {
	fn(o)
}

// WithScanMaxBytes sets the longest token a Scan stream accepts.
func WithScanMaxBytes(maxBytes int) ScanOpt {
	return func(o *scanOpts) {
		o.maxBytes = maxBytes
	}
}
