package main

import (
	"fmt"
	"slices"
	"testing"
)

func TestParseFields(t *testing.T) {
	tests := []struct {
		fields string
		exp    []int
	}{
		{
			fields: "1,2,3",
			exp:    []int{1, 2, 3},
		},
		{
			fields: "1,2-5",
			exp:    []int{1, 2, 3, 4, 5},
		},
		{
			fields: "2-5,1-2",
			exp:    []int{2, 3, 4, 5, 1, 2},
		},
		{
			fields: "2-51-2",
			exp:    nil,
		},
		{
			fields: "2-t,1-2",
			exp:    nil,
		},
	}

	for i, test := range tests {
		t.Run(fmt.Sprintf("Case %v:\n", i), func(t *testing.T) {
			act, err := parseFields(test.fields)
			if err != nil {
				if test.exp != nil {
					t.Fatalf("\nActual: %v\nExpected: %v\n", act, test.exp)
				}
			}
			if !slices.Equal(act, test.exp) {
				t.Fatalf("\nActual: %v\nExpected: %v\n", act, test.exp)
			}
		})
	}
}
