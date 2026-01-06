// Package cutter provides string-cutting helpers.
package cutter

import (
	"strings"
)

// Cutter provides functionality for string-cutting.
type Cutter struct {
	// separator
	sep string
	// column numbers to return
	fields []int
	// only lines containing a separator
	separated bool

	cut func(s string) []string
}

// New returns a new Cutter with default settings.
func New() *Cutter {
	c := &Cutter{
		sep:       "\t",
		fields:    nil,
		separated: false,
	}

	c.cut = c.cutDefault

	return c
}

// SetSep sets separator.
func (c *Cutter) SetSep(sep string) {
	c.sep = sep
}

// SetFields sets column numbers to return.
func (c *Cutter) SetFields(fields []int) {
	c.fields = fields
	c.cut = c.cutFields
}

// SetSeparated sets separated field.
// If true, returns only lines containing a separator.
func (c *Cutter) SetSeparated(separated bool) {
	c.separated = separated
}

// Cut splits the string s into all substrings separated by Cutter.Sep
// and returns a slice of substrings corresponding to Cutter.Cols.
func (c *Cutter) Cut(s string) []string {
	return c.cut(s)
}

func (c *Cutter) cutDefault(s string) []string {
	splits := strings.Split(s, c.sep)
	if c.separated && len(splits) < 2 {
		return []string{}
	}
	res := []string{}
	for _, field := range splits {
		if field != "" {
			res = append(res, field)
		}
	}

	return res
}

func (c *Cutter) cutFields(s string) []string {
	splits := strings.Split(s, c.sep)
	if c.separated && len(splits) < 2 {
		return []string{}
	}
	res := []string{}
	for _, field := range c.fields {
		if field > len(splits) {
			break
		}
		if splits[field-1] != "" {
			res = append(res, splits[field-1])
		}
	}

	return res
}
