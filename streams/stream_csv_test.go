package streams

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

type csvTest struct {
	Nombre   string
	Apellido string
}

func (t *csvTest) UnmarshalCSV(data []string) error {
	if len(data) < 2 {
		return fmt.Errorf("want at least 2 cols, have %d", len(data))
	}
	t.Nombre = data[0]
	t.Apellido = data[1]
	return nil
}

func TestNewCSVStream(t *testing.T) {
	buf := io.NopCloser(strings.NewReader(strings.TrimSpace(`
nombre,apellido
nombre2,apellido2,
nombre3,apellido3, , 


`)))

	s := newStreamCSV[csvTest](buf, ",")

	expected := []csvTest{
		{"nombre", "apellido"},
		{"nombre2", "apellido2"},
		{"nombre3", "apellido3"},
	}
	i := 0

	for s.Next(context.Background()) {
		if err := s.Err(); err != nil {
			t.Fatalf("unexpected err %v", err)
		}

		actual := s.Data()

		assert.Equal(t, actual, expected[i])
		i++
	}
}

func TestCSVStreamWithStringSlice(t *testing.T) {
	buf := io.NopCloser(strings.NewReader(strings.TrimSpace(`
field1,field2,field3
value1,value2,value3
a,b,c
`)))

	s := newStreamCSV[[]string](buf, ",")

	expected := [][]string{
		{"field1", "field2", "field3"},
		{"value1", "value2", "value3"},
		{"a", "b", "c"},
	}
	i := 0

	for s.Next(context.Background()) {
		if err := s.Err(); err != nil {
			t.Fatalf("unexpected err %v", err)
		}

		actual := s.Data()
		assert.Equal(t, expected[i], actual)
		i++
	}
}

// ExampleCSV demonstrates reading CSV data from a string.
func ExampleCSV() {
	// Create a CSV reader from a string
	csvData := "name,age,city\nAlice,25,NYC\nBob,30,LA\nCharlie,35,Chicago"
	reader := io.NopCloser(strings.NewReader(csvData))

	// Create a CSV stream directly
	csvStream, _ := CSV[[]string](
		WithCSVReader(reader),
		WithCSVSeparator(","),
	)

	// Collect the results
	result, _ := Consume(context.Background(), csvStream)
	for i, row := range result {
		fmt.Printf("Row %d: %v\n", i+1, row)
	}
	// Output:
	// Row 1: [name age city]
	// Row 2: [Alice 25 NYC]
	// Row 3: [Bob 30 LA]
	// Row 4: [Charlie 35 Chicago]
}

type closeSpy struct {
	io.Reader
	closeErr error
	closed   int
}

func (c *closeSpy) Close() error {
	c.closed++
	return c.closeErr
}

func newTestCloseSpy(data string, closeErr error) *closeSpy {
	return &closeSpy{Reader: strings.NewReader(data), closeErr: closeErr}
}

func TestCSVStreamClosesReaderWhenStreamEnds(t *testing.T) {
	closeErr := errors.New("close failed")
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()

	tests := []struct {
		name        string
		data        string
		ctx         context.Context
		closeErr    error
		expectItems int
		expectErr   error
	}{
		{name: "exhaustion", data: "a,b\nc,d\n", ctx: context.Background(), expectItems: 2},
		{name: "ctx done", data: "a,b\nc,d\n", ctx: cancelled, expectErr: context.Canceled},
		{
			name:        "close error joins the terminal error",
			data:        "a,b\n",
			ctx:         context.Background(),
			closeErr:    closeErr,
			expectItems: 1,
			expectErr:   closeErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			spy := newTestCloseSpy(tt.data, tt.closeErr)
			s := newStreamCSV[[]string](spy, ",")

			// Act
			items, err := Consume(tt.ctx, s)

			// Assert
			assert.Len(t, items, tt.expectItems)
			assert.Equal(t, 1, spy.closed, "reader should be closed exactly once")
			if tt.expectErr == nil {
				assert.NoError(t, err)
			} else {
				assert.ErrorIs(t, err, tt.expectErr)
			}
		})
	}

	t.Run("parse error closes the reader", func(t *testing.T) {
		// Arrange
		spy := newTestCloseSpy("only-one-col\n", nil)
		s := newStreamCSV[csvTest](spy, ",")

		// Act
		items, err := Consume(context.Background(), s)

		// Assert
		assert.Empty(t, items)
		assert.Error(t, err)
		assert.Equal(t, 1, spy.closed)
	})
}
