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

func TestNewJSONEachRowStream(t *testing.T) {
	buf := io.NopCloser(strings.NewReader(strings.TrimSpace(`
{"p":1.1,"v":123.345,"t":"1682298820000"}
{"p":1.2,"v":123.346,"t":"1682298821000"}
{"p":1.3,"v":123.347,"t":"1682298890000"}
{"p":1,  "v":123.349,"t":"1682298891000"}
`)))

	type trade struct {
		Price  float64 `json:"p"`
		Volume float64 `json:"v"`
		Time   string  `json:"t"`
	}

	s := JSON[trade](buf)

	expected := []trade{
		{Price: 1.1, Volume: 123.345, Time: "1682298820000"},
		{Price: 1.2, Volume: 123.346, Time: "1682298821000"},
		{Price: 1.3, Volume: 123.347, Time: "1682298890000"},
		{Price: 1, Volume: 123.349, Time: "1682298891000"},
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

// ExampleJSON demonstrates reading JSON data line by line.
func ExampleJSON() {
	// Create JSON-lines data (each line is a separate JSON object)
	jsonData := `{"name":"Alice","age":25}
{"name":"Bob","age":30}
{"name":"Charlie","age":35}`

	reader := strings.NewReader(jsonData)

	// Create a JSON stream for a simple struct
	type Person struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}

	jsonStream := JSON[Person](io.NopCloser(reader))

	// Collect the results
	result, _ := Consume(context.Background(), jsonStream)
	for _, person := range result {
		fmt.Printf("Person: %s, Age: %d\n", person.Name, person.Age)
	}
	// Output:
	// Person: Alice, Age: 25
	// Person: Bob, Age: 30
	// Person: Charlie, Age: 35
}

func TestJSONEachRowStreamClosesReaderWhenStreamEnds(t *testing.T) {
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
		{name: "exhaustion", data: `{"a":1} {"a":2}`, ctx: context.Background(), expectItems: 2},
		{name: "ctx done", data: `{"a":1}`, ctx: cancelled, expectErr: context.Canceled},
		{
			name:        "close error joins the terminal error",
			data:        `{"a":1}`,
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
			s := JSON[map[string]int](spy)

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

	t.Run("decode error closes the reader and ends the stream", func(t *testing.T) {
		// Arrange
		spy := newTestCloseSpy(`{"a":1} {not json`, nil)
		s := JSON[map[string]int](spy)

		// Act
		items, err := Consume(context.Background(), s)

		// Assert
		assert.Len(t, items, 1)
		assert.Error(t, err)
		assert.NotErrorIs(t, err, io.EOF)
		assert.Equal(t, 1, spy.closed)
		assert.False(t, s.Next(context.Background()))
	})
}
