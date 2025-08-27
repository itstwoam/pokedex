package main

import (
	"testing"
	"fmt"
)

func TestCleanInput(t *testing.T){
	fmt.Println("Beginning Test")
	cases := []struct {
	input	string
	expected []string
}{
	{
		input: " hello world ",
		expected: []string{"hello", "world"},
	},
	{
		input: "hello world",
		expected: []string{"hello", "world"},
	},
	{
		input: " hello ",
		expected: []string{"hello"},
	},
	{
		input: "hello ",
		expected: []string{"hello"},
	},
	{
		input: " ",
		expected: []string{},
	},
}

	for _, c := range cases {
		actual := cleanInput(c.input)
		alen := len(actual)
		elen := len(c.expected)
		if alen != elen{
			t.Errorf("Expected return slice length %v != actual return length %v", elen, alen)
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord{
				t.Errorf("Returned word %s != actual word %s", word, expectedWord)
			}
		}
	}
}
