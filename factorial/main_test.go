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

func TestFactorial(t *testing.T) {

	tests := []struct {
		name     string
		input    int
		expected int
		wantErr  bool
	}{
		{
			name:     "Zero",
			input:    0,
			expected: 1,
			wantErr:  false,
		},
		{
			name:     "One",
			input:    1,
			expected: 1,
			wantErr:  false,
		},
		{
			name:     "Five",
			input:    5,
			expected: 120,
			wantErr:  false,
		},
		{
			name:    "Negative Number",
			input:   -1,
			wantErr: true,
		},
	}

	for _, test := range tests {

		t.Run(test.name, func(t *testing.T) {

			result, err := factorial(test.input)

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
