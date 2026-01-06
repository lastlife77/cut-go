package cutter

import (
	"fmt"
	"slices"
	"testing"
)

func TestCutCols(t *testing.T) {
	tests := []struct {
		str  string
		cols []int
		exp  []string
	}{
		{
			str:  "1col\t2col\t3col",
			cols: []int{2, 3},
			exp:  []string{"2col", "3col"},
		},
		{
			str:  "1col\t2col\t3col",
			cols: []int{3, 2, 3, 1},
			exp:  []string{"3col", "2col", "3col", "1col"},
		},
		{
			str:  "1col\t2col\t3col",
			cols: []int{},
			exp:  []string{},
		},
		{
			str:  "1col\t2col\t3col",
			cols: []int{1},
			exp:  []string{"1col"},
		},
		{
			str:  "1col\t2col",
			cols: []int{1, 5, 6},
			exp:  []string{"1col"},
		},
	}

	c := New()

	for i, test := range tests {
		t.Run(fmt.Sprintf("Case %v:\n", i), func(t *testing.T) {
			c.SetFields(test.cols)
			act := c.Cut(test.str)
			if !slices.Equal(act, test.exp) {
				t.Fatalf("\nActual:%v\nExpected:%v\n", act, test.exp)
			}
		})
	}
}

func TestCutColsSeparated(t *testing.T) {
	tests := []struct {
		str       string
		cols      []int
		separated bool
		exp       []string
	}{
		{
			str:       "1col",
			cols:      []int{1},
			separated: true,
			exp:       []string{},
		},
		{
			str:       "1col",
			cols:      []int{1},
			separated: false,
			exp:       []string{"1col"},
		},
	}

	c := New()

	for i, test := range tests {
		t.Run(fmt.Sprintf("Case %v:\n", i), func(t *testing.T) {
			c.SetFields(test.cols)
			c.SetSeparated(test.separated)
			act := c.Cut(test.str)
			if !slices.Equal(act, test.exp) {
				t.Fatalf("\nActual:%v\nExpected:%v\n", act, test.exp)
			}
		})
	}
}

func TestCutColsSep(t *testing.T) {
	tests := []struct {
		str  string
		cols []int
		sep  string
		exp  []string
	}{
		{
			str:  "1col 2col 3col",
			cols: []int{1},
			sep:  " ",
			exp:  []string{"1col"},
		},
		{
			str:  "1col2col3col",
			cols: []int{1, 3, 4, 8},
			sep:  "col",
			exp:  []string{"1", "3"},
		},
	}

	c := New()

	for i, test := range tests {
		t.Run(fmt.Sprintf("Case %v:\n", i), func(t *testing.T) {
			c.SetFields(test.cols)
			c.SetSep(test.sep)
			act := c.Cut(test.str)
			if !slices.Equal(act, test.exp) {
				t.Fatalf("\nActual:%v\nExpected:%v\n", act, test.exp)
			}
		})
	}
}

func TestCutSep(t *testing.T) {
	tests := []struct {
		str string
		sep string
		exp []string
	}{
		{
			str: "1col 2col 3col",
			sep: " ",
			exp: []string{"1col", "2col", "3col"},
		},
		{
			str: "1col2col3col",
			sep: "col",
			exp: []string{"1", "2", "3"},
		},
	}

	c := New()

	for i, test := range tests {
		t.Run(fmt.Sprintf("Case %v:\n", i), func(t *testing.T) {
			c.SetSep(test.sep)
			act := c.Cut(test.str)
			if !slices.Equal(act, test.exp) {
				t.Fatalf("\nActual:%v\nExpected:%v\n", act, test.exp)
			}
		})
	}
}
