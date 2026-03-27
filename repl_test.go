package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {

	tests := []struct {
		name string
		in string
		want []string
	} {
		{name: "1", in: " Hello World ", want: []string{"hello", "world"}},
		{name: "2", in: " Hey is this thing working.       ", want: []string{"hey", "is", "this", "thing", "working."}},
		{name: "3", in: "     ", want: []string{}},
		{name: "4", in: " YES THIS WORKS", want: []string{"yes", "this", "works"}},
	}
	
	for _, test := range tests {
		got := cleanInput(test.in)
		if len(got) != len(test.want) {
			t.Errorf("Mismatch in array lengths test: %v", test.name)
		}
		for i, item := range got {
			if item != test.want[i] {
				t.Errorf("Expected does not match output test: %v", test.name)
			}
		}
	}

}
