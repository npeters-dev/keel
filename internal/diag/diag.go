// Package diag defines the structured diagnostics every Keel pass returns.
package diag

import (
	"sort"

	"github.com/npeters-dev/keel/internal/ir"
)

// Limit is the maximum number of diagnostics reported per run.
const Limit = 100

// Severity is "error" or, from Tier 1, "warning".
type Severity string

const Error Severity = "error"

// Span locates a diagnostic. Start and End are byte offsets; the other
// fields are 1-based and count code points.
type Span struct {
	Start   int `json:"start"`
	End     int `json:"end"`
	Line    int `json:"line"`
	Col     int `json:"col"`
	EndLine int `json:"endLine"`
	EndCol  int `json:"endCol"`
}

// Edit replaces source bytes [Start, End) with Text.
type Edit struct {
	Start int    `json:"start"`
	End   int    `json:"end"`
	Text  string `json:"text"`
}

// Fix is a suggested repair. Edits make it machine-applicable when set.
type Fix struct {
	Kind       string `json:"kind"`
	Message    string `json:"message,omitempty"`
	Prop       string `json:"prop,omitempty"`
	Suggestion string `json:"suggestion,omitempty"`
	Edits      []Edit `json:"edits,omitempty"`
}

// Diagnostic is the agent-facing contract (see docs/language/diagnostics.md).
type Diagnostic struct {
	Code     string   `json:"code"`
	Severity Severity `json:"severity"`
	Path     string   `json:"path,omitempty"`
	Span     Span     `json:"span"`
	Message  string   `json:"message"`
	Expected string   `json:"expected,omitempty"`
	Found    string   `json:"found,omitempty"`
	Legal    []string `json:"legal,omitempty"`
	Fix      *Fix     `json:"fix,omitempty"`
}

// NewSpan resolves line and column information for sp.
func NewSpan(src *ir.Source, sp ir.Span) Span {
	l, c := src.Position(sp.Start)
	el, ec := src.Position(sp.End)
	return Span{Start: sp.Start, End: sp.End, Line: l, Col: c, EndLine: el, EndCol: ec}
}

// New builds a diagnostic for code. The severity comes from the catalog.
// An unknown code is a programming error and panics.
func New(src *ir.Source, code string, sp ir.Span, msg string) Diagnostic {
	e, ok := catalog[code]
	if !ok {
		panic("diag: unknown code " + code)
	}
	return Diagnostic{Code: code, Severity: e.Severity, Span: NewSpan(src, sp), Message: msg}
}

// Sink collects diagnostics up to Limit.
type Sink struct {
	list []Diagnostic
}

// NewSink returns an empty sink.
func NewSink() *Sink { return &Sink{} }

// Add records d unless the limit has been reached.
func (s *Sink) Add(d Diagnostic) {
	if len(s.list) < Limit {
		s.list = append(s.list, d)
	}
}

// All returns the diagnostics sorted by (start offset, code).
func (s *Sink) All() []Diagnostic {
	out := append([]Diagnostic(nil), s.list...)
	Sort(out)
	return out
}

// Sort orders diagnostics by (start offset, code), keeping equal ones in
// their original order.
func Sort(ds []Diagnostic) {
	sort.SliceStable(ds, func(i, j int) bool {
		if ds[i].Span.Start != ds[j].Span.Start {
			return ds[i].Span.Start < ds[j].Span.Start
		}
		return ds[i].Code < ds[j].Code
	})
}

// HasErrors reports whether any diagnostic is an error.
func HasErrors(ds []Diagnostic) bool {
	for _, d := range ds {
		if d.Severity == Error {
			return true
		}
	}
	return false
}
