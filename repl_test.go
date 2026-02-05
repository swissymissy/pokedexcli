package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	// start by creating a slice of test case structs
	cases := []struct{
		input string 
		expected []string 
	}{
		{
			input: " hello world ",
			expected: []string{"hello", "world"},
		},
		// add more cases here

	}

	// then loop over the cases and run the tests
	for _, c := range cases {
		actual := cleanInput(c.input)

		// check the length of the actual slice against the expected slice
		// if they don't match, use t.Errorf to print an error message
		// and fail the test
		if len(actual) != len(c.expected) {
			t.Errorf("Length mismatch. Input: %q.Expected: %v, Got: %v", c.input, c.expected, actual)
			continue // skip, does not need to check anymore.
		}

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("Word mismatch at index %d. Input: %q. Expected: %q, Got: %q", i, c.input, expectedWord, word)
			}
		}

	}

}