package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "basic two words",
			input:    "hello world",
			expected: []string{"hello", "world"},
		},
		{
			name:     "multiple spaces between words",
			input:    "  hello   world",
			expected: []string{"hello", "world"},
		},
		{
			name:     "trailing spaces",
			input:    "hello world  ",
			expected: []string{"hello", "world"},
		},
		{
			name:     "single word",
			input:    "hello",
			expected: []string{"hello"},
		},
		{
			name:     "leading spaces with single word",
			input:    "  hello",
			expected: []string{"hello"},
		},
		{
			name:     "trailing spaces with single word",
			input:    "hello  ",
			expected: []string{"hello"},
		},
		{
			name:     "only spaces",
			input:    "  ",
			expected: []string{},
		},
		{
			name:     "empty string",
			input:    "",
			expected: []string{},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			actual := CleanInput(c.input)

			if len(actual) != len(c.expected) {
				t.Errorf("Expected %d words, got %d. Expected: %v, Got: %v",
					len(c.expected), len(actual), c.expected, actual)
				return
			}

			for i := range actual {
				if actual[i] != c.expected[i] {
					t.Errorf("At index %d: expected %q, got %q",
						i, c.expected[i], actual[i])
				}
			}
		})
	}
}
