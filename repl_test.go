package main

import (
	"slices"
	"testing"
)

type testcase struct {
	name     string
	text     string
	expected []string
}

func TestCleanInput(t *testing.T) {
	tests := []testcase{
		testcase{name: "hello world", text: "  hello world  ", expected: []string{"hello", "world"}},
		testcase{name: "some test", text: "   Charmander Wartortle PIKACHU", expected: []string{"Charmander", "Wartortle", "PIKACHU"}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := cleanInput(test.text)

			if !slices.Equal(got, test.expected) {
				t.Fatalf("expected: %v, got: %v", test.expected, got)
			}
		})
	}
}
