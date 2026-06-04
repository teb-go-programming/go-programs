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

func TestCheckPalindromeNumber(t *testing.T) {

	tests := []struct {
		name     string
		input    int64
		expected bool
		wantErr  bool
	}{
		{
			name:     "Palindrome Number",
			input:    121,
			expected: true,
			wantErr:  false,
		},
		{
			name:     "Non Palindrome Number",
			input:    123,
			expected: false,
			wantErr:  false,
		},
		{
			name:     "Single Digit",
			input:    7,
			expected: true,
			wantErr:  false,
		},
		{
			name:     "Zero",
			input:    0,
			expected: true,
			wantErr:  false,
		},
		{
			name:    "Negative Number",
			input:   -121,
			wantErr: true,
		},
	}

	for _, test := range tests {

		t.Run(test.name, func(t *testing.T) {

			result, err := checkPalindromeNumber(test.input)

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
					"expected %t, got %t",
					test.expected,
					result,
				)
			}
		})
	}
}
