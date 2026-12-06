package streams

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"math"
)

// Scan returns a ReadStream of the tokens split cuts out of reader, as
// bufio.Scanner does. A token longer than bufio.MaxScanTokenSize ends the
// stream with bufio.ErrTooLong; WithScanMaxBytes sets another limit. Each item
// is a copy, valid after the next Next. The caller owns the reader and closes it.
func Scan(reader io.Reader, split bufio.SplitFunc, opts ...ScanOpt) ReadStream[[]byte] {
	optsDef := &scanOpts{maxBytes: bufio.MaxScanTokenSize}
	for _, opt := range opts {
		opt.apply(optsDef)
	}
	// bufio.Scanner refuses a token that fills its buffer before split has seen
	// what follows, so the buffer holds one byte more than the longest token.
	buffer := optsDef.maxBytes
	if buffer < math.MaxInt {
		buffer++
	}
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(nil, buffer)
	scanner.Split(split)
	return Read(func(context.Context) ([]byte, error) {
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				return nil, err
			}
			return nil, io.EOF
		}
		if len(scanner.Bytes()) > optsDef.maxBytes {
			return nil, bufio.ErrTooLong
		}
		return bytes.Clone(scanner.Bytes()), nil
	})
}
