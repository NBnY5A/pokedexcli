package repl

import "testing"

type testSuit struct {
	input    string
	expected []string
}

func TestCleanInput(t *testing.T) {
	cases := []testSuit{
		{
			input:    "hello world",
			expected: []string{"hello", "world"},
		},
		{
			input:    "Some Testing",
			expected: []string{"some", "testing"},
		},
		{
			input:    "     Pokedex CLI      ",
			expected: []string{"pokedex", "cli"},
		},
	}

	for _, suit := range cases {
		got := cleanInput(suit.input)

		if len(got) != len(suit.expected) {
			t.Errorf("got slice with length of %d, expected length of %d", len(got), len(suit.expected))
		}

		for i := range got {
			word := got[i]
			expectedWord := suit.expected[i]

			if word != expectedWord {
				t.Errorf("got word %q, expected word %q", word, expectedWord)
				t.Fail()
			}
		}
	}
}
