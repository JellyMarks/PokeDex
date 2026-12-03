package main
import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		got    string
		want []string
	}{
		{
			got:    "  hello  world  ",
			want: []string{"hello", "world"},
		},
		{
			got:    "  Hello  worlD",
			want: []string{"hello", "world"},
		},
		{
			got:    "HELLO  WORLD  ",
			want: []string{"hello", "world"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.got)
		// Check the length of the actual slice
		// if they don't match, use t.Errorf and continue to the next case
		if len(actual) != len(c.want) {
			t.Errorf("wanted: %v, got: %v", c.want, actual)
			continue
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.want[i]
			// Check each word in the slice
			// if they don't match, use t.Errorf to print an error message
			// and fail the test
			if word != expectedWord {
				t.Errorf("Match Failed: Given Word: %s, Wanted Word: %s", word, expectedWord)
				break
			}
		}
	}	
}