package streams

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

var errTestMapErr = errors.New("bad item")

func upperUnlessBad(_ context.Context, item string) (string, error) {
	if item == "bad" {
		return "", errTestMapErr
	}
	return strings.ToUpper(item), nil
}

func TestMapErr(t *testing.T) {
	type testCase struct {
		name      string
		items     []string
		err       error
		wantItems []string
		wantErr   error
	}
	tests := []testCase{
		{
			name:      "maps every item when the mapper never fails",
			items:     []string{"a", "b", "c"},
			wantItems: []string{"A", "B", "C"},
		},
		{
			name:      "ends the stream at the item the mapper fails on",
			items:     []string{"a", "bad", "c"},
			wantItems: []string{"A"},
			wantErr:   errTestMapErr,
		},
		{
			name:      "passes the source terminal error through when the mapper never fails",
			items:     []string{"a"},
			err:       errors.New("boom"),
			wantItems: []string{"A"},
			wantErr:   errors.New("boom"),
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			stream := MapErr(NewMemStream(tc.items...).FailWith(tc.err), upperUnlessBad)

			// Act
			items := Collect(t.Context(), stream)

			// Assert
			require.Equal(t, tc.wantItems, items)
			if tc.wantErr == nil {
				require.NoError(t, stream.Err())
			} else {
				require.EqualError(t, stream.Err(), tc.wantErr.Error())
			}
		})
	}

	t.Run("a further Next after a mapper error does not advance the source", func(t *testing.T) {
		t.Parallel()
		// Arrange
		src := NewMemStream("bad", "c")
		stream := MapErr(src, upperUnlessBad)
		require.False(t, stream.Next(t.Context()))

		// Act
		next := stream.Next(t.Context())

		// Assert
		require.False(t, next)
		require.Equal(t, "bad", src.Data())
		require.ErrorIs(t, stream.Err(), errTestMapErr)
	})

	t.Run("the mapper receives the ctx passed to Next", func(t *testing.T) {
		t.Parallel()
		// Arrange
		ctx := context.WithValue(t.Context(), testCtxKey{}, "marker")
		var got any
		stream := MapErr(NewMemStream("a"), func(ctx context.Context, item string) (string, error) {
			got = ctx.Value(testCtxKey{})
			return item, nil
		})

		// Act
		require.True(t, stream.Next(ctx))

		// Assert
		require.Equal(t, "marker", got)
	})
}
