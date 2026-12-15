// Package ir defines the generic arena tree that every Keel pass works on.
package ir

import (
	"sort"
	"unicode/utf8"
)

// Span is a half-open byte range [Start, End) into a Source.
type Span struct {
	Start, End int
}

// Source is the text of one Keel file plus a line index for positions.
type Source struct {
	Name       string
	Text       []byte
	lineStarts []int
}

// NewSource indexes the lines of text.
func NewSource(name string, text []byte) *Source {
	starts := []int{0}
	for i, c := range text {
		if c == '\n' {
			starts = append(starts, i+1)
		}
	}
	return &Source{Name: name, Text: text, lineStarts: starts}
}

// Position converts a byte offset to a 1-based line and column. Columns
// count Unicode code points. Offsets are clamped to the text.
func (s *Source) Position(offset int) (line, col int) {
	if offset < 0 {
		offset = 0
	}
	if offset > len(s.Text) {
		offset = len(s.Text)
	}
	i := sort.Search(len(s.lineStarts), func(i int) bool { return s.lineStarts[i] > offset }) - 1
	return i + 1, utf8.RuneCount(s.Text[s.lineStarts[i]:offset]) + 1
}

// Slice returns the source text covered by sp.
func (s *Source) Slice(sp Span) string {
	if sp.Start < 0 || sp.End > len(s.Text) || sp.Start > sp.End {
		return ""
	}
	return string(s.Text[sp.Start:sp.End])
}
