package streams

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPipe(t *testing.T) {
	t.Parallel()

	errSrc := errors.New("source failed")
	errDst := errors.New("sink failed")

	type testCase struct {
		name      string
		src       *MemStream[int]
		dst       *MemSink[int]
		wantErr   error
		wantItems []int
	}

	tests := []testCase{
		{
			name:      "moves every item and returns nil on clean exhaustion",
			src:       NewMemStream(1, 2),
			dst:       NewMemSink[int](),
			wantItems: []int{1, 2},
		},
		{
			name:      "returns the source's error after the items before it",
			src:       NewMemStream(1).FailWith(errSrc),
			dst:       NewMemSink[int](),
			wantErr:   errSrc,
			wantItems: []int{1},
		},
		{
			name:    "returns the sink's error as soon as a write fails",
			src:     NewMemStream(1, 2),
			dst:     NewMemSink[int]().FailWith(errDst),
			wantErr: errDst,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Act
			err := Pipe(context.Background(), tc.src, tc.dst)

			// Assert
			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, tc.wantItems, tc.dst.Items())
		})
	}
}
