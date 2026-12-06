package mysql

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOnConflictUnmarshalText(t *testing.T) {
	t.Parallel()

	cases := []struct {
		text string
		want OnConflict
	}{
		{text: "odku", want: OnConflictUpdate},
		{text: "ignore", want: OnConflictIgnore},
		{text: "replace", want: OnConflictReplace},
	}
	for _, tc := range cases {
		t.Run(tc.text, func(t *testing.T) {
			t.Parallel()

			// Arrange
			var got OnConflict

			// Act
			err := got.UnmarshalText([]byte(tc.text))

			// Assert
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}

	t.Run("an unknown name returns ErrUnknownOnConflict", func(t *testing.T) {
		t.Parallel()

		// Arrange
		var got OnConflict

		// Act
		err := got.UnmarshalText([]byte("upsert"))

		// Assert
		require.ErrorIs(t, err, ErrUnknownOnConflict)
	})
}
