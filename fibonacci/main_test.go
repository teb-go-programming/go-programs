package main

import (
	"testing"

	"github.com/teb-go-programming/go-programs/exception"
)

func assertError(t *testing.T, got error, want error) bool {

	if got != want {
		t.Errorf("expected error %v, got %v", want, got)

		return false
	}

	return true
}

func TestFibonacci(t *testing.T) {

	tests := []struct {
		name     string
		input    int
		expected int
		wantErr  bool
	}{
		{"Zero", 0, 0, false},
		{"One", 1, 1, false},
		{"Two", 2, 1, false},
		{"Three", 3, 2, false},
		{"Five", 5, 5, false},
		{"Ten", 10, 55, false},
		{"Negative Number", -1, 0, true},
	}

	for _, test := range tests {

		t.Run(test.name, func(t *testing.T) {

			result, err := fibonacci(test.input)

			if test.wantErr {
				assertError(t, err, exception.ErrNegativeNumber)

				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)

				return
			}

			if result != test.expected {
				t.Errorf(
					"expected %d, got %d",
					test.expected,
					result,
				)
			}
		})
	}
}
