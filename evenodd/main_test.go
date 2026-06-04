package main

import "testing"

func TestFindEvenOdd(t *testing.T) {

	tests := []struct {
		name     string
		input    int
		expected string
		wantErr  bool
	}{
		{
			name:     "Even Number",
			input:    2,
			expected: "Even",
			wantErr:  false,
		},
		{
			name:     "Odd Number",
			input:    3,
			expected: "Odd",
			wantErr:  false,
		},
		{
			name:    "Zero",
			input:   0,
			wantErr: true,
		},
	}

	for _, test := range tests {

		t.Run(test.name, func(t *testing.T) {

			result, err := findEvenOdd(test.input)

			if test.wantErr {
				if err == nil {
					t.Errorf("expected error but got nil")
				}

				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)

				return
			}

			if result != test.expected {
				t.Errorf("expected %s, got %s", test.expected, result)
			}
		})
	}
}
