package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    " hello world ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "hi John",
			expected: []string{"hi", "john"},
		},
		{
			input:    "Charmander Bulbasaur PIKACHU",
			expected: []string{"charmander", "bulbasaur", "pikachu"},
		},
	}

	for i, c := range cases {
		got := cleanInput(c.input)

		if len(got) != len(c.expected) {
			t.Fatalf("test %d expected: %v, got %v", i+1, c.expected, got)
		}

		for i := range got {
			word := got[i]
			expectedWord := c.expected[i]

			if word != expectedWord {
				t.Fatalf("test %d words not match", i+1)
			}
		}
	}
}
